package parser_test

import (
	"strings"
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/parser"
)

func TestIsBlank(t *testing.T) {
	tests := []struct {
		name string
		code string
		want bool
	}{
		{"empty", "", true},
		{"whitespace", " \t\r\n ", true},
		{"line comment", "// nothing\n", true},
		{"line comment stops at carriage return", "// a\r render()", false},
		{"block comment", "/* nothing */", true},
		{"nested block comment", "/* a /* b */ c */", true},
		{"comment then space", "  /* a */ // b\n", true},
		{"string", `"text"`, false},
		{"semicolon", ";", false},
		{"unterminated block comment", "/* open", false},
		{"stray close", "*/", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parser.IsBlank(tt.code); got != tt.want {
				t.Fatalf("IsBlank(%q) = %v, want %v", tt.code, got, tt.want)
			}
		})
	}
}

func TestMask(t *testing.T) {
	src := "a // one\nb /* two */ c 'x'"
	skip := func(i int) int {
		switch {
		case strings.HasPrefix(src[i:], "//"):
			end := strings.IndexByte(src[i:], '\n')
			if end < 0 {
				return len(src)
			}
			return i + end
		case strings.HasPrefix(src[i:], "/*"):
			end := strings.Index(src[i:], "*/")
			if end < 0 {
				return len(src)
			}
			return i + end + len("*/")
		case src[i] == '\'':
			end := strings.IndexByte(src[i+1:], '\'')
			if end < 0 {
				return len(src)
			}
			return i + 1 + end + 1
		}
		return i
	}

	got := parser.Mask(src, skip)

	if len(got) != len(src) {
		t.Fatalf("Mask changed the length: got %d bytes, want %d", len(got), len(src))
	}
	if strings.Count(got, "\n") != strings.Count(src, "\n") {
		t.Fatalf("Mask changed the line breaks: got %q", got)
	}
	want := "a" + strings.Repeat(" ", 7) + "\n" + "b" + strings.Repeat(" ", 11) + `c " "`
	if got != want {
		t.Fatalf("Mask(%q) = %q, want %q", src, got, want)
	}
}

func TestMaskKeepsBothQuotesOfAMultilineLiteralOnItsFirstLine(t *testing.T) {
	src := "val s = \"\"\"\n    text\n\"\"\" }\nval after = 1"
	skip := func(i int) int {
		if strings.HasPrefix(src[i:], `"""`) {
			end := strings.Index(src[i+3:], `"""`)
			if end < 0 {
				return len(src)
			}
			return i + 3 + end + 3
		}
		return i
	}

	got := parser.Mask(src, skip)

	if len(got) != len(src) {
		t.Fatalf("Mask changed the length: got %d bytes, want %d", len(got), len(src))
	}
	want := "val s = \" \"\n        \n    }\nval after = 1"
	if got != want {
		t.Fatalf("Mask(%q) = %q, want %q", src, got, want)
	}
}

func TestMaskKeepsNewlinesInsideSpans(t *testing.T) {
	src := "x\n/* a\nb */\ny"
	skip := func(i int) int {
		if strings.HasPrefix(src[i:], "/*") {
			end := strings.Index(src[i:], "*/")
			if end < 0 {
				return len(src)
			}
			return i + end + len("*/")
		}
		return i
	}

	got := parser.Mask(src, skip)

	if len(got) != len(src) {
		t.Fatalf("Mask changed the length: got %d bytes, want %d", len(got), len(src))
	}
	if got != "x\n    \n    \ny" {
		t.Fatalf("Mask(%q) = %q", src, got)
	}
}
