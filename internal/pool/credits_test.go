package pool

import (
	"testing"
	"time"

	"github.com/linguo2625469/workbuddy2api-panel/internal/auth"
	"github.com/linguo2625469/workbuddy2api-panel/internal/credit"
)

// sampleSummary 两个包、还剩 100 的余额查询结果；expiring 由调用方给，用来测钳位。
func sampleSummary(expiring int64) credit.Summary {
	return credit.Summary{
		Remain: 100, Total: 200, Expiring: expiring,
		Detail: credit.Detail{
			Packages: []credit.Package{
				{Name: "签到包", Source: "daily_checkin", Size: 100, Remain: 60},
				{Name: "奖励包", Source: "growth_travel", Size: 100, Remain: 40},
			},
			TotalCount:  2,
			TotalDosage: 100,
		},
	}
}

// TestRefreshCreditsSnapshot 一次写入同时落总量、快过期、逐包明细与刷新时刻，并经
// Status / CreditDetail / CreditDetails 一致地读出来。
func TestRefreshCreditsSnapshot(t *testing.T) {
	p := New("")
	p.Add(&auth.Auth{UID: "u1"})
	p.Add(&auth.Auth{UID: "u2"})
	if _, ok := p.CreditDetail("u1"); ok {
		t.Fatal("account must have no credit detail before the first refresh")
	}
	if got := p.CreditDetails(); len(got) != 0 {
		t.Fatalf("CreditDetails before refresh = %v, want empty", got)
	}

	p.RefreshCredits("u1", sampleSummary(60), false)

	st, _ := p.Status("u1")
	if st.Credits != 100 || st.CreditsTotal != 200 || st.CreditsExpiring != 60 {
		t.Errorf("status credits=%d/%d expiring=%d, want 100/200/60", st.Credits, st.CreditsTotal, st.CreditsExpiring)
	}
	if st.CreditsUpdated.IsZero() {
		t.Error("CreditsUpdated must be stamped on refresh")
	}
	snap, ok := p.CreditDetail("u1")
	if !ok {
		t.Fatal("CreditDetail missing after refresh")
	}
	if len(snap.Packages) != 2 || snap.TotalCount != 2 || snap.TotalDosage != 100 {
		t.Errorf("snapshot packages=%d count=%d dosage=%d, want 2/2/100", len(snap.Packages), snap.TotalCount, snap.TotalDosage)
	}
	if !snap.UpdatedAt.Equal(st.CreditsUpdated) {
		t.Errorf("snapshot UpdatedAt=%s, want = Status.CreditsUpdated %s", snap.UpdatedAt, st.CreditsUpdated)
	}

	// 没有包的刷新也算「刷新过」：刷新时刻与总量照常更新，快过期回到 0。
	p.RefreshCredits("u1", credit.Summary{Remain: 1, Total: 1}, false)
	if st2, _ := p.Status("u1"); st2.Credits != 1 || st2.CreditsExpiring != 0 || st2.CreditsUpdated.IsZero() {
		t.Errorf("after package-less refresh: credits=%d expiring=%d updated zero=%v", st2.Credits, st2.CreditsExpiring, st2.CreditsUpdated.IsZero())
	}
	// 快照是按值拷贝：后续刷新换的是新切片，手里这份不被改写。
	if len(snap.Packages) != 2 || snap.Packages[0].Remain != 60 {
		t.Errorf("earlier snapshot was mutated by a later refresh: %v", snap.Packages)
	}

	all := p.CreditDetails()
	if len(all) != 1 {
		t.Fatalf("CreditDetails = %d entries, want 1 (only refreshed accounts)", len(all))
	}
	if _, ok := all["u2"]; ok {
		t.Error("u2 was never refreshed and must not appear in CreditDetails")
	}
	// 不存在的 uid：空操作。
	p.RefreshCredits("nope", sampleSummary(1), true)
	if _, ok := p.CreditDetail("nope"); ok {
		t.Error("unknown uid must not gain a credit detail")
	}
}

// TestRefreshCreditsExpiringClamped expiring 钳到 [0, Remain]：上游分桶异常时不污染选号权重。
func TestRefreshCreditsExpiringClamped(t *testing.T) {
	p := New("")
	p.Add(&auth.Auth{UID: "u1"})
	p.RefreshCredits("u1", sampleSummary(500), false)
	if st, _ := p.Status("u1"); st.CreditsExpiring != 100 {
		t.Errorf("expiring=%d, want clamp to remain 100", st.CreditsExpiring)
	}
	p.RefreshCredits("u1", credit.Summary{Remain: 100, Total: 200, Expiring: -5}, false)
	if st, _ := p.Status("u1"); st.CreditsExpiring != 0 {
		t.Errorf("expiring=%d, want clamp to 0", st.CreditsExpiring)
	}
}

