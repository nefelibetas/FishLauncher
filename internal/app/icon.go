package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"runtime"
)

const (
	trayIconSize    = 32
	trayIconSamples = 8
)

// trayIcon 生成 32×32 的托盘图标 PNG。图形用有向距离场在 8 倍采样下
// 抗锯齿绘制：macOS 使用透明背景上的黑色模板放大镜，由系统随菜单栏
// 明暗着色；其他平台使用品牌蓝渐变圆角方块和白色放大镜，在浅色和
// 深色任务栏上都清晰可见。
func trayIcon() []byte {
	img := renderTrayIcon(trayIconSize, runtime.GOOS == "darwin")
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func renderTrayIcon(size int, template bool) *image.NRGBA {
	const (
		centerX, centerY     = 16.0, 16.0
		plateHalf            = 14.5
		plateRadius          = 7.5
		ringX, ringY         = 13.5, 13.5
		ringOuter, ringInner = 7.6, 4.4
		handleX0, handleY0   = 18.9, 18.9
		handleX1, handleY1   = 25.2, 25.2
		handleHalf           = 1.6
	)
	plateMin := centerX - plateHalf
	plateMax := centerX + plateHalf
	topColor := [3]float64{0x5B, 0x8C, 0xFF}
	bottomColor := [3]float64{0x2F, 0x64, 0xF4}

	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	unit := 32.0 / float64(size)
	samples := trayIconSamples
	sampleCount := float64(samples * samples)
	for y := range size {
		for x := range size {
			var sumR, sumG, sumB, sumA float64
			for sy := range samples {
				for sx := range samples {
					px := (float64(x) + (float64(sx)+0.5)/float64(samples)) * unit
					py := (float64(y) + (float64(sy)+0.5)/float64(samples)) * unit

					ring := math.Abs(math.Hypot(px-ringX, py-ringY)-(ringOuter+ringInner)/2) - (ringOuter-ringInner)/2
					handle := sdSegment(px, py, handleX0, handleY0, handleX1, handleY1) - handleHalf
					glyph := sdfCoverage(math.Min(ring, handle))

					if template {
						sumA += glyph
						continue
					}

					plate := sdfCoverage(sdRoundBox(px, py, centerX, centerY, plateHalf, plateHalf, plateRadius))
					tx := math.Max(0, math.Min(1, (px-plateMin)/(plateMax-plateMin)))
					ty := math.Max(0, math.Min(1, (py-plateMin)/(plateMax-plateMin)))
					t := (tx + ty) / 2
					r := lerp(topColor[0], bottomColor[0], t)
					g := lerp(topColor[1], bottomColor[1], t)
					b := lerp(topColor[2], bottomColor[2], t)

					// 先铺底板，再把白色放大镜叠在上面。
					alpha := plate
					r *= alpha
					g *= alpha
					b *= alpha
					r = 255*glyph + r*(1-glyph)
					g = 255*glyph + g*(1-glyph)
					b = 255*glyph + b*(1-glyph)
					alpha = glyph + alpha*(1-glyph)

					sumR += r
					sumG += g
					sumB += b
					sumA += alpha
				}
			}
			if sumA == 0 {
				continue
			}
			alpha := math.Round(sumA / sampleCount * 255)
			if template {
				img.SetNRGBA(x, y, color.NRGBA{A: uint8(alpha)})
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(math.Round(math.Max(0, math.Min(255, sumR/sumA)))),
				G: uint8(math.Round(math.Max(0, math.Min(255, sumG/sumA)))),
				B: uint8(math.Round(math.Max(0, math.Min(255, sumB/sumA)))),
				A: uint8(alpha),
			})
		}
	}
	return img
}

// sdfCoverage 把有向距离转换成单个采样点的覆盖率。
func sdfCoverage(sdf float64) float64 {
	return math.Max(0, math.Min(1, 0.5-sdf))
}

// sdRoundBox 返回点到圆角矩形的有向距离。
func sdRoundBox(px, py, cx, cy, hx, hy, radius float64) float64 {
	dx := math.Abs(px-cx) - (hx - radius)
	dy := math.Abs(py-cy) - (hy - radius)
	ax, ay := math.Max(dx, 0), math.Max(dy, 0)
	return math.Hypot(ax, ay) + math.Min(math.Max(dx, dy), 0) - radius
}

// sdSegment 返回点到线段的距离。
func sdSegment(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	wx, wy := px-ax, py-ay
	t := math.Max(0, math.Min(1, (wx*dx+wy*dy)/(dx*dx+dy*dy)))
	return math.Hypot(wx-t*dx, wy-t*dy)
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}
