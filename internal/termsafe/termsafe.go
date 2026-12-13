// Package termsafe makes text read from Continuum storage safe to print on a
// terminal. Snapshots, handoffs, artifacts and activity events can come from
// other agents or machines through a shared remote, so their content must not
// be able to drive the terminal (move the cursor, retitle the window, forge
// hyperlinks, hide text) or reorder what the reader sees.
package termsafe

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	esc = 0x1b
	bel = 0x07
)

// Clean removes terminal escape sequences (CSI, OSC, DCS, APC, PM, SOS and
// two-byte escapes) in full, every other control character except newline
// and tab, invalid UTF-8 bytes, and Unicode bidirectional embedding, override
// and isolate characters. Printable text, including non-Latin scripts and
// emoji, is kept unchanged.
func Clean(s string) string {
	if isSafe(s) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == esc:
			i = skipEscape(s, i)
			continue
		case r == utf8.RuneError && size == 1:
			// invalid byte: drop it (a lone 0x9b can act as an 8-bit CSI)
		case r == '\n' || r == '\t':
			b.WriteRune(r)
		case unicode.IsControl(r) || isBidiControl(r):
			// drop
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}

// isSafe reports whether s needs no cleaning, so the common case allocates nothing.
func isSafe(s string) bool {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			return false
		}
		if r != '\n' && r != '\t' && (unicode.IsControl(r) || isBidiControl(r)) {
			return false
		}
		i += size
	}
	return true
}

func isBidiControl(r rune) bool {
	return (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069)
}

// skipEscape returns the index just past the escape sequence starting at i.
// Unterminated sequences consume the rest of the string.
func skipEscape(s string, i int) int {
	i++ // ESC
	if i >= len(s) {
		return i
	}
	switch s[i] {
	case '[': // CSI: parameters and intermediates, then one final byte
		for i++; i < len(s); i++ {
			if c := s[i]; c >= 0x40 && c <= 0x7e {
				return i + 1
			}
		}
		return len(s)
	case ']', 'P', '_', '^', 'X': // string sequences ended by ST (ESC \), or BEL for OSC
		osc := s[i] == ']'
		for i++; i < len(s); i++ {
			if osc && s[i] == bel {
				return i + 1
			}
			if s[i] == esc && i+1 < len(s) && s[i+1] == '\\' {
				return i + 2
			}
		}
		return len(s)
	default: // two-byte escape such as ESC c or ESC 7
		_, size := utf8.DecodeRuneInString(s[i:])
		return i + size
	}
}
