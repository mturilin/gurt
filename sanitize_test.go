// What: Tests for non-terminal output sanitization.
// Why: Piped replies (such as commit messages) must not carry escape
//      sequences, control characters, or invisible Unicode into downstream
//      tools and terminals.

package main

import "testing"

func TestSanitizeOutput(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "plain text with tabs newlines and utf8 preserved",
			in:   "feat: café\n\t日本語 🚀\n",
			want: "feat: café\n\t日本語 🚀\n",
		},
		{
			name: "crlf normalized and bare cr stripped",
			in:   "line1\r\nfake\roverwrite\r\n",
			want: "line1\nfakeoverwrite\n",
		},
		{
			name: "ansi sgr and csi stripped",
			in:   "\x1b[31mred\x1b[0m and \x1b[2J\x1b[?25lclear",
			want: "red and clear",
		},
		{
			name: "osc title hyperlinks and clipboard stripped",
			in:   "\x1b]0;pwned\x07hello \x1b]8;;https://evil.example\x1b\\link\x1b]8;;\x1b\\ \x1b]52;c;YmFk\x07done",
			want: "hello link done",
		},
		{
			name: "dcs apc and 2-byte esc stripped",
			in:   "\x1bcreset\x1bP+q544e\x1b\\ok\x1b_apc\x1b\\!",
			want: "resetok!",
		},
		{
			name: "8-bit c1 csi and osc stripped",
			in:   "\u009b31mred\u009b0m \u009d0;title\u009cplain",
			want: "red plain",
		},
		{
			name: "c0 control chars and del stripped",
			in:   "a\x00b\x07c\x08d\x7fe",
			want: "abcde",
		},
		{
			name: "bidi overrides zero-width and unicode tags stripped",
			in:   "\ufeffhe\u200bll\u200co\u200d \u202eworld\u202c\u2066!\u2069\U000e0001\U000e0041",
			want: "hello world!",
		},
		{
			name: "lone trailing esc stripped",
			in:   "ok\x1b",
			want: "ok",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := sanitizeOutput(c.in); got != c.want {
				t.Errorf("sanitizeOutput(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
