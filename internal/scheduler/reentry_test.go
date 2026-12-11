package scheduler

import "testing"

// TestTryRunReentry 同一批量任务在跑时，第二次 tryRun 应立即跳过而不是并发执行。
func TestTryRunReentry(t *testing.T) {
	s := New(Config{})
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan bool, 1)

	go func() {
		done <- s.tryRun(&s.keepaliveRunning, "测试任务", func() {
			close(started)
			<-release
		})
	}()
	<-started

	if s.tryRun(&s.keepaliveRunning, "测试任务", func() {
		t.Error("重入的 fn 不应执行")
	}) {
		t.Error("同一任务在跑时第二次 tryRun 应返回 false")
	}
	if !s.Running()["keepalive"] {
		t.Error("Running() 应反映 keepalive 正在执行")
	}

	close(release)
	if !<-done {
		t.Error("首次 tryRun 应返回 true")
	}
	if s.Running()["keepalive"] {
		t.Error("任务结束后 Running() 应恢复 false")
	}
}

// TestRunningEmpty 未启动任务时所有标志均为 false（面板冲突提示不会误报）。
func TestRunningEmpty(t *testing.T) {
	s := New(Config{})
	for name, running := range s.Running() {
		if running {
			t.Errorf("%s 不应在运行", name)
		}
	}
}
