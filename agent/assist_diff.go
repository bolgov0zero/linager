package agent

import "bytes"

// diffPad is how many pixels around what changed are looked at again: a block of the encoder that has a changed neighbour is re-encoded too,
// so that no seam shows between the new picture and the old one (the same margin the video encoders of remote desktops keep).
const diffPad = 8

// diffBlocks compares two pictures (BGRA, rows without gaps) and marks, in active (one byte for each block of block pixels, row after row,
// cols by rows), the blocks that hold a changed pixel or are within diffPad pixels of one. changedRows[y] says that row y differs. It
// returns how many blocks are marked. The comparison is by whole rows first, which is as fast as memory is for a screen that did not
// change; only a row that differs is looked at in pieces of diffPad pixels.
func diffBlocks(prev, cur []byte, w, h, block int, active []byte, changedRows []bool) int {
	cols, rows := (w+block-1)/block, (h+block-1)/block
	clear(active[:cols*rows])
	stride := w * 4
	for y := 0; y < h; y++ {
		a, b := prev[y*stride:(y+1)*stride], cur[y*stride:(y+1)*stride]
		if bytes.Equal(a, b) {
			changedRows[y] = false
			continue
		}
		changedRows[y] = true
		by0, by1 := max(0, y-diffPad)/block, min(rows-1, (y+diffPad)/block)
		for x := 0; x < w; x += diffPad {
			end := min(x+diffPad, w)
			if bytes.Equal(a[x*4:end*4], b[x*4:end*4]) {
				continue
			}
			bx0, bx1 := max(0, x-diffPad)/block, min(cols-1, (end+diffPad-1)/block)
			for by := by0; by <= by1; by++ {
				row := active[by*cols : by*cols+cols]
				for bx := bx0; bx <= bx1; bx++ {
					row[bx] = 1
				}
			}
		}
	}
	n := 0
	for _, v := range active[:cols*rows] {
		n += int(v)
	}
	return n
}
