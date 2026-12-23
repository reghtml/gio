// 本文件检查键盘事件过滤器在持续刷新时的内存复用。
package input

import (
	"testing"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/op"
)

// 相同的过滤条件在预热后应复用已分配的空间，不应随帧数扩容。
func TestKeyboardFilterReuse(t *testing.T) {
	var q Router
	var ops op.Ops
	filters := []event.Filter{key.Filter{Name: "A"}, key.Filter{Name: "B"}}
	frame := func() {
		q.Event(filters...)
		q.Frame(&ops)
	}
	for i := 0; i < 16; i++ {
		frame()
	}
	allocs := testing.AllocsPerRun(1, func() {
		for i := 0; i < 1024; i++ {
			frame()
		}
	})
	if allocs != 0 {
		t.Fatalf("预热后连续刷新仍分配 %.0f 次", allocs)
	}
}
