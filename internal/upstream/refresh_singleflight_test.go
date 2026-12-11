package upstream

import (
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/linguo2625469/workbuddy2api-panel/internal/auth"
)

// TestRefreshTokenSingleflight 并发刷新同一 uid 只应发一次上游请求：
// 上游 refresh token 是旋转 + 复用检测的，重复使用会吊销整个令牌族。
func TestRefreshTokenSingleflight(t *testing.T) {
	var mu sync.Mutex
	calls := 0
	c := testClient(func(r *http.Request) (*http.Response, error) {
		if !strings.HasSuffix(r.URL.Path, "/v2/plugin/auth/token/refresh") {
			return nil, errors.New("wrong path: " + r.URL.Path)
		}
		mu.Lock()
		calls++
		mu.Unlock()
		// 让所有并发调用方都能进入等待，验证单飞而不是“刚好串行”。
		time.Sleep(80 * time.Millisecond)
		return jsonResp(200, `{"code":0,"data":{"accessToken":"newat","refreshToken":"newrt","expiresIn":3600}}`), nil
	})

	a := &auth.Auth{UID: "uid-singleflight", AccessToken: "at", RefreshToken: "oldrt", ExpiresAt: 1}
	const n = 8
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- c.RefreshTokenWithReason(a, "test")
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent refresh error: %v", err)
		}
	}
	mu.Lock()
	got := calls
	mu.Unlock()
	if got != 1 {
		t.Fatalf("upstream refresh calls=%d want 1（并发刷新会触发上游复用吊销）", got)
	}
	if a.AccessToken != "newat" || a.RefreshToken != "newrt" {
		t.Fatalf("tokens not updated: %+v", a)
	}
}

// TestRefreshTokenSingleflightErrorShared 单飞失败时等待方共享同一个错误，
// 不应各自再打一次上游（否则 3 次阈值会被一个事件瞬间凑满）。
func TestRefreshTokenSingleflightErrorShared(t *testing.T) {
	var mu sync.Mutex
	calls := 0
	c := testClient(func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		time.Sleep(50 * time.Millisecond)
		return jsonResp(401, `{"code":12153,"msg":"12153:refresh token failed:idsvc token: invalid_grant: refresh token revoked"}`), nil
	})
	a := &auth.Auth{UID: "uid-singleflight-err", AccessToken: "at", RefreshToken: "rt"}
	const n = 5
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- c.RefreshToken(a)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err == nil {
			t.Fatal("want error")
		}
		if !IsRefreshTokenRevoked(err) {
			t.Fatalf("want revoked error, got %v", err)
		}
	}
	mu.Lock()
	got := calls
	mu.Unlock()
	if got != 1 {
		t.Fatalf("upstream refresh calls=%d want 1", got)
	}
}
