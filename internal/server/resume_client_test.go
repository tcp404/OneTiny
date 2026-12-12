package server

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/runtime"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Exercise the shipped JS and real HTTP server together; Node is optional for Go-only builds.
func TestResumeWebClient(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("optional Node 18+ client test")
	}
	if exec.Command(node, "-e", "process.exit(Number(process.versions.node.split('.')[0])<18?1:0)").Run() != nil {
		t.Skip("requires Node 18+")
	}
	root := filepath.Join(t.TempDir(), "share")
	if err = os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	rt := runtime.New(runtime.Snapshot{RootPath: root, IsAllowUpload: true, Output: io.Discard})
	r := gin.New()
	if err = setupEngine(t.Context(), r, rt, nil, nil); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(r)
	defer srv.Close()
	out, err := exec.CommandContext(t.Context(), node, "testdata/resume-client.mjs", srv.URL).CombinedOutput()
	if err != nil {
		t.Fatalf("client: %s: %v", out, err)
	}
	data, err := os.ReadFile(filepath.Join(root, "browser-upload.bin"))
	if err != nil || !bytes.Equal(data, append(make([]byte, 4<<20), []byte("tail")...)) {
		t.Fatal("published content mismatch", err)
	}
}
