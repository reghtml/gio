// 本文件验证 DirectWrite 中文字形、透明合成与缓存复用。
package text

import (
	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/paint"
	"golang.org/x/image/math/fixed"
	"image/color"
	"os"
	"testing"
)

// TestDirectWriteText 使用真实字体验证两种背景下的原生位图。
func TestDirectWriteText(t *testing.T) {
	const path = "C:/Windows/Fonts/msyh.ttc"
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Skip("系统没有微软雅黑")
	}
	opt, err := WithFontFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := NewShaper(opt)
	var ops op.Ops
	m := op.Record(&ops)
	paint.ColorOp{Color: color.NRGBA{20, 31, 53, 255}}.Add(&ops)
	mat := m.Stop()
	for _, px := range []int{13, 16, 20, 26} {
		s.LayoutString(Parameters{PxPerEm: fixed.I(px), MaxWidth: 2000}, "燕子浏览器 设置 ABC 123")
		var gs []Glyph
		for g, ok := s.NextGlyph(); ok; g, ok = s.NextGlyph() {
			gs = append(gs, g)
		}
		for _, bg := range []color.NRGBA{{255, 255, 255, 255}, {}} {
			if s.PaintNative(&ops, gs, f32.Point{}, op.CallOp{}, bg) {
				t.Fatal("非纯色材质应回退")
			}
			before := len(s.native.cache)
			for i := 0; i < 2; i++ {
				if !s.PaintNative(&ops, gs, f32.Point{}, mat, bg) {
					t.Fatalf("原生绘制失败 %d %v", px, bg)
				}
			}
			if len(s.native.cache) != before+1 {
				t.Fatal("缓存未复用")
			}
			for key, b := range s.native.cache {
				sz, idx, _ := splitGlyphID(key.glyphs[0].id)
				if sz != fixed.I(px) || key.bg != bg {
					continue
				}
				fileIdx, found := s.fileIndex(idx)
				if !found {
					t.Fatal("未找到对应的字体文件索引")
				}
				img, off := key.raster(path, fileIdx, float32(px))
				if img == nil || img.Bounds().Dx() < px*8 || img.Bounds().Dy() < px/2 || off.Y >= 0 || b.img.Size() != img.Bounds().Size() {
					t.Fatalf("字形范围异常 %v %v", b.img.Size(), off)
				}
				var ink, clear, upper int
				for j := 0; j < len(img.Pix); j += 4 {
					if img.Pix[j+3] == 0 {
						clear++
					}
					if img.Pix[j+3] > 100 && img.Pix[j] < 150 {
						ink++
						if j < len(img.Pix)/2 {
							upper++
						}
					}
				}
				if upper < px*3 || ink < px*6 || (bg.A == 0) != (clear > 0) {
					t.Fatalf("像素异常 %v %d %d", bg, ink, clear)
				}

			}
		}
	}
}
