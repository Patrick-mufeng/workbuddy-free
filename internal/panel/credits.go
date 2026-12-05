// credits.go 面板「积分明细」接口：全池逐包明细列表与单号明细。
//
// 两者都只读池内最近一次余额刷新的快照（Pool.CreditDetail），不打上游——要最新值走
// POST /panel/api/accounts/{uid}/balance（accountBalance），它向上游重查并回写池子。
// 列表接口不带原始字段（raw）：全池体积可达数百 KB，而横向对比各账号用不到它；
// 单号接口带全，供「全部字段」展示。
package panel

import (
	"net/http"
	"time"

	"github.com/linguo2625469/workbuddy2api-panel/internal/credit"
	"github.com/linguo2625469/workbuddy2api-panel/internal/pool"
)

// creditPayload 单账号积分明细的响应体：池内状态里的总量/快过期 + 快照里的逐包明细。
// hasSnap=false（本次进程尚未刷新过该账号）时不带 packages / credits_updated_at，
// 前端据此提示「待刷新」。
func (p *Panel) creditPayload(st pool.Status, snap pool.CreditSnapshot, hasSnap, withRaw bool) map[string]any {
	out := map[string]any{
		"uid":                   st.UID,
		"disabled":              st.Disabled,
		"cooling":               st.Cooling,
		"credits":               st.Credits,
		"credits_total":         st.CreditsTotal,
		"credits_expiring":      st.CreditsExpiring,
		"expiring_soon_minutes": p.expiringSoonMinutes(),
	}
	if st.Nickname != "" {
		out["nickname"] = st.Nickname
	}
	if st.Realm != "" {
		out["realm"] = st.Realm
	}
	if hasSnap {
		pkgs := snap.Packages
		if pkgs == nil {
			pkgs = []credit.Package{}
		}
		if !withRaw {
			pkgs = withoutRaw(pkgs)
		}
		out["credits_updated_at"] = snap.UpdatedAt
		out["packages"] = pkgs
		out["package_count"] = len(pkgs)
		out["total_count"] = snap.TotalCount
		out["total_dosage"] = snap.TotalDosage
	}
	return out
}

// withoutRaw 去掉逐包明细里的原始字段（元素按值拷贝，不动池内快照）。
func withoutRaw(pkgs []credit.Package) []credit.Package {
	out := make([]credit.Package, len(pkgs))
	for i, pk := range pkgs {
		pk.Raw = nil
		out[i] = pk
	}
	return out
}

// expiringSoon 快过期积分窗口；调度器未注入或未启用分桶时为 0。
func (p *Panel) expiringSoon() time.Duration {
	if p.cfg.Scheduler == nil {
		return 0
	}
	return p.cfg.Scheduler.ExpiringSoonWindow()
}

// expiringSoonMinutes 快过期窗口换算成分钟（向上取整），前端据此生成「N 天内到期」文案。
func (p *Panel) expiringSoonMinutes() int {
	d := p.expiringSoon()
	if d <= 0 {
		return 0
	}
	return int((d + time.Minute - 1) / time.Minute)
}

// creditsList 全池积分明细（不带原始字段），供「积分明细」页横向对比各账号。
func (p *Panel) creditsList(w http.ResponseWriter, r *http.Request) {
	snaps := p.cfg.Pool.CreditDetails()
	list := p.cfg.Pool.List()
	out := make([]map[string]any, 0, len(list))
	for _, st := range list {
		snap, ok := snaps[st.UID]
		out = append(out, p.creditPayload(st, snap, ok, false))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                    true,
		"expiring_soon_minutes": p.expiringSoonMinutes(),
		"accounts":              out,
	})
}

// accountCredits 单号积分明细（含原始字段），只读池内快照。
func (p *Panel) accountCredits(w http.ResponseWriter, r *http.Request) {
	uid := r.PathValue("uid")
	st, ok := p.cfg.Pool.Status(uid)
	if !ok {
		writeErr(w, http.StatusNotFound, "account not found")
		return
	}
	snap, has := p.cfg.Pool.CreditDetail(uid)
	writeJSON(w, http.StatusOK, p.creditPayload(st, snap, has, true))
}
