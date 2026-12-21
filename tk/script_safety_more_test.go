package tk

import (
	"fmt"
	"testing"
)

// the typed `Tablelist` methods not covered by `testTablelistScripts`.
func testTablelistScriptsMore(t *testing.T) {
	restore := record_command(t, "::atk_fake_tablelist")
	defer restore()
	w := &Tablelist{BaseWidget: BaseWidget{id: "::atk_fake_tablelist"}}

	for _, p := range script_payloads {
		check_recorded(t, "SetXViewArgs "+p, func() { w.SetXViewArgs([]string{p, p}) },
			expected_args(t, "xview", p, p))
		check_recorded(t, "SetYViewArgs "+p, func() { w.SetYViewArgs([]string{p, p}) },
			expected_args(t, "yview", p, p))
		check_recorded(t, "DeleteColumns2 "+p, func() { w.DeleteColumns2(p, p) },
			expected_args(t, "deletecolumns", p, p))
		check_recorded(t, "ExpandFully2 "+p, func() { w.ExpandFully2([]string{p, p}) },
			expected_args(t, "expand", []string{p, p}, "-fully"))
		check_recorded(t, "ExpandPartly1 "+p, func() { w.ExpandPartly1(p) },
			expected_args(t, "expand", p, "-partly"))
		check_recorded(t, "ExpandPartly2 "+p, func() { w.ExpandPartly2([]string{p, p}) },
			expected_args(t, "expand", []string{p, p}, "-partly"))
		check_recorded(t, "CollapseFully1 "+p, func() { w.CollapseFully1(p) },
			expected_args(t, "collapse", p, "-fully"))
		check_recorded(t, "CollapseFully2 "+p, func() { w.CollapseFully2([]string{p, p}) },
			expected_args(t, "collapse", []string{p, p}, "-fully"))
		check_recorded(t, "IsExpanded "+p, func() { w.IsExpanded(p) },
			expected_args(t, "isexpanded", p))
		check_recorded(t, "ChildCount "+p, func() { w.ChildCount(p) },
			expected_args(t, "childcount", p))
		check_recorded(t, "Activate "+p, func() { w.Activate(p) },
			expected_args(t, "activate", p))
		check_recorded(t, "Get "+p, func() { w.Get(p, p, TABLELIST_ROW_STATE(p)) },
			expected_args(t, "get", p, p, p))
		check_recorded(t, "GetCells "+p, func() { w.GetCells(p, p, TABLELIST_ROW_STATE(p)) },
			expected_args(t, "getcells", p, p, p))
		check_recorded(t, "GetFullKeys "+p, func() { w.GetFullKeys(p, p) },
			expected_args(t, "getfullkeys", p, p, string(TABLELIST_ROW_STATE_ALL)))
		check_recorded(t, "GetFullKeys2 "+p, func() { w.GetFullKeys2(p) },
			expected_args(t, "getfullkeys", p))
		check_recorded(t, "SelectionClear "+p, func() { w.SelectionClear(p) },
			expected_args(t, "selection", "clear", p))
		check_recorded(t, "SelectionIncludes "+p, func() { w.SelectionIncludes(p) },
			expected_args(t, "selection", "includes", p))
		check_recorded(t, "ToggleRowHide "+p, func() { w.ToggleRowHide(p, p) },
			expected_args(t, "togglerowhide", p, p))
		check_recorded(t, "CurSelection "+p, func() { w.CurSelection(TABLELIST_ROW_STATE(p)) },
			expected_args(t, "curselection", p))
	}
}

func init() {
	registerTest("TablelistScriptsMore", testTablelistScriptsMore)
}

// returns the `-label` of the last entry of `menu`.
func last_menu_label(t *testing.T, menu *Menu) string {
	t.Helper()
	actual, err := evalAsString(fmt.Sprintf("%v entrycget end -label", menu.Id()))
	if err != nil {
		t.Fatal(err)
	}
	return actual
}

