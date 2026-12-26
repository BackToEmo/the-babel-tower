package render

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"the-babel-tower/internal/model"
)

// Renderer is the smooth Gouraud-shaded 3D renderer + modern TrueType/pixel-art HUD
// for The Babel Tower 3D v2.
type Renderer struct {
	pipe        *Pipeline3D
	whiteTex    *ebiten.Image
	previewRoom *model.FloorRoom3D
}

// NewRenderer creates a new 3D Renderer with pre-allocated reusable triangle buffers.
func NewRenderer() *Renderer {
	return &Renderer{
		pipe: NewPipeline3D(model.ScreenWidth, model.ScreenHeight),
	}
}

// Pipeline exposes the underlying 3D pipeline for projection queries and unit tests.
func (r *Renderer) Pipeline() *Pipeline3D {
	return r.pipe
}

func (r *Renderer) ensureWhiteTex() *ebiten.Image {
	if r.whiteTex == nil {
		img := ebiten.NewImage(1, 1)
		img.Fill(color.White)
		r.whiteTex = img
	}
	return r.whiteTex
}

// BuildScene configures the 3D camera & environment and submits all world, entity,
// character, and 1st-person viewmodel triangles into the reusable Pipeline3D buffers.
// Safe to call headlessly without an Ebitengine graphics context.
func (r *Renderer) BuildScene(state *model.GameState3D) {
	if state == nil {
		return
	}
	p := r.pipe
	p.Reset()

	biome := model.BiomeForFloor(state.FloorNumber)
	lavaY := model.BaseLavaStartY
	if state.Room != nil {
		biome = state.Room.Biome
		lavaY = state.Room.EffectiveLavaY()
	}
	p.SetEnvironment(biome, lavaY)
	p.SetCamera(state.Camera, state.TickCount)

	if state.Room != nil {
		r.drawWorld3D(state)
		r.drawEntities3D(state)
	}

	// Render local player in 3rd-person when blended out, else render 1st-person hands/weapon.
	if state.Camera.Blend > 0.15 {
		r.drawThirdPersonPlayer(state.Player, state.TickCount, false)
	} else {
		r.drawFirstPersonViewmodel(state)
	}

	// Multiplayer-ready: always render remote peer runners in 3D space.
	for i := range state.RemotePlayers {
		r.drawThirdPersonPlayer(state.RemotePlayers[i], state.TickCount, true)
	}
}

// Draw renders the full 3D scene, projected overlays, and modern Italian UI/HUD to screen.
func (r *Renderer) Draw(screen *ebiten.Image, state *model.GameState3D, items model.ItemSystem3D) {
	if screen == nil || state == nil {
		return
	}

	if state.Phase == model.PhaseTitle {
		r.drawTitleScreen(screen, state, items)
		return
	}

	biome := model.BiomeForFloor(state.FloorNumber)
	if state.Room != nil {
		biome = state.Room.Biome
	}
	theme := ThemeForBiome(biome)

	// Fill atmospheric sky/void backdrop before flushing 3D geometry.
	screen.Fill(theme.FogColor)
	vector.FillRect(screen, 0, 0, float32(model.ScreenWidth), float32(model.ScreenHeight)*0.42, withAlpha(theme.SkyTopColor, 120), false)

	// Build and GPU-flush all 3D Gouraud-shaded triangles.
	r.BuildScene(state)
	r.pipe.Flush(screen, r.ensureWhiteTex())

	// 3D-projected world overlays (enemy HP bars + floating damage numbers).
	r.drawProjectedOverlays(screen, state)

	// Modern uncluttered Italian HUD.
	r.drawHUD(screen, state, items, theme)
	r.drawNotifications(screen, state, items)

	// Modal overlays & screens.
	switch state.Phase {
	case model.PhaseFloorTransition:
		r.drawFloorTransition(screen, state)
	case model.PhasePaused:
		r.drawPauseOverlay(screen, state)
	case model.PhaseGameOver:
		r.drawEndScreen(screen, state, false)
	case model.PhaseVictory:
		r.drawEndScreen(screen, state, true)
	}
}
