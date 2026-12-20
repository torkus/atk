package interp

import (
	"math/rand"
	"sync"
	"testing"
)

// a Tcl-only interpreter of its own: other tests in this package destroy the shared one.
var text_interp = sync.OnceValue(func() *Interp {
	p, err := NewInterp()
	if err != nil {
		panic(err)
	}
	if err := p.InitTcl(""); err != nil {
		panic(err)
	}
	return p
})

// evaluates `set x <Quote(s)>` and returns the value of `x`.
func quote_round_trip(t *testing.T, s string) string {
	t.Helper()
	actual, err := text_interp().UnsafeEvalAsString("set ::atk_quote_test " + Quote(s))
	if err != nil {
		t.Fatalf("Quote(%q) = %s did not evaluate: %v", s, Quote(s), err)
	}
	return actual
}

func TestTclText(t *testing.T) {
	cases := []struct{ given, expected string }{
		{"", ""},
		{"plain", "plain"},
		{"caf\xe9", "caf�"},
		{"a\x00b", "a�b"},
		{"\xff\xfe", "�"},
		{"emoji 😀", "emoji 😀"},
	}
	for _, c := range cases {
		actual := TclText(c.given)
		if actual != c.expected {
			t.Errorf("TclText(%q) = %q, expected %q", c.given, actual, c.expected)
		}
	}
}

func TestQuoteInvalidUTF8(t *testing.T) {
	given := "caf\xe9"
	expected := "caf�"
	actual := quote_round_trip(t, given)
	if actual != expected {
		t.Fatalf("expected %q, got %q", expected, actual)
	}
}

func TestQuoteMetacharacters(t *testing.T) {
	for _, given := range []string{
		`x}} ; set ::pwned 1 ;#`,
		`[exec true]`,
		`$::env(HOME)`,
		"{ unbalanced",
		`\`,
		`"`,
		"line\nbreak",
		"tab\tand\rreturn",
	} {
		actual := quote_round_trip(t, given)
		if actual != given {
			t.Errorf("Quote round trip of %q gave %q", given, actual)
		}
	}
	if _, err := text_interp().UnsafeEvalAsString("info exists ::pwned"); err != nil {
		t.Fatal(err)
	}
	if exists, _ := text_interp().UnsafeEvalAsString("info exists ::pwned"); exists != "0" {
		t.Fatal("a quoted value was evaluated: ::pwned exists")
	}
}

// property: any byte string survives `Quote` as its Tcl text.
func TestQuoteRoundTripProperty(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	alphabet := []byte("{}[]$\\\";# \n\tab\x00\xe9\xff")
	for i := 0; i < 5000; i++ {
		b := make([]byte, rng.Intn(24))
		for j := range b {
			if rng.Intn(3) == 0 {
				b[j] = byte(rng.Intn(256))
			} else {
				b[j] = alphabet[rng.Intn(len(alphabet))]
			}
		}
		given := string(b)
		expected := TclText(given)
		actual := quote_round_trip(t, given)
		if actual != expected {
			t.Fatalf("Quote round trip of %q: expected %q, got %q", given, expected, actual)
		}
	}
}

func FuzzQuote(f *testing.F) {
	for _, seed := range []string{"", "caf\xe9", "x}} ; set ::pwned 1 ;#", "[exec true]", "a\x00b", "😀"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, given string) {
		expected := TclText(given)
		actual := quote_round_trip(t, given)
		if actual != expected {
			t.Fatalf("Quote round trip of %q: expected %q, got %q", given, expected, actual)
		}
	})
}

func TestSetStringVarInvalidUTF8(t *testing.T) {
	given := "caf\xe9\x00x"
	expected := "caf��x"
	if err := text_interp().SetStringVar("atk_text_test", given, true); err != nil {
		t.Fatal(err)
	}
	actual := text_interp().GetStringVar("atk_text_test", true)
	if actual != expected {
		t.Fatalf("expected %q, got %q", expected, actual)
	}
	if err := text_interp().SetStringList("atk_list_test", []string{given, "b"}, true); err != nil {
		t.Fatal(err)
	}
	list := text_interp().GetList("atk_list_test", true).ToStringList()
	if len(list) != 2 || list[0] != expected {
		t.Fatalf("expected [%q b], got %q", expected, list)
	}
}
