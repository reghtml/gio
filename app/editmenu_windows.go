// SPDX-License-Identifier: Unlicense OR MIT

// 本文件实现 Windows 编辑框的系统右键菜单。
package app

import (
	"unsafe"

	"gioui.org/app/internal/windows"
	"gioui.org/io/input"
	"gioui.org/io/key"
	win "golang.org/x/sys/windows"
)

var (
	menuDLL            = win.NewLazySystemDLL("user32.dll")
	createPopupMenu    = menuDLL.NewProc("CreatePopupMenu")
	appendMenu         = menuDLL.NewProc("AppendMenuW")
	destroyMenu        = menuDLL.NewProc("DestroyMenu")
	trackPopupMenu     = menuDLL.NewProc("TrackPopupMenu")
	menuCursorPos      = menuDLL.NewProc("GetCursorPos")
	clipboardAvailable = menuDLL.NewProc("IsClipboardFormatAvailable")
)

// showEditorMenu 将弹窗推迟到当前帧提交后，避免系统菜单阻塞帧处理。
func (w *window) showEditorMenu(m input.EditorMenuCmd) {
	w.editorMenu = m
	if err := windows.PostMessage(w.hwnd, _WM_EDITOR_MENU, 0, 0); err != nil {
		w.editorMenu = input.EditorMenuCmd{}
	}
}

type editorAction struct {
	label   string
	name    key.Name
	mods    key.Modifiers
	enabled bool
}

// editorActions 根据选区、只读状态和剪贴板内容决定可用命令。
func editorActions(m input.EditorMenuCmd, canPaste bool) []editorAction {
	edit := !m.ReadOnly
	copyable := m.Selected && !m.Masked
	return []editorAction{
		{"撤销(&U)\tCtrl+Z", "Z", key.ModShortcut, edit && m.CanUndo},
		{"重做(&R)\tCtrl+Shift+Z", "Z", key.ModShortcut | key.ModShift, edit && m.CanRedo},
		{},
		{"剪切(&T)\tCtrl+X", "X", key.ModShortcut, edit && copyable},
		{"复制(&C)\tCtrl+C", "C", key.ModShortcut, copyable},
		{"粘贴(&P)\tCtrl+V", "V", key.ModShortcut, edit && canPaste},
		{"删除(&D)\tDel", key.NameDeleteForward, 0, edit && m.Selected},
		{},
		{"全选(&A)\tCtrl+A", "A", key.ModShortcut, m.HasText},
	}
}

// editorFocused 检查菜单打开期间焦点是否已转移到其他编辑器。
func (c *callbacks) editorFocused(m input.EditorMenuCmd) bool {
	return m.Tag != nil && c.w.queue.Source().Focused(m.Tag)
}

// openEditorMenu 在窗口线程显示系统菜单，将选中的命令交给编辑器原有快捷键处理。
func (w *window) openEditorMenu() {
	m := w.editorMenu
	w.editorMenu = input.EditorMenuCmd{}
	if !w.config.Focused || !w.w.editorFocused(m) {
		return
	}
	var pt windows.Point
	if ok, _, _ := menuCursorPos.Call(uintptr(unsafe.Pointer(&pt))); ok == 0 {
		return
	}
	h, _, _ := createPopupMenu.Call()
	if h == 0 {
		return
	}
	defer destroyMenu.Call(h)
	available, _, _ := clipboardAvailable.Call(windows.CF_UNICODETEXT)
	actions := editorActions(m, available != 0)
	const (
		mfSeparator    = 0x800
		mfGrayed       = 1
		tpmReturnCmd   = 0x100
		tpmRightButton = 2
		tpmNoNotify    = 0x80
	)
	for i, a := range actions {
		if a.label == "" {
			appendMenu.Call(h, mfSeparator, 0, 0)
			continue
		}
		var flags uintptr
		if !a.enabled {
			flags = mfGrayed
		}
		label, _ := win.UTF16PtrFromString(a.label)
		appendMenu.Call(h, flags, uintptr(i+1), uintptr(unsafe.Pointer(label)))
	}
	id, _, _ := trackPopupMenu.Call(h, tpmReturnCmd|tpmRightButton|tpmNoNotify, uintptr(pt.X), uintptr(pt.Y), 0, uintptr(w.hwnd), 0)
	if id == 0 || id > uintptr(len(actions)) || !w.config.Focused || !w.w.editorFocused(m) {
		return
	}
	if a := actions[id-1]; a.enabled {
		w.ProcessEvent(key.Event{Name: a.name, Modifiers: a.mods, State: key.Press})
	}
}
