package assist

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestSafeRel(t *testing.T) {
	for _, p := range []string{"a.txt", "dir/sub/b.md", "имя файла.txt", "a b/c"} {
		if !SafeRel(p) {
			t.Errorf("%q is a path of a batch", p)
		}
	}
	for _, p := range []string{"", "../x", "a/../b", "/abs", "C:/x", `a\b`, "a//b", "a/./b", "end.", "end ", "q?.txt", "a*", "x\x00", strings.Repeat("a/", 600)} {
		if SafeRel(p) {
			t.Errorf("%q must be refused", p)
		}
	}
}

func TestParseFilesBeginChecksTheLimits(t *testing.T) {
	ok := FilesBegin{ID: "b-1", Items: []FileItem{{Path: "d", Dir: true}, {Path: "d/a.txt", Size: 5}}}
	b, _ := json.Marshal(ok)
	if got, err := ParseFilesBegin(b); err != nil || len(got.Items) != 2 {
		t.Fatalf("%+v %v", got, err)
	}
	bad := map[string]FilesBegin{
		"id":      {ID: "bad id!", Items: ok.Items},
		"empty":   {ID: "x"},
		"path":    {ID: "x", Items: []FileItem{{Path: "../x", Size: 1}}},
		"size":    {ID: "x", Items: []FileItem{{Path: "a", Size: -1}}},
		"dirsize": {ID: "x", Items: []FileItem{{Path: "a", Dir: true, Size: 3}}},
		"twice":   {ID: "x", Items: []FileItem{{Path: "A", Size: 1}, {Path: "a", Size: 1}}},
		"bytes":   {ID: "x", Items: []FileItem{{Path: "a", Size: MaxFilesBytes}, {Path: "b", Size: 1}}},
	}
	many := FilesBegin{ID: "x"}
	for i := 0; i <= MaxFilesItems; i++ {
		many.Items = append(many.Items, FileItem{Path: strings.Repeat("a", 1+i%5) + string(rune('a'+i%26)) + strings.Repeat("z", i/26)})
	}
	bad["many"] = many
	for name, f := range bad {
		b, _ := json.Marshal(f)
		if _, err := ParseFilesBegin(b); err == nil {
			t.Errorf("%s: must be refused", name)
		}
	}
	if _, err := ParseFilesBegin([]byte("{")); err == nil {
		t.Error("not JSON")
	}
}

func TestChunksAndRefs(t *testing.T) {
	c := AppendChunk(nil, 7, []byte("data"))
	i, d, err := ParseChunk(c)
	if err != nil || i != 7 || !bytes.Equal(d, []byte("data")) {
		t.Fatalf("%d %q %v", i, d, err)
	}
	if _, _, err := ParseChunk([]byte{1, 2}); err == nil {
		t.Error("a piece without an index")
	}
	if _, _, err := ParseChunk(make([]byte, 4+MaxFileChunk+1)); err == nil {
		t.Error("a piece over the limit")
	}
	if r, err := ParseFilesRef([]byte(`{"id":"abc-1"}`)); err != nil || r.ID != "abc-1" {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err := ParseFilesRef([]byte(`{"id":"a b"}`)); err == nil {
		t.Error("a bad id")
	}
	if err := CheckOffer(FilesOffer{ID: "o1", Items: []FileItem{{Path: "a", Size: 1}}}); err != nil {
		t.Error(err)
	}
	if err := CheckOffer(FilesOffer{ID: "o1", Items: []FileItem{{Path: "../a"}}}); err == nil {
		t.Error("an offer with a path out of the batch")
	}
	// the types are the ones of the table
	if TypeFilesOffer != 9 || TypeFileData != 10 || TypeFilesDone != 11 || TypeFilesBegin != 24 || TypeFilesAbort != 28 {
		t.Fatal("the numbers of the frame types are part of the protocol")
	}
}
