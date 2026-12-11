package pool

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/linguo2625469/workbuddy2api-panel/internal/auth"
)

// TestSaveAuthIfCurrent 池内凭证被替换（面板重登）后，旧刷新结果的写回必须被跳过，
// 否则会把刚登录的新 token 覆盖回旧值。
func TestSaveAuthIfCurrent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workbuddy-u1.json")
	p := New("")
	oldAuth := &auth.Auth{UID: "u1", AccessToken: "old", RefreshToken: "oldrt", FilePath: path}
	p.Add(oldAuth)

	newAuth := &auth.Auth{UID: "u1", AccessToken: "new", RefreshToken: "newrt", FilePath: path}
	p.Add(newAuth) // 模拟面板重登：同 uid 替换凭证对象

	if err := p.SaveAuthIfCurrent(newAuth); err != nil {
		t.Fatalf("save current: %v", err)
	}
	if err := p.SaveAuthIfCurrent(oldAuth); err != nil {
		t.Fatalf("stale save should be skipped without error: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read auth: %v", err)
	}
	var doc struct {
		Auth struct {
			AccessToken string `json:"accessToken"`
		} `json:"auth"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if doc.Auth.AccessToken != "new" {
		t.Fatalf("accessToken=%q want new（旧刷新结果不得覆盖重登凭证）", doc.Auth.AccessToken)
	}
}
