// SPDX-License-Identifier: Unlicense OR MIT

// 本文件验证 Windows 右键菜单的触发、选区与焦点。
package widget

import (
	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"image"
	"io"
	"strings"
	"testing"
)

// TestEditorContextMenu 验证右键才会打开菜单，且保留中文选区。
func TestEditorContextMenu(t *testing.T) {
	var q input.Router
	e := new(Editor)
	e.SetText("选择文字")
	e.SetCaret(2, 0)
	g := layout.Context{Ops: new(op.Ops), Constraints: layout.Exact(image.Pt(180, 40)), Source: q.Source()}
	sh := text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	frame := func() {
		g.Ops.Reset()
		e.Layout(g, sh, font.Font{}, 14, op.CallOp{}, op.CallOp{})
		q.Frame(g.Ops)
	}
	frame()
	click := func(btn pointer.Buttons, kind pointer.Kind) {
		q.Queue(pointer.Event{Kind: pointer.Press, Buttons: btn, Source: pointer.Mouse, Position: f32.Pt(6, 6)})
		frame()
		q.Queue(pointer.Event{Kind: kind, Source: pointer.Mouse, Position: f32.Pt(6, 6)})
		frame()
	}
	click(pointer.ButtonSecondary, pointer.Release)
	m, ok := q.EditorMenu()
	if !ok || m.Tag != e || !m.Selected || !m.HasText || e.SelectedText() != "选择" {
		t.Fatalf("menu=%+v ok=%v selected=%q", m, ok, e.SelectedText())
	}
	if _, ok := q.EditorMenu(); ok {
		t.Fatal("duplicate menu")
	}
	q.Queue(key.Event{Name: "C", Modifiers: key.ModShortcut, State: key.Press})
	frame()
	if _, b, ok := q.WriteClipboard(); !ok || string(b) != "选择" {
		t.Fatalf("复制选区失败 %q", b)
	}
	click(pointer.ButtonPrimary, pointer.Release)
	if e.SelectionLen() != 0 {
		t.Fatal("左键未清除选区")
	}
	if _, ok := q.EditorMenu(); ok {
		t.Fatal("left click")
	}
	click(pointer.ButtonSecondary, pointer.Cancel)
	if _, ok := q.EditorMenu(); ok {
		t.Fatal("cancel")
	}
	e.SetCaret(0, 0)
	e.Mask = '*'
	click(pointer.ButtonSecondary, pointer.Release)
	if m, ok = q.EditorMenu(); !ok || m.Selected || !m.Masked {
		t.Fatalf("masked menu %+v", m)
	}
}

// TestWindowsPasteSelection 模拟输入法粘贴中文并验证选区替换与只读保护。
func TestWindowsPasteSelection(t *testing.T) {
	var q input.Router
	e := new(Editor)
	e.SetText("前旧后")
	e.SetCaret(2, 1)
	g := layout.Context{Ops: new(op.Ops), Constraints: layout.Exact(image.Pt(180, 40)), Source: q.Source()}
	sh := text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	frame := func() { g.Ops.Reset(); e.Layout(g, sh, font.Font{}, 14, op.CallOp{}, op.CallOp{}); q.Frame(g.Ops) }
	frame()
	g.Execute(key.FocusCmd{Tag: e})
	frame()
	paste := key.Event{Name: "V", Modifiers: key.ModShortcut, State: key.Press}
	q.Queue(paste)
	frame()
	if !q.ClipboardRequested() {
		t.Fatal("未触发剪贴板读取")
	}
	q.Queue(transfer.DataEvent{Type: "application/text", Open: func() io.ReadCloser { return io.NopCloser(strings.NewReader("语音文字")) }})
	frame()
	if e.Text() != "前语音文字后" {
		t.Fatal(e.Text())
	}
	e.ReadOnly = true
	frame()
	q.Queue(paste)
	frame()
	if q.ClipboardRequested() {
		t.Fatal("只读编辑器不应请求粘贴")
	}
}
