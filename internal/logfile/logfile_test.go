package logfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestWriteRotates 超过 maxBytes 时轮转到带时间戳的归档，新文件继续写入。
func TestWriteRotates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	w, err := New(path, 10, 10)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := w.Write([]byte("12345678\n")); err != nil { // 9 字节
		t.Fatalf("write: %v", err)
	}
	if _, err := w.Write([]byte("abcdef\n")); err != nil { // 再写会超过 10 → 轮转
		t.Fatalf("write: %v", err)
	}
	w.Close()

	archives, _ := filepath.Glob(path + ".*")
	if len(archives) != 1 {
		t.Fatalf("archives=%v want 1", archives)
	}
	raw, err := os.ReadFile(archives[0])
	if err != nil {
		t.Fatalf("read archive: %v", err)
	}
	if !strings.Contains(string(raw), "12345678") {
		t.Errorf("archive content=%q 应包含第一段", raw)
	}
	cur, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read current: %v", err)
	}
	if !strings.Contains(string(cur), "abcdef") {
		t.Errorf("current content=%q 应包含轮转后的写入", cur)
	}
}

// TestCleanupKeepsMaxFiles 归档数量超过 maxFiles 时只保留最近 N 个。
func TestCleanupKeepsMaxFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	// 预置 4 个“归档”，再用 maxFiles=2 触发一次轮转清理。
	for i := 1; i <= 4; i++ {
		name := path + ".2026010" + string(rune('0'+i)) + "-000000"
		if err := os.WriteFile(name, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w, err := New(path, 1, 2)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	w.Write([]byte("hello\n"))
	w.Close()

	archives, _ := filepath.Glob(path + ".*")
	// 清理在轮转时执行：4 预置 + 1 新归档 - 2 保留 = 删除 3 个，剩 2 个。
	if len(archives) != 2 {
		t.Fatalf("archives=%d want 2: %v", len(archives), archives)
	}
}

// TestLooksLikeTimestamp 只清理本包生成的时间戳后缀，避免误删用户文件。
func TestLooksLikeTimestamp(t *testing.T) {
	for _, s := range []string{"20260101-120000", "20260101-120000-3"} {
		if !looksLikeTimestamp(s) {
			t.Errorf("%q 应识别为时间戳", s)
		}
	}
	for _, s := range []string{"prev", "2026-01-01", "20260101_120000", "notes.txt"} {
		if looksLikeTimestamp(s) {
			t.Errorf("%q 不应识别为时间戳", s)
		}
	}
}
