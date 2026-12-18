// Copyright 2026 The TCell Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use file except in compliance with the License.
// You may obtain a copy of the license at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package tcell

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2/terminfo"
)

// drawTestScreen is the smallest tScreen that can run drawCell: a cell buffer, the cursor address
// format, and the style state draw() would have set up. Writes stay in t.buf (buffering is on), so
// the test reads exactly the bytes the frame would have sent.
func drawTestScreen(w, h int) *tScreen {
	t := &tScreen{w: w, h: h}
	t.ti = &terminfo.Terminfo{
		Columns:   w,
		Lines:     h,
		SetCursor: "\x1b[%i%p1%d;%p2%dH",
	}
	t.cells.Resize(w, h)
	if enc := GetEncoding("UTF-8"); enc != nil {
		t.encoder = enc.NewEncoder()
	}
	t.style = StyleDefault
	t.curstyle = styleInvalid
	t.buffering = true
	return t
}

func drawTestRow(t *tScreen, y int) string {
	t.buf.Reset()
	t.cx, t.cy = -1, -1
	for x := 0; x < t.w; {
		width := t.drawCell(x, y)
		if width < 1 {
			width = 1
		}
		x += width
	}
	return t.buf.String()
}

// TestConsecutiveWideCellsNeedOneCursorMove pins the U-TUI-50 defect: after a wide rune the cursor
// is exactly two columns further on, so the next adjacent wide rune needs no cursor address. Before
// the fork every wide cell was followed by an absolute move (and a four-byte clobber when the next
// cell was blank), which is what made a full-width row cost about fourteen bytes a character.
func TestConsecutiveWideCellsNeedOneCursorMove(t *testing.T) {
	s := drawTestScreen(20, 2)
	for x := 0; x < s.w; x += 2 {
		s.cells.Put(x, 0, "あ", StyleDefault)
	}
	out := drawTestRow(s, 0)

	if got := strings.Count(out, "\x1b["); got != 1 {
		t.Fatalf("a row of ten wide cells used %d cursor addresses, want one (the row's first cell): %q", got, out)
	}
	if got := strings.Count(out, "  \b\b"); got != 0 {
		t.Fatalf("a blank next cell still got %d clobbers, want none: %q", got, out)
	}
	if got := strings.Count(out, "あ"); got != 10 {
		t.Fatalf("the row carries %d of its ten wide runes: %q", got, out)
	}
}

// TestWideRuneOverASingleCellStillClobbers pins the compatibility fallback from upstream #976: when
// the cell to the right holds a single character, the four-byte clobber is still written, because
// that is the case the workaround exists for. A blank cell cannot leave an image of itself.
func TestWideRuneOverASingleCellStillClobbers(t *testing.T) {
	s := drawTestScreen(8, 2)
	if _, width := s.cells.Put(0, 0, "あ", StyleDefault); width != 2 {
		t.Fatalf("the fixture's rune is %d cells wide, want 2", width)
	}
	s.cells.Put(1, 0, "x", StyleDefault)
	out := drawTestRow(s, 0)
	if !strings.Contains(out, "  \b\bあ") {
		t.Fatalf("a wide rune over a single-character cell did not clobber it first: %q", out)
	}
}

// TestAWideRuneAtTheRightEdgeLeavesTheCursorUnknown keeps the upstream last-column rule: at the last
// two columns the terminal is in its pending-wrap state, so the cursor must not be assumed to be at
// x+width. Every other wide cell keeps an exact cursor position.
func TestAWideRuneAtTheRightEdgeLeavesTheCursorUnknown(t *testing.T) {
	s := drawTestScreen(8, 2)
	s.cells.Put(s.w-2, 0, "あ", StyleDefault)
	out := drawTestRow(s, 0)
	if strings.Contains(out, "  \b\b") {
		t.Fatalf("the right edge got a clobber, which upstream removed because backspace does not move in the pending-wrap state: %q", out)
	}
	if s.cx != -1 {
		t.Fatalf("cursor after the right-edge wide rune = %d, want -1 (unknown)", s.cx)
	}

	other := drawTestScreen(8, 2)
	other.cells.Put(0, 0, "あ", StyleDefault)
	drawTestRow(other, 0)
	if other.cx != 2 {
		t.Fatalf("cursor after an interior wide rune = %d, want 2", other.cx)
	}
}

// TestMixedGraphemesReachTheWriter collects the shapes the work order asks to keep: ASCII, CJK,
// half/full-width mixed, a combining sequence, an emoji, and a run that ends at the right edge.
func TestMixedGraphemesReachTheWriter(t *testing.T) {
	s := drawTestScreen(20, 2)
	var want []string
	x := 0
	for _, grapheme := range []string{"a", "あ", "b", "い", "e\u0301", "🙂", "c", "う"} {
		rest, width := s.cells.Put(x, 0, grapheme, StyleDefault)
		if rest != "" {
			t.Fatalf("Put(%q) left %q for the next cell", grapheme, rest)
		}
		want = append(want, grapheme)
		x += width
	}
	out := drawTestRow(s, 0)
	for _, grapheme := range want {
		if !strings.Contains(out, grapheme) {
			t.Errorf("%q did not reach the writer: %q", grapheme, out)
		}
	}
	if got := strings.Count(out, "\x1b["); got > len(want) {
		t.Errorf("the mixed row used %d cursor addresses for %d graphemes: %q", got, len(want), out)
	}
}

// writeCountingTty records each Write call, which is the boundary the frame count is about.
type writeCountingTty struct {
	writes [][]byte
}

func (w *writeCountingTty) Read([]byte) (int, error) { return 0, nil }
func (w *writeCountingTty) Write(b []byte) (int, error) {
	w.writes = append(w.writes, append([]byte(nil), b...))
	return len(b), nil
}
func (w *writeCountingTty) Close() error        { return nil }
func (w *writeCountingTty) Start() error        { return nil }
func (w *writeCountingTty) Stop() error         { return nil }
func (w *writeCountingTty) Drain() error        { return nil }
func (w *writeCountingTty) NotifyResize(func()) {}
func (w *writeCountingTty) WindowSize() (WindowSize, error) {
	return WindowSize{Width: 20, Height: 2}, nil
}

// TestAFrameIsOneWrite is the U-TUI-50 write boundary: the synchronized-update start, the body and
// the end marker leave in one Write. Upstream's defer ended the block after the body had been
// written, so every frame was two writes and a frame at the PTY buffer's size could be split.
func TestAFrameIsOneWrite(t *testing.T) {
	s := drawTestScreen(8, 2)
	s.startSyncOut = "\x1b[?2026h"
	s.endSyncOut = "\x1b[?2026l"
	tty := &writeCountingTty{}
	s.tty = tty
	s.cells.Put(0, 0, "あ", StyleDefault)

	s.draw()

	if len(tty.writes) != 1 {
		t.Fatalf("a frame made %d writes, want one (the sync start, body and end in one buffer)", len(tty.writes))
	}
	out := string(tty.writes[0])
	if !strings.HasPrefix(out, "\x1b[?2026h") || !strings.HasSuffix(out, "\x1b[?2026l") {
		t.Fatalf("the one write does not carry the whole synchronized-update block: %q", out)
	}
}
