package render

import (
	"bytes"
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	text "github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"the-babel-tower/internal/assets"
)

// Standard crisp UI font sizes (in pixels) cached for zero-allocation TrueType rendering.
const (
	FontXS    = 13
	FontSM    = 15
	FontMD    = 18
	FontLG    = 24
	FontXL    = 36
	FontTitle = 52
)

var (
	ttfOnce       sync.Once
	ttfRegularSrc *text.GoTextFaceSource
	ttfBoldSrc    *text.GoTextFaceSource
	ttfLoaded     bool

	faceRegular map[int]*text.GoTextFace
	faceBold    map[int]*text.GoTextFace
)

func initTrueTypeFonts() {
	ttfOnce.Do(func() {
		faceRegular = make(map[int]*text.GoTextFace, 8)
		faceBold = make(map[int]*text.GoTextFace, 8)

		regBytes := assets.FontRegularBytes()
		boldBytes := assets.FontBoldBytes()

		if len(regBytes) > 0 {
			if src, err := text.NewGoTextFaceSource(bytes.NewReader(regBytes)); err == nil {
				ttfRegularSrc = src
				ttfLoaded = true
			}
		}
		if len(boldBytes) > 0 {
			if src, err := text.NewGoTextFaceSource(bytes.NewReader(boldBytes)); err == nil {
				ttfBoldSrc = src
				ttfLoaded = true
			}
		}
		if ttfRegularSrc == nil && ttfBoldSrc != nil {
			ttfRegularSrc = ttfBoldSrc
		}
		if ttfBoldSrc == nil && ttfRegularSrc != nil {
			ttfBoldSrc = ttfRegularSrc
		}

		if ttfLoaded {
			sizes := []int{FontXS, FontSM, FontMD, FontLG, FontXL, FontTitle}
			for _, sz := range sizes {
				faceRegular[sz] = &text.GoTextFace{Source: ttfRegularSrc, Size: float64(sz)}
				faceBold[sz] = &text.GoTextFace{Source: ttfBoldSrc, Size: float64(sz)}
			}
		}
	})
}

func snapFontSize(px int) int {
	switch {
	case px <= 13:
		return FontXS
	case px <= 16:
		return FontSM
	case px <= 20:
		return FontMD
	case px <= 29:
		return FontLG
	case px <= 43:
		return FontXL
	default:
		return FontTitle
	}
}

func getTextFace(sizePx int, bold bool) *text.GoTextFace {
	initTrueTypeFonts()
	if !ttfLoaded {
		return nil
	}
	snapped := snapFontSize(sizePx)
	if bold {
		return faceBold[snapped]
	}
	return faceRegular[snapped]
}

// MeasureTextPT returns the pixel width and height of s rendered in TrueType at sizePx.
func MeasureTextPT(s string, sizePx int, bold bool) (float32, float32) {
	if face := getTextFace(sizePx, bold); face != nil {
		w, h := text.Measure(s, face, float64(sizePx)*1.25)
		return float32(w), float32(h)
	}
	scale := float32(sizePx) / 7.5
	if scale < 1 {
		scale = 1
	}
	return measureFallback(s, scale)
}

// DrawTextPT renders crisp anti-aliased TrueType text at (x, y) top-left.
func DrawTextPT(dst *ebiten.Image, s string, x, y float32, sizePx int, bold bool, clr color.RGBA) {
	if dst == nil || s == "" || clr.A == 0 {
		return
	}
	if face := getTextFace(sizePx, bold); face != nil {
		op := &text.DrawOptions{}
		op.GeoM.Translate(float64(x), float64(y))
		op.ColorScale.ScaleWithColor(clr)
		op.LineSpacing = float64(sizePx) * 1.25
		text.Draw(dst, s, face, op)
		return
	}
	scale := float32(sizePx) / 7.5
	if scale < 1 {
		scale = 1
	}
	drawFallbackText(dst, s, x, y, scale, clr)
}

