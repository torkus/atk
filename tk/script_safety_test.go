package tk

import (
	"fmt"
	"strings"
	"testing"
)

// text that changes the meaning of a script when placed in it without escaping.
var script_payloads = []string{
	`x}} ; set ::pwned 1 ;#`,
	`[set ::pwned 1]`,
	`$::env(HOME)`,
	`{`,
	`"`,
	`\`,
	`-name`,
	"a b\nc",
}

// replaces the Tcl command `name` with a proc that records its arguments in `::atk_got`.
// Returns a function that restores the original command.
func record_command(t *testing.T, name string) func() {
	t.Helper()
	exists, _ := evalAsBool(fmt.Sprintf("expr {[info commands %v] ne {}}", name))
	if exists {
		if err := eval(fmt.Sprintf("rename %v ::atk_saved_command", name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := eval(fmt.Sprintf("proc %v {args} {set ::atk_got $args; return 0}", name)); err != nil {
		t.Fatal(err)
	}
	return func() {
		eval(fmt.Sprintf("rename %v {}", name))
		if exists {
			eval(fmt.Sprintf("rename ::atk_saved_command %v", name))
		}
	}
}

// returns the Tcl list of `args`, built through variables so the expectation does not depend on `Quote`.
// Each arg is a `string`, a `[]string` (one list) or a `[][]string` (a list of lists).
func expected_args(t *testing.T, args ...any) string {
	t.Helper()
	words := []string{}
	for i, arg := range args {
		name := fmt.Sprintf("atk_expected_%v", i)
		switch v := arg.(type) {
		case string:
			mainInterp.SetStringVar(name, v, true)
		case []string:
			mainInterp.SetStringList(name, v, true)
		case [][]string:
			eval(fmt.Sprintf("set ::%v {}", name))
			for j, row := range v {
				row_name := fmt.Sprintf("atk_expected_%v_%v", i, j)
				mainInterp.SetStringList(row_name, row, true)
				eval(fmt.Sprintf("lappend ::%v $::%v", name, row_name))
			}
		default:
			t.Fatalf("unsupported expected argument %T", arg)
		}
		words = append(words, "$::"+name)
	}
	expected, err := evalAsString("list " + strings.Join(words, " "))
	if err != nil {
		t.Fatal(err)
	}
	return expected
}

// calls `fn`, then fails when `::pwned` exists or the recorded arguments differ from `expected`.
func check_recorded(t *testing.T, label string, fn func(), expected string) {
	t.Helper()
	eval("unset -nocomplain ::atk_got ::pwned")
	fn()
	if pwned, _ := evalAsBool("info exists ::pwned"); pwned {
		t.Errorf("%s: a value was evaluated as script", label)
	}
	actual, _ := evalAsString("set ::atk_got")
	if actual != expected {
		t.Errorf("%s:\nexpected %q\nactual   %q", label, expected, actual)
	}
}

func testTablelistScripts(t *testing.T) {
	restore := record_command(t, "::atk_fake_tablelist")
	defer restore()
	w := &Tablelist{BaseWidget: BaseWidget{id: "::atk_fake_tablelist"}}

	for _, p := range script_payloads {
		row := []string{p, "plain", p}
		check_recorded(t, "RowConfigureText "+p, func() { w.RowConfigureText(p, row) },
			expected_args(t, "rowconfigure", p, "-text", row))
		check_recorded(t, "RowConfigure "+p, func() { w.RowConfigure(p, map[string]string{"background": p}) },
			expected_args(t, "rowconfigure", p, "-background", p))
		check_recorded(t, "ColumnConfigure "+p, func() { w.ColumnConfigure(p, WidgetAttr{Key: "title", Value: p}) },
			expected_args(t, "columnconfigure", p, "-title", p))
		check_recorded(t, "RowConfigure key "+p, func() { w.RowConfigure("0", map[string]string{p: "x"}) },
			expected_args(t, "rowconfigure", "0", "-"+p, "x"))
		check_recorded(t, "ColumnConfigure key "+p, func() { w.ColumnConfigure("0", WidgetAttr{Key: p, Value: "x"}) },
			expected_args(t, "columnconfigure", "0", "-"+p, "x"))
		check_recorded(t, "ColumnConfigure list "+p, func() { w.ColumnConfigure("0", WidgetAttr{Key: "title", Value: []string{p, "plain"}}) },
			expected_args(t, "columnconfigure", "0", "-title", []string{p, "plain"}))
		check_recorded(t, "SelectionClearRange "+p, func() { w.SelectionClearRange(p, p) },
			expected_args(t, "selection", "clear", p, p))
		check_recorded(t, "ConfigRowList "+p, func() { w.ConfigRowList([]ConfigRowListSpec{{Index: p, Option: "hide", Value: p}}) },
			expected_args(t, "configrowlist", []string{p, "-hide", p}))
		check_recorded(t, "Index "+p, func() { w.Index(p) },
			expected_args(t, "index", p))
		check_recorded(t, "Delete2 "+p, func() { w.Delete2(p, p) },
			expected_args(t, "delete", p, p))
		check_recorded(t, "DeleteColumns "+p, func() { w.DeleteColumns(p, p) },
			expected_args(t, "deletecolumns", p, p))
		check_recorded(t, "GetCells2 "+p, func() { w.GetCells2([]string{p, p}) },
			expected_args(t, "getcells", []string{p, p}))
		check_recorded(t, "GetFullKeys3 "+p, func() { w.GetFullKeys3(p, p) },
			expected_args(t, "getfullkeys", []string{p, p}))
		check_recorded(t, "ToggleRowHide2 "+p, func() { w.ToggleRowHide2([]string{p}) },
			expected_args(t, "togglerowhide", []string{p}))
		check_recorded(t, "ExpandFully1 "+p, func() { w.ExpandFully1(p) },
			expected_args(t, "expand", p, "-fully"))
		check_recorded(t, "SelectionSet "+p, func() { w.SelectionSet(p) },
			expected_args(t, "selection", "set", p))
		check_recorded(t, "SetTakeFocus "+p, func() { w.SetTakeFocus(p) },
			expected_args(t, "configure", "-takefocus", p))
		check_recorded(t, "SetSelectMode "+p, func() { w.SetSelectMode(TABLELIST_SELECT_MODE(p)) },
			expected_args(t, "configure", "-selectmode", p))
		check_recorded(t, "InsertChildren "+p, func() { w.InsertChildren(p, 0, [][]string{row}) },
			expected_args(t, "insertchildren", p, "0", row))
		check_recorded(t, "InsertChildList "+p, func() { w.InsertChildList(p, 0, [][]string{row, row}) },
			expected_args(t, "insertchildlist", p, "0", [][]string{row, row}))

		check_recorded(t, "RowCGet "+p, func() { w.RowCGet(p, p) },
			expected_args(t, "rowcget", p, p))
		check_recorded(t, "CellCGet "+p, func() { w.CellCGet(p, p) },
			expected_args(t, "cellcget", p, p))
		check_recorded(t, "CellConfigure key "+p, func() { w.CellConfigure("0,0", map[string]string{p: "x"}) },
			expected_args(t, "cellconfigure", "0,0", "-"+p, "x"))
		check_recorded(t, "CellConfigure "+p, func() { w.CellConfigure(p, map[string]string{"text": p}) },
			expected_args(t, "cellconfigure", p, "-text", p))
		check_recorded(t, "ColumnCGet "+p, func() { w.ColumnCGet(p, p) },
			expected_args(t, "columncget", p, p))
		check_recorded(t, "ChildKeys "+p, func() { w.ChildKeys(p) },
			expected_args(t, "childkeys", p))

		column := &TablelistColumn{Width: 1, Title: p, Align: TABLELIST_HALIGN(p)}
		check_recorded(t, "InsertColumns "+p, func() { w.InsertColumns(p, []*TablelistColumn{column}) },
			expected_args(t, "insertcolumns", p, "1", p, p))
		check_recorded(t, "InsertColumnList "+p, func() { w.InsertColumnList(p, []*TablelistColumn{column}) },
			expected_args(t, "insertcolumnlist", p, []string{"1", p, p}))
		check_recorded(t, "ColumnConfigureEx "+p, func() { w.ColumnConfigureEx(p, &TablelistColumn{Title: p}) },
			expected_args(t, "columnconfigure", p, "-changesnipside", "false", "-changetitlesnipside", "false", "-editable", "false",
				"-hide", "false", "-resizable", "false", "-showarrow", "false", "-showlinenumbers", "false", "-stretchable", "false",
				"-stretchwindow", "false", "-title", p, "-wrap", "false"))
	}
}

func init() {
	registerTest("TablelistScripts", testTablelistScripts)
}

func testMenuScripts(t *testing.T) {
	restore := record_command(t, "::atk_fake_menu")
	defer restore()
	w := &Menu{BaseWidget: BaseWidget{id: "::atk_fake_menu"}}
	for _, p := range script_payloads {
		check_recorded(t, "SetEntryState "+p, func() { w.SetEntryState(2, p) },
			expected_args(t, "entryconfigure", "2", "-state", p))
	}

	menu := NewMenu(nil)
	defer menu.Destroy()
	called := false
	if err := menu.OnPostCommand(func() { called = true }); err != nil {
		t.Fatal(err)
	}
	command, _ := evalAsString(fmt.Sprintf("%v cget -postcommand", menu.Id()))
	eval(command)
	if !called {
		t.Error("OnPostCommand: the function was not called")
	}
}

func init() {
	registerTest("MenuScripts", testMenuScripts)
}

// calls `fn` with Tcl errors returned instead of raised; this package's tests otherwise panic on any Tcl error.
func allow_tcl_errors(fn func()) {
	saved := mainInterp.FnErrorHandle
	mainInterp.FnErrorHandle = nil
	defer func() { mainInterp.FnErrorHandle = saved }()
	fn()
}

// fails when `::pwned` exists.
func check_not_evaluated(t *testing.T, label string) {
	t.Helper()
	if pwned, _ := evalAsBool("info exists ::pwned"); pwned {
		t.Errorf("%s: a value was evaluated as script", label)
	}
	eval("unset -nocomplain ::pwned")
}

func testScriptRoundTrips(t *testing.T) {
	for _, p := range script_payloads {
		expected := p

		set_file_types([]FileType{{Info: p, Ext: p}})
		check_not_evaluated(t, "set_file_types "+p)
		for _, script := range []string{"lindex $atk_tmp_filetypes 0 0", "lindex $atk_tmp_filetypes 0 1"} {
			if actual, _ := evalAsString(script); actual != expected {
				t.Errorf("set_file_types: expected %q, got %q", expected, actual)
			}
		}

		nb := NewNotebook(nil)
		frame := NewFrame(nb)
		nb.AddTab(frame, p)
		actual, _ := evalAsString(fmt.Sprintf("%v tab %v -text", nb.Id(), frame.Id()))
		check_not_evaluated(t, "Notebook.AddTab "+p)
		if actual != expected {
			t.Errorf("Notebook.AddTab: expected %q, got %q", expected, actual)
		}
		nb.SetTab(frame, p+p)
		actual, _ = evalAsString(fmt.Sprintf("%v tab %v -text", nb.Id(), frame.Id()))
		if actual != expected+expected {
			t.Errorf("Notebook.SetTab: expected %q, got %q", expected+expected, actual)
		}
		nb.Destroy()

		label := NewLabel(nil, p, WidgetAttrText(p))
		check_not_evaluated(t, "NewLabel "+p)
		if actual := label.Text(); actual != expected {
			t.Errorf("NewLabel: expected %q, got %q", expected, actual)
		}
		label.SetAttributes(WidgetAttrText(p + p))
		if actual := label.Text(); actual != expected+expected {
			t.Errorf("BaseWidget.SetAttributes: expected %q, got %q", expected+expected, actual)
		}
		label.SetNativeAttributes(NativeAttr{"text", p})
		if actual := label.NativeAttribute("text"); actual != expected {
			t.Errorf("BaseWidget.SetNativeAttributes: expected %q, got %q", expected, actual)
		}
		label.Destroy()

		spin := NewSpinBox(nil)
		spin.SetTextValue(p)
		check_not_evaluated(t, "SpinBox.SetTextValue "+p)
		if actual := spin.TextValue(); actual != expected {
			t.Errorf("SpinBox.SetTextValue: expected %q, got %q", expected, actual)
		}
		spin.Destroy()

		tree := NewTreeView(nil)
		tree.SetColumnCount(1)
		tree.SetHeaderLabels([]string{p})
		check_not_evaluated(t, "TreeView.SetHeaderLabels "+p)
		if actual := tree.HeaderLabel(0); actual != expected {
			t.Errorf("TreeView.SetHeaderLabels: expected %q, got %q", expected, actual)
		}
		tree.Destroy()

		evalSetValue("atk_test_value", p)
		check_not_evaluated(t, "evalSetValue "+p)
		if actual := evalGetValue("atk_test_value"); actual != expected {
			t.Errorf("evalSetValue: expected %q, got %q", expected, actual)
		}

		saved_auto_path, _ := evalAsString("set auto_path")
		SetAutoPath(p)
		check_not_evaluated(t, "SetAutoPath "+p)
		if actual, _ := evalAsString("lindex $auto_path 0"); actual != expected {
			t.Errorf("SetAutoPath: expected %q, got %q", expected, actual)
		}
		mainInterp.SetStringVar("auto_path", saved_auto_path, true)

		allow_tcl_errors(func() {
			BindInfo(p)
			ClearBindEvent(p, "<"+p+">")
			AddVirtualEventPhysicalEvent("<<"+p+">>", "<"+p+">")
			RemoveVirtualEventPhysicalEvent("<<"+p+">>", "<"+p+">")
			VirtualEventInfo("<<" + p + ">>")
			OffscreenWindowPath(p)
		})
		check_not_evaluated(t, "events and windows "+p)

		restore := record_command(t, "tk_chooseColor")
		check_recorded(t, "ChooseColor "+p, func() { ChooseColor(nil, p, p) },
			expected_args(t, "-initialcolor", p, "-title", p))
		restore()
	}
}

func init() {
	registerTest("ScriptRoundTrips", testScriptRoundTrips)
}