// menu text reaches Tk as data: labels, a tear-off title and an entry state.
func testMenuTextRoundTrips(t *testing.T) {
	for _, p := range script_payloads {
		expected := p
		menu := NewMenu(nil)

		menu.AddAction(NewAction(p))
		check_not_evaluated(t, "Menu.AddAction "+p)
		if actual := last_menu_label(t, menu); actual != expected {
			t.Errorf("Menu.AddAction: expected %q, got %q", expected, actual)
		}

		menu.AddAction(NewCheckAction(p))
		check_not_evaluated(t, "Menu.AddAction check "+p)
		if actual := last_menu_label(t, menu); actual != expected {
			t.Errorf("Menu.AddAction check: expected %q, got %q", expected, actual)
		}

		menu.AddAction(NewRadioAction(NewActionGroup(), p))
		check_not_evaluated(t, "Menu.AddAction radio "+p)
		if actual := last_menu_label(t, menu); actual != expected {
			t.Errorf("Menu.AddAction radio: expected %q, got %q", expected, actual)
		}

		sub := NewMenu(menu)
		menu.AddSubMenu(p, sub)
		check_not_evaluated(t, "Menu.AddSubMenu "+p)
		if actual := last_menu_label(t, menu); actual != expected {
			t.Errorf("Menu.AddSubMenu: expected %q, got %q", expected, actual)
		}

		menu.SetTearoffTitle(p)
		check_not_evaluated(t, "Menu.SetTearoffTitle "+p)
		if actual := menu.TearoffTitle(); actual != expected {
			t.Errorf("Menu.SetTearoffTitle: expected %q, got %q", expected, actual)
		}

		// not a valid state, so Tk refuses it, but it is never run as script
		allow_tcl_errors(func() {
			menu.AddActionWithState(NewAction("x"), p)
		})
		check_not_evaluated(t, "Menu.AddActionWithState "+p)

		menu.Destroy()
	}
}

func init() {
	registerTest("MenuTextRoundTrips", testMenuTextRoundTrips)
}

// combobox and entry text reaches Tk as data.
func testInputTextRoundTrips(t *testing.T) {
	for _, p := range script_payloads {
		expected := p

		combo := NewComboBox(nil)
		combo.SetValues([]string{p, "plain"})
		check_not_evaluated(t, "ComboBox.SetValues "+p)
		if actual := combo.Values(); len(actual) != 2 || actual[0] != expected {
			t.Errorf("ComboBox.SetValues: expected [%q plain], got %q", expected, actual)
		}
		combo.SetCurrentText(p)
		check_not_evaluated(t, "ComboBox.SetCurrentText "+p)
		if actual := combo.CurrentText(); actual != expected {
			t.Errorf("ComboBox.SetCurrentText: expected %q, got %q", expected, actual)
		}
		combo.SetEcho(p)
		check_not_evaluated(t, "ComboBox.SetEcho "+p)
		if actual := combo.Echo(); actual != expected {
			t.Errorf("ComboBox.SetEcho: expected %q, got %q", expected, actual)
		}
		combo.Destroy()

		entry := NewEntry(nil)
		entry.SetText(p)
		check_not_evaluated(t, "Entry.SetText "+p)
		if actual := entry.Text(); actual != expected {
			t.Errorf("Entry.SetText: expected %q, got %q", expected, actual)
		}
		entry.Clear()
		entry.Append(p)
		entry.Insert(0, p)
		check_not_evaluated(t, "Entry.Insert "+p)
		if actual := entry.Text(); actual != expected+expected {
			t.Errorf("Entry.Insert: expected %q, got %q", expected+expected, actual)
		}
		entry.SetShow(p)
		check_not_evaluated(t, "Entry.SetShow "+p)
		if actual := entry.Show(); actual != expected {
			t.Errorf("Entry.SetShow: expected %q, got %q", expected, actual)
		}
		allow_tcl_errors(func() {
			entry.SetXViewArgs([]string{p})
			entry.index(p)
		})
		check_not_evaluated(t, "Entry.SetXViewArgs "+p)
		entry.Destroy()
	}
}

func init() {
	registerTest("InputTextRoundTrips", testInputTextRoundTrips)
}

// `Attach` refuses an id that is not a window path atk could have made, without running it.
// an id atk made, nested or not, is a valid window path and can be attached.
func testAttachRefusesScript(t *testing.T) {
	for _, p := range script_payloads {
		for _, given := range []string{p, "." + p, ".atk_frame1" + p} {
			allow_tcl_errors(func() {
				if err := (&Frame{}).Attach(given); err == nil {
					t.Errorf("Attach(%q): expected an error", given)
				}
			})
			check_not_evaluated(t, "Attach "+given)
		}
	}

	// a window that exists, created by a script with a name atk would never make
	hostile := ".x;set ::pwned 1"
	mainInterp.SetStringVar("atk_hostile_name", hostile, true)
	if err := eval("frame $::atk_hostile_name"); err != nil {
		t.Fatal(err)
	}
	if err := (&Frame{}).Attach(hostile); err == nil {
		t.Errorf("Attach(%q): expected an error for an existing window with a hostile name", hostile)
	}
	eval("destroy $::atk_hostile_name")

	frame := NewFrame(nil)
	defer frame.Destroy()
	button := NewButton(frame, "x")
	for _, id := range []string{frame.Id(), button.Id()} {
		if !valid_window_path(id) {
			t.Errorf("atk made the id %q, which is not a valid window path", id)
		}
	}
	if err := (&Button{}).Attach(button.Id()); err != nil {
		t.Errorf("Attach(%q): %v", button.Id(), err)
	}
}

func init() {
	registerTest("AttachRefusesScript", testAttachRefusesScript)
}
