package taskwarrior

import (
	"slices"
	"testing"
)

func TestBuildArgs_Context(t *testing.T) {
	ptr := func(s string) *string { return &s }
	tests := []struct {
		name    string
		context *string
		want    []string
	}{
		{"active context kept", nil, []string{"add", "x", "project:p"}},
		{"context overridden", ptr("dus"), []string{"rc.context=dus", "add", "x", "project:p"}},
		{"context cleared", ptr(""), []string{"rc.context=", "add", "x", "project:p"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildArgs(AddOptions{Description: "x", Project: "p", Context: tt.context})
			if !slices.Equal(got, tt.want) {
				t.Errorf("BuildArgs() = %q, want %q", got, tt.want)
			}
		})
	}
}
