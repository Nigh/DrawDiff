package processor

import (
	"bytes"
	"drawdiff/config"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"math"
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

	// 使用 2D 交叉点检测算法
	splitX, splitY := detectGrid2D(img)

	// 计算 Padding
	pad, err := config.ParsePadding(paddingStr, w)
	if err != nil {
		pad = 0
	}

	var bgColor color.Color
	if pad < 0 {
		if getAverageBrightness(img) > 127 {
			bgColor = color.Black
		} else {
			bgColor = color.White
		}
	}

	os.MkdirAll(outDir, 0755)

	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			xStart, xEnd := splitX[col], splitX[col+1]
			yStart, yEnd := splitY[row], splitY[row+1]

			if pad > 0 {
				xStart += pad
				xEnd -= pad
				yStart += pad
				yEnd -= pad
			}

			cellW := xEnd - xStart
			cellH := yEnd - yStart

			if cellW <= 0 || cellH <= 0 {
				continue
			}

			var finalImg image.Image
			if pad < 0 {
				border := -pad
				outW, outH := cellW+border*2, cellH+border*2
				canvas := image.NewRGBA(image.Rect(0, 0, outW, outH))
				draw.Draw(canvas, canvas.Bounds(), &image.Uniform{bgColor}, image.Point{}, draw.Src)

				for dy := 0; dy < cellH; dy++ {
					for dx := 0; dx < cellW; dx++ {
						if xStart+dx < w && yStart+dy < h {
							canvas.Set(dx+border, dy+border, img.At(xStart+dx, yStart+dy))
						}
					}
				}
				finalImg = canvas
			} else {
				rect := image.Rect(0, 0, cellW, cellH)
				sub := image.NewRGBA(rect)
				for dy := 0; dy < cellH; dy++ {
					for dx := 0; dx < cellW; dx++ {
						if xStart+dx < w && yStart+dy < h {
							sub.Set(dx, dy, img.At(xStart+dx, yStart+dy))
						}
					}
				}
				finalImg = sub
			}

			name := filepath.Join(outDir, fmt.Sprintf("output_%d.png", row*3+col+1))
			f, _ := os.Create(name)
			if format == "jpeg" {
				jpeg.Encode(f, finalImg, nil)
			} else {
				png.Encode(f, finalImg)
			}
			f.Close()
			fmt.Printf("✓ %s\n", name)
		}
	}
	return nil
}

// detectGrid2D 采用 2D 交叉点检测。
// 它寻找四个点 (X1, Y1), (X2, Y1), (X1, Y2), (X2, Y2)，这些点是四张图片的交汇处。
func detectGrid2D(img image.Image) (splitX, splitY []int) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()

	// 1. 粗略获取候选线（缩小搜索范围以提高性能）
	energyX := computeEnergy(img, true)
	energyY := computeEnergy(img, false)

	findCandidates := func(energies []float64, size int) []int {
		// 在 1/3 和 2/3 附近各找 15 个高能量点作为候选
		return append(
			findTopNInRange(energies, size/4, 5*size/12, 15),
			findTopNInRange(energies, 7*size/12, 3*size/4, 15)...,
		)
	}

	candX := findCandidates(energyX, w)
	candY := findCandidates(energyY, h)

	// 2. 对所有候选组合评分
	bestX1, bestX2, bestY1, bestY2 := 0, 0, 0, 0
	maxTotalScore := -1.0

	for _, x1 := range candX {
		if x1 >= 5*w/12 {
			continue
		}
		for _, x2 := range candX {
			if x2 <= 7*w/12 {
				continue
			}
			for _, y1 := range candY {
				if y1 >= 5*h/12 {
					continue
				}
				for _, y2 := range candY {
					if y2 <= 7*h/12 {
						continue
					}

					// 计算这四个交叉点的 2D 特征得分
					score := scoreIntersection(img, x1, y1) +
						scoreIntersection(img, x2, y1) +
						scoreIntersection(img, x1, y2) +
						scoreIntersection(img, x2, y2)

					if score > maxTotalScore {
						maxTotalScore = score
						bestX1, bestX2, bestY1, bestY2 = x1, x2, y1, y2
					}
				}
			}
		}
	}

	if bestX1 == 0 { // 回退
		return []int{0, w / 3, 2 * w / 3, w}, []int{0, h / 3, 2 * h / 3, h}
	}

	return []int{0, bestX1, bestX2, w}, []int{0, bestY1, bestY2, h}
}

