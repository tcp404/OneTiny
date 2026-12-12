package share

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tcp404/OneTiny/internal/kit/safepath"
)

type Entry struct {
	Size  int64
	IsDir bool
	Name  string
}

func ParseWildcardFilename(filename string) string {
	if filename == "" || filename == "/" {
		return "/"
	}
	return strings.TrimPrefix(filename, "/")
}

func CleanRelPath(filePath string) string {
	if filePath == "/" {
		return "/"
	}
	cleaned := filepath.Clean(filePath)
	if cleaned == "." {
		return "/"
	}
	return cleaned
}

func IsDir(rootPath, filePath string) bool {
	if filePath == "/" {
		return true
	}
	target, ok := safepath.ResolveExistingWithinRoot(rootPath, filePath)
	if !ok {
		return false
	}
	fInfo, err := os.Stat(target)
	if err != nil || fInfo == nil {
		return false
	}
	return fInfo.IsDir()
}

func IsOverLevel(rootPath string, maxLevel uint8, relPath string, isFile bool, isDownload bool) bool {
	cleanRoot, err := filepath.Abs(rootPath)
	if err != nil {
		return true
	}
	target, ok := safepath.ResolveWithinRoot(rootPath, relPath)
	if !ok {
		return true
	}
	if PathExists(target) {
		target, ok = safepath.ResolveExistingWithinRoot(rootPath, relPath)
		if !ok {
			return true
		}
	}
	rel, err := filepath.Rel(cleanRoot, target)
	if err != nil {
		return true
	}
	parts := strings.Split(rel, string(filepath.Separator))
	level := len(parts)
	if parts[0] == "." {
		level = 0
	}
	if isFile || isDownload {
		level--
	}
	return level > int(maxLevel)
}

func PathExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func List(absPath string) ([]Entry, error) {
	dirEntries, err := os.ReadDir(absPath)
	if err != nil {
		return nil, err
	}

	return listEntries(dirEntries)
}

func listEntries(dirEntries []os.DirEntry) ([]Entry, error) {
	entries := make([]Entry, 0, len(dirEntries))

	for _, f := range dirEntries {
		info, err := f.Info()
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		size := info.Size()
		if info.IsDir() {
			size = 0
		}
		entries = append(entries, Entry{Name: f.Name(), Size: size, IsDir: info.IsDir()})
	}
	slices.SortStableFunc(entries, func(a, b Entry) int {
		switch {
		case a.IsDir && !b.IsDir:
			return -1
		case !a.IsDir && b.IsDir:
			return 1
		default:
			return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		}
	})
	return entries, nil
}

func SafeUploadFilename(filename string) (string, bool) {
	base := path.Base(strings.ReplaceAll(filename, "\\", "/"))
	base = filepath.Base(base)
	if base == "" || base == "." || base == ".." {
		return "", false
	}
	return base, true
}
