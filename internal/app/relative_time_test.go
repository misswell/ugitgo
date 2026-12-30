package app

import (
	"testing"
	"time"
)

func TestRelativeTimesSayFuture(t *testing.T) {
	now := time.Now()
	for _, c := range []struct {
		ahead time.Duration
		want  string
	}{{30 * time.Second, "just now"}, {time.Hour, "in the future"}} {
		at := now.Add(c.ahead)
		for name, got := range map[string]string{
			"relTime":               relTime(at.Unix()),
			"relativeTime":          relativeTime(at),
			"codeBlameRelativeTime": codeBlameRelativeTime(at.Unix()),
		} {
			if got != c.want {
				t.Errorf("%s(now+%v) = %q, want %q", name, c.ahead, got, c.want)
			}
		}
	}
}

func TestRelativeTimeRoundsNearDayBoundary(t *testing.T) {
	before := timeNow
	timeNow = func() int64 { return 1_800_000_000 }
	t.Cleanup(func() { timeNow = before })
	for _, item := range []struct {
		hours       int64
		short, long string
	}{{21, "21h ago", "21 hours ago"}, {22, "1d ago", "1 day ago"}, {64, "3d ago", "3 days ago"}} {
		at := timeNow() - item.hours*3600
		if short, long := relTime(at), relativeTime(time.Unix(at, 0)); short != item.short || long != item.long {
			t.Errorf("%d hours: %q %q", item.hours, short, long)
		}
	}
}
