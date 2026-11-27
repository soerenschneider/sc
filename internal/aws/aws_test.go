package aws

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestListProfiles(t *testing.T) {
	dir := t.TempDir()
	configFile := filepath.Join(dir, "config")
	credentialsFile := filepath.Join(dir, "credentials")

	if err := os.WriteFile(configFile, []byte(`[default]
region = eu-central-1

[profile  prod]
region = eu-west-1

[sso-session corp]
sso_region = eu-central-1
`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(credentialsFile, []byte(`[default]
aws_access_key_id = x

[dev]
aws_access_key_id = y
`), 0600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("AWS_CONFIG_FILE", configFile)
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", credentialsFile)

	got, err := ListProfiles()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"default", "dev", "prod"}
	if !slices.Equal(got, want) {
		t.Errorf("ListProfiles() = %v, want %v", got, want)
	}
}

func TestListProfilesMissingFiles(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(dir, "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))

	got, err := ListProfiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("ListProfiles() = %v, want none", got)
	}
}

func TestIsAwsManaged(t *testing.T) {
	tests := []struct {
		name    string
		aliases []string
		want    bool
	}{
		{"no alias", nil, false},
		{"customer alias", []string{"alias/my-key"}, false},
		{"aws alias", []string{"alias/aws/s3"}, true},
		{"mixed", []string{"alias/aws/s3", "alias/my-key"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isAwsManaged(KmsKey{Aliases: tt.aliases}); got != tt.want {
				t.Errorf("isAwsManaged() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRegionFromKeyID(t *testing.T) {
	tests := map[string]string{
		"arn:aws:kms:eu-central-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab": "eu-central-1",
		"arn:aws:kms:us-west-2:111122223333:alias/my-key":                                "us-west-2",
		"alias/my-key":                         "",
		"1234abcd-12ab-34cd-56ef-1234567890ab": "",
	}
	for keyID, want := range tests {
		if got := RegionFromKeyID(keyID); got != want {
			t.Errorf("RegionFromKeyID(%q) = %q, want %q", keyID, got, want)
		}
	}
}
