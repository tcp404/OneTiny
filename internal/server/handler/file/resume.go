package file

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"github.com/tcp404/OneTiny/internal/kit/safepath"
	"github.com/tcp404/OneTiny/internal/runtime"
	"github.com/tcp404/OneTiny/internal/server/middleware"
	"github.com/tcp404/OneTiny/internal/share"
)

const (
	chunkLimit        = 4 << 20
	sessionTTL        = 24 * time.Hour
	maxReserved int64 = 32 << 30
)

type uploadSpec struct {
	Name   string `json:"name"`
	Dir    string `json:"dir"`
	Size   *int64 `json:"size"`
	Digest string `json:"digest"`
}
type partialUpload struct {
	mu         sync.Mutex
	spec       uploadSpec
	root, temp string
	offset     int64
	sum        hash.Hash
	expires    time.Time
	done       bool
	retired    bool
}
type uploads struct {
	mu       sync.Mutex
	byID     map[string]*partialUpload
	reserved atomic.Int64
	rt       *runtime.Runtime
	closed   bool
}

// RegisterUploads gives each running HTTP server its own expiring sessions.
func RegisterUploads(life context.Context, g *gin.RouterGroup, rt *runtime.Runtime) {
	u := &uploads{byID: make(map[string]*partialUpload), rt: rt}
	g.POST("", u.create)
	g.HEAD("", u.session)
	g.PATCH("", u.session)
	g.POST("/finish", u.session)
	go func() {
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		for {
			select {
			case <-life.Done():
				u.sweep(time.Now(), true)
				return
			case now := <-tick.C:
				u.sweep(now, false)
			}
		}
	}()
}
func (u *uploads) sweep(now time.Time, all bool) {
	u.mu.Lock()
	if all {
		u.closed = true
	}
	ids := make([]string, 0, len(u.byID))
	for id, s := range u.byID {
		if all || !now.Before(s.expires) {
			ids = append(ids, id)
		}
	}
	u.mu.Unlock()

	for _, id := range ids {
		u.mu.Lock()
		s := u.byID[id]
		u.mu.Unlock()
		if s == nil {
			continue
		}
		s.mu.Lock()
		if !all && now.Before(s.expires) {
			// A request refreshed the session while we were collecting it.
			s.mu.Unlock()
			continue
		}
		u.discardLocked(s)
		s.mu.Unlock()
	}
}

// discardLocked removes a session the caller no longer wants to keep. The
// caller must hold s.mu; sessions are deleted from the map before their temp
// file and reserved quota are released so the id can never be reused.
func (u *uploads) discardLocked(s *partialUpload) {
	if s.retired {
		return
	}
	s.retired = true
	u.mu.Lock()
	for id, candidate := range u.byID {
		if candidate == s {
			delete(u.byID, id)
			break
		}
	}
	u.mu.Unlock()
	s.expires = time.Time{}
	if !s.done {
		u.reserved.Add(-*s.spec.Size)
	}
	if s.temp != "" {
		_ = os.Remove(s.temp)
		s.temp = ""
	}
}

func targetFor(cfg runtime.Snapshot, s uploadSpec) (string, bool) {
	name, ok := share.SafeUploadFilename(s.Name)
	if !ok || name != s.Name || !filepath.IsLocal(name) || strings.ContainsAny(name, ":\x00") {
		return "", false
	}
	rel := filepath.Join(s.Dir, name)
	if share.IsOverLevel(cfg.RootPath, cfg.MaxLevel, rel, true, false) {
		return "", false
	}
	return safepath.ResolveCreateWithinRoot(cfg.RootPath, s.Dir, name)
}
func (u *uploads) create(c *gin.Context) {
	cfg := u.rt.Snapshot()
	if !cfg.IsAllowUpload {
		c.Status(403)
		return
	}
	var spec uploadSpec
	if c.ContentType() != "application/json" || json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 8192)).Decode(&spec) != nil || spec.Size == nil || *spec.Size < 0 || *spec.Size > maxReserved {
		c.Status(400)
		return
	}
	digest, err := hex.DecodeString(spec.Digest)
	if err != nil || len(digest) != sha256.Size {
		c.Status(400)
		return
	}
	spec.Digest = hex.EncodeToString(digest)
	if spec.Dir == "/" {
		spec.Dir = "."
	}
	if !filepath.IsLocal(spec.Dir) {
		c.Status(400)
		return
	}
	target, ok := targetFor(cfg, spec)
	if !ok {
		c.Status(403)
		return
	}
	if _, err = os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
		c.String(409, "目标文件已存在或不可用")
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	// Forget old completion receipts before rejecting new uploads at capacity.
	if len(u.byID) >= 128 {
		for id, s := range u.byID {
			if s.mu.TryLock() {
				evict := s.done && s.temp == ""
				s.mu.Unlock()
				if evict {
					delete(u.byID, id)
					break
				}
			}
		}
	}
	if u.closed || len(u.byID) >= 128 || u.reserved.Load()+*spec.Size > maxReserved {
		c.String(503, "上传会话配额已满")
		return
	}
	// Use a private file OUTSIDE the served tree. Prefer a sibling of the share
	// so uploads to a different volume do not depend on the system temp volume.
	root, err := filepath.EvalSymlinks(cfg.RootPath)
	if err != nil {
		c.Status(403)
		return
	}
	root, err = filepath.Abs(root)
	if err != nil {
		c.Status(403)
		return
	}
	var f *os.File
	for _, dir := range []string{filepath.Dir(root), os.TempDir()} {
		dir, err = filepath.EvalSymlinks(dir)
		if err != nil {
			continue
		}
		rel, e := filepath.Rel(root, dir)
		if e == nil && (rel == "." || filepath.IsLocal(rel)) {
			continue
		}
		f, err = os.CreateTemp(dir, ".onetiny-part-*")
		if err == nil {
			break
		}
	}
	if f == nil {
		c.String(507, "无法在共享目录外创建临时文件")
		return
	}
	if err = f.Close(); err != nil {
		_ = os.Remove(f.Name())
		c.Status(507)
		return
	}
	id := rand.Text()
	u.reserved.Add(*spec.Size)
	u.byID[id] = &partialUpload{spec: spec, root: cfg.RootPath, temp: f.Name(), sum: sha256.New(), expires: time.Now().Add(sessionTTL)}
	c.Header("Cache-Control", "no-store")
	c.JSON(201, gin.H{"id": id})
}

