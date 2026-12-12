package share

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"
)

type unreadableEntry struct {
	os.DirEntry
	err error
}

func (e unreadableEntry) Info() (fs.FileInfo, error) { return nil, e.err }

func TestListSortsDirectoriesFirstAndPreservesTies(t *testing.T) {
	// Construct the input explicitly: a host filesystem may be case insensitive.
	fsys := fstest.MapFS{"b": {}, "B": {}, "a": {}, "Zdir": {Mode: fs.ModeDir}, "adir": {Mode: fs.ModeDir}}
	var input []fs.DirEntry
	for _, name := range []string{"b", "Zdir", "B", "a", "adir"} {
		info, err := fs.Stat(fsys, name)
		if err != nil {
			t.Fatal(err)
		}
		input = append(input, fs.FileInfoToDirEntry(info))
	}
	entries, err := listEntries(input)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name)
	}
	want := []string{"adir", "Zdir", "a", "b", "B"}
	if !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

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
			got, err := listEntries(input)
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
