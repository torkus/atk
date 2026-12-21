package tk

import "testing"

func TestValidWindowPath(t *testing.T) {
	cases := []struct {
		given    string
		expected bool
	}{
		{".", true},
		{".atk_frame1", true},
		{".atk_frame1.atk_button2", true},
		{"", false},
		{"..", false},
		{"atk_frame1", false},
		{".atk_frame1.", false},
		{".x;exec ls", false},
		{".x}} ; set ::pwned 1 ;#", false},
		{".[set ::pwned 1]", false},
		{".$::env(HOME)", false},
		{".x y", false},
	}
	for _, c := range cases {
		actual := valid_window_path(c.given)
		if actual != c.expected {
			t.Errorf("valid_window_path(%q): expected %v, got %v", c.given, c.expected, actual)
		}
	}
}
