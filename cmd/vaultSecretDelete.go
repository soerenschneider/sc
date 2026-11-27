package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/sc/internal/tui"
	"github.com/soerenschneider/sc/internal/vault"
	"github.com/soerenschneider/sc/pkg"
	"github.com/spf13/cobra"
)

const (
	vaultSecretRecursive = "recursive"
	vaultSecretPermanent = "permanent"

	// vaultSecretDeleteListMax caps the number of paths shown before asking for confirmation.
	vaultSecretDeleteListMax = 25
)

var vaultSecretDeleteCmd = &cobra.Command{
	Use:     "delete <path>...",
	Aliases: []string{"del", "rm"},
	Short:   "Delete Vault KV2 secrets",
	Long: `Delete Vault KV2 secrets.

By default, the latest version of each secret is soft-deleted. Its data is no longer readable,
but it can be restored using 'sc vault secret undelete'. Older versions are left untouched.

Using --permanent, the metadata and every version of each secret are deleted instead. This can
not be undone.

Using --recursive, every path is treated as a folder and every secret below it is deleted.

Unless --force is given, the deletion has to be confirmed.`,
	Example: `  sc vault secret delete my/app
  sc vault secret delete -r my/old-stuff
  sc vault secret delete -r --permanent my/old-stuff -f`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		recursive := pkg.MustGetBool(cmd, vaultSecretRecursive)
		permanent := pkg.MustGetBool(cmd, vaultSecretPermanent)
		force := pkg.MustGetBool(cmd, vaultForce)
		if !force && !isTerminal(os.Stdin) {
			log.Fatal().Msgf("deletion can not be confirmed without terminal, use --%s", vaultForce)
		}

		client := vault.MustAuthenticateClient(vault.MustBuildClient(cmd))
		mount := pkg.GetString(cmd, vaultMountPath)

		paths, err := tui.LoadWithSpinner(cmd.Context(), "Looking up secrets...", func(ctx context.Context) ([]string, error) {
			return resolveSecretPaths(ctx, client, mount, args, recursive, vaultDefaultTimeout)
		})
		if err != nil {
			log.Fatal().Msg(vault.HumanizeError(err, "looking up secrets"))
		}
		if len(paths) == 0 {
			log.Info().Msg("No secrets found, nothing to delete")
			return
		}

		if !force {
			printSecretPaths(mount, paths)
			question := fmt.Sprintf("Soft-delete the latest version of %d secret(s)?", len(paths))
			if permanent {
				question = fmt.Sprintf("Permanently delete %d secret(s) including all versions? This can not be undone.", len(paths))
			}
			if tui.SelectInput(question, []string{"no", "yes"}) != "yes" {
				log.Info().Msg("Aborted, nothing has been deleted")
				return
			}
		}

		errs := deleteSecrets(cmd.Context(), client, mount, paths, permanent, vaultDefaultTimeout)
		for _, err := range errs {
			log.Error().Msg(vault.HumanizeError(err, "deleting secret"))
		}
		deleted := len(paths) - len(errs)
		if permanent {
			log.Info().Msgf("Permanently deleted %d secret(s)", deleted)
		} else {
			log.Info().Msgf("Soft-deleted %d secret(s), restore them using 'sc vault secret undelete'", deleted)
		}
		if len(errs) > 0 {
			log.Fatal().Msgf("could not delete %d secret(s)", len(errs))
		}
	},
}

// secretLister is the subset of the vault client needed to find secrets.
type secretLister interface {
	List(ctx context.Context, mount, prefix string) ([]vault.Entry, error)
	GetMetadata(ctx context.Context, mount, path string) (*vault.SecretMetadata, error)
}

type secretDeleter interface {
	SoftDelete(ctx context.Context, mount, path string) error
	Purge(ctx context.Context, mount, path string) error
}