// scoreIntersection 计算 (x, y) 作为一个十字交叉点的得分。
// 它分析该点周围四个象限的颜色差异。如果是四张图交汇，四个象限的平均颜色应该有显著差异。
func scoreIntersection(img image.Image, x, y int) float64 {
	win := 10 // 采样窗口大小

	avgColor := func(xStart, xEnd, yStart, yEnd int) (r, g, b float64) {
		var sr, sg, sb float64
		var count float64
		for iy := yStart; iy < yEnd; iy++ {
			for ix := xStart; ix < xEnd; ix++ {
				cr, cg, cb, _ := img.At(ix, iy).RGBA()
				sr += float64(cr)
				sg += float64(cg)
				sb += float64(cb)
				count++
			}
		}
		if count == 0 {
			return 0, 0, 0
		}
		return sr / count, sg / count, sb / count
	}

	// 四个象限
	r1, g1, b1 := avgColor(x-win, x, y-win, y) // 左上
	r2, g2, b2 := avgColor(x, x+win, y-win, y) // 右上
	r3, g3, b3 := avgColor(x-win, x, y, y+win) // 左下
	r4, g4, b4 := avgColor(x, x+win, y, y+win) // 右下

	diff := func(ra, ga, ba, rb, gb, bb float64) float64 {
		return math.Sqrt(math.Pow(ra-rb, 2) + math.Pow(ga-gb, 2) + math.Pow(ba-bb, 2))
	}

	// 十字交叉点得分：横向和纵向的邻居之间都应该有大差异
	score := diff(r1, g1, b1, r2, g2, b2) + // 水平
		diff(r3, g3, b3, r4, g4, b4) + // 水平
		diff(r1, g1, b1, r3, g3, b3) + // 垂直
		diff(r2, g2, b2, r4, g4, b4) // 垂直

	return score
}

func computeEnergy(img image.Image, horizontal bool) []float64 {
	b := img.Bounds()
	size := b.Dy()
	crossSize := b.Dx()
	if horizontal {
		size = b.Dx()
		crossSize = b.Dy()
	}

	energies := make([]float64, size)
	for i := 1; i < size; i++ {
		var sum float64
		for j := 0; j < crossSize; j++ {
			var c1, c2 color.Color
			if horizontal {
				c1 = img.At(i-1, j)
				c2 = img.At(i, j)
			} else {
				c1 = img.At(j, i-1)
				c2 = img.At(j, i)
			}
			r1, g1, b1, _ := c1.RGBA()
			r2, g2, b2, _ := c2.RGBA()
			sum += math.Abs(float64(r1)-float64(r2)) + math.Abs(float64(g1)-float64(g2)) + math.Abs(float64(b1)-float64(b2))
		}
		energies[i] = sum
	}
	return energies
}

func findTopNInRange(energies []float64, start, end, n int) []int {
	type cand struct {
		idx int
		val float64
	}
	var cands []cand
	for i := start; i < end; i++ {
		cands = append(cands, cand{i, energies[i]})
	}
	for i := 0; i < len(cands); i++ {
		for j := i + 1; j < len(cands); j++ {
			if cands[j].val > cands[i].val {
				cands[i], cands[j] = cands[j], cands[i]
			}
		}
	}
	var res []int
	for i := 0; i < n && i < len(cands); i++ {
		res = append(res, cands[i].idx)
	}
	return res
}

func getAverageBrightness(img image.Image) int {
	b := img.Bounds()
	var totalLuma int64
	count := int64(b.Dx() * b.Dy())
	if count == 0 {
		return 0
	}

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			luma := (299*(r>>8) + 587*(g>>8) + 114*(b>>8)) / 1000
			totalLuma += int64(luma)
		}
	}
	return int(totalLuma / count)
}
