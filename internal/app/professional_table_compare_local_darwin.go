package app

import "golang.org/x/sys/unix"

func tableCompareMounts(_, _ string) []tableCompareMount {
	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil || n < 1 {
		return nil
	}
	entries := make([]unix.Statfs_t, n+8)
	n, err = unix.Getfsstat(entries, unix.MNT_NOWAIT)
	if err != nil || n >= len(entries) {
		return nil
	}
	var mounts []tableCompareMount
	for _, entry := range entries[:n] {
		root := unix.ByteSliceToString(entry.Mntonname[:])
		local := entry.Flags&unix.MNT_LOCAL != 0 && unix.ByteSliceToString(entry.Fstypename[:]) != "autofs"
		mounts = append(mounts, tableCompareMount{root, local})
	}
	return mounts
}
