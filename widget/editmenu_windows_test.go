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
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"image"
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
