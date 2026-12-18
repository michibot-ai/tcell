package tcell

import (
	"testing"
	"time"
)

// firstKey drains the event channel and returns the first EventKey received,
// or nil if none arrives within 100ms.
func firstKey(evch chan Event) *EventKey {
	var got *EventKey
	for {
		select {
		case ev := <-evch:
			if got == nil {
				if kev, ok := ev.(*EventKey); ok {
					got = kev
				}
			}
			continue
		case <-time.After(100 * time.Millisecond):
		}
		break
	}
	return got
}

// TestEscDuringCsiResetsParser verifies that an ESC byte received while
// the parser is in CSI state correctly transitions to escape state per
// ECMA-48 §5.3.1, rather than being swallowed as a "bad parse".
func TestEscDuringCsiResetsParser(t *testing.T) {
	evch := make(chan Event, 10)
	ip := NewInputProcessor(evch)

	// Feed a partial CSI (ESC [) followed immediately by a new escape
	// sequence for Down arrow (ESC [ B). Without the fix, the second
	// ESC would be swallowed and 'B' would be emitted as a literal key.
	ip.ScanUTF8([]byte("\x1b[\x1b[B"))

	got := firstKey(evch)
	if got == nil {
		t.Fatal("expected a key event, got none")
	}
	if got.Key() != KeyDown {
		t.Errorf("expected KeyDown, got key=%v rune=%v mod=%v", got.Key(), got.Rune(), got.Modifiers())
	}
}

// TestEncodedTellsASpelledKeyFromABareByte pins the distinction notepad-go's raw-paste guard is
// built on: a terminal that has been asked to disambiguate keys spells a pressed Ctrl+S as an escape
// sequence (xterm's modifyOtherKeys `CSI 27;5;115~` or kitty's `CSI 115;5u`), while the 0x13 byte of
// a paste arrives as itself. Both decode to the same KeyCtrlS; only the encoding differs.
func TestEncodedTellsASpelledKeyFromABareByte(t *testing.T) {
	for _, tc := range []struct {
		name    string
		seq     string
		key     Key
		encoded bool
	}{
		{"a pasted control byte", "\x13", KeyCtrlS, false},
		{"xterm modifyOtherKeys", "\x1b[27;5;115~", KeyCtrlS, true},
		{"kitty CSI-u", "\x1b[115;5u", KeyCtrlS, true},
		{"a pasted DEL", "\x7f", KeyBackspace, false},
		{"modifyOtherKeys Ctrl+Backspace", "\x1b[27;5;8~", KeyBackspace, true},
		{"kitty Ctrl+Backspace", "\x1b[127;5u", KeyBackspace, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			evch := make(chan Event, 8)
			p := NewInputProcessor(evch)
			p.ScanUTF8([]byte(tc.seq))
			close(evch)
			var got *EventKey
			for ev := range evch {
				if k, ok := ev.(*EventKey); ok {
					got = k
				}
			}
			if got == nil {
				t.Fatalf("%q produced no key", tc.seq)
			}
			if got.Key() != tc.key {
				t.Fatalf("%q decoded to key %v (%d), want %v", tc.seq, got.Key(), int(got.Key()), tc.key)
			}
			if got.Encoded() != tc.encoded {
				t.Fatalf("%q has Encoded()=%v, want %v", tc.seq, got.Encoded(), tc.encoded)
			}
		})
	}
}

// TestEscDuringSs3ResetsParser verifies that an ESC byte received while
// the parser is in SS3 state correctly transitions to escape state per
// ECMA-48 §5.3.1.
func TestEscDuringSs3ResetsParser(t *testing.T) {
	evch := make(chan Event, 10)
	ip := NewInputProcessor(evch)

	// Feed ESC O (enters SS3) then ESC [ B (Down arrow). Without the
	// fix, the ESC is lost inside SS3 handling.
	ip.ScanUTF8([]byte("\x1bO\x1b[B"))

	got := firstKey(evch)
	if got == nil {
		t.Fatal("expected a key event, got none")
	}
	if got.Key() != KeyDown {
		t.Errorf("expected KeyDown, got key=%v rune=%v mod=%v", got.Key(), got.Rune(), got.Modifiers())
	}
}
