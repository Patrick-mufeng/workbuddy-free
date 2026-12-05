// 积分快照：余额刷新结果的原子写入（RefreshCredits）与读取（CreditDetail / CreditDetails）。
//
// 总量（credits / creditsTotal）与派生明细（creditsExpiring / 逐包明细 / 刷新时刻）必须
// 出自同一次上游查询：只写总量的入口（SetCredits / ReenableIfCredits）会把派生明细作废
// （entry.setCreditsLocked），要带明细就整体走 RefreshCredits。否则 creditsExpiring 可能
// 大于改写后的 credits，把选号权重里的快过期占比放大到失真。
package pool

import (
	"time"

	"github.com/linguo2625469/workbuddy2api-panel/internal/credit"
)

// setCreditsLocked 写入总量并作废派生明细：expiring / 逐包明细 / 刷新时刻只对「与它们
// 同一次查询得到的总量」成立，总量换了来源它们就必须跟着失效。调用方必须已持有 p.mu。
func (e *entry) setCreditsLocked(credits, total int64) {
	e.credits = credits
	e.creditsTotal = total
	e.creditsExpiring = 0
	e.creditDetail = nil
	e.creditsAt = time.Time{}
}

// RefreshCredits 写入一次余额查询的完整结果：总量、快过架子集、逐包明细与刷新时刻，
// 单次持锁原子更新。
//
// revive 沿用签到解冻语义（= ReenableIfCredits）：Remain > 0 且账号未禁用时清冷却
// （不动熔断，见 reviveCoolingLocked）；false 表示只更新数字（面板单号「余额」）。
// expiring 钳到 [0, Remain]：上游分桶异常时不污染选号权重。
func (p *Pool) RefreshCredits(uid string, s credit.Summary, revive bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	e, ok := p.byUID[uid]
	if !ok {
		return
	}
	if revive && s.Remain > 0 && !e.disabled {
		p.reviveCoolingLocked(e, s.Remain, s.Total)
	} else {
		e.setCreditsLocked(s.Remain, s.Total)
	}
	// 派生明细与上面的总量出自同一次查询，在旧明细被作废之后整体写回。
	expiring := s.Expiring
	if expiring < 0 {
		expiring = 0
	}
	if expiring > s.Remain {
		expiring = s.Remain
	}
	e.creditsExpiring = expiring
	// 即便上游没返回任何包也落一个快照：TotalCount 等汇总字段仍有展示价值，
	// 且「刷新过」这件事本身要能被读到（creditsAt 非零）。
	e.creditDetail = &credit.Detail{
		Packages:    s.Packages,
		TotalCount:  s.TotalCount,
		TotalDosage: s.TotalDosage,
	}
	e.creditsAt = time.Now()
	p.dirty.Store(true)
}

// CreditSnapshot 池内保存的积分明细：逐包明细 + 上游汇总字段 + 刷新时刻。
type CreditSnapshot struct {
	credit.Detail
	UpdatedAt time.Time `json:"updated_at"`
}

// CreditDetail 返回单账号的积分明细快照；本次进程尚未刷新过该账号（或 uid 不存在）
// 时返回 false。快照与池内共享切片，调用方不得修改。
func (p *Pool) CreditDetail(uid string) (CreditSnapshot, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.creditDetailLocked(uid)
}

// CreditDetails 返回全池的积分明细快照（uid → 快照），只含本次进程刷新过的账号。
// 快照与池内共享切片，调用方不得修改。
func (p *Pool) CreditDetails() map[string]CreditSnapshot {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make(map[string]CreditSnapshot, len(p.byUID))
	for uid := range p.byUID {
		if snap, ok := p.creditDetailLocked(uid); ok {
			out[uid] = snap
		}
	}
	return out
}

// creditDetailLocked 调用方必须已持有 p.mu（读锁即可）。每次刷新都换新的 Detail，
// 这里按值拷贝即可——调用方手里的快照不会被后续刷新改写。
func (p *Pool) creditDetailLocked(uid string) (CreditSnapshot, bool) {
	e, ok := p.byUID[uid]
	if !ok || e.creditDetail == nil {
		return CreditSnapshot{}, false
	}
	return CreditSnapshot{Detail: *e.creditDetail, UpdatedAt: e.creditsAt}, true
}
