package processor

import (
	"bytes"
	"drawdiff/config"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"

	_ "golang.org/x/image/webp"
)

func CutGrid(data []byte, paddingStr, outDir string) error {
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return err
	}

	b := img.Bounds()
	w, h := b.Dx(), b.Dy()

	pad, err := config.ParsePadding(paddingStr, w)
	if err != nil {
		return err
	}

	cellW := (w - pad*4) / 3
	cellH := (h - pad*4) / 3

	if cellW <= 0 || cellH <= 0 {
		return fmt.Errorf("calculated cell size is too small: %dx%d (padding too large?)", cellW, cellH)
	}

	os.MkdirAll(outDir, 0755)

	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			x := pad + col*(cellW+pad)
			y := pad + row*(cellH+pad)

			// 边界保护：确保不超出原图范围
			rect := image.Rect(0, 0, cellW, cellH)
			sub := image.NewRGBA(rect)
			for dy := 0; dy < cellH; dy++ {
				for dx := 0; dx < cellW; dx++ {
					if x+dx < w && y+dy < h {
						sub.Set(dx, dy, img.At(x+dx, y+dy))
					}
				}
			}

			name := filepath.Join(outDir, fmt.Sprintf("output_%d.png", row*3+col+1))
			f, _ := os.Create(name)
			if format == "jpeg" {
				jpeg.Encode(f, sub, nil)
			} else {
				png.Encode(f, sub)
			}
			f.Close()
			fmt.Printf("✓ %s\n", name)
		}
	}
	return nil
}
