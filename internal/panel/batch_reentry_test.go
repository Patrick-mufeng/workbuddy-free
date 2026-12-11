package panel

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/linguo2625469/workbuddy2api-panel/internal/auth"
	"github.com/linguo2625469/workbuddy2api-panel/internal/pool"
	"github.com/linguo2625469/workbuddy2api-panel/internal/scheduler"
	"github.com/linguo2625469/workbuddy2api-panel/internal/upstream"
)

// TestKeepaliveAllReentry409 同一批量任务在跑时，第二次触发应返回 409 而不是
// 再起一趟（面板连点/脚本重放都会走这里）。
func TestKeepaliveAllReentry409(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/v2/plugin/auth/token/refresh") {
			http.NotFound(w, r)
			return
		}
		select {
		case started <- struct{}{}:
		default:
		}
		<-release // 挂住刷新，给第二次触发留出窗口
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":{"accessToken":"newat","refreshToken":"newrt","expiresIn":3600}}`))
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })

	p := pool.New("")
	p.Add(&auth.Auth{UID: "u1", AccessToken: "at", RefreshToken: "rt"})
	up := &upstream.Client{HTTP: srv.Client(), ChatBaseCN: srv.URL, BillingBaseCN: srv.URL}
	sch := scheduler.New(scheduler.Config{Pool: p, Upstream: up})
	pn := New(Config{Pool: p, Upstream: up, Scheduler: sch, APIKey: "test-key"})

	call := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/panel/api/keepalive_all", nil)
		r.Header.Set("Authorization", "Bearer test-key")
		w := httptest.NewRecorder()
		pn.ServeHTTP(w, r)
		return w
	}

	if code := call().Code; code != http.StatusOK {
		t.Fatalf("第一次触发 code=%d want 200", code)
	}
	<-started // 确保刷新已在飞
	if code := call().Code; code != http.StatusConflict {
		t.Fatalf("第二次触发 code=%d want 409（防重入）", code)
	}
}
