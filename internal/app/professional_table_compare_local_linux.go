package app

import (
	"os"
	"strings"
)

func tableCompareMounts(_, _ string) []tableCompareMount {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil
	}
	unescape := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	var mounts []tableCompareMount
	for _, line := range strings.Split(string(data), "\n") {
		before, after, ok := strings.Cut(line, " - ")
		fields := strings.Fields(before)
		if !ok || len(fields) < 5 {
			continue
		}
		fs, _, _ := strings.Cut(after, " ")
		local := false
		switch fs {
		case "ext2", "ext3", "ext4", "xfs", "btrfs", "tmpfs", "overlay", "zfs", "vfat", "exfat", "ntfs3", "f2fs", "squashfs", "ramfs":
			local = true
		}
		mounts = append(mounts, tableCompareMount{unescape.Replace(fields[4]), local})
	}
	return mounts
}
