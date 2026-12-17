// SPDX-License-Identifier: Unlicense OR MIT

// 本文件检查系统编辑菜单的权限和快捷键。
package app

import (
	"errors"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"testing"
)

// TestEditorActions 验证只读、掩码、普通输入框及剪贴板为空时的菜单。
func TestEditorActions(t *testing.T) {
	for _, tc := range []struct {
		m     input.EditorMenuCmd
		paste bool
		want  string
	}{
		{input.EditorMenuCmd{ReadOnly: true, Selected: true, HasText: true}, true, "CA"},
		{input.EditorMenuCmd{Masked: true, Selected: true, HasText: true}, true, "VDA"},
		{input.EditorMenuCmd{Selected: true, HasText: true, CanUndo: true, CanRedo: true}, true, "ZZXCVDA"},
		{input.EditorMenuCmd{}, true, "V"},
		{input.EditorMenuCmd{}, false, ""},
	} {
		got := ""
		for _, a := range editorActions(tc.m, tc.paste) {
			if !a.enabled {
				continue
			}
			if a.name == key.NameDeleteForward {
				got += "D"
			} else {
				got += string(a.name)
			}
		}
		if got != tc.want {
			t.Fatalf("%+v: got %s want %s", tc.m, got, tc.want)
		}
	}
}

// TestWindowsPaste 验证系统粘贴命令及剪贴板短时占用时的重试上限。
func TestWindowsPaste(t *testing.T) {
	if k := pasteShortcut(); k.Name != "V" || k.State != key.Press || k.Modifiers != key.ModShortcut {
		t.Fatal(k)
	}
	for _, busy := range []int{0, 2, 9} {
		calls := 0
		err := openForPaste(func() error {
			calls++
			if calls <= busy {
				return errors.New("busy")
			}
			return nil
		})
		if calls > 4 || (err == nil) != (busy < 4) {
			t.Fatal(busy, calls, err)
		}
	}
}