// resolveSecretPaths returns the secrets the given paths refer to. Without recursive, every path
// has to be an existing secret. With recursive, every path is a folder that is searched for secrets.
func resolveSecretPaths(ctx context.Context, store secretLister, mount string, args []string, recursive bool, timeout time.Duration) ([]string, error) {
	var paths []string
	seen := map[string]bool{}
	for _, arg := range args {
		arg = strings.TrimPrefix(arg, "/")
		if !recursive {
			if arg == "" || strings.HasSuffix(arg, "/") {
				return nil, fmt.Errorf("%q is a folder, use --%s to delete every secret below it", arg, vaultSecretRecursive)
			}
			reqCtx, cancel := context.WithTimeout(ctx, timeout)
			_, err := store.GetMetadata(reqCtx, mount, arg)
			cancel()
			if vault.IsNotFound(err) {
				return nil, fmt.Errorf("secret %q does not exist", arg)
			}
			if err != nil {
				return nil, err
			}
			if !seen[arg] {
				seen[arg] = true
				paths = append(paths, arg)
			}
			continue
		}

		found, err := collectSecrets(ctx, store, mount, normalizePrefix(arg), timeout)
		if err != nil {
			return nil, err
		}
		for _, p := range found {
			if !seen[p] {
				seen[p] = true
				paths = append(paths, p)
			}
		}
	}
	return paths, nil
}

// collectSecrets returns the paths of all secrets below prefix, which is "" for the mount root
// and otherwise ends with "/".
func collectSecrets(ctx context.Context, store secretLister, mount, prefix string, timeout time.Duration) ([]string, error) {
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	entries, err := store.List(reqCtx, mount, prefix)
	cancel()
	if err != nil && !vault.IsNotFound(err) {
		return nil, err
	}

	var paths []string
	for _, e := range sortEntries(entries) {
		if !e.IsDir {
			paths = append(paths, prefix+e.Name)
			continue
		}
		below, err := collectSecrets(ctx, store, mount, prefix+e.Name+"/", timeout)
		if err != nil {
			return nil, err
		}
		paths = append(paths, below...)
	}
	return paths, nil
}

// deleteSecrets deletes every secret and returns the errors of those that could not be deleted.
// A failure does not stop the remaining secrets from being deleted.
func deleteSecrets(ctx context.Context, store secretDeleter, mount string, paths []string, permanent bool, timeout time.Duration) []error {
	var errs []error
	for _, p := range paths {
		reqCtx, cancel := context.WithTimeout(ctx, timeout)
		var err error
		if permanent {
			err = store.Purge(reqCtx, mount, p)
		} else {
			err = store.SoftDelete(reqCtx, mount, p)
		}
		cancel()
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p, err))
			continue
		}
		log.Debug().Msgf("Deleted secret %q", p)
	}
	return errs
}

func printSecretPaths(mount string, paths []string) {
	for i, p := range paths {
		if i == vaultSecretDeleteListMax {
			fmt.Fprintf(os.Stderr, "  … and %d more\n", len(paths)-i)
			break
		}
		fmt.Fprintf(os.Stderr, "  %s/%s\n", strings.TrimRight(mount, "/"), p)
	}
}

