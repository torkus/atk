# Security

atk builds Tcl scripts from Go values and evaluates them. Text placed in a script without escaping
can end a word, start a command or substitute a variable. A widget that shows text from the
internet would then run code from the internet.

## Rules

1. Every function assumes its arguments are not escaped and makes them safe before they reach a
   script. It passes text in a Tcl variable, or places it through one of the `Quote*` functions:
   - `Quote`: one word that evaluates to the text
   - `QuoteList`: one word that evaluates to a Tcl list of the texts
   - `QuoteValue`: one word that evaluates to the text of any value, as `fmt.Sprint` formats it
   - `QuoteOption`: one word that evaluates to the option name `-key`
2. A function that evaluates its argument as script is named `Unsafe*`, and its doc comment says
   why. Code outside atk that calls an `Unsafe*` function must build the script only from
   constants, embedded files, numbers or atk-generated ids.
3. All text given to Tcl is valid UTF-8 with no NUL bytes. `interp.TclText` converts each invalid
   byte sequence and each NUL to U+FFFD. `Quote`, the variable setters, `NewStringObj`, list
   appends and `UnsafeEval*` all convert.
4. Text stored in a script that Tcl runs later, such as a `bind` script or a `-command`, is quoted
   as a whole word. Text from outside the program never forms part of such a script.

## Enforcement

`tk/internal/scriptaudit` parses package `tk` and fails when a function places free text in a
script. It needs no display. Free text is any parameter or struct field whose type is not a number or a boolean.
A value is safe when it passes through a `Quote*` or `quote_*` function, a variable setter or
`strconv`, or when it is an atk-generated id (`id`, `Id()`). The test skips:

- functions named `Unsafe*`
- the `eval*` wrappers, which are the sinks themselves
- `String` and `Error` methods, which format text for a person
- the functions in `audit_allowed`, each with its reason

`tk/script_safety_test.go` and `tk/script_safety_more_test.go` check the escaping with text that changes a script when placed in it
unescaped, such as `x}} ; set ::pwned 1 ;#`. Each check either records the exact arguments a
Tcl command receives or reads the value back from a real widget.

Under a virtual display with no window manager, set `ATK_TEST_NO_WINDOW_MANAGER=1`. The test of
maximising a window is then skipped.

### Limits of the audit

- A value read back from Tcl, such as the result of `evalAsString`, is not tracked. Placing it
  in a second script needs the same quoting as any other text.
- Any `id` field is trusted as an atk-generated id. atk makes widget ids from fixed names and
  counters. `Attach(id)` stores the caller's text in that field only when it is a Tk window
  path of letters, digits and `_` (`valid_window_path`), so it cannot hold script.
- Package `tk/interp` is not audited by the test. It was reviewed by hand: `InitTcl` and
  `InitTk` set the library paths through variables, and the only other scripts it evaluates
  are the caller's, through `UnsafeEval*`.

## Audit, 2026-12-20

The audit found 94 functions on atk `master` (`9a38abe`) that placed free text in a script.

