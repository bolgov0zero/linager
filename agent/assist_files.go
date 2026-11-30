package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/bolgov0zero/linager/internal/assist"
)

// assistFiler is a host that has files on its clipboard: the Windows session (the clipboard format of the files that Explorer copies),
// or the drawn computer of the tests. The files the operator pastes are written under PasteDir and put on the clipboard from there.
type assistFiler interface {
	// ClipboardFiles is the list of paths that the clipboard holds as copied files (empty when it holds none).
	ClipboardFiles() ([]string, error)
	// SetClipboardFiles puts these paths on the clipboard as copied files.
	SetClipboardFiles(paths []string) error
	// PasteDir is the folder the pasted files are kept in; the person at the computer must be able to read it.
	PasteDir() string
}

// filesSession is the files of one Assistant: the batch that comes from the operator and the offer made to it.
type filesSession struct {
	host assistFiler
	send func(typ byte, data []byte) error
	log  func(string, ...any)

	mu sync.Mutex
	// up: the batch of the operator
	upID    string
	upDir   string
	upItems []assist.FileItem
	upDone  []int64
	upIdx   int
	upFile  *os.File
	// down: what the computer offered
	offerID    string
	offerPaths []string // the file of every item of the offer ("" for a folder)
	offerItems []assist.FileItem
	offerTotal int64
	cancel     context.CancelFunc
}

func newFilesSession(h assistFiler, send func(byte, []byte) error, log func(string, ...any)) *filesSession {
	return &filesSession{host: h, send: send, log: log, upIdx: -1}
}

func (f *filesSession) done(id string, up bool, err error, names int) {
	d := assist.FilesDone{ID: id, Up: up, OK: err == nil, Names: names}
	if err != nil {
		d.Reason = err.Error()
	}
	_ = sendJSONFrame(f.send, assist.TypeFilesDone, d)
}

func sendJSONFrame(send func(byte, []byte) error, typ byte, v any) error {
	b, err := jsonMarshal(v)
	if err != nil {
		return err
	}
	return send(typ, b)
}

// begin starts the batch of the operator: the folder is made, the one of the batch before is removed.
func (f *filesSession) begin(b assist.FilesBegin) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dropUpLocked()
	root := f.host.PasteDir()
	if root == "" {
		f.done(b.ID, true, errors.New("no place for the files"), 0)
		return
	}
	cleanOldBatches(root)
	dir := filepath.Join(root, b.ID)
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // the person at the computer must read what is pasted
		f.done(b.ID, true, fmt.Errorf("cannot make the folder: %w", err), 0)
		return
	}
	for _, it := range b.Items {
		p := filepath.Join(dir, filepath.FromSlash(it.Path))
		target := filepath.Dir(p)
		if it.Dir {
			target = p
		}
		if err := os.MkdirAll(target, 0o755); err != nil { //nolint:gosec // as above
			_ = os.RemoveAll(dir)
			f.done(b.ID, true, fmt.Errorf("cannot make a folder: %w", err), 0)
			return
		}
	}
	f.upID, f.upDir, f.upItems, f.upDone, f.upIdx = b.ID, dir, b.Items, make([]int64, len(b.Items)), -1
}

func (f *filesSession) closeFileLocked() {
	if f.upFile != nil {
		_ = f.upFile.Close()
		f.upFile = nil
	}
	f.upIdx = -1
}

func (f *filesSession) dropUpLocked() {
	f.closeFileLocked()
	if f.upDir != "" {
		_ = os.RemoveAll(f.upDir)
	}
	f.upID, f.upDir, f.upItems, f.upDone = "", "", nil, nil
}

// chunk writes a piece of a file of the batch.
func (f *filesSession) chunk(index uint32, data []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.upID == "" || int(index) >= len(f.upItems) || f.upItems[index].Dir {
		return // a piece of nothing: ignored
	}
	i := int(index)
	if f.upIdx != i {
		f.closeFileLocked()
		file, err := os.OpenFile(filepath.Join(f.upDir, filepath.FromSlash(f.upItems[i].Path)), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644) //nolint:gosec // the path was checked in the batch
		if err != nil {
			id := f.upID
			f.dropUpLocked()
			f.done(id, true, fmt.Errorf("cannot write: %w", err), 0)
			return
		}
		f.upFile, f.upIdx = file, i
		f.upDone[i] = 0
	}
	if f.upDone[i]+int64(len(data)) > f.upItems[i].Size {
		id := f.upID
		f.dropUpLocked()
		f.done(id, true, errors.New("a file is longer than announced"), 0)
		return
	}
	if _, err := f.upFile.Write(data); err != nil {
		id := f.upID
		f.dropUpLocked()
		f.done(id, true, fmt.Errorf("cannot write: %w", err), 0)
		return
	}
	f.upDone[i] += int64(len(data))
}

// end checks that every file is whole and puts the batch on the clipboard of the computer.
func (f *filesSession) end(id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.upID == "" || f.upID != id {
		f.done(id, true, errors.New("no such batch"), 0)
		return
	}
	f.closeFileLocked()
	for i, it := range f.upItems {
		if !it.Dir && f.upDone[i] != it.Size {
			f.dropUpLocked()
			f.done(id, true, fmt.Errorf("%s is not whole", it.Path), 0)
			return
		}
	}
	tops := map[string]bool{}
	var paths []string
	for _, it := range f.upItems {
		top, _, _ := strings.Cut(it.Path, "/")
		if !tops[top] {
			tops[top] = true
			paths = append(paths, filepath.Join(f.upDir, top))
		}
	}
	sort.Strings(paths)
	if err := f.host.SetClipboardFiles(paths); err != nil {
		f.dropUpLocked()
		f.done(id, true, err, 0)
		return
	}
	f.done(id, true, nil, len(paths))
	f.upID = "" // the files stay where they are: the clipboard names them
}

