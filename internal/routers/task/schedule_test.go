package task

import (
	"testing"
	"time"
)

func TestPreviewAt(t *testing.T) {
	zone := time.FixedZone("CST", 8*3600)
	// 2026-09-11 是周五，预览要跨天、跨周且不包含当前触发点。
	now := time.Date(2026, 9, 11, 9, 0, 0, 450000000, zone)
	for _, tc := range []struct {
		spec string
		want [3]string
	}{
		{"0 0 9 * * 1-5", [3]string{"14 09:00:00", "15 09:00:00", "16 09:00:00"}},
		{"@daily", [3]string{"12 00:00:00", "13 00:00:00", "14 00:00:00"}},
		{"@every 7m", [3]string{"11 09:07:00", "11 09:14:00", "11 09:21:00"}},
		// 当前调度器的五字段写法省略星期，首字段仍为秒。
		{"*/10 * * * *", [3]string{"11 09:00:10", "11 09:00:20", "11 09:00:30"}},
	} {
		p := previewAt(tc.spec, now)
		if p.Error != "" || len(p.Times) != len(tc.want) || p.Timezone != "CST (UTC+08:00)" {
			t.Errorf("%q: %+v", tc.spec, p)
			continue
		}
		for i, v := range p.Times {
			if v.Location() != zone || v.Format("02 15:04:05") != tc.want[i] || v.Nanosecond() != 0 {
				t.Errorf("%q execution %d: %v, want %s", tc.spec, i, v, tc.want[i])
			}
		}
	}
}

func TestPreviewInvalidSchedule(t *testing.T) {
	for _, spec := range []string{"", "*/0 * * * * *", "0 0 9 31 2 *", "0 0 25 * * *", "@every 0s"} {
		p := previewAt(spec, time.Now())
		if p.Error == "" || p.Times == nil || len(p.Times) != 0 {
			t.Errorf("%q: %+v", spec, p)
		}
	}
}
