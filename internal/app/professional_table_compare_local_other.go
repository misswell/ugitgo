//go:build !darwin && !linux && !windows

package app

// Without a mount inventory we cannot establish locality.
func tableCompareMounts(_, _ string) []tableCompareMount { return nil }
