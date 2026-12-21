// 本文件使用 Windows DirectWrite 绘制已由 Gio 排版的文字。
package text

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"golang.org/x/sys/windows"
)

type nativeText struct {
	file       string
	collection []FontFace
	cache      map[runKey]runBitmap
	bytes      int
}

type runKey struct {
	fg, bg color.NRGBA
	glyphs [32]struct {
		id   GlyphID
		x, y int32
	}
	count int
}

type runBitmap struct {
	img    paint.ImageOp
	offset image.Point
}

var (
	createFactory = windows.NewLazySystemDLL("dwrite.dll").NewProc("DWriteCreateFactory")
	factoryID     = windows.GUID{Data1: 0xb859ee5a, Data2: 0xd838, Data3: 0x4b5b, Data4: [8]byte{0xa2, 0xe8, 0x1a, 0xdc, 0x7d, 0x93, 0xdb, 0x48}}
	gdi           = windows.NewLazySystemDLL("gdi32.dll")
	currentObject = gdi.NewProc("GetCurrentObject")
	getObject     = gdi.NewProc("GetObjectW")
)

// dwObject 按 Windows SDK 的接口顺序访问虚表，前三项为 IUnknown。
type dwObject struct{ table *[24]uintptr }

// addr 取得原生接口地址，供 Windows 系统调用使用。
func (p *dwObject) addr() uintptr { return uintptr(unsafe.Pointer(p)) }

// release 释放本次绘制持有的 COM 引用。
func (p *dwObject) release() { syscall.SyscallN(p.table[2], p.addr()) }

// fontFace 按字体文件实际的集合索引打开字形，避免同名字体错配。
func (factory *dwObject) fontFace(path string, index int) *dwObject {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil
	}
	var file, face *dwObject
	hr, _, _ := syscall.SyscallN(factory.table[7], factory.addr(), uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&file)))
	if int32(hr) < 0 {
		return nil
	}
	defer file.release()
	var supported, fileType, faceType, count uint32
	hr, _, _ = syscall.SyscallN(file.table[5], file.addr(), uintptr(unsafe.Pointer(&supported)), uintptr(unsafe.Pointer(&fileType)), uintptr(unsafe.Pointer(&faceType)), uintptr(unsafe.Pointer(&count)))
	if int32(hr) < 0 || supported == 0 || index >= int(count) {
		return nil
	}
	hr, _, _ = syscall.SyscallN(factory.table[9], factory.addr(), uintptr(faceType), 1, uintptr(unsafe.Pointer(&file)), uintptr(index), 0, uintptr(unsafe.Pointer(&face)))
	if int32(hr) < 0 {
		return nil
	}
	return face
}

type dwRun struct {
	face            *dwObject
	size            float32
	count           uint32
	indices         *uint16
	advances        *float32
	offsets         *[2]float32
	sideways, level uint32
}

type dwBitmap struct {
	kind, width, height, stride int32
	planes, bits                uint16
	pixels                      *byte
}

// pixels 读取 DirectWrite 固定为自上而下排列的 32 位 DIB。
func (target *dwObject) pixels(w, h int) []byte {
	dc, _, _ := syscall.SyscallN(target.table[4], target.addr())
	handle, _, _ := currentObject.Call(dc, 7)
	var bm dwBitmap
	n, _, _ := getObject.Call(handle, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm)))
	if n < unsafe.Sizeof(bm) || bm.pixels == nil || bm.bits != 32 || int(bm.stride) != 4*w || int(bm.height) != h {
		return nil
	}
	return unsafe.Slice(bm.pixels, 4*w*h)
}

