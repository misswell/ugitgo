//go:build !windows

package app

import "os"

func tableCompareReparse(os.FileInfo) bool { return false }
