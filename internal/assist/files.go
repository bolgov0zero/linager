package assist

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"strings"
)

// Files through the clipboard of the Assistant (Windows computers). The operator pastes files: FilesBegin names them, FileChunk carries
// them, FilesEnd says they are all there, and the helper puts them on the clipboard of the computer (and answers FilesDone). The
// operator copies files on the computer: after the keys of a copy the helper offers what the clipboard holds (FilesOffer), the
// application asks for it (FilesGet) and gets FileData pieces and FilesDone. Nothing is moved without the module "files" (the panel drops
// these frames for who has not got it) and nothing is bigger than the limits here.

// Limits of a batch.
const (
	MaxFilesBytes = 512 << 20
	MaxFilesItems = 2000
	// MaxFileChunk is the largest piece of a file in one frame (a message of a WebSocket stays small, the pictures are not held back long).
	MaxFileChunk = 64 << 10
)

// FileItem is one file or folder of a batch; Path is relative to the folder the batch is kept in, with slashes.
type FileItem struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
	Dir  bool   `json:"dir,omitempty"`
}

// FilesBegin announces a batch that comes from the operator.
type FilesBegin struct {
	ID    string     `json:"id"`
	Items []FileItem `json:"items"`
}

// FilesOffer is what the computer holds on its clipboard: the files and folders, folders opened into their contents.
type FilesOffer struct {
	ID        string     `json:"id"`
	Items     []FileItem `json:"items"`
	Total     int64      `json:"total"`
	Truncated bool       `json:"truncated,omitempty"` // there was more than the limit of items
}

// FilesRef names a batch.
type FilesRef struct {
	ID string `json:"id"`
}

// FilesDone ends a batch: on the clipboard (up), or all the pieces were sent (down), or why not.
type FilesDone struct {
	ID     string `json:"id"`
	Up     bool   `json:"up,omitempty"` // the batch of the operator (the answer to FilesEnd)
	OK     bool   `json:"ok"`
	Reason string `json:"reason,omitempty"`
	Names  int    `json:"names,omitempty"` // how many names the clipboard got
}

// SafeRel says whether a path of a batch stays inside it: slashes, no empty part, no "..", no drive, no trailing space or dot.
func SafeRel(p string) bool {
	if p == "" || len(p) > 1024 {
		return false
	}
	for _, x := range strings.Split(p, "/") {
		if x == "" || x == "." || x == ".." || strings.ContainsAny(x, ":\\\x00<>\"|?*") || strings.HasSuffix(x, " ") || strings.HasSuffix(x, ".") {
			return false
		}
	}
	return true
}

func validID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, c := range id {
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
		if !letter && c != '-' && c != '_' {
			return false
		}
	}
	return true
}

// checkItems checks a list of items against the limits and returns the bytes of the files in it.
func checkItems(items []FileItem) (int64, error) {
	if len(items) == 0 {
		return 0, errors.New("no files")
	}
	if len(items) > MaxFilesItems {
		return 0, errors.New("too many files")
	}
	var total int64
	seen := map[string]bool{}
	for _, it := range items {
		if !SafeRel(it.Path) {
			return 0, errors.New("bad path")
		}
		if it.Size < 0 || (it.Dir && it.Size != 0) {
			return 0, errors.New("bad size")
		}
		if seen[strings.ToLower(it.Path)] {
			return 0, errors.New("the same path twice")
		}
		seen[strings.ToLower(it.Path)] = true
		total += it.Size
		if total > MaxFilesBytes {
			return 0, errors.New("too many bytes")
		}
	}
	return total, nil
}

// ParseFilesBegin reads and checks the announcement of a batch.
func ParseFilesBegin(b []byte) (FilesBegin, error) {
	var f FilesBegin
	if len(b) > 1<<20 {
		return f, errors.New("the list is too long")
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return f, err
	}
	if !validID(f.ID) {
		return f, errors.New("bad id")
	}
	if _, err := checkItems(f.Items); err != nil {
		return f, err
	}
	return f, nil
}

// ParseFilesRef reads the name of a batch.
func ParseFilesRef(b []byte) (FilesRef, error) {
	var f FilesRef
	if len(b) > 256 {
		return f, errors.New("too long")
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return f, err
	}
	if !validID(f.ID) {
		return f, errors.New("bad id")
	}
	return f, nil
}

// CheckOffer checks an offer that comes from a helper: a broken one is not passed on. It may be bigger than the limits (the operator is
// told how much there is and decides); only its names must stay inside the batch.
func CheckOffer(o FilesOffer) error {
	if !validID(o.ID) {
		return errors.New("bad id")
	}
	if len(o.Items) > MaxFilesItems {
		return errors.New("too many files")
	}
	for _, it := range o.Items {
		if !SafeRel(it.Path) || it.Size < 0 {
			return errors.New("bad path")
		}
	}
	return nil
}

// AppendChunk makes the payload of FileChunk and FileData: the index of the file and a piece of it.
func AppendChunk(dst []byte, index uint32, data []byte) []byte {
	var h [4]byte
	binary.BigEndian.PutUint32(h[:], index)
	dst = append(dst, h[:]...)
	return append(dst, data...)
}

// ParseChunk splits the payload of FileChunk and FileData.
func ParseChunk(b []byte) (index uint32, data []byte, err error) {
	if len(b) < 4 || len(b) > 4+MaxFileChunk {
		return 0, nil, errors.New("bad piece")
	}
	return binary.BigEndian.Uint32(b[:4]), b[4:], nil
}
