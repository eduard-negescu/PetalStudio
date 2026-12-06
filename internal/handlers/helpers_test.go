package handlers

import (
	"strings"
	"testing"
)

func TestSafeNext(t *testing.T) {
	cases := map[string]string{
		"":                    "/",
		"/":                   "/",
		"/cos":                "/cos",
		"/a?b=1":              "/a?b=1",
		"//evil.example":      "/",
		"http://evil":         "/",
		"javascript:alert(1)": "/",
	}
	for in, want := range cases {
		if got := safeNext(in); got != want {
			t.Errorf("safeNext(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Grădina de vară": "gradina-de-vara",
		"  Reverie  ":     "reverie",
		"Țară & Șosea":    "tara-sosea",
		"":                "",
		"!!!":             "",
		"a--b":            "a-b",
	}
	for in, want := range cases {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParsePriceBani(t *testing.T) {
	cases := []struct {
		in   string
		want int64
		ok   bool
	}{
		{"189", 18900, true},
		{"189,5", 18950, true},
		{"189.50", 18950, true},
		{"1.234,56", 123456, true},
		{"1 234,56", 123456, true},
		{"0", 0, true},
		{"", 0, false},
		{"abc", 0, false},
		{"-5", 0, false},
	}
	for _, c := range cases {
		got, err := parsePriceBani(c.in)
		if c.ok && err != nil {
			t.Errorf("parsePriceBani(%q) unexpected error: %v", c.in, err)
			continue
		}
		if !c.ok && err == nil {
			t.Errorf("parsePriceBani(%q) expected error", c.in)
			continue
		}
		if c.ok && got != c.want {
			t.Errorf("parsePriceBani(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestParseNumbers(t *testing.T) {
	if got := parseUint("42"); got != 42 {
		t.Errorf("parseUint = %d, want 42", got)
	}
	if got := parseUint("bad"); got != 0 {
		t.Errorf("parseUint(bad) = %d, want 0", got)
	}
	if got := parseInt("7"); got != 7 {
		t.Errorf("parseInt = %d, want 7", got)
	}
	if got := parseInt("x"); got != 0 {
		t.Errorf("parseInt(x) = %d, want 0", got)
	}
}

func TestSanitizeLabel(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"  Pentru   Ana  ", "Pentru Ana"},
		{"La mulți ani,\n Ana!", "La mulți ani, Ana!"},
		{"", ""},
	}
	for _, c := range cases {
		if got := sanitizeLabel(c.in); got != c.want {
			t.Errorf("sanitizeLabel(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	long := strings.Repeat("ă", 80)
	if got := []rune(sanitizeLabel(long)); len(got) != 60 {
		t.Errorf("sanitizeLabel long = %d runes, want 60", len(got))
	}
}
