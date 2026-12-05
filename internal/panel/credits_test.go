package panel

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/linguo2625469/workbuddy2api-panel/internal/auth"
	"github.com/linguo2625469/workbuddy2api-panel/internal/credit"
	"github.com/linguo2625469/workbuddy2api-panel/internal/pool"
	"github.com/linguo2625469/workbuddy2api-panel/internal/scheduler"
	"github.com/linguo2625469/workbuddy2api-panel/internal/upstream"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// creditsPanel 带真实池与调度器（只注入快过期窗口，不起任何 goroutine）的面板。
func creditsPanel(p *pool.Pool) *Panel {
	return New(Config{
		Pool:      p,
		APIKey:    "k",
		Scheduler: scheduler.New(scheduler.Config{Pool: p, ExpiringSoonWindow: 7 * 24 * time.Hour}),
	})
}

// call 发请求并把 200 响应解成 map；非 200 返回码与空 map。
func call(t *testing.T, pn *Panel, method, path string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer k")
	rec := httptest.NewRecorder()
	pn.ServeHTTP(rec, req)
	out := map[string]any{}
	if rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: bad json: %v", method, path, err)
		}
	}
	return rec.Code, out
}

// accountOf 从列表响应里按 uid 取一条。
func accountOf(t *testing.T, d map[string]any, uid string) map[string]any {
	t.Helper()
	for _, a := range d["accounts"].([]any) {
		if m := a.(map[string]any); m["uid"] == uid {
			return m
		}
	}
	t.Fatalf("account %s not in response", uid)
	return nil
}

// TestCreditsEndpointsRequireAuth 新增的两个只读接口与其他面板 API 同口径鉴权。
func TestCreditsEndpointsRequireAuth(t *testing.T) {
	pn := newTestPanel()
	for _, path := range []string{"/panel/api/credits", "/panel/api/accounts/u1/credits"} {
		rec := httptest.NewRecorder()
		pn.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("GET %s without key: code=%d want 401", path, rec.Code)
		}
	}
}

// TestCreditsListAndDetail 列表接口不带原始字段、未刷新的账号不带明细；单号接口带全。
func TestCreditsListAndDetail(t *testing.T) {
	p := pool.New("")
	p.Add(&auth.Auth{UID: "u1", Nickname: "甲"})
	p.Add(&auth.Auth{UID: "u2"})
	p.RefreshCredits("u1", credit.Summary{
		Remain: 100, Total: 200, Expiring: 60,
		Detail: credit.Detail{
			Packages:   []credit.Package{{Name: "签到包", Source: "daily_checkin", Size: 100, Remain: 60, Raw: json.RawMessage(`{"DealName":"d1"}`)}},
			TotalCount: 1, TotalDosage: 100,
		},
	}, false)
	pn := creditsPanel(p)

	code, d := call(t, pn, http.MethodGet, "/panel/api/credits")
	if code != http.StatusOK {
		t.Fatalf("credits list: code=%d", code)
	}
	if got := d["expiring_soon_minutes"]; got != float64(7*24*60) {
		t.Errorf("expiring_soon_minutes=%v, want 10080", got)
	}
	u1 := accountOf(t, d, "u1")
	if u1["nickname"] != "甲" || u1["credits"] != float64(100) || u1["credits_total"] != float64(200) || u1["credits_expiring"] != float64(60) {
		t.Errorf("u1 scalars: %v", u1)
	}
	if _, ok := u1["credits_updated_at"]; !ok {
		t.Error("refreshed account must carry credits_updated_at")
	}
	pkgs := u1["packages"].([]any)
	if len(pkgs) != 1 || u1["total_count"] != float64(1) || u1["total_dosage"] != float64(100) {
		t.Fatalf("u1 packages/total_count/total_dosage: %v / %v / %v", pkgs, u1["total_count"], u1["total_dosage"])
	}
	// 列表要给全池用，体积必须小：不带原始字段。
	if _, ok := pkgs[0].(map[string]any)["raw"]; ok {
		t.Error("list endpoint must strip raw fields")
	}
	u2 := accountOf(t, d, "u2")
	if _, ok := u2["packages"]; ok {
		t.Error("never-refreshed account must not carry packages")
	}
	if _, ok := u2["credits_updated_at"]; ok {
		t.Error("never-refreshed account must not carry credits_updated_at")
	}

	code, one := call(t, pn, http.MethodGet, "/panel/api/accounts/u1/credits")
	if code != http.StatusOK {
		t.Fatalf("account credits: code=%d", code)
	}
	raw := one["packages"].([]any)[0].(map[string]any)["raw"].(map[string]any)
	if raw["DealName"] != "d1" {
		t.Errorf("single-account endpoint must carry raw fields, got %v", raw)
	}

	if code, _ := call(t, pn, http.MethodGet, "/panel/api/accounts/nope/credits"); code != http.StatusNotFound {
		t.Errorf("unknown uid: code=%d want 404", code)
	}
}

// TestAccountBalanceReturnsCreditDetail 单号「余额」刷新：向上游重查后，响应直接带上
// 逐包明细（含原始字段），且不触碰冷却状态。
func TestAccountBalanceReturnsCreditDetail(t *testing.T) {
	p := pool.New("")
	p.Add(&auth.Auth{UID: "u1", AccessToken: "at"})
	p.Cooldown("u1", pool.CoolSoft, time.Hour, "rate")
	up := upstream.New()
	up.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body: io.NopCloser(strings.NewReader(`{"code":0,"data":{"Response":{"Data":{"TotalCount":1,"Accounts":[
				{"PackageName":"p","CapacitySize":100,"CapacityRemain":30,"CapacityUsed":70,
				 "CycleCapacitySize":100,"CycleCapacityRemain":30,"CycleCapacityUsed":70,
				 "CycleEndTime":"2030-01-01 00:00:00","Status":0,"DealName":"d1"}]}}}}`)),
		}, nil
	})}
	pn := New(Config{Pool: p, Upstream: up, APIKey: "k"})

	code, d := call(t, pn, http.MethodPost, "/panel/api/accounts/u1/balance")
	if code != http.StatusOK {
		t.Fatalf("balance: code=%d", code)
	}
	if d["ok"] != true || d["credits"] != float64(30) || d["credits_total"] != float64(100) {
		t.Errorf("balance scalars: %v", d)
	}
	pkgs := d["packages"].([]any)
	if len(pkgs) != 1 || pkgs[0].(map[string]any)["name"] != "p" {
		t.Fatalf("balance must return package detail, got %v", pkgs)
	}
	if _, ok := pkgs[0].(map[string]any)["raw"].(map[string]any)["DealName"]; !ok {
		t.Errorf("balance must carry raw fields: %v", pkgs[0])
	}
	// 池内同步更新：总量、明细都有；「余额」只刷新数字，冷却照旧。
	st, _ := p.Status("u1")
	if st.Credits != 30 || st.CreditsTotal != 100 || !st.Cooling {
		t.Errorf("pool after balance: credits=%d/%d cooling=%v, want 30/100 cooling", st.Credits, st.CreditsTotal, st.Cooling)
	}
	if _, ok := p.CreditDetail("u1"); !ok {
		t.Error("pool must hold the credit detail after balance refresh")
	}

	if code, _ := call(t, pn, http.MethodPost, "/panel/api/accounts/nope/balance"); code != http.StatusNotFound {
		t.Errorf("unknown uid: code=%d want 404", code)
	}
}
