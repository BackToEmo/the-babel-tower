package render

import (
	"image/color"

	"the-babel-tower/internal/model"
)

// BiomeTheme wraps model.BiomePalette with derived architectural highlight/shadow tones
// for crisp SUPERHOT / PEAK / Risk of Rain 2 flat-shaded 3D readability.
type BiomeTheme struct {
	FogColor      color.RGBA
	SkyTopColor   color.RGBA
	WallColor     color.RGBA
	WallBandAlt   color.RGBA
	WallRibColor  color.RGBA
	PlatformSide  color.RGBA
	PlatformTop   color.RGBA
	PlatformBot   color.RGBA
	PillarColor   color.RGBA
	AccentColor   color.RGBA
	LavaColor     color.RGBA
	HUDHeaderTint color.RGBA
}

// ThemeForBiome derives a high-contrast 3D flat-shaded theme from model.BiomeType.Palette().
func ThemeForBiome(b model.BiomeType) BiomeTheme {
	bp := b.Palette()
	return BiomeTheme{
		FogColor:      bp.FogColor,
		SkyTopColor:   brighten(bp.FogColor, 0.86),
		WallColor:     bp.WallColor,
		WallBandAlt:   brighten(bp.WallColor, 0.90),
		WallRibColor:  brighten(bp.WallColor, 0.72),
		PlatformSide:  brighten(bp.PlatformColor, 0.88),
		PlatformTop:   brighten(bp.PlatformColor, 1.06),
		PlatformBot:   brighten(bp.PlatformColor, 0.68),
		PillarColor:   brighten(bp.WallColor, 0.82),
		AccentColor:   bp.AccentColor,
		LavaColor:     bp.LavaColor,
		HUDHeaderTint: bp.AccentColor,
	}
}

func rgba(r, g, b, a uint8) color.RGBA {
	return color.RGBA{R: r, G: g, B: b, A: a}
}

func withAlpha(c color.RGBA, a uint8) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: a}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampU8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}

func lerpColor(a, b color.RGBA, t float64) color.RGBA {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return color.RGBA{
		R: clampU8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: clampU8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: clampU8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		A: clampU8(float64(a.A) + (float64(b.A)-float64(a.A))*t),
	}
}

func brighten(c color.RGBA, factor float64) color.RGBA {
	return color.RGBA{
		R: clampU8(float64(c.R) * factor),
		G: clampU8(float64(c.G) * factor),
		B: clampU8(float64(c.B) * factor),
		A: c.A,
	}
}

func addTint(base, tint color.RGBA, amount float64) color.RGBA {
	if amount <= 0 {
		return base
	}
	return color.RGBA{
		R: clampU8(float64(base.R) + float64(tint.R)*amount),
		G: clampU8(float64(base.G) + float64(tint.G)*amount),
		B: clampU8(float64(base.B) + float64(tint.B)*amount),
		A: base.A,
	}
}
