package agent

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"

	"github.com/bolgov0zero/linager/internal/protocol"
)

// Zip archives made and opened on the managed computer itself. Both are streams: they report how far they are, and
// closing the stream cancels them.

const (
	maxArchiveEntries = 200_000
	archiveSpareSpace = 64 << 20 // left free on the disk after an extraction
	archiveReport     = 200 * time.Millisecond
	zipUTF8Flag       = 0x800
	zipEncryptedFlag  = 0x1
)

// What an extraction into a folder does with a name that is already there. "fail" writes nothing and answers
// "already exists", so that the person is asked; "replace" is confirmed by the server before it comes here.
const (
	extractFail    = "fail"
	extractReplace = "replace"
	extractSkip    = "skip"
	extractKeep    = "keep"
)

// archiveLine is one line of the output of an archive stream (JSON, a line per message).
type archiveLine struct {
	Done    int64  `json:"done"`
	Total   int64  `json:"total"`
	Current string `json:"current,omitempty"`
	OK      bool   `json:"ok,omitempty"`
	Name    string `json:"name,omitempty"` // the archive or the folder that was made
	Skipped int    `json:"skipped,omitempty"`
}

type archiveProgress struct {
	out  func([]byte) error
	line archiveLine
	last time.Time
}

func (p *archiveProgress) send() error {
	b, err := json.Marshal(p.line)
	if err != nil {
		return err
	}
	p.last = time.Now()
	return p.out(append(b, '\n'))
}

func (p *archiveProgress) tick() error {
	if time.Since(p.last) < archiveReport {
		return nil
	}
	return p.send()
}

// copy moves the bytes of one file, counting them and stopping when the stream is cancelled.
func (p *archiveProgress) copy(ctx context.Context, w io.Writer, r io.Reader) error {
	buf := make([]byte, 128<<10)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, rerr := r.Read(buf)
		if n > 0 {
			if _, err := w.Write(buf[:n]); err != nil {
				return err
			}
			p.line.Done += int64(n)
			if err := p.tick(); err != nil {
				return err
			}
		}
		if errors.Is(rerr, io.EOF) {
			return nil
		}
		if rerr != nil {
			return rerr
		}
	}
}

func archiveErr(err error) error {
	switch {
	case err == nil:
		return nil
	case isNoSpace(err):
		return errors.New(protocol.ErrNoSpace)
	case errors.Is(err, zip.ErrFormat), errors.Is(err, zip.ErrChecksum), errors.Is(err, io.ErrUnexpectedEOF):
		return errors.New(protocol.ErrZipDamaged)
	case errors.Is(err, zip.ErrAlgorithm):
		return errors.New(protocol.ErrZipMethod)
	}
	return fsErr(err)
}

// walkNames visits the named entries of a folder, folders recursively. Only files and folders are visited; the rest
// (links, devices, sockets) is counted as skipped.
func walkNames(ctx context.Context, dir string, names []string, visit func(full, rel string, info fs.FileInfo) error) (skipped int, err error) {
	for _, name := range names {
		err = filepath.WalkDir(filepath.Join(dir, name), func(full string, d fs.DirEntry, werr error) error {
			if werr != nil {
				return werr
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			rel, err := filepath.Rel(dir, full)
			if err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			if !d.IsDir() && !info.Mode().IsRegular() {
				skipped++
				return nil
			}
			return visit(full, filepath.ToSlash(rel), info)
		})
		if err != nil {
			return skipped, err
		}
	}
	return skipped, nil
}

// addToZip writes one visited entry; content copies the bytes of a file.
func addToZip(zw *zip.Writer, full, rel string, info fs.FileInfo, content func(io.Writer, io.Reader) error) error {
	h, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	if info.IsDir() {
		h.Name, h.Method = rel+"/", zip.Store
		_, err = zw.CreateHeader(h)
		return err
	}
	h.Name, h.Method = rel, zip.Deflate
	f, err := os.Open(full) //nolint:gosec // a path chosen in the file manager
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	w, err := zw.CreateHeader(h)
	if err != nil {
		return err
	}
	return content(w, f)
}

// filesCompress puts the named entries of a folder into a new zip archive in the same folder. An existing file is
// never replaced.
func filesCompress(ctx context.Context, raw json.RawMessage, sio *StreamIO) error {
	var p struct {
		Dir, Name string
		Names     []string
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return errors.New("invalid request")
	}
	dir, err := cleanPath(p.Dir)
	if err != nil {
		return err
	}
	if len(p.Names) == 0 || len(p.Names) > maxZipNames {
		return errors.New("invalid request")
	}
	for _, n := range p.Names {
		if !validBaseName(n) {
			return errors.New("invalid name")
		}
	}
	name := p.Name
	if !strings.EqualFold(filepath.Ext(name), ".zip") {
		name += ".zip"
	}
	if !validBaseName(name) || !filepath.IsLocal(name) {
		return errors.New("invalid name")
	}
	target := filepath.Join(dir, name)
	if exists(target) {
		return errors.New(protocol.ErrExists)
	}
	prog := &archiveProgress{out: sio.Out, last: time.Now()}
	entries := 0
	if _, err := walkNames(ctx, dir, p.Names, func(_, _ string, info fs.FileInfo) error {
		if entries++; entries > maxArchiveEntries {
			return errors.New(protocol.ErrTooLarge)
		}
		if !info.IsDir() {
			prog.line.Total += info.Size()
		}
		return nil
	}); err != nil {
		return archiveErr(err)
	}
	if err := prog.send(); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".linager-zip-*")
	if err != nil {
		return archiveErr(err)
	}
	defer func() { _ = tmp.Close(); _ = os.Remove(tmp.Name()) }()
	zw := zip.NewWriter(tmp)
	skipped, err := walkNames(ctx, dir, p.Names, func(full, rel string, info fs.FileInfo) error {
		prog.line.Current = rel
		return addToZip(zw, full, rel, info, func(w io.Writer, r io.Reader) error { return prog.copy(ctx, w, r) })
	})
	if err == nil {
		err = zw.Close()
	}
	if err == nil {
		err = tmp.Close()
	}
	if err != nil {
		return archiveErr(err)
	}
	_ = os.Chmod(tmp.Name(), 0o644) //nolint:gosec // like an uploaded file
	if exists(target) {
		return errors.New(protocol.ErrExists)
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		return archiveErr(err)
	}
	prog.line = archiveLine{Done: prog.line.Total, Total: prog.line.Total, OK: true, Name: name, Skipped: skipped}
	return prog.send()
}

