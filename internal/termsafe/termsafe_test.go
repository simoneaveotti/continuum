package termsafe

import "testing"

func TestClean(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"plain text", "Export CSV", "Export CSV"},
		{"keeps newlines and tabs", "a\n\tb\n", "a\n\tb\n"},
		{"unicode and emoji kept", "caffè ✅ 👩‍💻", "caffè ✅ 👩‍💻"},
		{"SGR colour", "\x1b[31mred\x1b[0m", "red"},
		{"CSI cursor move", "a\x1b[2Jb\x1b[10;20Hc", "abc"},
		{"CSI private mode", "a\x1b[?25lb", "ab"},
		{"OSC title with BEL", "x\x1b]0;PWNED\x07y", "xy"},
		{"OSC hyperlink with ST", "\x1b]8;;http://evil\x1b\\click\x1b]8;;\x1b\\", "click"},
		{"DCS sequence", "a\x1bPq#0;2;0;0;0\x1b\\b", "ab"},
		{"two-byte escape", "a\x1bcb", "ab"},
		{"lone ESC at end", "abc\x1b", "abc"},
		{"unterminated OSC drops rest", "ok\x1b]0;never ends", "ok"},
		{"carriage return", "visible\rhidden", "visiblehidden"},
		{"other C0 controls", "a\x00b\x07c\x08d\x7fe", "abcde"},
		{"C1 controls", "a\u009b31mb\u0085c", "a31mbc"},
		{"bidi override", "admin‮exe.txt", "adminexe.txt"},
		{"bidi isolates", "a⁦b⁩c", "abc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Clean(tt.in); got != tt.want {
				t.Errorf("Clean(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCleanIsIdempotent(t *testing.T) {
	in := "\x1b]0;t\x07a\x1b[31mb‮c\r\n"
	once := Clean(in)
	if twice := Clean(once); twice != once {
		t.Fatalf("Clean not idempotent: %q then %q", once, twice)
	}
}

func TestCleanLeavesSafeStringsUntouched(t *testing.T) {
	in := "PRJ:demo FOCUS:t1\nOBJ:Export CSV | done"
	if got := Clean(in); got != in {
		t.Fatalf("Clean changed a safe string: %q", got)
	}
}
