package routes

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"github.com/tcp404/OneTiny/internal/runtime"
	"github.com/tcp404/OneTiny/internal/server/middleware"
)

func TestBrowseSharedDirectoryLinks(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "album #1")
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a%.txt"), []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	rt := runtime.New(runtime.Snapshot{RootPath: root, MaxLevel: 1, Output: io.Discard, SessionVal: "test"})
	r := gin.New()
	middleware.Setup(r, rt, nil)
	if err := Setup(t.Context(), r, nil, rt); err != nil {
		t.Fatal(err)
	}
	get := func(url string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest("GET", url, nil))
		return rec
	}
	const album = "/file/album%20%231/"
	rootPage := get("/file/")
	if rootPage.Code != 200 || !strings.Contains(rootPage.Body.String(), album+"?action=view") {
		t.Fatal("missing escaped directory URL")
	}
	page := get(album + "?action=view")
	if page.Code != 200 {
		t.Fatal(page.Code)
	}
	for _, link := range []string{album + "a%25.txt?action=view", album + "a%25.txt?action=dl", album + "sub/?action=view"} {
		if !strings.Contains(page.Body.String(), link) {
			t.Errorf("missing %s", link)
		}
	}
	view := get(album + "a%25.txt?action=view")
	if view.Code != 200 || view.Body.String() != "hello" || view.Header().Get("Content-Disposition") != "" {
		t.Fatalf("file view: %v", view)
	}
	if deep := get(album + "sub/?action=view"); deep.Code != 404 {
		t.Fatalf("nested directory exceeds configured depth: %d", deep.Code)
	}
}

func TestDirectoryArchiveResponse(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "photos")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	payload := []byte("photo contents")
	if err := os.WriteFile(filepath.Join(dir, "one.txt"), payload, 0600); err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	middleware.Setup(r, runtime.New(runtime.Snapshot{RootPath: root, MaxLevel: 2, Output: io.Discard, SessionVal: "test"}), nil)
	loadCoreRoute(r)
	s := httptest.NewServer(r)
	defer s.Close()
	url := s.URL + "/file/photos/?action=dl"
	resp, err := s.Client().Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK || resp.ContentLength != int64(len(data)) || resp.Header.Get("Content-Type") != "application/zip" {
		t.Fatalf("GET: status %d, length %d, read %d, type %q: %v", resp.StatusCode, resp.ContentLength, len(data), resp.Header.Get("Content-Type"), err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	f, err := z.Open("one.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got, err := io.ReadAll(f)
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("archive member = %q, err %v", got, err)
	}
	head, err := s.Client().Head(url)
	if err != nil {
		t.Fatal(err)
	}
	defer head.Body.Close()
	if head.StatusCode != http.StatusOK || head.ContentLength != resp.ContentLength {
		t.Fatalf("HEAD: status %d, length %d", head.StatusCode, head.ContentLength)
	}
}

func TestResumeOrdinaryFile(t *testing.T) {
	root := t.TempDir()
	name := filepath.Join(root, "sample.bin")
	data := "abcdefghij"
	if err := os.WriteFile(name, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	rt := runtime.New(runtime.Snapshot{RootPath: root, Output: io.Discard, SessionVal: "test"})
	r := gin.New()
	logger := accesslog.New(filepath.Join(t.TempDir(), "log"))
	middleware.Setup(r, rt, logger)
	loadCoreRoute(r)
	request := func(method, span, tag string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/file/sample.bin?action=dl", nil)
		if span != "" {
			req.Header.Set("Range", span)
		}
		if tag != "" {
			req.Header.Set("If-Range", tag)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}
	head := request("HEAD", "", "")
	tag := head.Header().Get("ETag")
	if head.Code != 200 || head.Body.Len() != 0 || head.Header().Get("Accept-Ranges") != "bytes" || head.Header().Get("Content-Length") != "10" || tag == "" {
		t.Fatal(head)
	}
	prefix := request("GET", "bytes=0-3", "")
	suffix := request("GET", "bytes=4-", tag)
	if prefix.Code != 206 || suffix.Code != 206 || suffix.Header().Get("Content-Range") != "bytes 4-9/10" || prefix.Body.String()+suffix.Body.String() != data {
		t.Fatalf("partial: %v %v", prefix, suffix)
	}
	if bad := request("GET", "bytes=10-", tag); bad.Code != 416 || bad.Header().Get("Content-Range") != "bytes */10" {
		t.Fatal(bad)
	}
	entries, err := logger.Read(accesslog.Filter{Event: accesslog.EventDownload})
	if err != nil {
		t.Fatal(err)
	}
	var partial, invalid bool
	for _, e := range entries {
		partial = partial || e.Status == 206 && e.Result == accesslog.ResultSuccess
		invalid = invalid || e.Status == 416 && e.Result == accesslog.ResultFailure
	}
	if !partial || !invalid {
		t.Fatalf("logs: %+v", entries)
	}
	if err := os.WriteFile(name, []byte("0123456789"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(name, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if changed := request("GET", "bytes=4-", tag); changed.Code != 200 || changed.Body.String() != "0123456789" || changed.Header().Get("ETag") == tag {
		t.Fatal(changed)
	}
	secure := true
	rt.Update(runtime.Patch{IsSecure: &secure})
	for _, method := range []string{"HEAD", "GET"} {
		if rec := request(method, "bytes=4-", tag); rec.Code != 307 || rec.Header().Get("Location") != "/login" {
			t.Fatalf("%s: %v", method, rec)
		}
	}
}
