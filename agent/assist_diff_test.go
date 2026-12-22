package agent

import "testing"

func TestDiffBlocks(t *testing.T) {
	const w, h, blk = 100, 70, 16 // not multiples of the block
	cols, rows := (w+blk-1)/blk, (h+blk-1)/blk
	prev := make([]byte, w*h*4)
	cur := append([]byte(nil), prev...)
	active := make([]byte, cols*rows)
	changed := make([]bool, h)
	if n := diffBlocks(prev, cur, w, h, blk, active, changed); n != 0 {
		t.Fatalf("nothing changed: %d blocks", n)
	}
	mark := func(x, y int) { cur[(y*w+x)*4] = 1 }
	at := func(bx, by int) bool { return active[by*cols+bx] != 0 }

	// a pixel in the middle of a block (8 or more pixels from every edge, but the margin is 8: the pixel is 8 from the right and the bottom edge)
	mark(40, 40) // block 2,2 holds pixels 32..47; 40 is in the middle
	n := diffBlocks(prev, cur, w, h, blk, active, changed)
	if !at(2, 2) {
		t.Fatal("the block of the changed pixel is marked")
	}
	if !changed[40] || changed[39] || changed[41] {
		t.Fatal("only the row of the pixel is changed")
	}
	// the margin reaches 8 pixels: 40-8=32 and 40+8=48, so the blocks left of and above 32 stay out, the one after 47 comes in
	if at(1, 2) || at(2, 1) {
		t.Fatalf("blocks before the margin must stay out (n=%d)", n)
	}
	if !at(3, 2) || !at(2, 3) {
		t.Fatalf("the margin of 8 pixels reaches the next block (n=%d)", n)
	}

	// a pixel next to the edge of a block marks the neighbour too
	clear(cur)
	mark(33, 33)
	diffBlocks(prev, cur, w, h, blk, active, changed)
	if !at(2, 2) || !at(1, 1) || !at(1, 2) || !at(2, 1) {
		t.Fatal("a pixel near a corner marks the four blocks around it")
	}

	// the last, partial column and row
	clear(cur)
	mark(w-1, h-1)
	n = diffBlocks(prev, cur, w, h, blk, active, changed)
	if !at(cols-1, rows-1) || n == 0 || !changed[h-1] {
		t.Fatal("the corner of the picture is marked")
	}
	// the same picture again leaves nothing
	copy(prev, cur)
	if n := diffBlocks(prev, cur, w, h, blk, active, changed); n != 0 || changed[h-1] {
		t.Fatalf("equal pictures: %d", n)
	}
}

// Every changed pixel is inside a marked block, wherever it is.
func TestDiffBlocksCoversEveryChange(t *testing.T) {
	const w, h, blk = 61, 47, 16
	cols, rows := (w+blk-1)/blk, (h+blk-1)/blk
	prev := make([]byte, w*h*4)
	active := make([]byte, cols*rows)
	changed := make([]bool, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			cur := append([]byte(nil), prev...)
			cur[(y*w+x)*4+2] = 9
			if n := diffBlocks(prev, cur, w, h, blk, active, changed); n == 0 || active[(y/blk)*cols+x/blk] == 0 {
				t.Fatalf("pixel %d,%d is not in a marked block", x, y)
			}
		}
	}
}