// abort forgets the batch of the operator (a pasted batch that was put on the clipboard stays: the person may still paste it) and stops
// a download that is going.
func (f *filesSession) abort(id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.upID == id {
		f.dropUpLocked()
	}
	if f.offerID == id && f.cancel != nil {
		f.cancel()
	}
}

// close ends what is going on (the session of the helper ends).
func (f *filesSession) close() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cancel != nil {
		f.cancel()
	}
	f.closeFileLocked()
}

// offer tells the operator what the clipboard of the computer holds, when it holds files.
func (f *filesSession) offer(id string) {
	paths, err := f.host.ClipboardFiles()
	if err != nil || len(paths) == 0 {
		return
	}
	o := assist.FilesOffer{ID: id}
	var files []string
	add := func(rel, abs string, info fs.FileInfo) {
		if len(o.Items) >= assist.MaxFilesItems {
			o.Truncated = true
			return
		}
		if !assist.SafeRel(rel) {
			o.Truncated = true
			return
		}
		it := assist.FileItem{Path: rel, Dir: info.IsDir()}
		if !info.IsDir() {
			it.Size = info.Size()
			o.Total += it.Size
			files = append(files, abs)
		} else {
			files = append(files, "")
		}
		o.Items = append(o.Items, it)
	}
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		base := filepath.Base(p)
		add(base, p, info)
		if info.IsDir() {
			_ = filepath.WalkDir(p, func(q string, d fs.DirEntry, err error) error {
				if err != nil || q == p {
					return nil
				}
				i, err := d.Info()
				if err != nil {
					return nil
				}
				if !i.IsDir() && !i.Mode().IsRegular() {
					return nil
				}
				rel, rerr := filepath.Rel(filepath.Dir(p), q)
				if rerr != nil {
					return nil
				}
				add(path.Clean(filepath.ToSlash(rel)), q, i)
				if len(o.Items) >= assist.MaxFilesItems {
					return filepath.SkipAll
				}
				return nil
			})
		}
	}
	if len(o.Items) == 0 {
		return
	}
	f.mu.Lock()
	f.offerID, f.offerItems, f.offerPaths, f.offerTotal = id, o.Items, files, o.Total
	f.mu.Unlock()
	_ = sendJSONFrame(f.send, assist.TypeFilesOffer, o)
}

// get sends the files of the offer as pieces, in the background (the loop goes on with the pictures and the input meanwhile).
func (f *filesSession) get(ctx context.Context, id string) {
	f.mu.Lock()
	if f.offerID != id || len(f.offerItems) == 0 {
		f.mu.Unlock()
		f.done(id, false, errors.New("no such offer"), 0)
		return
	}
	if f.offerTotal > assist.MaxFilesBytes || len(f.offerItems) > assist.MaxFilesItems {
		f.mu.Unlock()
		f.done(id, false, errors.New("too big"), 0)
		return
	}
	if f.cancel != nil {
		f.cancel()
	}
	cctx, cancel := context.WithCancel(ctx)
	f.cancel = cancel
	items, paths := f.offerItems, f.offerPaths
	f.mu.Unlock()
	go func() {
		defer cancel()
		f.done(id, false, f.stream(cctx, items, paths), len(items))
	}()
}

func (f *filesSession) stream(ctx context.Context, items []assist.FileItem, paths []string) error {
	buf := make([]byte, assist.MaxFileChunk)
	for i, it := range items {
		if it.Dir {
			continue
		}
		file, err := os.Open(paths[i]) //nolint:gosec // a file the person at the computer copied
		if err != nil {
			return fmt.Errorf("cannot read %s: %w", it.Path, err)
		}
		var sent int64
		for {
			if err := ctx.Err(); err != nil {
				_ = file.Close()
				return errors.New("stopped")
			}
			n, rerr := file.Read(buf)
			if n > 0 {
				if sent+int64(n) > it.Size {
					_ = file.Close()
					return fmt.Errorf("%s changed", it.Path)
				}
				sent += int64(n)
				if err := f.send(assist.TypeFileData, assist.AppendChunk(nil, uint32(i), buf[:n])); err != nil { //nolint:gosec // an index of a list below 2001
					_ = file.Close()
					return err
				}
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				_ = file.Close()
				return fmt.Errorf("cannot read %s: %w", it.Path, rerr)
			}
		}
		_ = file.Close()
		if sent != it.Size {
			return fmt.Errorf("%s changed", it.Path)
		}
	}
	return nil
}

// cleanOldBatches removes the batches of an earlier time (more than a day old) from the folder of the pasted files.
func cleanOldBatches(root string) {
	ents, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, e := range ents {
		info, err := e.Info()
		if err == nil && timeSince(info.ModTime()) > 24*3600 {
			_ = os.RemoveAll(filepath.Join(root, e.Name()))
		}
	}
}

var jsonMarshal = func(v any) ([]byte, error) { return json.Marshal(v) }

func timeSince(t time.Time) int64 { return int64(time.Since(t).Seconds()) }
