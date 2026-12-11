package upstream

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

// TestExplainCommonErrors 日志里的「说明」应把上游错误翻译成可操作的中文。
func TestExplainCommonErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "refresh revoked",
			err: &Error{Kind: ErrSessionDead, Status: 401,
				Msg: `{"code":12153,"msg":"12153:refresh token failed:idsvc token: invalid_grant: refresh token revoked"}`},
			want: "重新登录",
		},
		{
			name: "session dead generic",
			err:  &Error{Kind: ErrSessionDead, Status: 401, Msg: `{"code":12153,"msg":"Offline user session not found"}`},
			want: "会话失效",
		},
		{
			name: "gateway 401 html",
			err:  &Error{Kind: ErrClient, Status: 401, Msg: gateway401HTML},
			want: "网关",
		},
		{
			name: "model not found",
			err:  &Error{Kind: ErrClient, Status: 400, Msg: `{"code":11102,"msg":"model [deepseek] service info not found"}`},
			want: "模型名",
		},
		{
			name: "network reset",
			err:  errors.New(`Post "https://x": stream error: stream ID 1; INTERNAL_ERROR`),
			want: "网络",
		},
		{
			name: "soft rate",
			err:  &Error{Kind: ErrSoftRate, Status: 429, Msg: `{"code":6004,"msg":"将在 2026-12-11 15:00:00 UTC+8 重置"}`},
			want: "限流",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Explain(tc.err)
			if !strings.Contains(got, tc.want) {
				t.Errorf("Explain()=%q want contains %q", got, tc.want)
			}
		})
	}
	if got := Explain(&Error{Kind: ErrClient, Status: http.StatusUnauthorized, Msg: gateway401HTML}); got == "" {
		t.Error("Explain 不应返回空串")
	}
}
