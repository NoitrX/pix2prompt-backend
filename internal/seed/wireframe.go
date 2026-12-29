package seed

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
)

func EnsureWireframePNG(uploadDir, fileName string, variant int) (int64, error) {
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return 0, err
	}
	fullPath := filepath.Join(uploadDir, fileName)
	if info, err := os.Stat(fullPath); err == nil && info.Size() > 0 {
		return info.Size(), nil
	}

	const w, h = 1280, 800
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	bg := color.RGBA{R: 18, G: 16, B: 14, A: 255}
	surface := color.RGBA{R: 28, G: 25, B: 21, A: 255}
	elevated := color.RGBA{R: 40, G: 36, B: 30, A: 255}
	border := color.RGBA{R: 78, G: 71, B: 61, A: 255}
	muted := color.RGBA{R: 132, G: 123, B: 109, A: 255}
	bright := color.RGBA{R: 236, G: 231, B: 221, A: 255}
	amber := color.RGBA{R: 240, G: 164, B: 41, A: 255}
	amberSoft := color.RGBA{R: 74, G: 53, B: 20, A: 255}

	fillRect(img, 0, 0, w, h, bg)
	strokeRect(img, 36, 32, w-72, h-64, border)

	// Window chrome bar
	fillRect(img, 37, 33, w-74, 48, surface)
	fillRect(img, 37, 81, w-74, 1, border)
	fillRect(img, 64, 52, 110, 10, bright)
	fillRect(img, w-260, 48, 86, 18, elevated)
	fillRect(img, w-156, 48, 92, 18, amber)

	switch variant % 5 {
	case 0:
		// Split rail + primary telemetry canvas + detail inspector
		fillRect(img, 37, 82, 210, h-115, surface)
		fillRect(img, 247, 82, 1, h-115, border)
		for i := 0; i < 6; i++ {
			rowColor := elevated
			if i == 1 {
				rowColor = amberSoft
			}
			fillRect(img, 58, 112+i*44, 168, 28, rowColor)
		}
		fillRect(img, 280, 112, 340, 22, bright)
		fillRect(img, 280, 146, 220, 12, muted)
		drawFrameCard(img, 280, 184, 610, 290, surface, border)
		// Bar series inside main chart card
		heights := []int{90, 140, 115, 185, 160, 210, 175, 220}
		for i, bh := range heights {
			barCol := muted
			if i == 5 || i == 7 {
				barCol = amber
			}
			fillRect(img, 320+i*66, 434-bh, 42, bh, barCol)
		}
		drawFrameCard(img, 914, 184, 294, 290, surface, border)
		for i := 0; i < 4; i++ {
			fillRect(img, 938, 216+i*60, 180, 12, bright)
			fillRect(img, 938, 236+i*60, 246, 8, elevated)
		}
		drawFrameCard(img, 280, 498, 928, 226, surface, border)
		for i := 0; i < 4; i++ {
			fillRect(img, 306, 532+i*44, 220, 12, bright)
			fillRect(img, 580, 532+i*44, 140, 12, muted)
			fillRect(img, 1080, 528+i*44, 96, 20, elevated)
		}
	case 1:
		// Editorial asymmetric split hero + staggered showcase
		fillRect(img, 88, 138, 140, 14, amber)
		fillRect(img, 88, 172, 470, 34, bright)
		fillRect(img, 88, 220, 410, 34, bright)
		fillRect(img, 88, 276, 430, 14, muted)
		fillRect(img, 88, 302, 360, 14, muted)
		fillRect(img, 88, 352, 164, 44, amber)
		strokeRect(img, 270, 352, 154, 44, border)

		drawFrameCard(img, 620, 126, 568, 340, surface, border)
		fillRect(img, 652, 158, 504, 200, elevated)
		strokeRect(img, 684, 186, 440, 144, amber)
		fillRect(img, 652, 382, 240, 16, bright)
		fillRect(img, 652, 412, 360, 12, muted)

		drawFrameCard(img, 88, 506, 710, 214, surface, border)
		fillRect(img, 118, 540, 280, 18, bright)
		fillRect(img, 118, 574, 620, 12, muted)
		fillRect(img, 118, 616, 640, 68, elevated)

		drawFrameCard(img, 822, 506, 366, 214, surface, border)
		fillRect(img, 852, 540, 180, 18, amber)
		fillRect(img, 852, 578, 300, 108, elevated)
	case 2:
		// E-commerce / Configurator two-column stage
		drawFrameCard(img, 84, 118, 660, 606, surface, border)
		fillRect(img, 120, 154, 588, 430, elevated)
		strokeRect(img, 250, 220, 328, 290, amber)
		for i := 0; i < 4; i++ {
			boxBorder := border
			if i == 0 {
				boxBorder = amber
			}
			drawFrameCard(img, 120+i*152, 606, 132, 86, bg, boxBorder)
		}

		fillRect(img, 788, 128, 120, 12, amber)
		fillRect(img, 788, 158, 380, 28, bright)
		fillRect(img, 788, 204, 160, 22, bright)
		fillRect(img, 788, 252, 396, 12, muted)
		fillRect(img, 788, 276, 340, 12, muted)
		for i := 0; i < 3; i++ {
			optBorder := border
			if i == 1 {
				optBorder = amber
			}
			drawFrameCard(img, 788+i*136, 326, 122, 64, surface, optBorder)
		}
		drawFrameCard(img, 788, 420, 396, 184, surface, border)
		fillRect(img, 816, 450, 220, 14, bright)
		fillRect(img, 816, 482, 330, 12, muted)
		fillRect(img, 788, 636, 396, 54, amber)
	case 3:
		// Dual mobile viewport showcase + specification rail
		drawFrameCard(img, 140, 114, 310, 616, surface, border)
		fillRect(img, 245, 132, 100, 8, muted)
		fillRect(img, 166, 164, 258, 150, amberSoft)
		strokeRect(img, 166, 164, 258, 150, amber)
		for i := 0; i < 4; i++ {
			fillRect(img, 166, 338+i*76, 258, 58, elevated)
		}
		fillRect(img, 166, 666, 258, 40, amber)

		drawFrameCard(img, 486, 154, 310, 576, surface, border)
		fillRect(img, 512, 192, 180, 20, bright)
		fillRect(img, 512, 232, 258, 220, elevated)
		fillRect(img, 512, 476, 258, 96, elevated)
		fillRect(img, 512, 596, 258, 96, elevated)

		fillRect(img, 844, 154, 140, 14, amber)
		fillRect(img, 844, 186, 330, 26, bright)
		for i := 0; i < 5; i++ {
			drawFrameCard(img, 844, 242+i*92, 344, 74, surface, border)
			fillRect(img, 868, 268+i*92, 210, 14, bright)
		}
	default:
		// Prompt workbench / studio 3-pane layout
		drawFrameCard(img, 76, 114, 280, 612, surface, border)
		for i := 0; i < 7; i++ {
			c := elevated
			if i == 2 {
				c = amberSoft
			}
			fillRect(img, 100, 144+i*74, 232, 54, c)
		}
		drawFrameCard(img, 380, 114, 500, 612, surface, border)
		fillRect(img, 412, 148, 280, 20, bright)
		fillRect(img, 412, 190, 436, 340, bg)
		strokeRect(img, 412, 190, 436, 340, border)
		for i := 0; i < 8; i++ {
			lineW := 360 - (i%3)*70
			col := muted
			if i == 0 || i == 4 {
				col = amber
			}
			fillRect(img, 436, 218+i*36, lineW, 10, col)
		}
		fillRect(img, 412, 560, 436, 132, elevated)
		fillRect(img, 696, 636, 132, 38, amber)

		drawFrameCard(img, 904, 114, 300, 612, surface, border)
		fillRect(img, 932, 148, 180, 18, bright)
		for i := 0; i < 4; i++ {
			fillRect(img, 932, 194+i*124, 244, 98, elevated)
		}
	}

	// Reticle corner ticks matching Deep Observatory identity motif
	drawReticleTicks(img, 50, 94, 12, amber)
	drawReticleTicks(img, w-62, h-58, 12, amber)

	f, err := os.Create(fullPath)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	if err := png.Encode(f, img); err != nil {
		return 0, err
	}
	info, err := f.Stat()
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func fillRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	draw.Draw(img, image.Rect(x, y, x+w, y+h), &image.Uniform{C: c}, image.Point{}, draw.Src)
}

func strokeRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	fillRect(img, x, y, w, 1, c)
	fillRect(img, x, y+h-1, w, 1, c)
	fillRect(img, x, y, 1, h, c)
	fillRect(img, x+w-1, y, 1, h, c)
}

func drawFrameCard(img *image.RGBA, x, y, w, h int, fill, stroke color.RGBA) {
	fillRect(img, x, y, w, h, fill)
	strokeRect(img, x, y, w, h, stroke)
}

func drawReticleTicks(img *image.RGBA, x, y, size int, c color.RGBA) {
	fillRect(img, x, y, size, 2, c)
	fillRect(img, x, y, 2, size, c)
}
