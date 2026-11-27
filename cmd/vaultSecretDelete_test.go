package cmd

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/soerenschneider/sc/internal/vault"
)

// fakeKv2Tree is a mount holding secrets at the given paths.
type fakeKv2Tree struct {
	secrets  map[string]*vault.SecretMetadata
	deleted  []string
	purged   []string
	restored map[string][]int
	failOn   string
}

func (f *fakeKv2Tree) List(_ context.Context, _, prefix string) ([]vault.Entry, error) {
	seen := map[string]bool{}
	var out []vault.Entry
	for p := range f.secrets {
		rest, ok := strings.CutPrefix(p, prefix)
		if !ok {
			continue
		}
		name, _, isDir := strings.Cut(rest, "/")
		if !seen[name] {
			seen[name] = true
			out = append(out, vault.Entry{Name: name, IsDir: isDir})
		}
	}
	if len(out) == 0 {
		return nil, &vault.VaultError{Kind: vault.ErrKindNotFound}
	}
	return out, nil
}

func (f *fakeKv2Tree) GetMetadata(_ context.Context, _, path string) (*vault.SecretMetadata, error) {
	md, ok := f.secrets[path]
	if !ok {
		return nil, &vault.VaultError{Kind: vault.ErrKindNotFound}
	}
	return md, nil
}

func (f *fakeKv2Tree) SoftDelete(_ context.Context, _, path string) error {
	if path == f.failOn {
		return errors.New("boom")
	}
	f.deleted = append(f.deleted, path)
	return nil
}

func (f *fakeKv2Tree) Purge(_ context.Context, _, path string) error {
	f.purged = append(f.purged, path)
	return nil
}

func (f *fakeKv2Tree) Undelete(_ context.Context, _, path string, versions []int) error {
	if f.restored == nil {
		f.restored = map[string][]int{}
	}
	f.restored[path] = versions
	return nil
}

func newFakeTree(paths ...string) *fakeKv2Tree {
	f := &fakeKv2Tree{secrets: map[string]*vault.SecretMetadata{}}
	for _, p := range paths {
		f.secrets[p] = &vault.SecretMetadata{CurrentVersion: 1, Versions: []vault.VersionInfo{{Version: 1}}}
	}
	return f
}

func TestCollectSecrets(t *testing.T) {
	store := newFakeTree("a/x", "a/b/y", "a/b/c/z", "other/w", "top")

	got, err := collectSecrets(context.Background(), store, "secret", "a/", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a/b/c/z", "a/b/y", "a/x"}; !slices.Equal(got, want) {
		t.Errorf("expected %v, got %v", want, got)
	}

	got, err = collectSecrets(context.Background(), store, "secret", "", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 {
		t.Errorf("expected all 5 secrets from the root, got %v", got)
	}

	got, err = collectSecrets(context.Background(), store, "secret", "missing/", time.Second)
	if err != nil || len(got) != 0 {
		t.Errorf("expected nothing for a missing folder, got %v, %v", got, err)
	}
}

func TestResolveSecretPaths(t *testing.T) {
	store := newFakeTree("a/x", "a/b/y", "top")

	got, err := resolveSecretPaths(context.Background(), store, "secret", []string{"/top", "top"}, false, time.Second)
	if err != nil || !slices.Equal(got, []string{"top"}) {
		t.Errorf("expected [top], got %v, %v", got, err)
	}

	if _, err := resolveSecretPaths(context.Background(), store, "secret", []string{"nope"}, false, time.Second); err == nil {
		t.Error("expected an error for a missing secret")
	}
	if _, err := resolveSecretPaths(context.Background(), store, "secret", []string{"a/"}, false, time.Second); err == nil {
		t.Error("expected an error for a folder without --recursive")
	}

	got, err = resolveSecretPaths(context.Background(), store, "secret", []string{"a", "a/b"}, true, time.Second)
	if err != nil || !slices.Equal(got, []string{"a/b/y", "a/x"}) {
		t.Errorf("expected deduplicated secrets below a/, got %v, %v", got, err)
	}
}

func TestDeleteSecrets(t *testing.T) {
	store := newFakeTree()
	store.failOn = "b"

	errs := deleteSecrets(context.Background(), store, "secret", []string{"a", "b", "c"}, false, time.Second)
	if len(errs) != 1 || !strings.HasPrefix(errs[0].Error(), "b:") {
		t.Errorf("expected a single error for b, got %v", errs)
	}
	if !slices.Equal(store.deleted, []string{"a", "c"}) || len(store.purged) != 0 {
		t.Errorf("expected a and c to be soft-deleted, got %v, purged %v", store.deleted, store.purged)
	}

	errs = deleteSecrets(context.Background(), store, "secret", []string{"a"}, true, time.Second)
	if len(errs) != 0 || !slices.Equal(store.purged, []string{"a"}) {
		t.Errorf("expected a to be purged, got %v, %v", store.purged, errs)
	}
}

func TestUndeleteSecret(t *testing.T) {
	deleted := time.Now()
	store := &fakeKv2Tree{secrets: map[string]*vault.SecretMetadata{
		"live": {CurrentVersion: 2, Versions: []vault.VersionInfo{{Version: 2}, {Version: 1, DeletedAt: deleted}}},
		"gone": {CurrentVersion: 3, Versions: []vault.VersionInfo{{Version: 3, DeletedAt: deleted}, {Version: 2, Destroyed: true}}},
	}}
	ctx := context.Background()

	if _, err := undeleteSecret(ctx, store, "secret", "live", nil, time.Second); !errors.Is(err, errNothingToUndelete) {
		t.Errorf("expected nothing to undelete for a live secret, got %v", err)
	}

	v, err := undeleteSecret(ctx, store, "secret", "live", []int{1}, time.Second)
	if err != nil || !slices.Equal(v, []int{1}) || !slices.Equal(store.restored["live"], []int{1}) {
		t.Errorf("expected version 1 to be restored, got %v, %v", v, err)
	}

	v, err = undeleteSecret(ctx, store, "secret", "gone", nil, time.Second)
	if err != nil || !slices.Equal(v, []int{3}) {
		t.Errorf("expected the latest version to be restored, got %v, %v", v, err)
	}

	if _, err := undeleteSecret(ctx, store, "secret", "gone", []int{2}, time.Second); err == nil {
		t.Error("expected an error for a destroyed version")
	}
	if _, err := undeleteSecret(ctx, store, "secret", "gone", []int{9}, time.Second); err == nil {
		t.Error("expected an error for a missing version")
	}
	if _, err := undeleteSecret(ctx, store, "secret", "missing", nil, time.Second); !vault.IsNotFound(err) {
		t.Errorf("expected not found for a missing secret, got %v", err)
	}
}
