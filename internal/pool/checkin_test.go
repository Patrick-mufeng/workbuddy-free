package pool

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/linguo2625469/workbuddy2api-panel/internal/auth"
)

// TestMarkCheckinStatus 签到状态按 CST 自然日计算：今天标记 → checked_in_today=true；
// 换成旧日期 → false（第二天按钮自动回到“签到”）。
func TestMarkCheckinStatus(t *testing.T) {
	p := New("")
	p.Add(&auth.Auth{UID: "u1"})

	today := CheckinDay(time.Now())
	p.MarkCheckin("u1", today)
	st, ok := p.Status("u1")
	if !ok {
		t.Fatal("no status")
	}
	if !st.CheckedInToday || st.LastCheckin != today {
		t.Fatalf("today mark: checked=%v last=%q want true/%q", st.CheckedInToday, st.LastCheckin, today)
	}

	p.MarkCheckin("u1", "2000-01-01")
	st, _ = p.Status("u1")
	if st.CheckedInToday {
		t.Fatalf("旧日期不应算今天已签到: %+v", st)
	}
	if st.LastCheckin != "2000-01-01" {
		t.Errorf("LastCheckin=%q want 2000-01-01", st.LastCheckin)
	}
}

// TestCheckinPersisted 签到自然日随 state.json 落盘，重启后按钮状态不丢。
func TestCheckinPersisted(t *testing.T) {
	fp := filepath.Join(t.TempDir(), "state.json")
	today := CheckinDay(time.Now())

	p := New(fp)
	p.Add(&auth.Auth{UID: "u1"})
	p.MarkCheckin("u1", today)
	p.Flush()
	p.Close()

	p2 := New(fp)
	defer p2.Close()
	st, ok := p2.Status("u1")
	if !ok {
		t.Fatal("no status after reload")
	}
	if st.LastCheckin != today || !st.CheckedInToday {
		t.Fatalf("reload: last=%q checked=%v want %q/true", st.LastCheckin, st.CheckedInToday, today)
	}
}
