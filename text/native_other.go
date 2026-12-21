// 本文件在没有 DirectWrite 后端的平台保留原有字形绘制。
//go:build !windows || !amd64

package text

import (
	"gioui.org/f32"
	"gioui.org/op"
	"image/color"
)

type nativeText struct {
	file       string
	collection []FontFace
}

// PaintNative 返回未绘制状态，由控件继续使用原有路径。
func (*Shaper) PaintNative(*op.Ops, []Glyph, f32.Point, op.CallOp, color.NRGBA) bool { return false }