var vaultSecretUndeleteCmd = &cobra.Command{
	Use:     "undelete <path>...",
	Aliases: []string{"restore"},
	Short:   "Restore soft-deleted Vault KV2 secrets",
	Long: `Restore soft-deleted Vault KV2 secrets.

By default, the latest version of each secret is restored if it is soft-deleted. Secrets whose
latest version is not deleted are skipped. Using --version, specific versions are restored instead.

Using --recursive, every path is treated as a folder and every secret below it is restored.

Destroyed versions and permanently deleted secrets can not be restored.`,
	Example: `  sc vault secret undelete my/app
  sc vault secret undelete my/app --version 3
  sc vault secret undelete -r my/old-stuff`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		recursive := pkg.MustGetBool(cmd, vaultSecretRecursive)
		versions, _ := cmd.Flags().GetIntSlice(vaultSecretUndeleteVersion)
		if recursive && len(versions) > 0 {
			log.Fatal().Msgf("--%s can not be combined with --%s", vaultSecretUndeleteVersion, vaultSecretRecursive)
		}

		client := vault.MustAuthenticateClient(vault.MustBuildClient(cmd))
		mount := pkg.GetString(cmd, vaultMountPath)

		paths, err := tui.LoadWithSpinner(cmd.Context(), "Looking up secrets...", func(ctx context.Context) ([]string, error) {
			return resolveSecretPaths(ctx, client, mount, args, recursive, vaultDefaultTimeout)
		})
		if err != nil {
			log.Fatal().Msg(vault.HumanizeError(err, "looking up secrets"))
		}

		restored, failed := 0, 0
		for _, p := range paths {
			v, err := undeleteSecret(cmd.Context(), client, mount, p, versions, vaultDefaultTimeout)
			switch {
			case errors.Is(err, errNothingToUndelete):
				log.Debug().Msgf("Latest version of %q is not deleted, skipping", p)
			case err != nil:
				failed++
				log.Error().Msg(vault.HumanizeError(err, fmt.Sprintf("restoring secret %q", p)))
			default:
				restored++
				log.Info().Ints("versions", v).Msgf("Restored secret %q", p)
			}
		}
		if restored == 0 && failed == 0 {
			log.Info().Msg("No soft-deleted secrets found, nothing to restore")
		}
		if failed > 0 {
			log.Fatal().Msgf("could not restore %d secret(s)", failed)
		}
	},
}

const vaultSecretUndeleteVersion = "version"

var errNothingToUndelete = errors.New("latest version is not deleted")

type secretUndeleter interface {
	GetMetadata(ctx context.Context, mount, path string) (*vault.SecretMetadata, error)
	Undelete(ctx context.Context, mount, path string, versions []int) error
}

// undeleteSecret restores the given versions of a secret, or its latest version if none are given.
// It returns the restored versions, or errNothingToUndelete if the latest version is not deleted.
func undeleteSecret(ctx context.Context, store secretUndeleter, mount, path string, versions []int, timeout time.Duration) ([]int, error) {
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	md, err := store.GetMetadata(reqCtx, mount, path)
	cancel()
	if err != nil {
		return nil, err
	}

	byVersion := make(map[int]vault.VersionInfo, len(md.Versions))
	for _, v := range md.Versions {
		byVersion[v.Version] = v
	}

	if len(versions) == 0 {
		latest, ok := byVersion[md.CurrentVersion]
		if !ok || (latest.DeletedAt.IsZero() && !latest.Destroyed) {
			return nil, errNothingToUndelete
		}
		versions = []int{md.CurrentVersion}
	}

	for _, v := range versions {
		info, ok := byVersion[v]
		switch {
		case !ok:
			return nil, fmt.Errorf("version %d does not exist", v)
		case info.Destroyed:
			return nil, fmt.Errorf("version %d is destroyed and can not be restored", v)
		}
	}

	reqCtx, cancel = context.WithTimeout(ctx, timeout)
	defer cancel()
	return versions, store.Undelete(reqCtx, mount, path, versions)
}

func init() {
	vaultSecretCmd.AddCommand(vaultSecretDeleteCmd)
	vaultSecretDeleteCmd.Flags().BoolP(vaultSecretRecursive, "r", false, "Delete every secret below the given folders")
	vaultSecretDeleteCmd.Flags().Bool(vaultSecretPermanent, false, "Delete the metadata and all versions, which can not be undone")
	vaultSecretDeleteCmd.Flags().BoolP(vaultForce, "f", false, "Skip the confirmation prompt")

	vaultSecretCmd.AddCommand(vaultSecretUndeleteCmd)
	vaultSecretUndeleteCmd.Flags().BoolP(vaultSecretRecursive, "r", false, "Restore every secret below the given folders")
	vaultSecretUndeleteCmd.Flags().IntSlice(vaultSecretUndeleteVersion, nil, "Restore these versions instead of the latest one, can be given multiple times")
}