| Function | Free text | Outcome |
|---|---|---|
| `Action.IsChecked` | field checkid, field groupid | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Action.SetChecked` | field checkid, field groupid, field radioid | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `ActionGroup.checkedValue` | field groupid | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `addEventHelper` | ev, event, fnid, tag | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `AddVirtualEventPhysicalEvent` | event, virtual | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `BaseWidget.NativeAttribute` | key | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `BaseWidget.NativeAttributes` | field Attributes | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `BaseWidget.SetAttributes` | attributes | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `BaseWidget.SetNativeAttributes` | attributes, field Key | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `bindCommand` | command, id | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `bindCommandEx` | command, id | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `bindEventHelper` | ev, event, fnid, tag | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `BindInfo` | tag | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `buildTabAttributeScript` | attributes, field Key, field Value | renamed `quote_tab_attributes`; values quoted |
| `buildWidgetAttributeScript` | attributes, field Key, field Value | renamed `quote_widget_attributes`; values quoted |
| `checkPaddingScript` | field Value | renamed `quote_padding`; numbers formatted with `strconv` |
| `ChooseColor` | initcolor | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `ClearBindEvent` | event, tag | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `column_triple_string` | column_list, field Align | renamed `quote_column_triples`; values quoted |
| `CreateWidgetInfo` | field Command, iid | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Entry.index` | index | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Entry.SetXViewArgs` | args | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `evalGetValue` | id | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `evalSetValue` | id, value | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `findClassById` | id | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `gridIndex` | attributes, field key, field value | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `GridList` | attributes, field Key, field Value | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `ListBox.SetXViewArgs` | args | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `ListBox.SetYViewArgs` | args | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Menu.AddActionWithState` | act, field actid, field checkid, field groupid, field radioid, state | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Menu.InsertAction` | act, field actid, field checkid, field groupid, field radioid | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `NewImage` | attributes, field key, field value | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `NewUserFont` | attributes, field key, field value | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `NewUserFontFromClone` | font | font description passed as a list variable and expanded with `{*}` |
| `Notebook.AddTab` | attributes | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Notebook.InsertTab` | attributes | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Notebook.SetTab` | attributes | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `OffscreenWindowPath` | path | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `PackList` | attributes, field Key, field Value | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Place` | attributes, field Key, field Value | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `RemoveVirtualEventPhysicalEvent` | events, virtual | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `ScrollBar.SetScrollArgs` | args | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `sendEvent` | attrs, event, field key, field value, id | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `SetAutoPath` | path | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `SpinBox.SetTextValue` | value | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.Activate` | index | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.ChildCount` | node_index | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.CollapseFully1` | index | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.ColumnConfigure` | attribute_list, column_index, field Key, field Value | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.ColumnConfigureEx` | column, column_index, field Name | values quoted; empty string fields are skipped, where empty enum fields used to shift the options that followed |
| `Tablelist.ConfigRowList` | field Index, field Value, specs | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.CurSelection` | state | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.Delete2` | idx | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.DeleteColumns` | first_column, last_column | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.DeleteColumns2` | column_index_list | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.ExpandFully1` | index | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.ExpandPartly1` | index | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.Get` | idx1, idx2, state | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.GetCells` | idx1, idx2, state | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.GetCells2` | idx | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.GetFullKeys` | idx1, idx2 | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.GetFullKeys2` | idx | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.GetFullKeys3` | idx | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.GetKeys` | option | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.Index` | index | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.InsertChildList` | parent_node_index | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.InsertChildren` | parent_node_idx | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.InsertColumnList` | column_index, column_list | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.InsertColumns` | column_index, column_list | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.IsExpanded` | index | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.LabelCommand` | command | renamed `Tablelist.UnsafeLabelCommand`: the argument is Tcl script |
| `Tablelist.LabelCommand2` | command | renamed `Tablelist.UnsafeLabelCommand2`: the argument is Tcl script |
| `Tablelist.RowCGet` | option | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.RowConfigure` | idx, options | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.RowConfigureText` | idx, text | row values passed as a list variable; index quoted |
| `Tablelist.SelectionClear` | idx | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.SelectionIncludes` | idx | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.SelectionSet` | idx | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.SetSelectMode` | mode | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.SetTakeFocus` | takefocus | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.SetXViewArgs` | args | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.SetYViewArgs` | args | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.ToggleRowHide` | idx1, idx2 | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Tablelist.ToggleRowHide2` | idx | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Text.SetXViewArgs` | args | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `Text.SetYViewArgs` | args | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `TKPaned.AddWidget` | attribute | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `traceVariable` | id | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `TreeView.SetHeaderLabels` | labels | column number formatted with `strconv` |
| `TreeView.SetXViewArgs` | args | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `TreeView.SetYViewArgs` | args | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `ttkTheme.SetThemeId` | id | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `VirtualEventInfo` | virtual | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |
| `WidgetType.ThemeConfigure` | field Key, field Value | quoted with `Quote`, `QuoteList`, `QuoteValue` or `QuoteOption` |

`interp.Interp.Eval` and its `EvalAs*` variants are renamed `UnsafeEval` and `UnsafeEvalAs*`.

The audit also allows three functions that build text which is not a script:
`baseNamedId.GetId`, `safeNamedId.GetId` and `dumpWidgetHelp`.
