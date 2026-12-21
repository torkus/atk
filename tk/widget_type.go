// Copyright 2018 visualfc. All rights reserved.

package tk

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	ErrorInvalidWidgetInfo  = fmt.Errorf("invalid widget info")
	ErrorNotMatchWidgetInfo = fmt.Errorf("widget info not match")
)

type WidgetType int

const (
	WidgetTypeNone WidgetType = iota
	WidgetTypeButton
	WidgetTypeCanvas
	WidgetTypeCheckButton
	WidgetTypeComboBox
	WidgetTypeEntry
	WidgetTypeFrame
	WidgetTypeLabel
	WidgetTypeLabelFrame
	WidgetTypeListBox
	WidgetTypeMenu
	WidgetTypeMenuButton
	WidgetTypeNotebook
	WidgetTypePaned
	WidgetTypeProgressBar
	WidgetTypeRadioButton
	WidgetTypeScale
	WidgetTypeScrollBar
	WidgetTypeSeparator
	WidgetTypeSizeGrip
	WidgetTypeSpinBox
	WidgetTypeText
	WidgetTypeWindow
	WidgetTypeTreeView
	WidgetTypeTablelist
	WidgetTypeLayoutFrame
	WidgetTypeLayoutSpacer
	WidgetTypeLast
)

func (typ WidgetType) MetaClass(theme bool) (typName string, meta *MetaClass, ttk bool) {
	mc, ok := typeMetaMap[typ]
	if !ok {
		panic(fmt.Errorf("error find metaclass type:%v", typ))
	}
	if theme && mainTheme != nil && mainTheme.IsTtk() {
		if mc.Ttk != nil {
			return mc.Type, mc.Ttk, true
		}
		return mc.Type, mc.Tk, false
	}
	if mc.Tk != nil {
		return mc.Type, mc.Tk, false
	}
	return mc.Type, mc.Ttk, true
}

func (typ WidgetType) ThemeConfigure() string {
	if mainTheme == nil {
		return ""
	}
	var list []string
	attrs := mainTheme.InitAttributes(typ)
	_, meta, _ := typ.MetaClass(true)
	for _, attr := range attrs {
		if !meta.HasAttribute(attr.Key) {
			continue
		}
		list = append(list, QuoteOption(attr.Key), QuoteValue(attr.Value))
	}
	return strings.Join(list, " ")
}

type WidgetInfo struct {
	Type      WidgetType
	TypeName  string
	IsTtk     bool
	MetaClass *MetaClass
}

// returns `attributes` as option and value script words.
func quote_widget_attributes(meta *MetaClass, ttk bool, attributes []*WidgetAttr) string {
	var list []string
	for _, attr := range attributes {
		if attr == nil {
			continue
		}
		if attr.Key == "padding" {
			list = append(list, quote_padding(ttk, attr))
			continue
		}
		// disabled: do not fail silently
		/*
			if !meta.HasAttribute(attr.Key) {
				continue
			}
		*/
		if strs, ok := attr.Value.([]string); ok {
			list = append(list, QuoteOption(attr.Key), QuoteList(strs))
			continue
		}
		list = append(list, QuoteOption(attr.Key), QuoteValue(attr.Value))
	}
	return strings.Join(list, " ")
}

func CreateWidgetInfo(iid string, typ WidgetType, theme bool, attributes []*WidgetAttr) *WidgetInfo {
	typName, meta, isttk := typ.MetaClass(theme)
	script := fmt.Sprintf("%v %v", Quote(meta.Command), Quote(iid))
	if theme {
		cfg := typ.ThemeConfigure()
		if cfg != "" {
			script += " " + cfg
		}
	}
	if len(attributes) > 0 {
		extra := quote_widget_attributes(meta, isttk, attributes)
		if len(extra) > 0 {
			script += " " + extra
		}
	}
	err := eval(script)
	if err != nil {
		return nil
	}
	return &WidgetInfo{typ, typName, isttk, meta}
}

// a Tk window path built only from characters with no meaning in a Tcl script.
// atk makes widget ids of this form, see `makeNamedWidgetId`:
//
//	"."                        matches
//	".atk_frame1.atk_button2"  matches
//	".x;exec"                  does not
var window_path_regexp = regexp.MustCompile(`^(\.|(\.[A-Za-z0-9_]+)+)$`)

// returns `true` when `id` is a Tk window path that is safe to place in a script unquoted.
func valid_window_path(id string) bool {
	return window_path_regexp.MatchString(id)
}

func findClassById(id string) string {
	if id == "." {
		return "Toplevel"
	}
	s, err := evalAsString(fmt.Sprintf("winfo class %v", Quote(id)))
	if err != nil {
		return ""
	}
	return s
}

// returns the type of the existing Tk window `id`, or nil.
// an id that is not a window path atk could have made returns nil, so `Attach` never stores
// text that would change a script.
func FindWidgetInfo(id string) *WidgetInfo {
	if !valid_window_path(id) {
		return nil
	}
	class := findClassById(id)
	if class == "" {
		return nil
	}
	for k, v := range typeMetaMap {
		if v.Tk != nil && v.Tk.Class == class {
			return &WidgetInfo{k, v.Type, false, v.Tk}
		}
		if v.Ttk != nil && v.Ttk.Class == class {
			return &WidgetInfo{k, v.Type, true, v.Ttk}
		}
	}
	return nil
}

func CheckWidgetInfo(id string, typ WidgetType) (*WidgetInfo, error) {
	info := FindWidgetInfo(id)
	if info == nil {
		return nil, ErrorInvalidWidgetInfo
	}
	if info.Type != typ {
		return nil, ErrorNotMatchWidgetInfo
	}
	return info, nil
}