// raster 将整段文字一次写入内存位图，沿用系统的对比度和子像素设置。
func (k *runKey) raster(path string, index int, size float32) (*image.RGBA, image.Point) {
	if createFactory.Find() != nil {
		return nil, image.Point{}
	}
	var factory, params, interop, target *dwObject
	hr, _, _ := createFactory.Call(0, uintptr(unsafe.Pointer(&factoryID)), uintptr(unsafe.Pointer(&factory)))
	if int32(hr) < 0 {
		return nil, image.Point{}
	}
	defer factory.release()
	face := factory.fontFace(path, index)
	if face == nil {
		return nil, image.Point{}
	}
	defer face.release()
	// CreateRenderingParams 使用系统当前的文字平滑参数。
	hr, _, _ = syscall.SyscallN(factory.table[10], factory.addr(), uintptr(unsafe.Pointer(&params)))
	if int32(hr) < 0 {
		return nil, image.Point{}
	}
	defer params.release()
	hr, _, _ = syscall.SyscallN(factory.table[17], factory.addr(), uintptr(unsafe.Pointer(&interop)))
	if int32(hr) < 0 {
		return nil, image.Point{}
	}
	defer interop.release()
	var ids [32]uint16
	var advances [32]float32
	var offsets [32][2]float32
	pad := int(math.Ceil(float64(size) * 2))
	left, right := 0, 0
	for i, g := range k.glyphs[:k.count] {
		_, _, gid := splitGlyphID(g.id)
		ids[i] = uint16(gid)
		x := int(math.Round(float64(g.x) / 64))
		if x < left {
			left = x
		}
		if x > right {
			right = x
		}
		offsets[i] = [2]float32{float32(x), float32(g.y) / 64}
	}
	w, h := right-left+2*pad, 2*pad
	if w > 4096 || h > 256 {
		return nil, image.Point{}
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ = syscall.SyscallN(interop.table[7], interop.addr(), 0, uintptr(w), uintptr(h), uintptr(unsafe.Pointer(&target)))
	if int32(hr) < 0 {
		return nil, image.Point{}
	}
	defer target.release()
	// SetPixelsPerDip 固定为 1，Gio 已将字号和位置换算为物理像素。
	hr, _, _ = syscall.SyscallN(target.table[6], target.addr(), uintptr(math.Float32bits(1)))
	if int32(hr) < 0 {
		return nil, image.Point{}
	}
	pixels := target.pixels(w, h)
	if pixels == nil {
		return nil, image.Point{}
	}
	fg, bg := k.fg, k.bg
	opaque := bg.A == 255 && fg.A == 255
	if !opaque {
		fg = color.NRGBA{255, 255, 255, 255}
		bg = color.NRGBA{}
	}
	for i := 0; i < len(pixels); i += 4 {
		pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = bg.B, bg.G, bg.R, 255
	}
	run := dwRun{face: face, size: size, count: uint32(k.count), indices: &ids[0], advances: &advances[0], offsets: &offsets[0]}
	var bounds [4]int32
	rgb := uintptr(fg.R) | uintptr(fg.G)<<8 | uintptr(fg.B)<<16
	hr, _, _ = syscall.SyscallN(target.table[3], target.addr(), uintptr(math.Float32bits(float32(pad-left))), uintptr(math.Float32bits(float32(pad))), 0, uintptr(unsafe.Pointer(&run)), params.addr(), rgb, uintptr(unsafe.Pointer(&bounds)))
	runtime.KeepAlive(run)
	if int32(hr) < 0 {
		return nil, image.Point{}
	}
	rect := image.Rect(int(bounds[0]), int(bounds[1]), int(bounds[2]), int(bounds[3])).Intersect(image.Rect(0, 0, w, h))
	dst := image.NewRGBA(image.Rectangle{Max: rect.Size()})
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			i := (y*w + x) * 4
			c := color.RGBA{R: pixels[i+2], G: pixels[i+1], B: pixels[i], A: 255}
			if !opaque {
				// 仅保留覆盖率，让选区、光标与透明背景继续由 Gio 合成。
				a := (uint32(c.R) + uint32(c.G) + uint32(c.B)) * uint32(k.fg.A) / (3 * 255)
				c = color.RGBA{R: uint8(uint32(k.fg.R) * a / 255), G: uint8(uint32(k.fg.G) * a / 255), B: uint8(uint32(k.fg.B) * a / 255), A: uint8(a)}
			}
			dst.SetRGBA(x-rect.Min.X, y-rect.Min.Y, c)
		}
	}
	return dst, rect.Min.Sub(image.Pt(pad-left, pad))
}

// fileIndex 将系统字体扫描和手动加载产生的不同编号映射回同一文件。
func (s *Shaper) fileIndex(idx int) (int, bool) {
	n := &s.native
	face := s.shaper.faces[idx].Font
	if idx < len(n.collection) && face == n.collection[idx].Face.Face().Font {
		return idx, true
	}
	loc := s.shaper.fontMap.FontLocation(face)
	return int(loc.Index), loc.Instance == 0 && strings.EqualFold(loc.File, n.file)
}

// PaintNative 绘制纯色文字，缺少匹配字体或原生接口失败时沿用 Gio 路径。
func (s *Shaper) PaintNative(ops *op.Ops, gs []Glyph, origin f32.Point, material op.CallOp, bg color.NRGBA) bool {
	n := &s.native
	if n.file == "" || len(gs) == 0 || len(gs) > 32 {
		return false
	}
	fg, ok := material.SolidColor()
	if !ok {
		return false
	}
	size, idx, _ := splitGlyphID(gs[0].ID)
	if idx >= len(s.shaper.faces) || size < 64 || size > 64*64 {
		return false
	}
	key := runKey{fg: fg, bg: bg, count: len(gs)}
	for i, g := range gs {
		ppem, face, gid := splitGlyphID(g.ID)
		if face != idx || ppem != size || gid > 65535 {
			return false
		}
		p := &key.glyphs[i]
		p.id, p.x, p.y = g.ID, int32(g.X-gs[0].X-g.Offset.X), int32(g.Offset.Y)
	}
	b, ok := n.cache[key]
	if !ok {
		fileIndex, ok := s.fileIndex(idx)
		if !ok {
			return false
		}
		img, offset := key.raster(n.file, fileIndex, fixedToFloat(size))
		if img == nil {
			return false
		}
		if n.cache == nil || len(n.cache) >= 512 || n.bytes+len(img.Pix) > 4<<20 {
			n.cache = make(map[runKey]runBitmap)
			n.bytes = 0
		}
		b = runBitmap{img: paint.NewImageOp(img), offset: offset}
		b.img.Filter = paint.FilterNearest
		n.cache[key] = b
		n.bytes += len(img.Pix)
	}
	if b.img.Size() != (image.Point{}) {
		defer op.Offset(origin.Round().Add(b.offset)).Push(ops).Pop()
		defer clip.Rect{Max: b.img.Size()}.Push(ops).Pop()
		b.img.Add(ops)
		paint.PaintOp{}.Add(ops)
	}
	return true
}
