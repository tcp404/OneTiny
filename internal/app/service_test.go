package app

import (
	"net"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tcp404/OneTiny/internal/config"
	"github.com/tcp404/OneTiny/internal/runtime"
	"github.com/tcp404/OneTiny/internal/server"
)

func freeTCPPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen tcp: %v", err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

func newTestService(t *testing.T) (*Service, *config.Store, *runtime.Runtime) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte(`
server:
  road: `+root+`
  port: 0
  allow_upload: false
  max_level: 1
account:
  secure: false
`), 0o600); err != nil {
		t.Fatalf("WriteFile config: %v", err)
	}
	store := config.NewStore(path)
	cfg, err := store.Load()
	if err != nil {
		t.Fatalf("Load config: %v", err)
	}
	process := runtime.Process{IP: "127.0.0.1", Pwd: root, SessionVal: "session"}
	rt := runtime.New(runtime.SnapshotFromConfig(RuntimeConfig(cfg), process))
	svc := NewService(Dependencies{
		ConfigStore: store,
		Runtime:     rt,
		Manager:     server.NewManager(rt),
	})
	return svc, store, rt
}

func TestRecentShareRoots(t *testing.T) {
	svc, store, rt := newTestService(t)
	roots := make([]string, 6)
	for i := range roots {
		roots[i] = t.TempDir()
	}
	port := freeTCPPort(t)
	st, err := svc.UpdateConfig(ConfigPatchDTO{RootPath: &roots[0], Port: &port})
	if err != nil || len(st.RecentRoots) != 0 {
		t.Fatalf("stopped selection: %v %v", st.RecentRoots, err)
	}
	st, err = svc.StartSharing()
	if err != nil || !slices.Equal(st.RecentRoots, roots[:1]) {
		t.Fatalf("start: %v %v", st.RecentRoots, err)
	}
	t.Cleanup(func() { _, _ = svc.StopSharing() })
	for _, path := range append(slices.Clone(roots[1:]), roots[2]) {
		if _, err := svc.UpdateConfig(ConfigPatchDTO{RootPath: &path}); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{roots[2], roots[5], roots[4], roots[3], roots[1]}
	for _, bad := range []string{filepath.Join(t.TempDir(), "missing"), store.Path()} {
		st, err = svc.UpdateConfig(ConfigPatchDTO{RootPath: &bad})
		if err == nil || !st.Running || rt.Snapshot().RootPath != roots[2] || store.Current().RootPath != roots[2] || !slices.Equal(st.RecentRoots, want) {
			t.Fatalf("invalid root changed state: %+v, %v", st, err)
		}
	}
	fresh := config.NewStore(store.Path())
	cfg, err := fresh.Load()
	if err != nil || !slices.Equal(cfg.RecentRoots, want) {
		t.Fatalf("reload: %v %v", cfg.RecentRoots, err)
	}
	cfg.RecentRoots[0] = "mutated"
	if fresh.Current().RecentRoots[0] != roots[2] {
		t.Fatal("mutable history alias")
	}
	st, err = svc.ForgetRecentRoot(roots[2])
	if err != nil || !slices.Equal(st.RecentRoots, want[1:]) || !st.Running || st.Config.RootPath != roots[2] {
		t.Fatal("forget active entry", st, err)
	}
	st, err = svc.ForgetRecentRoot("")
	if err != nil || len(st.RecentRoots) != 0 || st.Config.RootPath != roots[2] || !st.Running {
		t.Fatal("clear changed share", st, err)
	}
	cfg, err = fresh.Load()
	if err != nil || len(cfg.RecentRoots) != 0 {
		t.Fatal("clear not persisted", cfg, err)
	}
}

func TestFailedStartDoesNotRememberRoot(t *testing.T) {
	svc, _, _ := newTestService(t)
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	if _, err := svc.UpdateConfig(ConfigPatchDTO{Port: &port}); err != nil {
		t.Fatal(err)
	}
	st, err := svc.StartSharing()
	if err == nil || st.Running || len(st.RecentRoots) != 0 {
		t.Fatal("failed start changed history", st, err)
	}
}

func TestRunningPortChangeWaitsForConfirmation(t *testing.T) {
	svc, store, rt := newTestService(t)
	active := freeTCPPort(t)
	if _, err := svc.UpdateConfig(ConfigPatchDTO{Port: &active}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.StartSharing(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = svc.StopSharing() })
	next := freeTCPPort(t)
	if _, err := svc.UpdateConfig(ConfigPatchDTO{Port: &next}); err != nil {
		t.Fatal(err)
	}
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if saved.Port != next || rt.Snapshot().Port != active {
		t.Fatalf("stored %d, active %d", saved.Port, rt.Snapshot().Port)
	}
	if _, err := svc.UpdateConfig(ConfigPatchDTO{Port: &next, RestartPort: true}); err != nil {
		t.Fatal(err)
	}
	if rt.Snapshot().Port != next {
		t.Fatalf("confirmed port = %d", rt.Snapshot().Port)
	}
}

func TestNewServiceReportsInitialStatus(t *testing.T) {
	svc, store, _ := newTestService(t)
	status, err := svc.GetStatus()
	if err != nil {
		t.Fatalf("GetStatus() error = %v", err)
	}
	if status.Running {
		t.Fatal("new service should not report running")
	}
	if status.Config.Port != store.Current().Port {
		t.Fatalf("status port = %d, want %d", status.Config.Port, store.Current().Port)
	}
	if status.ConfigPath != store.Path() {
		t.Fatalf("config path = %q, want %q", status.ConfigPath, store.Path())
	}
}

func TestUpdateConfigPersistsAndUpdatesRuntime(t *testing.T) {
	svc, store, rt := newTestService(t)
	nextPort := 12345
	status, err := svc.UpdateConfig(ConfigPatchDTO{Port: &nextPort})
	if err != nil {
		t.Fatalf("UpdateConfig() error = %v", err)
	}
	if store.Current().Port != nextPort {
		t.Fatalf("stored port = %d, want %d", store.Current().Port, nextPort)
	}
	if rt.Snapshot().Port != nextPort {
		t.Fatalf("runtime port = %d, want %d", rt.Snapshot().Port, nextPort)
	}
	if status.Config.Port != nextPort {
		t.Fatalf("status port = %d, want %d", status.Config.Port, nextPort)
	}
}

func TestUpdateConfigPersistsScratchLimitsAndUpdatesRuntime(t *testing.T) {
	svc, store, rt := newTestService(t)
	maxItems := 25
	maxSize := "2MB"

	status, err := svc.UpdateConfig(ConfigPatchDTO{
		ScratchMaxItems:    &maxItems,
		ScratchMaxItemSize: &maxSize,
	})
	if err != nil {
		t.Fatalf("UpdateConfig returned error: %v", err)
	}

	if store.Current().ScratchMaxItems != 25 || store.Current().ScratchMaxItemSize != "2MB" {
		t.Fatalf("stored scratch config = %d %q", store.Current().ScratchMaxItems, store.Current().ScratchMaxItemSize)
	}
	snapshot := rt.Snapshot()
	if snapshot.ScratchMaxItems != 25 || snapshot.ScratchMaxItemSize != "2MB" || snapshot.ScratchMaxItemBytes != 2*1024*1024 {
		t.Fatalf("runtime scratch = %+v", snapshot)
	}
	if status.Config.ScratchMaxItems != 25 || status.Config.ScratchMaxItemSize != "2MB" {
		t.Fatalf("status scratch = %+v", status.Config)
	}
}

func TestUpdateConfigRestartPortSyncsScratchLimits(t *testing.T) {
	svc, store, rt := newTestService(t)
	startPort := freeTCPPort(t)
	nextPort := freeTCPPort(t)
	if _, err := svc.UpdateConfig(ConfigPatchDTO{Port: &startPort}); err != nil {
		t.Fatalf("UpdateConfig start port: %v", err)
	}
	if _, err := svc.StartSharing(); err != nil {
		t.Fatalf("StartSharing: %v", err)
	}
	defer func() {
		if _, err := svc.StopSharing(); err != nil {
			t.Fatalf("StopSharing: %v", err)
		}
	}()

	maxItems := 25
	maxSize := "2MB"
	status, err := svc.UpdateConfig(ConfigPatchDTO{
		Port:               &nextPort,
		RestartPort:        true,
		ScratchMaxItems:    &maxItems,
		ScratchMaxItemSize: &maxSize,
	})
	if err != nil {
		t.Fatalf("UpdateConfig restart port: %v", err)
	}

	if store.Current().Port != nextPort || store.Current().ScratchMaxItems != 25 || store.Current().ScratchMaxItemSize != "2MB" {
		t.Fatalf("stored config = %+v", store.Current())
	}
	snapshot := rt.Snapshot()
	if snapshot.Port != nextPort || snapshot.ScratchMaxItems != 25 || snapshot.ScratchMaxItemSize != "2MB" || snapshot.ScratchMaxItemBytes != 2*1024*1024 {
		t.Fatalf("runtime snapshot = %+v", snapshot)
	}
	if !status.Running {
		t.Fatal("status should report running after confirmed restart")
	}
	if status.Config.Port != nextPort || status.Config.ScratchMaxItems != 25 || status.Config.ScratchMaxItemSize != "2MB" {
		t.Fatalf("status config = %+v", status.Config)
	}
}

func TestUpdateConfigRestartPortFailureRollsBackScratchPatch(t *testing.T) {
	svc, store, rt := newTestService(t)
	startPort := freeTCPPort(t)
	if _, err := svc.UpdateConfig(ConfigPatchDTO{Port: &startPort}); err != nil {
		t.Fatalf("UpdateConfig start port: %v", err)
	}
	if _, err := svc.StartSharing(); err != nil {
		t.Fatalf("StartSharing: %v", err)
	}
	defer func() {
		if _, err := svc.StopSharing(); err != nil {
			t.Fatalf("StopSharing: %v", err)
		}
	}()

	blocker, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("Listen blocker: %v", err)
	}
	defer blocker.Close()
	occupiedPort := blocker.Addr().(*net.TCPAddr).Port
	beforeConfig := store.Current()
	beforeSnapshot := rt.Snapshot()
	maxItems := beforeConfig.ScratchMaxItems + 1
	maxSize := "2MB"

	_, err = svc.UpdateConfig(ConfigPatchDTO{
		Port:               &occupiedPort,
		RestartPort:        true,
		ScratchMaxItems:    &maxItems,
		ScratchMaxItemSize: &maxSize,
	})
	if err == nil {
		t.Fatal("UpdateConfig restart port error is nil, want occupied port error")
	}

	gotConfig := store.Current()
	if gotConfig.Port != beforeConfig.Port {
		t.Fatalf("stored port = %d, want %d", gotConfig.Port, beforeConfig.Port)
	}
	if gotConfig.ScratchMaxItems != beforeConfig.ScratchMaxItems {
		t.Fatalf("stored ScratchMaxItems = %d, want %d", gotConfig.ScratchMaxItems, beforeConfig.ScratchMaxItems)
	}
	if gotConfig.ScratchMaxItemSize != beforeConfig.ScratchMaxItemSize {
		t.Fatalf("stored ScratchMaxItemSize = %q, want %q", gotConfig.ScratchMaxItemSize, beforeConfig.ScratchMaxItemSize)
	}
	gotSnapshot := rt.Snapshot()
	if gotSnapshot.Port != beforeSnapshot.Port {
		t.Fatalf("runtime port = %d, want %d", gotSnapshot.Port, beforeSnapshot.Port)
	}
	if gotSnapshot.ScratchMaxItems != beforeSnapshot.ScratchMaxItems {
		t.Fatalf("runtime ScratchMaxItems = %d, want %d", gotSnapshot.ScratchMaxItems, beforeSnapshot.ScratchMaxItems)
	}
	if gotSnapshot.ScratchMaxItemSize != beforeSnapshot.ScratchMaxItemSize {
		t.Fatalf("runtime ScratchMaxItemSize = %q, want %q", gotSnapshot.ScratchMaxItemSize, beforeSnapshot.ScratchMaxItemSize)
	}
}
