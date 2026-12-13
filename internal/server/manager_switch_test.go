package server

import (
	"errors"
	"net"
	"net/http"
	"testing"

	"github.com/tcp404/OneTiny/internal/runtime"
)

func TestRestartWithSnapshotReportsPreviousShutdownWarning(t *testing.T) {
	rt := runtime.New(runtime.Snapshot{RootPath: t.TempDir(), Port: 0, MaxLevel: 1, SessionVal: "session", ScratchMaxItems: 10, ScratchMaxItemSize: "10MB", ScratchMaxItemBytes: 10 << 20})
	manager := NewManager(rt)
	if err := manager.Start(); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	t.Cleanup(func() { _ = manager.Stop() })

	original := shutdownPreviousServer
	shutdownPreviousServer = func(srv *http.Server, listener net.Listener, done <-chan error) error {
		_ = shutdownPrevious(srv, listener, done)
		return errors.New("shutdown deadline exceeded")
	}
	t.Cleanup(func() { shutdownPreviousServer = original })

	err := manager.RestartWithSnapshot(rt.Snapshot(), nil)
	if !errors.Is(err, ErrPreviousShutdown) {
		t.Fatalf("RestartWithSnapshot() error = %v, want %v", err, ErrPreviousShutdown)
	}
	if !manager.Running() {
		t.Fatal("new listener must stay active after a cleanup warning")
	}
}
