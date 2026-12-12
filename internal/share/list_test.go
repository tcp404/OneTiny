package share

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

type unreadableEntry struct {
	os.DirEntry
	err error
}

func (e unreadableEntry) Info() (fs.FileInfo, error) { return nil, e.err }

func TestListEntryMetadataErrors(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "keep"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		err  error
		skip bool
	}{{"removed", fs.ErrNotExist, true}, {"unreadable", fs.ErrPermission, false}} {
		t.Run(tc.name, func(t *testing.T) {
			input := []os.DirEntry{unreadableEntry{entries[0], &fs.PathError{Op: "stat", Path: "other", Err: tc.err}}, entries[0]}
			got, err := listEntries(root, root, input)
			if tc.skip {
				if err != nil || len(got) != 1 || got[0].Name != "keep" {
					t.Fatalf("listing = %+v, err %v", got, err)
				}
			} else if !errors.Is(err, tc.err) {
				t.Fatalf("got %v, want %v", err, tc.err)
			}
		})
	}
}
