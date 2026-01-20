package fzf

import (
	"testing"
)

func TestNewWithCommandName(t *testing.T) {
	_, err := New("fzf", []string{"--version"})
	if err != nil {
		t.Fatalf("Expected New('fzf') to work, but got error: %v", err)
	}
}

func TestNewWithAbsolutePath(t *testing.T) {
	// Assuming fzf is at /usr/sbin/fzf based on previous checks, but let's use LookPath to be safe in test environment
	// or just hardcode if we are sure. "which fzf" said /usr/sbin/fzf.
	path := "/usr/sbin/fzf"
	_, err := New(path, []string{"--version"})
	if err != nil {
		t.Fatalf("Expected New('%s') to work, but got error: %v", path, err)
	}
}
