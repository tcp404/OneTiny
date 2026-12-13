package file

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/runtime"
	"github.com/tcp404/OneTiny/internal/server/middleware"
)

func TestResumableUpload(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "share")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	rt := runtime.New(runtime.Snapshot{RootPath: root, IsAllowUpload: true, SessionVal: "unit", Output: io.Discard})
	r := gin.New()
	middleware.Setup(r, rt, nil)
	life := t.Context()
	RegisterUploads(life, r.Group("/upload-session", middleware.CheckLogin), rt)
	request := func(method, url, id, offset string, body []byte, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, url, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Upload-Token", id)
		req.Header.Set("Upload-Offset", offset)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, url, rec.Code, want, rec.Body.String())
		}
		return rec
	}
	const api = "/upload-session"
	const content = "abcdef"
	size := int64(len(content))
	spec := uploadSpec{Name: "example.bin", Dir: "/", Size: &size, Digest: fmt.Sprintf("%x", sha256.Sum256([]byte(content)))}
	create := func(s uploadSpec, want int) string {
		t.Helper()
		data, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		rec := request("POST", api, "", "", data, want)
		if want != 201 {
			return ""
		}
		var result struct{ ID string }
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || result.ID == "" {
			t.Fatal(rec)
		}
		return result.ID
	}
	id := create(spec, 201)
	request("PATCH", api, id, "0", []byte("abc"), 204)
	request("PATCH", api, id, "0", []byte("abc"), 409)
	request("POST", api+"/finish", id, "", nil, 409)
	if rec := request("HEAD", api, id, "", nil, 200); rec.Header().Get("Upload-Offset") != "3" {
		t.Fatal(rec.Header())
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
	off := false
	rt.Update(runtime.Patch{IsAllowUpload: &off})
	request("PATCH", api, id, "3", []byte("def"), 403)
	on := true
	rt.Update(runtime.Patch{IsAllowUpload: &on, IsSecure: &on})
	request("HEAD", api, id, "", nil, 401)
	rt.Update(runtime.Patch{IsSecure: &off})
	other := t.TempDir()
	rt.Update(runtime.Patch{RootPath: &other})
	request("POST", api+"/finish", id, "", nil, 403)
	rt.Update(runtime.Patch{RootPath: &root})
	request("PATCH", api, id, "3", []byte("defg"), 413)
	request("PATCH", api, id, "3", []byte("def"), 204)
	request("POST", api+"/finish", id, "", nil, 204)
	request("POST", api+"/finish", id, "", nil, 204)
	if rec := request("HEAD", api, id, "", nil, 200); rec.Header().Get("Upload-Complete") != "true" {
		t.Fatal(rec.Header())
	}
	data, err := os.ReadFile(filepath.Join(root, spec.Name))
	if err != nil || string(data) != content {
		t.Fatal(string(data), err)
	}
	create(spec, 409)
	spec.Name = "bad.bin"
	bad := create(spec, 201)
	request("PATCH", api, bad, "0", []byte("ABCDEF"), 204)
	request("POST", api+"/finish", bad, "", nil, 422)
	if _, err := os.Stat(filepath.Join(root, spec.Name)); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	spec.Dir = "../"
	create(spec, 400)
	spec.Dir = "nested"
	create(spec, 403)
	request("HEAD", api, "unknown", "", nil, 404)
}

func TestExpiredPartialIsRemoved(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "part")
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	n := int64(10)
	s := &partialUpload{spec: uploadSpec{Size: &n}, temp: f.Name(), expires: time.Now().Add(-time.Minute)}
	u := uploads{byID: map[string]*partialUpload{"id": s}}
	u.reserved.Add(n)
	u.sweep(time.Now(), false)
	if _, err = os.Stat(f.Name()); !os.IsNotExist(err) || len(u.byID) != 0 || u.reserved.Load() != 0 {
		t.Fatal(err, u.reserved.Load())
	}
}

func newResumeTestServer(t *testing.T) (*gin.Engine, string) {
	t.Helper()
	parent := t.TempDir()
	root := filepath.Join(parent, "share")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	rt := runtime.New(runtime.Snapshot{RootPath: root, IsAllowUpload: true, Output: io.Discard})
	r := gin.New()
	middleware.Setup(r, rt, nil)
	RegisterUploads(t.Context(), r.Group("/upload-session"), rt)
	return r, root
}

func resumeRequest(t *testing.T, r *gin.Engine, method, url, id, offset string, body []byte, want int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Upload-Token", id)
	req.Header.Set("Upload-Offset", offset)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("%s %s: got %d want %d: %s", method, url, rec.Code, want, rec.Body.String())
	}
	return rec
}

func createResumeSession(t *testing.T, r *gin.Engine, spec uploadSpec) string {
	t.Helper()
	data, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	rec := resumeRequest(t, r, "POST", "/upload-session", "", "", data, 201)
	var payload struct{ ID string }
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil || payload.ID == "" {
		t.Fatalf("create response = %s", rec.Body.String())
	}
	return payload.ID
}

func TestResumableUploadDiscardsSessionAfterDigestMismatch(t *testing.T) {
	r, _ := newResumeTestServer(t)
	content := []byte("abcdef")
	size := int64(len(content))
	spec := uploadSpec{
		Name:   "example.bin",
		Dir:    "/",
		Size:   &size,
		Digest: fmt.Sprintf("%x", sha256.Sum256([]byte("tampered"))),
	}
	id := createResumeSession(t, r, spec)
	resumeRequest(t, r, "PATCH", "/upload-session", id, "0", content, 204)
	resumeRequest(t, r, "POST", "/upload-session/finish", id, "", nil, 422)

	// The failed session must be gone, otherwise every retry hits the same 422.
	resumeRequest(t, r, "HEAD", "/upload-session", id, "", nil, 404)

	// Its reserved quota is released as well: this session only fits if it was.
	big := int64(maxReserved)
	createResumeSession(t, r, uploadSpec{
		Name:   "big.bin",
		Dir:    "/",
		Size:   &big,
		Digest: fmt.Sprintf("%x", sha256.Sum256(nil)),
	})
}

func TestResumableUploadDiscardsSessionWhenTargetExists(t *testing.T) {
	r, root := newResumeTestServer(t)
	existing := filepath.Join(root, "example.bin")
	content := []byte("abcdef")
	size := int64(len(content))
	spec := uploadSpec{
		Name:   "example.bin",
		Dir:    "/",
		Size:   &size,
		Digest: fmt.Sprintf("%x", sha256.Sum256(content)),
	}
	id := createResumeSession(t, r, spec)
	// The name is taken while the upload is in flight.
	if err := os.WriteFile(existing, []byte("existing"), 0o644); err != nil {
		t.Fatal(err)
	}
	resumeRequest(t, r, "PATCH", "/upload-session", id, "0", content, 204)
	resumeRequest(t, r, "POST", "/upload-session/finish", id, "", nil, 409)
	resumeRequest(t, r, "HEAD", "/upload-session", id, "", nil, 404)

	data, err := os.ReadFile(existing)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "existing" {
		t.Fatalf("existing file = %q, want untouched content", data)
	}
}
