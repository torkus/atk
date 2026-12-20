package tk

import "testing"

// registered so it runs inside `MainLoop`: a top-level test can move `TestMain` to an OS thread without Tk's main window.
func init() {
	registerTest("QuoteInvalidUTF8", testQuoteInvalidUTF8)
}

func testQuoteInvalidUTF8(t *testing.T) {
	given := "caf\xe9"
	expected := `"caf` + "�" + `"`
	actual := Quote(given)
	if actual != expected {
		t.Fatalf("expected %q, got %q", expected, actual)
	}
}