func (u *uploads) session(c *gin.Context) {
	// Keep the bearer ID in a header, never in URLs or access logs.
	c.Header("Cache-Control", "no-store")
	if !u.rt.Snapshot().IsAllowUpload {
		c.Status(403)
		return
	}
	u.mu.Lock()
	s := u.byID[c.GetHeader("Upload-Token")]
	u.mu.Unlock()
	if s == nil {
		c.Status(404)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.retired || !time.Now().Before(s.expires) {
		c.Status(404)
		return
	}
	cfg := u.rt.Snapshot()
	target, ok := targetFor(cfg, s.spec)
	if !cfg.IsAllowUpload || s.root != cfg.RootPath || !ok {
		c.Status(403)
		return
	}
	if !s.done {
		s.expires = time.Now().Add(sessionTTL)
	}
	c.Header("Upload-Offset", strconv.FormatInt(s.offset, 10))
	c.Header("Upload-Complete", strconv.FormatBool(s.done))
	switch c.Request.Method {
	case "HEAD":
		c.Status(200)
	case "PATCH":
		u.appendChunk(c, s)
	case "POST":
		u.finish(c, s, target)
	}
}

func (u *uploads) appendChunk(c *gin.Context, s *partialUpload) {
	offset, err := strconv.ParseInt(c.GetHeader("Upload-Offset"), 10, 64)
	if err != nil || s.done || offset != s.offset {
		c.Status(409)
		return
	}
	n := c.Request.ContentLength
	if n <= 0 || n > chunkLimit || n > *s.spec.Size-s.offset {
		c.Status(413)
		return
	}
	// Buffer at most one chunk; aborted requests never advance the durable offset.
	data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, n))
	if err != nil || int64(len(data)) != n {
		c.Status(400)
		return
	}
	cfg := u.rt.Snapshot()
	if !cfg.IsAllowUpload || s.root != cfg.RootPath {
		c.Status(403)
		return
	}
	if _, ok := targetFor(cfg, s.spec); !ok {
		c.Status(403)
		return
	}
	f, err := os.OpenFile(s.temp, os.O_WRONLY, 0)
	if err != nil {
		c.Status(507)
		return
	}
	_, err = f.WriteAt(data, s.offset)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		c.Status(507)
		return
	}
	_, _ = s.sum.Write(data)
	s.offset += n
	c.Header("Upload-Offset", strconv.FormatInt(s.offset, 10))
	c.Status(204)
}

func (u *uploads) finish(c *gin.Context, s *partialUpload, target string) {
	if !s.done {
		if s.offset != *s.spec.Size {
			c.String(409, "上传尚未完成，请重新查询进度后继续")
			return
		}
		if hex.EncodeToString(s.sum.Sum(nil)) != s.spec.Digest {
			u.discardLocked(s)
			c.String(422, "文件内容校验失败，本次上传已作废，请重新上传")
			return
		}
		// Link publishes complete bytes atomically and never overwrites a concurrent upload.
		if err := os.Chmod(s.temp, 0o644); err != nil {
			u.discardLocked(s)
			c.String(507, "目标磁盘无法保存，请改用普通上传")
			return
		}
		if err := os.Link(s.temp, target); err != nil {
			if errors.Is(err, os.ErrExist) {
				u.discardLocked(s)
				c.String(409, "同名文件已存在，请改名后重新上传")
			} else {
				u.discardLocked(s)
				c.String(507, "目标磁盘不支持原子发布，请使用普通上传")
			}
			return
		}
		s.done = true
		u.reserved.Add(-*s.spec.Size)
		if os.Remove(s.temp) == nil {
			s.temp = ""
		}
		middleware.Report(c, accesslog.EventUpload, accesslog.ResultSuccess)
	}
	c.Header("Upload-Complete", "true")
	c.Status(204)
}
