// Package aws contains helpers to interact with AWS services.
package aws

import (
	"bufio"
	"context"
	"errors"
	"os"
	"slices"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
)

// LoadConfig loads the AWS config the same way the AWS CLI does. Profile and region are
// only applied if not empty, so the usual environment variables and shared config are honored.
func LoadConfig(ctx context.Context, profile, region string) (aws.Config, error) {
	var opts []func(*config.LoadOptions) error
	if profile != "" {
		opts = append(opts, config.WithSharedConfigProfile(profile))
	}
	if region != "" {
		opts = append(opts, config.WithRegion(region))
	}
	return config.LoadDefaultConfig(ctx, opts...)
}

// HasEnvCredentialsOrProfile returns true if the environment already determines which
// credentials are used, so there is no need to ask for a profile.
func HasEnvCredentialsOrProfile() bool {
	for _, env := range []string{"AWS_PROFILE", "AWS_DEFAULT_PROFILE", "AWS_ACCESS_KEY_ID", "AWS_WEB_IDENTITY_TOKEN_FILE", "AWS_CONTAINER_CREDENTIALS_FULL_URI", "AWS_CONTAINER_CREDENTIALS_RELATIVE_URI"} {
		if os.Getenv(env) != "" {
			return true
		}
	}
	return false
}

// ListProfiles returns the sorted names of the profiles defined in the shared config and
// credentials files. Files that do not exist are ignored.
func ListProfiles() ([]string, error) {
	var profiles []string

	configProfiles, err := readSections(configFile(), func(section string) (string, bool) {
		if section == "default" {
			return section, true
		}
		return strings.CutPrefix(section, "profile ")
	})
	if err != nil {
		return nil, err
	}
	profiles = append(profiles, configProfiles...)

	credentialProfiles, err := readSections(credentialsFile(), func(section string) (string, bool) {
		return section, true
	})
	if err != nil {
		return nil, err
	}
	profiles = append(profiles, credentialProfiles...)

	slices.Sort(profiles)
	return slices.Compact(profiles), nil
}

func configFile() string {
	if file := os.Getenv("AWS_CONFIG_FILE"); file != "" {
		return file
	}
	return config.DefaultSharedConfigFilename()
}

func credentialsFile() string {
	if file := os.Getenv("AWS_SHARED_CREDENTIALS_FILE"); file != "" {
		return file
	}
	return config.DefaultSharedCredentialsFilename()
}

// readSections returns the names of the ini sections of the given file that are accepted by profileName.
func readSections(file string, profileName func(section string) (string, bool)) ([]string, error) {
	f, err := os.Open(file) //#nosec:G304
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()

	var names []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "[") || !strings.HasSuffix(line, "]") {
			continue
		}
		section := strings.Join(strings.Fields(line[1:len(line)-1]), " ")
		if name, ok := profileName(section); ok && name != "" {
			names = append(names, name)
		}
	}
	return names, scanner.Err()
}
