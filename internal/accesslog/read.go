package accesslog

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
)

type volumeView struct {
	file *os.File
	info os.FileInfo
}
type snapshot []volumeView

func (s snapshot) close() {
	for _, v := range s {
		v.file.Close()
	}
}
func (l *Logger) snapshot() (snapshot, error) {
	var s snapshot
	err := l.locked(func() error {
		for i := 0; i <= historyFiles; i++ {
			f, err := openSnapshot(l.volume(i))
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return err
			}
			info, err := f.Stat()
			if err != nil {
				f.Close()
				return err
			}
			s = append(s, volumeView{f, info})
		}
		return nil
	})
	if err != nil {
		s.close()
		return nil, err
	}
	return s, nil
}
func (f Filter) decode(line []byte) (Event, bool) {
	var e Event
	if len(line) == 0 || len(line) > maxLogLineBytes || json.Unmarshal(line, &e) != nil {
		return e, false
	}
	return e, (f.Event == "" || e.Event == f.Event) && (f.Since.IsZero() || !e.Time.Before(f.Since)) && (f.Until.IsZero() || !e.Time.After(f.Until))
}

// Walk exports oldest first from pinned file descriptors and captured lengths.
func (l *Logger) Walk(f Filter, visit func(Event) error) error {
	s, err := l.snapshot()
	if err != nil {
		return err
	}
	defer s.close()
	for _, v := range slices.Backward(s) {
		r := bufio.NewReader(io.NewSectionReader(v.file, 0, v.info.Size()))
		var line []byte
		oversized := false
		for {
			frag, err := r.ReadSlice('\n')
			if !oversized {
				if len(line)+len(frag) > maxLogLineBytes {
					oversized = true
				} else {
					line = append(line, frag...)
				}
			}
			if err == bufio.ErrBufferFull {
				continue
			}
			if err != nil && err != io.EOF {
				return err
			}
			if !oversized {
				if e, ok := f.decode(line); ok {
					if visitErr := visit(e); visitErr != nil {
						return visitErr
					}
				}
			}
			line = line[:0]
			oversized = false
			if err == io.EOF {
				break
			}
		}
	}
	return nil
}

func (l *Logger) Read(f Filter) ([]Event, error) {
	var rows []Event
	err := l.Walk(f, func(e Event) error { rows = append(rows, e); return nil })
	return rows, err
}

// Cursor identifies a byte boundary, not a row number: appends and renames do
// not displace the next page. A removed volume requires an explicit refresh.
type Cursor struct {
	info os.FileInfo
	end  int64
}

func (l *Logger) Page(f Filter, cursor *Cursor) ([]Event, *Cursor, error) {
	const pageSize = 100
	s, err := l.snapshot()
	if err != nil {
		return nil, nil, err
	}
	defer s.close()
	var rows []Event
	found := cursor == nil
	for _, v := range s {
		end := v.info.Size()
		if !found {
			if !os.SameFile(cursor.info, v.info) {
				continue
			}
			found = true
			end = cursor.end
		}
		if end <= 0 {
			continue
		}
		var next *Cursor
		err := v.reverse(end, func(line []byte, after int64) bool {
			if e, ok := f.decode(line); ok {
				if len(rows) == pageSize {
					next = &Cursor{v.info, after}
					return false
				}
				rows = append(rows, e)
			}
			return true
		})
		if err != nil {
			return nil, nil, err
		}
		if next != nil {
			return rows, next, nil
		}
	}
	if !found {
		return nil, nil, errors.New("该页日志已轮转或清空，请刷新")
	}
	return rows, nil, nil
}

// Read bounded blocks backwards without allocating an entire file or a malformed giant line.
func (v volumeView) reverse(end int64, visit func([]byte, int64) bool) error {
	const block = 32 << 10
	var buf [block]byte
	var tail []byte
	after := end
	over := false
	for end > 0 {
		start := max(int64(0), end-block)
		b := buf[:end-start]
		if _, err := v.file.ReadAt(b, start); err != nil {
			return err
		}
		for len(b) > 0 {
			i := bytes.LastIndexByte(b, '\n')
			piece := b[i+1:]
			if len(piece)+len(tail) > maxLogLineBytes {
				over = true
			}
			if i < 0 {
				if !over {
					tail = append(bytes.Clone(piece), tail...)
				}
				break
			}
			if !over {
				line := piece
				if len(tail) > 0 {
					line = append(bytes.Clone(piece), tail...)
				}
				if !visit(line, after) {
					return nil
				}
			}
			tail = nil
			over = false
			after = start + int64(i) + 1
			b = b[:i]
		}
		end = start
	}
	if !over {
		visit(tail, after)
	}
	return nil
}
