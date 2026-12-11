package panel

import (
	"net/http"
	"testing"
)

// TestLoginHTTPIgnoresEnvProxy 登录流程不能走环境代理：Clash/V2Ray 设置的
// HTTP(S)_PROXY 在代理未启动时会让“添加账号”直接报 proxyconnect refused。
// 网关其余上游客户端都不走环境代理，登录必须一致。
func TestLoginHTTPIgnoresEnvProxy(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:10808")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:10808")

	tr, ok := loginHTTP.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("loginHTTP.Transport 类型=%T，期望 *http.Transport", loginHTTP.Transport)
	}
	if tr.Proxy != nil {
		req, _ := http.NewRequest(http.MethodPost, "https://copilot.tencent.com/v2/plugin/auth/state", nil)
		if proxy, err := tr.Proxy(req); err != nil || proxy != nil {
			t.Fatalf("登录 client 不应使用环境代理，got proxy=%v err=%v", proxy, err)
		}
	}
}
