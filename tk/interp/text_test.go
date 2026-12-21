package interp

import (
	"errors"
	"math/rand"
	"runtime"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"
)

// a goroutine locked to one OS thread that owns a Tcl-only interpreter, as Tcl state belongs
// to the thread that creates it. It runs closures sent to `work`, which never call `t`.
type tcl_thread struct {
	interp *Interp
	work   chan func()
}

// the text tests' interpreter: other tests in this package destroy the shared one.
var text_thread = sync.OnceValue(func() *tcl_thread {
	th := &tcl_thread{work: make(chan func())}
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		p, err := NewInterp()
		if err != nil {
			panic(err)
		}
		if err := p.InitTcl(""); err != nil {
			panic(err)
		}
		th.interp = p
		close(ready)
		for fn := range th.work {
			fn()
		}
	}()
	<-ready
	return th
})

// returns the result of `fn` called on the text tests' interpreter, on its thread.
func on_text_thread[T any](fn func(p *Interp) T) T {
	th := text_thread()
	done := make(chan T)
	th.work <- func() { done <- fn(th.interp) }
	return <-done
}

// a value and the error that came with it.
type result[T any] struct {
	value T
	err   error
}

// evaluates `set x <Quote(s)>` and returns the value of `x`.
func quote_round_trip(t *testing.T, s string) string {
	t.Helper()
	actual := on_text_thread(func(p *Interp) result[string] {
		v, err := p.UnsafeEvalAsString("set ::atk_quote_test " + Quote(s))
		return result[string]{v, err}
	})
	if actual.err != nil {
		t.Fatalf("Quote(%q) = %s did not evaluate: %v", s, Quote(s), actual.err)
	}
	return actual.value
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
	exists := on_text_thread(func(p *Interp) result[string] {
		v, err := p.UnsafeEvalAsString("info exists ::pwned")
		return result[string]{v, err}
	})
	if exists.err != nil {
		t.Fatal(exists.err)
	}
	if exists.value != "0" {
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
	actual := on_text_thread(func(p *Interp) result[string] {
		err := p.SetStringVar("atk_text_test", given, true)
		return result[string]{p.GetStringVar("atk_text_test", true), err}
	})
	if actual.err != nil {
		t.Fatal(actual.err)
	}
	if actual.value != expected {
		t.Fatalf("expected %q, got %q", expected, actual.value)
	}
	list := on_text_thread(func(p *Interp) result[[]string] {
		err := p.SetStringList("atk_list_test", []string{given, "b"}, true)
		return result[[]string]{p.GetList("atk_list_test", true).ToStringList(), err}
	})
	if list.err != nil {
		t.Fatal(list.err)
	}
	if len(list.value) != 2 || list.value[0] != expected {
		t.Fatalf("expected [%q b], got %q", expected, list.value)
	}
}

// the error text of a failed Go command reaches Tcl as valid UTF-8 with no NUL.
func TestCommandErrorInvalidUTF8(t *testing.T) {
	expected := "caf��x"
	actual := on_text_thread(func(p *Interp) result[string] {
		_, err := p.CreateCommand("atk_failing_command", func([]string) (string, error) {
			return "", errors.New("caf\xe9\x00x")
		})
		if err != nil {
			return result[string]{"", err}
		}
		v, err := p.UnsafeEvalAsString(`catch atk_failing_command ::atk_error_test; set ::atk_error_test`)
		return result[string]{v, err}
	})
	if actual.err != nil {
		t.Fatal(actual.err)
	}
	if !utf8.ValidString(actual.value) || !strings.Contains(actual.value, expected) {
		t.Fatalf("expected valid UTF-8 holding %q, got %q", expected, actual.value)
	}
}

// an interpreter used from a thread other than the one that created it refuses the call
// with `ErrWrongThread`, where Tcl would otherwise fail or crash.
func TestWrongThreadRefused(t *testing.T) {
	runtime.LockOSThread() // keeps this test on a thread other than the interpreter's
	defer runtime.UnlockOSThread()
	p := text_thread().interp

	if err := p.UnsafeEval("set x 1"); err != ErrWrongThread {
		t.Errorf("UnsafeEval: expected ErrWrongThread, got %v", err)
	}
	if err := p.SetStringVar("x", "1", true); err != ErrWrongThread {
		t.Errorf("SetStringVar: expected ErrWrongThread, got %v", err)
	}
	if err := p.SetStringList("x", []string{"1"}, true); err != ErrWrongThread {
		t.Errorf("SetStringList: expected ErrWrongThread, got %v", err)
	}
	if _, err := p.CreateCommand("atk_wrong_thread", func([]string) (string, error) { return "", nil }); err != ErrWrongThread {
		t.Errorf("CreateCommand: expected ErrWrongThread, got %v", err)
	}
	if obj := p.GetVar("x", true); obj != nil {
		t.Errorf("GetVar: expected nil, got %v", obj.ToString())
	}

	expected := "1"
	actual := on_text_thread(func(p *Interp) result[string] {
		v, err := p.UnsafeEvalAsString("set x 1")
		return result[string]{v, err}
	})
	if actual.err != nil || actual.value != expected {
		t.Errorf("on its own thread: expected %q, got %q, %v", expected, actual.value, actual.err)
	}
}
