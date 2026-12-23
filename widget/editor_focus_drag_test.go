// 本文件验证不同布局顺序的编辑器首次拖选行为。
package widget

import (
	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"image"
	"testing"
	"time"
)

// 验证焦点在两个输入框之间来回切换时，首次按下即可拖选。
func TestEditorDragAcrossFocus(t *testing.T) {
	var router input.Router
	var editors [2]Editor
	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	for i := range editors {
		editors[i].SetText("select this text")
	}
	g := layout.Context{Source: router.Source(), Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(180, 30))}
	frame := func() {
		g.Ops.Reset()
		g.Now = time.Now()
		for i := range editors {
			offset := op.Offset(image.Pt(0, i*40)).Push(g.Ops)
			editors[i].Layout(g, shaper, font.Font{}, unit.Sp(16), op.CallOp{}, op.CallOp{})
			offset.Pop()
		}
		router.Frame(g.Ops)
	}
	frame()
	frame()
	for step, i := range []int{0, 1, 0} {
		for n, kind := range []pointer.Kind{pointer.Move, pointer.Press, pointer.Move, pointer.Release} {
			var buttons pointer.Buttons
			if n == 1 || n == 2 {
				buttons = pointer.ButtonPrimary
			}
			x := float32(2)
			if n >= 2 {
				x = 65
			}
			router.Queue(pointer.Event{Kind: kind, Source: pointer.Mouse, Position: f32.Pt(x, float32(i*40+10)), Buttons: buttons, Time: time.Duration(step+1)*time.Second + time.Duration(n)*time.Millisecond})
			frame()
			if n >= 2 && (!g.Focused(&editors[i]) || editors[i].SelectionLen() == 0) {
				t.Fatalf("第%d次切换时输入框%d未选中文字，事件%v", step, i, kind)
			}
		}
	}
}
