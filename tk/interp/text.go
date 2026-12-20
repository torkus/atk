// quoting is adapted from `https://github.com/nsf/gothic/`:
// - https://github.com/nsf/gothic/blob/97dfcc195b9de36c911a69a6ec2b5b2659c05652/fmt.go

// Copyright (C) 2013 https://github.com/nsf
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package interp

import (
	"strings"
	"unicode/utf8"
)

// returns `s` as text Tcl can hold: valid UTF-8 with no NUL bytes.
// Each invalid byte sequence and each NUL becomes U+FFFD.
// Every string atk gives to Tcl passes through here, so text from any source displays and never panics.
func TclText(s string) string {
	if utf8.ValidString(s) && strings.IndexByte(s, 0) < 0 {
		return s
	}
	return strings.ReplaceAll(strings.ToValidUTF8(s, "�"), "\x00", "�")
}

func quote_rune(buf *strings.Builder, r rune) {
	const lowerhex = "0123456789abcdef"
	switch r {
	case '{', '}', '[', ']', '"', '$', '\\', ';':
		buf.WriteByte('\\')
		buf.WriteRune(r)
	case '\n':
		buf.WriteString(`\n`)
	case '\r':
		buf.WriteString(`\r`)
	case '\t':
		buf.WriteString(`\t`)
	default:
		if r < ' ' || r == 0x7f {
			// `\u` takes at most four hex digits in every Tcl version; `\x` does not.
			buf.WriteString(`\u00`)
			buf.WriteByte(lowerhex[r>>4])
			buf.WriteByte(lowerhex[r&0xF])
			return
		}
		buf.WriteRune(r)
	}
}

// returns `s` as one double-quoted Tcl word that evaluates to `TclText(s)`.
// The result is safe to place in a script: it cannot end the word, start a command or substitute a variable.
func Quote(s string) string {
	var buf strings.Builder
	buf.Grow(len(s) + 2)
	buf.WriteByte('"')
	for _, r := range TclText(s) {
		quote_rune(&buf, r)
	}
	buf.WriteByte('"')
	return buf.String()
}