// zipEntryName decodes a name. Archives made by the built-in tools of Russian Windows keep names in the code page 866
// without saying so.
func zipEntryName(f *zip.File) string {
	if f.Flags&zipUTF8Flag != 0 || utf8.ValidString(f.Name) {
		return f.Name
	}
	if s, err := charmap.CodePage866.NewDecoder().String(f.Name); err == nil {
		return s
	}
	return strings.ToValidUTF8(f.Name, "_")
}

type zipItem struct {
	f    *zip.File
	rel  string // slash separated, inside the destination
	dir  bool
	size int64
}

// planZip checks the whole archive before anything is written.
func planZip(files []*zip.File) (items []zipItem, total int64, skipped int, err error) {
	if len(files) > maxArchiveEntries {
		return nil, 0, 0, errors.New(protocol.ErrTooLarge)
	}
	for _, f := range files {
		name := strings.ReplaceAll(zipEntryName(f), `\`, "/")
		mode := f.Mode()
		isDir := strings.HasSuffix(name, "/") || mode.IsDir()
		rel := path.Clean(name)
		if rel == "." {
			continue
		}
		if strings.ContainsRune(rel, 0) || !filepath.IsLocal(filepath.FromSlash(rel)) {
			return nil, 0, 0, errors.New(protocol.ErrZipUnsafe)
		}
		if !isDir && !mode.IsRegular() {
			skipped++ // a link or a device: not made
			continue
		}
		it := zipItem{f: f, rel: rel, dir: isDir}
		if !isDir {
			if f.Flags&zipEncryptedFlag != 0 {
				return nil, 0, 0, errors.New(protocol.ErrZipEncrypted)
			}
			if f.Method != zip.Store && f.Method != zip.Deflate {
				return nil, 0, 0, errors.New(protocol.ErrZipMethod)
			}
			// the reader refuses to give more than the declared size, so the sum is a bound of what is written
			if f.UncompressedSize64 > 1<<50 || total > 1<<60 {
				return nil, 0, 0, errors.New(protocol.ErrNoSpace)
			}
			it.size = int64(f.UncompressedSize64) //nolint:gosec // bounded above
			total += it.size
		}
		items = append(items, it)
	}
	return items, total, skipped, nil
}

// freeRel is "name (2).ext", ... for a name that is taken inside a root.
func freeRel(root *os.Root, rel string) string {
	dir, name := path.Split(rel)
	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 2; i < 10000; i++ {
		cand := dir + numbered(stem, i, ext)
		if _, err := root.Lstat(filepath.FromSlash(cand)); errors.Is(err, fs.ErrNotExist) {
			return cand
		}
	}
	return dir + numbered(stem, int(time.Now().Unix()), ext)
}

// zipConflicts reports whether an extraction would meet something that is already there.
func zipConflicts(root *os.Root, items []zipItem) (bool, error) {
	for _, it := range items {
		st, err := root.Lstat(filepath.FromSlash(it.rel))
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case isNotDir(err):
			return true, nil
		case err != nil:
			return false, err
		case !it.dir || (!st.IsDir() && st.Mode()&fs.ModeSymlink == 0):
			return true, nil
		}
	}
	return false, nil
}

// extractFile writes one file next to its place and renames it there, so a cancelled extraction leaves no half file
// and a replaced file is replaced at once.
func extractFile(ctx context.Context, root *os.Root, it zipItem, rel string, prog *archiveProgress) error {
	r, err := it.f.Open()
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	tmp := filepath.FromSlash(path.Join(path.Dir(rel), ".linager-unzip-"+protocol.NewID()))
	w, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = w.Close(); _ = root.Remove(tmp) }()
	if err := prog.copy(ctx, w, r); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	target := filepath.FromSlash(rel)
	// what the archive says, without setuid and friends and without writing by others; a replaced file keeps its mode
	mode := it.f.Mode().Perm()&0o755 | 0o600
	if it.f.CreatorVersion>>8 != 3 && it.f.CreatorVersion>>8 != 19 { // not made on a unix or a Mac: no real mode
		mode = 0o644
	}
	if st, err := root.Lstat(target); err == nil && st.Mode().IsRegular() {
		mode = st.Mode().Perm()
	}
	_ = root.Chmod(tmp, mode)
	if t := it.f.Modified; !t.IsZero() {
		_ = root.Chtimes(tmp, t, t)
	}
	return root.Rename(tmp, target)
}

func extractInto(ctx context.Context, root *os.Root, items []zipItem, mode string, prog *archiveProgress) error {
	for _, it := range items {
		if err := ctx.Err(); err != nil {
			return err
		}
		prog.line.Current = it.rel
		parent := it.rel
		if !it.dir {
			parent = path.Dir(it.rel)
		}
		if parent != "." {
			if err := root.MkdirAll(filepath.FromSlash(parent), 0o755); err != nil {
				// a file stands where the archive has a folder: it is kept, and what would go inside is left out
				if isNotDir(err) || errors.Is(err, fs.ErrExist) {
					prog.line.Skipped++
					prog.line.Done += it.size
					continue
				}
				return err
			}
		}
		if it.dir {
			continue
		}
		rel := it.rel
		st, err := root.Lstat(filepath.FromSlash(rel))
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			return err
		case mode == extractKeep:
			rel = freeRel(root, rel)
		case mode != extractReplace || st.IsDir(): // "fail" meets only a name that the archive has twice
			prog.line.Skipped++
			prog.line.Done += it.size
			continue
		}
		if err := extractFile(ctx, root, it, rel, prog); err != nil {
			return err
		}
	}
	return nil
}

// filesExtract opens a zip archive in its own folder ("here") or into a new folder named after it ("folder").
func filesExtract(ctx context.Context, raw json.RawMessage, sio *StreamIO) error {
	var p struct{ Path, Into, Mode string }
	if err := json.Unmarshal(raw, &p); err != nil {
		return errors.New("invalid request")
	}
	archive, err := cleanPath(p.Path)
	if err != nil {
		return err
	}
	if p.Into != "here" && p.Into != "folder" {
		return errors.New("invalid request")
	}
	switch p.Mode {
	case "":
		p.Mode = extractFail
	case extractFail, extractReplace, extractSkip, extractKeep:
	default:
		return errors.New("invalid mode")
	}
	st, err := os.Stat(archive)
	if err != nil {
		return fsErr(err)
	}
	if !st.Mode().IsRegular() {
		return errors.New(protocol.ErrNotZip)
	}
	zr, err := zip.OpenReader(archive)
	if errors.Is(err, zip.ErrFormat) {
		return errors.New(protocol.ErrNotZip)
	}
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) { // the names are checked here
		return archiveErr(err)
	}
	defer func() { _ = zr.Close() }()
	items, total, skipped, err := planZip(zr.File)
	if err != nil {
		return err
	}
	dir := filepath.Dir(archive)
	if free, ok := freeSpace(dir); ok && uint64(total)+archiveSpareSpace > free { //nolint:gosec // total is not negative
		return errors.New(protocol.ErrNoSpace)
	}
	root, err := os.OpenRoot(dir) // nothing is written outside it, whatever links are inside
	if err != nil {
		return fsErr(err)
	}
	defer func() { _ = root.Close() }()
	prog := &archiveProgress{out: sio.Out, line: archiveLine{Total: total, Skipped: skipped}, last: time.Now()}
	made := ""
	mode := p.Mode
	dst := root
	if p.Into == "folder" {
		base := filepath.Base(archive)
		made = strings.TrimSuffix(base, filepath.Ext(base))
		if !validBaseName(made) || !filepath.IsLocal(made) || made == base {
			made = "archive"
		}
		if exists(filepath.Join(dir, made)) {
			made = uniqueName(dir, made, true)
		}
		if err := root.Mkdir(made, 0o755); err != nil {
			return archiveErr(err)
		}
		if dst, err = root.OpenRoot(made); err != nil {
			return archiveErr(err)
		}
		defer func() { _ = dst.Close() }()
	} else if mode == extractFail {
		found, err := zipConflicts(root, items)
		if err != nil {
			return archiveErr(err)
		}
		if found {
			return errors.New(protocol.ErrExists)
		}
	}
	if err := prog.send(); err != nil {
		return err
	}
	if err := extractInto(ctx, dst, items, mode, prog); err != nil {
		if made != "" { // the folder is new: nothing of it is left behind
			_ = dst.Close()
			_ = root.RemoveAll(made)
		}
		return archiveErr(err)
	}
	prog.line = archiveLine{Done: total, Total: total, OK: true, Name: made, Skipped: prog.line.Skipped}
	return prog.send()
}