// TestRefreshCreditsRevive revive=true 沿用签到解冻语义：余额 > 0 清冷却、不动熔断、
// 不复活禁用号；revive=false 只更新数字。
func TestRefreshCreditsRevive(t *testing.T) {
	p := New("")
	for _, uid := range []string{"u1", "u2", "u3", "u4"} {
		p.Add(&auth.Auth{UID: uid})
	}
	p.Cooldown("u1", CoolSoft, time.Hour, "rate")
	p.Cooldown("u2", CoolSoft, time.Hour, "rate")
	p.Disable("u3", "manual")
	// 连续失败到阈值即熔断（breakerUntil 非零），与软冷却并存。
	for i := 0; i < defaultBreakerThreshold; i++ {
		p.Cooldown("u4", CoolSoft, time.Hour, "rate")
	}

	p.RefreshCredits("u1", sampleSummary(0), true)
	if st, _ := p.Status("u1"); st.Cooling {
		t.Error("revive=true with remain>0 must clear cooling")
	}
	p.RefreshCredits("u2", sampleSummary(0), false)
	if st, _ := p.Status("u2"); !st.Cooling {
		t.Error("revive=false must not touch cooling")
	}
	p.RefreshCredits("u3", sampleSummary(0), true)
	if st, _ := p.Status("u3"); !st.Disabled || st.Credits != 100 {
		t.Errorf("disabled account: disabled=%v credits=%d, want still disabled with updated credits", st.Disabled, st.Credits)
	}
	p.RefreshCredits("u4", sampleSummary(0), true)
	p.mu.RLock()
	until, breakerUntil := p.byUID["u4"].until, p.byUID["u4"].breakerUntil
	p.mu.RUnlock()
	if !until.IsZero() {
		t.Errorf("soft cooldown must be cleared by revive, until=%s", until)
	}
	if breakerUntil.IsZero() {
		t.Error("revive must not clear the breaker")
	}
}

// TestTotalsOnlyWritersInvalidateDetail 只写总量的入口必须作废派生明细：否则旧的
// creditsExpiring 可能大于新的 credits，把选号权重里的快过期占比放大到失真。
func TestTotalsOnlyWritersInvalidateDetail(t *testing.T) {
	writers := map[string]func(p *Pool){
		"SetCredits":        func(p *Pool) { p.SetCredits("u1", 10, 0) },
		"ReenableIfCredits": func(p *Pool) { p.ReenableIfCredits("u1", 10, 0) },
	}
	for name, write := range writers {
		p := New("")
		p.Add(&auth.Auth{UID: "u1"})
		p.RefreshCredits("u1", sampleSummary(100), false)
		write(p)
		st, _ := p.Status("u1")
		if st.Credits != 10 {
			t.Errorf("%s: credits=%d, want 10", name, st.Credits)
		}
		if st.CreditsExpiring != 0 || !st.CreditsUpdated.IsZero() {
			t.Errorf("%s: derived detail must be invalidated, expiring=%d updated=%s", name, st.CreditsExpiring, st.CreditsUpdated)
		}
		if _, ok := p.CreditDetail("u1"); ok {
			t.Errorf("%s: credit detail must be dropped", name)
		}
	}
}

// TestPickPrefersExpiringCredits 快过期占比是选号的加成项：总量相同的两个号，快过期
// 占比高的优先被消耗（奖励积分到期作废之前先用掉）。注入恒为 0 的随机源 → 抽签
// 总落在权重最高的号上。
func TestPickPrefersExpiringCredits(t *testing.T) {
	withNoPickGap(t)
	p := New("")
	p.SetRandomSource(func(n int64) int64 { return 0 })
	p.Add(&auth.Auth{UID: "plain"})
	p.Add(&auth.Auth{UID: "expiring"})
	p.RefreshCredits("plain", credit.Summary{Remain: 1000, Total: 1000}, false)
	p.RefreshCredits("expiring", credit.Summary{Remain: 1000, Total: 1000, Expiring: 1000}, false)
	for i := 0; i < 20; i++ {
		if got := p.Pick(); got == nil || got.UID != "expiring" {
			t.Fatalf("iter %d: pick=%+v, want expiring (expiring-ratio bonus)", i, got)
		}
	}
}
