// Package logfile 提供按大小轮转的追加写文件，用于保留完整运行日志。
//
// 设计目标：进程内写日志不丢历史。达到 maxBytes 时把当前文件改名为
// <path>.<yyyyMMdd-HHmmss>，新开同名文件继续写；同时只保留最近 maxFiles 个
// 轮转文件。与 Windows 启动脚本的「重启前轮转 stdout/stderr」互补：
//   - 脚本轮转覆盖每次进程重启；
//   - 本包轮转覆盖单次长跑内的容量增长。
package logfile

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Writer 并发安全的轮转追加 writer（实现 io.Writer）。
type Writer struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	maxFiles int
	f        *os.File
	size     int64
}

// New 打开（或创建）path，之后每次写入前检查大小；maxBytes<=0 不轮转，
// maxFiles<=0 回退 10。
func New(path string, maxBytes int64, maxFiles int) (*Writer, error) {
	if maxFiles <= 0 {
		maxFiles = 10
	}
	w := &Writer{path: path, maxBytes: maxBytes, maxFiles: maxFiles}
	if err := w.openLocked(); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *Writer) openLocked() error {
	if err := os.MkdirAll(filepath.Dir(w.path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(w.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	w.f = f
	w.size = st.Size()
	return nil
}

// Write 追加写入；写入前若会超过 maxBytes，先轮转当前文件。
func (w *Writer) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil {
		if err := w.openLocked(); err != nil {
			return 0, err
		}
	}
	if w.maxBytes > 0 && w.size+int64(len(p)) > w.maxBytes {
		w.rotateLocked()
	}
	n, err := w.f.Write(p)
	w.size += int64(n)
	return n, err
}

func (w *Writer) rotateLocked() {
	if w.f != nil {
		_ = w.f.Close()
		w.f = nil
	}
	rotated := fmt.Sprintf("%s.%s", w.path, time.Now().Format("20060102-150405"))
	// 同一秒内多次轮转（极端情况）：追加序号避免覆盖。
	for i := 1; ; i++ {
		if _, err := os.Stat(rotated); os.IsNotExist(err) {
			break
		}
		rotated = fmt.Sprintf("%s.%s-%d", w.path, time.Now().Format("20060102-150405"), i)
	}
	if err := os.Rename(w.path, rotated); err != nil {
		// 改名失败（占用/权限）：不阻断写入，继续追加当前文件。
		_ = w.openLocked()
		return
	}
	if err := w.openLocked(); err != nil {
		return
	}
	w.cleanupLocked()
}

func (w *Writer) cleanupLocked() {
	matches, err := filepath.Glob(w.path + ".*")
	if err != nil || len(matches) <= w.maxFiles {
		return
	}
	// 轮转文件名带时间戳后缀，字典序即时间序（同一秒的 -N 后缀也按字符串排序）。
	sort.Strings(matches)
	// 只删本包产生的「时间戳后缀」文件，避免误删用户手放的同名前缀文件。
	cut := len(matches) - w.maxFiles
	removed := 0
	for _, m := range matches {
		if removed >= cut {
			break
		}
		suffix := strings.TrimPrefix(m, w.path+".")
		if !looksLikeTimestamp(suffix) {
			continue
		}
		if os.Remove(m) == nil {
			removed++
		}
	}
}

func looksLikeTimestamp(s string) bool {
	// 20060102-150405 或 20060102-150405-N
	if len(s) < len("20060102-150405") {
		return false
	}
	base := s[:len("20060102-150405")]
	if base[8] != '-' {
		return false
	}
	for i, r := range base {
		if i == 8 {
			continue
		}
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Close 关闭底层文件（进程退出/测试用）。
func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil {
		return nil
	}
	err := w.f.Close()
	w.f = nil
	return err
}
