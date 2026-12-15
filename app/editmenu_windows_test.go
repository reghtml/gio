// SPDX-License-Identifier: Unlicense OR MIT

// 本文件检查系统编辑菜单的权限和快捷键。
package app

import (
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
