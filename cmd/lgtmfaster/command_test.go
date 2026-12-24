package main

import (
	"errors"
	"flag"
	"testing"
)

func TestValidateCommand(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{"no command", []string{}, nil},
		{"link here", []string{linkCommand}, nil},
		{"link a folder", []string{linkCommand, "~/src/repo"}, nil},
		{"two folders", []string{linkCommand, "a", "b"}, errTooManyLinkPaths},
		{"unknown command", []string{"unlink"}, errUnknownCommand},
		{"with a listing", []string{"-prs", linkCommand}, errLinkWithOptions},
		{"with a pull request", []string{"-pr", linkCommand}, errLinkWithOptions},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := flag.NewFlagSet(programName, flag.ContinueOnError)
			_, prFlags, listFlags, _ := registerFlags(fs)
			if err := fs.Parse(tt.args); err != nil {
				t.Fatal(err)
			}

			err := validateCommand(fs.Args(), prFlags, listFlags)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestLinkFolder_DefaultsToTheCurrentFolder(t *testing.T) {
	if got := linkFolder([]string{linkCommand}); got != currentRepository {
		t.Errorf("linkFolder = %q, want %q", got, currentRepository)
	}
	if got := linkFolder([]string{linkCommand, "repo"}); got != "repo" {
		t.Errorf("linkFolder = %q, want repo", got)
	}
}
