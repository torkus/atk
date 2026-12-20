// Copyright 2018 visualfc. All rights reserved.

package interp

import (
	"fmt"
	"log"
	"math"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

var (
	interp *Interp
)

// creates the shared interpreter and runs each test that uses it, all on one locked OS
// thread, as Tcl state belongs to the thread that creates the interpreter.
// `testTkSync` runs last, as it destroys the interpreter.
func TestInterpOnItsThread(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	var err error
	interp, err = NewInterp()
	if err != nil {
		t.Fatal(err)
	}
	err = interp.InitTcl("")
	if err != nil {
		log.Println(err)
	}
	fmt.Println("tcl version", interp.TclPatchLevel())
	err = interp.InitTk("")
	if err != nil {
		log.Println(err)
	}
	fmt.Println("tk version", interp.TkPatchLevel())

	testInterp(t)
	testVar(t)
	testCommand(t)
	testObj(t)
	testPhoto(t)
	testTkSync(t)
}

func testInterp(t *testing.T) {
	a, err := interp.UnsafeEvalAsString("set a {hello world}\nset a")
	if err != nil {
		t.Fatal(err)
	}
	if a != "hello world" {
		t.Fatal("EvalAsString", a)
	}
	b, err := interp.UnsafeEvalAsInt64(fmt.Sprintf("set b %v\nexpr $b", int64(math.MaxInt64)))
	if err != nil {
		t.Fatal(err)
	}
	if b != int64(math.MaxInt64) {
		t.Fatal("EvalAsInt64", b)
	}
	c, err := interp.UnsafeEvalAsInt("set c 100\nexpr $c")
	if err != nil {
		t.Fatal(err)
	}
	if c != 100 {
		t.Fatal("EvalAsInt")
	}
	d, err := interp.UnsafeEvalAsFloat64("set d 1e12\nexpr $d")
	if err != nil {
		t.Fatal(err)
	}
	if d != 1e12 {
		t.Fatal("EvalAsFloat64", d)
	}
}

func testVar(t *testing.T) {
	var err error
	err = interp.SetStringVar("a", "$hello world {", true)
	if err != nil {
		t.Fatal(err)
	}
	if r := interp.GetStringVar("a", true); r != "$hello world {" {
		t.Fatal("string", r)
	}
	err = interp.AppendStringVar("a", "$ok}\"", true)
	if r := interp.GetStringVar("a", true); r != "$hello world {$ok}\"" {
		t.Fatal("string", r)
	}
	interp.SetIntVar("a", 100, true)
	if r := interp.GetIntVar("a", true); r != 100 {
		t.Fatal("int", r)
	}
	interp.SetFloat64Var("a", 1.123456789e9, true)
	if r := interp.GetFloadt64Var("a", true); r != 1.123456789e9 {
		t.Fatal("float64", r)
	}
	interp.SetBoolVar("a", true, true)
	if r := interp.GetBoolVar("a", true); r != true {
		t.Fatal("bool", r)
	}
	err = interp.UnsetVar("a", true)
	if err != nil {
		t.Fatal(err)
	}

	lst := NewListObj(interp)
	lst.AppendStringList([]string{"123", "OK {$ok"})
	if v := lst.Length(); v != 2 {
		t.Fatal("length", v)
	}
	lst.SetStringList([]string{"abc", "中文 $var\t{", "{}$OK"})
	if v := lst.Length(); v != 3 {
		t.Fatal("SetStringList", v)
	}
	lst.AppendString("$OK")
	lst.AppendStringList([]string{"end"})
	if v := lst.Length(); v != 5 {
		t.Fatal("AppendStringList", v)
	}
	if v := lst.IndexString(1); v != "中文 $var\t{" {
		t.Fatal("IndexString", v)
	}
	lst.InsertString(0, "first")
	if v := lst.Length(); v != 6 {
		t.Fatal("InsertString", v)
	}
	if v := lst.IndexString(0); v != "first" {
		t.Fatal("IndexString", v)
	}
	lst.SetIndexObj(0, nil)
	lst.SetIndexString(0, "update")
	if v := lst.IndexString(0); v != "update" {
		t.Fatal("SetIndexString", v)
	}
	lst.Remove(1, 2)
	if v := lst.Length(); v != 4 {
		t.Fatal("Remove", v)
	}
}

func testCommand(t *testing.T) {
	interp.CreateCommand("go::join", func(args []string) (string, error) {
		return strings.Join(args, ","), nil
	})
	s, err := interp.UnsafeEvalAsString("go::join hello world")
	if err != nil {
		t.Fatal(err, s)
	}
	if s != "hello,world" {
		t.Fatal(s)
	}
	interp.CreateCommand("go::sum", func(args []string) (string, error) {
		var sum int
		for _, arg := range args {
			i, err := strconv.Atoi(arg)
			if err != nil {
				return "", err
			}
			sum += i
		}
		return strconv.Itoa(sum), nil
	})
	sum, err := interp.UnsafeEvalAsInt("expr [go::sum 100 200 300]")
	if err != nil {
		t.Fatal(err)
	}
	if sum != 600 {
		t.Fatal("CreateCommand")
	}
	var check_success bool
	interp.CreateAction("go::action", func(args []string) {
		check_success = true
	})
	err = interp.UnsafeEval("go::action")
	if err != nil {
		t.Fatal(err)
	}
	if !check_success {
		t.Fatal("CreateAction")
	}
}

func testObj(t *testing.T) {
	if NewStringObj("string", interp).ToString() != "string" {
		t.Fatal("string obj")
	}
	if f := NewFloat64Obj(math.MaxFloat64, interp).ToFloat64(); f != math.MaxFloat64 {
		t.Fatal("float64 obj", f)
	}
	if f := NewFloat64Obj(-math.MaxFloat64, interp).ToFloat64(); f != -math.MaxFloat64 {
		t.Fatal("float64 obj", f)
	}
	if f := NewFloat64Obj(1.123456789123456789, interp).ToFloat64(); f != 1.123456789123456789 {
		t.Fatal("float64 obj", f)
	}
	if f := NewInt64Obj(math.MaxInt64, interp).ToInt64(); f != math.MaxInt64 {
		t.Fatal("int64 obj", f)
	}
	if f := NewInt64Obj(math.MinInt64, interp).ToInt64(); f != math.MinInt64 {
		t.Fatal("int64 obj", f)
	}
	if f := NewIntObj(math.MaxInt32, interp).ToInt(); f != math.MaxInt32 {
		t.Fatal("int obj", f)
	}
	if f := NewIntObj(math.MinInt32, interp).ToInt(); f != math.MinInt32 {
		t.Fatal("int obj", f)
	}
	if NewBoolObj(true, interp).ToBool() != true {
		t.Fatal("bool boj")
	}
}

func testPhoto(t *testing.T) {
	err := interp.UnsafeEval("image create photo myimg -file $tk_library/images/pwrdLogo200.gif")
	if err != nil {
		t.Log("skip test photo", err)
		return
	}
	photo := FindPhoto(interp, "myimg")
	if photo == nil {
		t.Fatal("FindPhoto")
	}
	w, h := photo.Size()
	if w != 130 || h != 200 {
		t.Fatal("Size", w, h)
	}
	err = photo.SetSize(100, 150)
	if err != nil {
		t.Fatal(err)
	}
	goImage := photo.ToImage()
	if goImage == nil {
		t.Fatal("ToImage")
	}
	err = interp.UnsafeEval("image create photo myimg2")
	if err != nil {
		t.Fatal("create photo false")
	}
	photo2 := FindPhoto(interp, "myimg2")
	if photo2 == nil {
		t.Fatal("FindPhoto")
	}
	err = photo2.PutImage(goImage, nil)
	if err != nil {
		t.Fatal(err)
	}
	err = photo2.PutZoomedImage(goImage, 1, 2, 3, 6, nil)
	if err != nil {
		t.Fatal(err)
	}
	w2, h2 := photo2.Size()
	if w2 != 100 || h2 != 150 {
		t.Fatal("Size")
	}
}

func testTkSync(t *testing.T) {
	MainLoop(func() {
		go func() {
			fmt.Println("run tk mainloop wait 1 sec async destroy")
			<-time.After(1e9)
			Async(func() {
				interp.Destroy()
			})
		}()
	})
}
