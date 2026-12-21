// 本文件将磁盘字体集合关联到平台文字渲染器。
package text

import (
	"gioui.org/font/opentype"
	"os"
	"path/filepath"
)

// WithFontFile 从同一份字体文件建立排版和原生绘制所需的字形索引。
func WithFontFile(path string) (ShaperOption, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	faces, err := opentype.ParseCollection(data)
	if err != nil {
		return nil, err
	}
	return func(s *Shaper) {
		s.config.collection = faces
		s.native = nativeText{file: path, collection: faces}
	}, nil
}