// DrawTextShadowPT draws crisp TrueType text with a soft dark drop shadow for readability.
func DrawTextShadowPT(dst *ebiten.Image, s string, x, y float32, sizePx int, bold bool, clr color.RGBA) {
	if dst == nil || s == "" || clr.A == 0 {
		return
	}
	shadowA := uint8(float64(clr.A) * 0.65)
	off := float32(1.5)
	if sizePx >= FontXL {
		off = 2.5
	}
	DrawTextPT(dst, s, x+off, y+off, sizePx, bold, color.RGBA{R: 4, G: 6, B: 12, A: shadowA})
	DrawTextPT(dst, s, x, y, sizePx, bold, clr)
}

// DrawTextCenteredPT draws TrueType text horizontally centered around cx.
func DrawTextCenteredPT(dst *ebiten.Image, s string, cx, y float32, sizePx int, bold bool, clr color.RGBA) {
	w, _ := MeasureTextPT(s, sizePx, bold)
	DrawTextShadowPT(dst, s, cx-w*0.5, y, sizePx, bold, clr)
}

// DrawTextRightPT draws TrueType text right-aligned to rx.
func DrawTextRightPT(dst *ebiten.Image, s string, rx, y float32, sizePx int, bold bool, clr color.RGBA) {
	w, _ := MeasureTextPT(s, sizePx, bold)
	DrawTextShadowPT(dst, s, rx-w, y, sizePx, bold, clr)
}

// TruncateTextPT truncates s to fit maxWidth pixels at sizePx, appending "..." if clipped.
func TruncateTextPT(s string, sizePx int, bold bool, maxWidth float32) string {
	w, _ := MeasureTextPT(s, sizePx, bold)
	if w <= maxWidth {
		return s
	}
	runes := []rune(s)
	for len(runes) > 1 {
		runes = runes[:len(runes)-1]
		cand := string(runes) + "…"
		cw, _ := MeasureTextPT(cand, sizePx, bold)
		if cw <= maxWidth {
			return cand
		}
	}
	return string(runes)
}

// --- Backward-compatible scale-based helpers (delegating to TrueType) ---

func scaleToPT(scale float32) int {
	px := int(scale*8.5 + 0.5)
	if px < FontXS {
		px = FontXS
	}
	return snapFontSize(px)
}

// MeasureText returns the pixel width and height of s rendered at scale.
func MeasureText(s string, scale float32) (float32, float32) {
	return MeasureTextPT(s, scaleToPT(scale), false)
}

// DrawText draws s at (x, y) top-left.
func DrawText(dst *ebiten.Image, s string, x, y, scale float32, clr color.RGBA) {
	DrawTextPT(dst, s, x, y, scaleToPT(scale), false, clr)
}

// DrawTextShadow draws text with a soft dark drop shadow for legibility.
func DrawTextShadow(dst *ebiten.Image, s string, x, y, scale float32, clr color.RGBA) {
	DrawTextShadowPT(dst, s, x, y, scaleToPT(scale), false, clr)
}

// DrawTextCentered draws text horizontally centered on cx.
func DrawTextCentered(dst *ebiten.Image, s string, cx, y, scale float32, clr color.RGBA) {
	DrawTextCenteredPT(dst, s, cx, y, scaleToPT(scale), scale >= 2.0, clr)
}

// DrawTextRight draws text right-aligned at rx.
func DrawTextRight(dst *ebiten.Image, s string, rx, y, scale float32, clr color.RGBA) {
	DrawTextRightPT(dst, s, rx, y, scaleToPT(scale), false, clr)
}

// TruncateText truncates s to fit maxWidth pixels at scale.
func TruncateText(s string, scale, maxWidth float32) string {
	return TruncateTextPT(s, scaleToPT(scale), false, maxWidth)
}

// --- Minimal fallback bitmap glyphs (only used if TTF files are missing on disk) ---

func measureFallback(s string, scale float32) (float32, float32) {
	n := 0
	for range s {
		n++
	}
	if n == 0 {
		return 0, 7 * scale
	}
	return float32(n*6-1) * scale, 7 * scale
}

func drawFallbackText(dst *ebiten.Image, s string, x, y, scale float32, clr color.RGBA) {
	if clr.A == 0 || scale <= 0 {
		return
	}
	curX := x
	for range s {
		vector.FillRect(dst, curX, y, 4*scale, 6*scale, clr, false)
		curX += 6 * scale
	}
}
