package app

import (
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

func tableCompareMounts(source, target string) []tableCompareMount {
	var mounts []tableCompareMount
	for _, path := range []string{source, target} {
		root := filepath.VolumeName(path) + `\`
		name, err := windows.UTF16PtrFromString(root)
		if err != nil {
			return nil
		}
		switch windows.GetDriveType(name) {
		case 2, 3, 5, 6: // removable, fixed, optical, RAM disk
			mounts = append(mounts, tableCompareMount{root, true})
		}
	}
	return mounts
}

func tableCompareReparse(info os.FileInfo) bool {
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return !ok || data.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
}
