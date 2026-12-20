package tk

import (
	"fmt"
	"strings"

	"github.com/visualfc/atk/tk/interp"
)

// returns `s` as one double-quoted Tcl word that evaluates to the text of `s`.
// See `interp.Quote`.
func Quote(s string) string {
	return interp.Quote(s)
}

// quotes each string in `string_list`.
func QuoteAll(string_list []string) []string {
	new_string_list := make([]string, 0, len(string_list))
	for _, str := range string_list {
		new_string_list = append(new_string_list, Quote(str))
	}
	return new_string_list
}

// returns `Quote(string(r))`.
func QuoteRune(r rune) string {
	return Quote(string(r))
}

// returns a script word that evaluates to the Tcl list of `items`.
func QuoteList(items []string) string {
	return "[list " + strings.Join(QuoteAll(items), " ") + "]"
}

// returns a script word that evaluates to the text of `value` as formatted by `fmt.Sprint`.
func QuoteValue(value any) string {
	return Quote(fmt.Sprint(value))
}

// returns a script word that evaluates to the option name `-key`.
func QuoteOption(key string) string {
	return Quote("-" + key)
}
