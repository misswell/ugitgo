package app

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Never clean UNC prefixes into ostensibly local paths. No filesystem probes
// here: both input strings have to pass before the worker inspects either one.
func tableCompareLocalPath(raw string) (string, bool) {
	path := expandHome(strings.TrimSpace(raw))
	if !filepath.IsAbs(path) || strings.HasPrefix(path, "//") || strings.HasPrefix(path, `\\`) || strings.ContainsAny(path, "\x00\r\n") {
		return "", false
	}
	volume := filepath.VolumeName(path)
	if runtime.GOOS == "windows" && (len(volume) != 2 || volume[1] != ':') {
		return "", false
	}
	if strings.Contains(path[len(volume):], ":") {
		return "", false
	}
	path = filepath.Clean(path)
	if runtime.GOOS == "darwin" && (strings.HasPrefix(path, "/var/") || strings.HasPrefix(path, "/tmp/") || strings.HasPrefix(path, "/etc/")) {
		path = "/private" + path
	}
	return path, true
}

type tableCompareMount struct {
	root  string
	local bool
}

func tableCompareOnLocalMount(path string, mounts []tableCompareMount) bool {
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
		path = strings.ToLower(path)
	}
	best, local := -1, false
	for _, mount := range mounts {
		root := mount.root
		if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
			root = strings.ToLower(root)
		}
		if len(root) >= best && (path == root || strings.HasPrefix(path, strings.TrimSuffix(root, string(filepath.Separator))+string(filepath.Separator))) {
			best, local = len(root), mount.local
		}
	}
	return local
}

func tableCompareCheckInputs(source, target string) tableCompareProblemKind {
	mounts := tableCompareMounts(source, target)
	for _, path := range []string{source, target} {
		if !filepath.IsAbs(path) || !tableCompareOnLocalMount(path, mounts) {
			return tableCompareNotLocal
		}
	}
	for _, path := range []string{source, target} {
		volume := filepath.VolumeName(path)
		current := volume + string(filepath.Separator)
		for _, part := range strings.Split(path[len(current):], string(filepath.Separator)) {
			current = filepath.Join(current, part)
			info, err := os.Lstat(current)
			if errors.Is(err, os.ErrNotExist) {
				return tableCompareFileNotFound
			}
			if err != nil {
				return tableCompareFileUnreadable
			}
			if info.Mode()&os.ModeSymlink != 0 || tableCompareReparse(info) {
				return tableCompareNotLocal
			}
			if current == path {
				if info.IsDir() {
					return tableCompareFileIsDirectory
				}
				if !info.Mode().IsRegular() {
					return tableCompareFileNotRegular
				}
				if info.Size() > tableCompareFileLimitBytes {
					return tableCompareFileTooLarge
				}
			}
		}
	}
	return tableCompareProblemNone
}
