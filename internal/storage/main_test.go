package storage

import (
	"fmt"
	"os"
	"testing"
)

const isolatedHomePattern = "lgtmfaster-storage-test-home-*"

// TestMain points HOME at a throwaway directory and clears the config dir override, so no test
// reads or writes the real ~/.lgtmfaster (its files may be symlinks into a dotfiles repo).
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", isolatedHomePattern)
	if err != nil {
		fmt.Fprintf(os.Stderr, "storage: failed to create isolated HOME: %v\n", err)
		os.Exit(1)
	}
	os.Setenv("HOME", home)
	os.Unsetenv(ConfigDirEnv)
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}
