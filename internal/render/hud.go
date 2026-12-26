package render

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"the-babel-tower/internal/assets"
	"the-babel-tower/internal/model"
)

// Glassmorphic UI styling tokens.
var (
	glassBG       = rgba(12, 16, 26, 205)
	glassBGStrong = rgba(12, 16, 26, 232)
	glassBorder   = rgba(210, 224, 248, 44)
	uiTextPrimary = rgba(244, 248, 255, 255)
	uiTextMuted   = rgba(176, 190, 214, 235)
	uiAccentWarm  = rgba(242, 92, 54, 255)
	uiAccentGold  = rgba(255, 208, 66, 255)
	uiAccentCyan  = rgba(76, 224, 255, 255)
)

// menuBtnRect defines a clickable menu button with exact screen-space hit-test bounds.
type menuBtnRect struct {
	x, y, w, h float32
	label      string
	primary    bool
	danger     bool
}

func (b menuBtnRect) contains(mx, my float64) bool {
	fx, fy := float32(mx), float32(my)
	return fx >= b.x && fx <= b.x+b.w && fy >= b.y && fy <= b.y+b.h
}

// menuButtonsForState is the single source of truth for clickable menu button layout
// shared by both rendering and MenuButtonAt hit-testing.
func menuButtonsForState(gs *model.GameState3D) []menuBtnRect {
	if gs == nil {
		return nil
	}
	sw := float32(model.ScreenWidth)
	sh := float32(model.ScreenHeight)
	cx := sw * 0.5
	cy := sh * 0.5

	switch gs.Phase {
	case model.PhaseTitle:
		switch gs.MenuScreen {
		case model.MenuControls:
			return []menuBtnRect{
				{x: cx - 120, y: sh - 78, w: 240, h: 46, label: "INDIETRO", primary: true},
			}
		case model.MenuCompendium:
			return []menuBtnRect{
				{x: cx - 120, y: sh - 64, w: 240, h: 42, label: "INDIETRO", primary: true},
			}
		default: // MenuMain
			const btnW float32 = 310
			const btnH float32 = 52
			const gap float32 = 14
			startY := float32(288)
			bx := cx - btnW*0.5
			return []menuBtnRect{
				{x: bx, y: startY + 0*(btnH+gap), w: btnW, h: btnH, label: "GIOCA", primary: true},
				{x: bx, y: startY + 1*(btnH+gap), w: btnW, h: btnH, label: "COMANDI"},
				{x: bx, y: startY + 2*(btnH+gap), w: btnW, h: btnH, label: "COMPENDIO OGGETTI"},
				{x: bx, y: startY + 3*(btnH+gap), w: btnW, h: btnH, label: "ESCI", danger: true},
			}
		}

	case model.PhasePaused:
		const btnW float32 = 290
		const btnH float32 = 46
		const gap float32 = 12
		bx := cx - btnW*0.5
		startY := cy - 52
		return []menuBtnRect{
			{x: bx, y: startY + 0*(btnH+gap), w: btnW, h: btnH, label: "RIPRENDI", primary: true},
			{x: bx, y: startY + 1*(btnH+gap), w: btnW, h: btnH, label: "RICOMINCIA"},
			{x: bx, y: startY + 2*(btnH+gap), w: btnW, h: btnH, label: "MENU PRINCIPALE", danger: true},
		}

	case model.PhaseGameOver, model.PhaseVictory:
		const btnW float32 = 228
		const btnH float32 = 46
		const gap float32 = 20
		by := float32(552)
		return []menuBtnRect{
			{x: cx - btnW - gap*0.5, y: by, w: btnW, h: btnH, label: "NUOVA RUN", primary: true},
			{x: cx + gap*0.5, y: by, w: btnW, h: btnH, label: "MENU PRINCIPALE"},
		}
	}
	return nil
}

// MenuButtonAt hit-tests (mx, my) in logical screen coordinates against the currently active
// menu buttons for gs. Returns the button index (0..N-1) or -1 if no button is under the cursor.
func (r *Renderer) MenuButtonAt(mx, my float64, gs *model.GameState3D) int {
	btns := menuButtonsForState(gs)
	for i, b := range btns {
		if b.contains(mx, my) {
			return i
		}
	}
	return -1
}

// drawGlassCard draws a sleek dark frosted-glass card with a crisp 1px border.
func drawGlassCard(dst *ebiten.Image, x, y, w, h float32, bg, border color.RGBA) {
	vector.FillRect(dst, x, y, w, h, bg, false)
	vector.StrokeRect(dst, x, y, w, h, 1.0, border, false)
}

// drawMenuButton renders a modern glassmorphic interactive button with hover highlight.
func drawMenuButton(dst *ebiten.Image, b menuBtnRect, hovered bool) {
	bg := rgba(18, 24, 38, 215)
	border := rgba(160, 184, 224, 90)
	textCol := uiTextPrimary

	if b.primary {
		bg = rgba(226, 76, 42, 228)
		border = rgba(255, 198, 118, 220)
		if hovered {
			bg = rgba(246, 98, 56, 248)
			border = rgba(255, 232, 168, 255)
		}
	} else if b.danger {
		if hovered {
			bg = rgba(132, 34, 42, 230)
			border = rgba(255, 116, 112, 235)
		} else {
			border = rgba(220, 96, 96, 110)
		}
	} else if hovered {
		bg = rgba(34, 46, 70, 235)
		border = uiAccentCyan
	}

	drawGlassCard(dst, b.x, b.y, b.w, b.h, bg, border)

	// Subtle left accent bar on hover or primary.
	if hovered || b.primary {
		barCol := uiAccentGold
		if !b.primary && !b.danger {
			barCol = uiAccentCyan
		} else if b.danger {
			barCol = rgba(255, 110, 102, 255)
		}
		vector.FillRect(dst, b.x+1, b.y+6, 3.5, b.h-12, barCol, false)
	}

	_, th := MeasureTextPT(b.label, FontMD, true)
	DrawTextCenteredPT(dst, b.label, b.x+b.w*0.5, b.y+(b.h-th)*0.5, FontMD, true, textCol)
}

// drawIconImage draws a crisp nearest-neighbor pixel-art 32x32 icon scaled to size x size.
func drawIconImage(dst, icon *ebiten.Image, x, y, size float32) {
	if dst == nil || icon == nil || size <= 0 {
		return
	}
	bw := float64(icon.Bounds().Dx())
	bh := float64(icon.Bounds().Dy())
	if bw <= 0 || bh <= 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterNearest
	op.GeoM.Scale(float64(size)/bw, float64(size)/bh)
	op.GeoM.Translate(float64(x), float64(y))
	dst.DrawImage(icon, op)
}

// crosshairKind indicates contextual crosshair feedback in the 3D viewport.
type crosshairKind int

const (
	crosshairNormal crosshairKind = iota
	crosshairEnemyAim
	crosshairMeleeRange
	crosshairGrappleLock
)

// detectCrosshairState checks what is centered in the player's aim ray for tactile crosshair color feedback.
func (r *Renderer) detectCrosshairState(state *model.GameState3D) crosshairKind {
	if state == nil || state.Room == nil || !state.Player.Alive {
		return crosshairNormal
	}
	camPos := r.pipe.CamPos
	camFwd := r.pipe.CamFwd
	bestDist := 999.0
	hitEnemy := false

	checkTarget := func(pos model.Vec3, rad, height float64) {
		center := pos.Add(model.Vec3{Y: height * 0.5})
		toT := center.Sub(camPos)
		proj := toT.Dot(camFwd)
		if proj <= 0.5 || proj > 65.0 || proj >= bestDist {
			return
		}
		perpSq := toT.LenSq() - proj*proj
		hitR := math.Max(rad, height*0.5) * 1.15
		if perpSq <= hitR*hitR {
			bestDist = proj
			hitEnemy = true
		}
	}

	for i := range state.Room.Enemies {
		e := &state.Room.Enemies[i]
		if e.Alive {
			checkTarget(e.Pos, e.Radius, e.Height)
		}
	}
	if b := state.Room.Boss; b != nil && b.Active && !b.Defeated {
		checkTarget(b.Pos, b.Radius, b.Height)
	}

	if hitEnemy {
		if bestDist <= 4.0 && state.Player.ActiveSlot == 1 {
			return crosshairMeleeRange
		}
		return crosshairEnemyAim
	}

	if state.Player.Stats.HasGrapple && state.Player.Grapple.Cooldown <= 0.05 && !state.Player.Grapple.Active {
		gRange := model.BaseGrappleRange * state.Player.Stats.GrappleRangeMult
		if gRange <= 0 {
			gRange = model.BaseGrappleRange
		}
		for i := range state.Room.Platforms {
			plat := &state.Room.Platforms[i]
			if plat.Broken {
				continue
			}
			c := plat.Bounds.Center()
			toP := c.Sub(camPos)
			proj := toP.Dot(camFwd)
			if proj > 2.5 && proj <= gRange {
				perp := math.Sqrt(math.Max(0, toP.LenSq()-proj*proj))
				if perp <= plat.Bounds.HalfSize().Len()+0.8 {
					return crosshairGrappleLock
				}
			}
		}
	}

	return crosshairNormal
}

// drawProjectedOverlays draws 3D-projected enemy HP bars and floating damage numbers.
func (r *Renderer) drawProjectedOverlays(screen *ebiten.Image, state *model.GameState3D) {
	p := r.pipe
	if state.Room != nil {
		for i := range state.Room.Enemies {
			e := &state.Room.Enemies[i]
			if !e.Alive || e.MaxHP <= 0 {
				continue
			}
			dist := e.Pos.Dist(p.CamPos)
			if e.HP >= e.MaxHP && dist > 22.0 {
				continue
			}
			sx, sy, depth, vis := p.ProjectPoint(e.Pos.Add(model.Vec3{Y: e.Height + 0.55}))
			if !vis || depth > 55.0 {
				continue
			}
			barW := float32(model.Clamp(620.0/depth, 30.0, 76.0))
			barH := float32(6)
			bx := float32(sx) - barW*0.5
			by := float32(sy) - barH
			frac := clamp01(e.HP / e.MaxHP)

			vector.FillRect(screen, bx-1, by-1, barW+2, barH+2, rgba(10, 12, 18, 210), false)
			fillCol := rgba(242, 68, 56, 255)
			if e.StunTimer > 0 {
				fillCol = rgba(255, 212, 56, 255)
			}
			vector.FillRect(screen, bx, by, barW*float32(frac), barH, fillCol, false)
		}
	}

	for i := range state.DamageNumbers {
		dn := &state.DamageNumbers[i]
		if dn.Life <= 0 || dn.MaxLife <= 0 {
			continue
		}
		sx, sy, depth, vis := p.ProjectPoint(dn.Pos)
		if !vis || depth > 70.0 {
			continue
		}
		alpha := clampU8(255.0 * clamp01(dn.Life/dn.MaxLife))
		clr := dn.Color
		if clr.A == 0 {
			clr = rgba(255, 240, 180, 255)
		}
		clr.A = alpha
		sz := FontSM
		if dn.Crit {
			sz = FontMD
		}
		DrawTextCenteredPT(screen, dn.Text, float32(sx), float32(sy), sz, true, clr)
	}
}

// drawHUD renders the clean, uncluttered, frosted-glass modern HUD during PhasePlaying.
func (r *Renderer) drawHUD(screen *ebiten.Image, state *model.GameState3D, items model.ItemSystem3D, theme BiomeTheme) {
	sw := float32(model.ScreenWidth)
	sh := float32(model.ScreenHeight)

	// 1. Subtle Lava Danger Edge Vignette only when lava is < 8.5m below player.
	if state.Room != nil && state.Player.Alive && state.Room.LavaGraceTimer <= 0 {
		distM := state.Player.Pos.Y - state.Room.EffectiveLavaY()
		if distM < 8.5 {
			danger := clamp01(1.0 - math.Max(0, distM)/8.5)
			pulse := 0.65 + 0.35*math.Sin(float64(state.TickCount)*0.24)
			alpha := clampU8(danger * pulse * 90.0)
			edgeCol := rgba(255, 58, 22, alpha)
			thick := float32(16 + 24*danger)
			vector.FillRect(screen, 0, 0, sw, thick, edgeCol, false)
			vector.FillRect(screen, 0, sh-thick, sw, thick, edgeCol, false)
			vector.FillRect(screen, 0, 0, thick, sh, edgeCol, false)
			vector.FillRect(screen, sw-thick, 0, thick, sh, edgeCol, false)
		}
	}

	// 2. Minimalist Dynamic Crosshair + Wall-Climb Stamina + Interact Pill.
	if state.Phase == model.PhasePlaying {
		r.drawCrosshair(screen, state, sw*0.5, sh*0.5)
	}
	r.drawWallClimbStamina(screen, state, sw*0.5, sh*0.5)

	if state.InteractPrompt != "" && state.Phase == model.PhasePlaying {
		pw, ph := MeasureTextPT(state.InteractPrompt, FontSM, true)
		boxW := pw + 30
		boxH := ph + 14
		bx := sw*0.5 - boxW*0.5
		by := sh*0.5 + 46
		drawGlassCard(screen, bx, by, boxW, boxH, glassBGStrong, withAlpha(uiAccentGold, 220))
		DrawTextCenteredPT(screen, state.InteractPrompt, sw*0.5, by+7, FontSM, true, rgba(255, 244, 206, 255))
	}

	// 3. Top-Left: Floor, Biome, Altitude, Coins.
	r.drawTopLeftHUD(screen, state, theme)

	// 4. Top-Center: Boss HP Bar + subtle Lava proximity alert pill (only within 20m or grace).
	topCenterY := float32(16)
	if state.Room != nil && state.Room.Boss != nil && state.Room.Boss.Active && !state.Room.Boss.Defeated {
		r.drawBossHPBar(screen, state.Room.Boss, sw, topCenterY)
		topCenterY += 74
	}
	r.drawLavaAlertPill(screen, state, sw, topCenterY)

	// 5. Top-Right: Compact Camera & Audio status pill (notifications slide in below it).
	r.drawTopRightStatusPill(screen, state, sw)

	// 6. Bottom-Left: HP Bar, Equipped Weapon Card (with 32x32 pixel-art icon), and Ability Chips.
	r.drawBottomLeftHUD(screen, state, items, sh)

	// 7. Bottom-Center: Isaac / Risk of Rain 2 style Pixel-Art Inventory Strip.
	r.drawBottomCenterInventory(screen, state, items, sw, sh)

	// 8. Sleek Mini Vertical Altimeter on right margin.
	r.drawMiniAltimeter(screen, state, sw, sh)
}

func (r *Renderer) drawCrosshair(screen *ebiten.Image, state *model.GameState3D, cx, cy float32) {
	kind := r.detectCrosshairState(state)
	clr := rgba(250, 252, 255, 230)
	gap := float32(6)
	arm := float32(6)

	switch kind {
	case crosshairEnemyAim:
		clr = rgba(255, 72, 56, 255)
		gap = 4
		arm = 8
	case crosshairMeleeRange:
		clr = rgba(255, 196, 52, 255)
		gap = 5
		arm = 9
	case crosshairGrappleLock:
		clr = uiAccentGold
		gap = 8
		arm = 7
	}

	shadow := rgba(8, 10, 16, 175)
	vector.StrokeLine(screen, cx-gap-arm, cy+1, cx-gap, cy+1, 2.5, shadow, false)
	vector.StrokeLine(screen, cx+gap, cy+1, cx+gap+arm, cy+1, 2.5, shadow, false)
	vector.StrokeLine(screen, cx+1, cy-gap-arm, cx+1, cy-gap, 2.5, shadow, false)
	vector.StrokeLine(screen, cx+1, cy+gap, cx+1, cy+gap+arm, 2.5, shadow, false)

	vector.StrokeLine(screen, cx-gap-arm, cy, cx-gap, cy, 1.8, clr, false)
	vector.StrokeLine(screen, cx+gap, cy, cx+gap+arm, cy, 1.8, clr, false)
	vector.StrokeLine(screen, cx, cy-gap-arm, cx, cy-gap, 1.8, clr, false)
	vector.StrokeLine(screen, cx, cy+gap, cx, cy+gap+arm, 1.8, clr, false)
	vector.FillRect(screen, cx-1.5, cy-1.5, 3, 3, clr, false)

	if kind == crosshairGrappleLock {
		b := float32(15)
		vector.StrokeRect(screen, cx-b, cy-b, b*2, b*2, 1.4, withAlpha(clr, 190), false)
	}
}

func (r *Renderer) drawWallClimbStamina(screen *ebiten.Image, state *model.GameState3D, cx, cy float32) {
	pl := state.Player
	maxStam := pl.MaxWallClimbStamina()
	if maxStam <= 0 {
		return
	}
	frac := clamp01(pl.WallClimbStamina / maxStam)
	if !pl.WallClimbing && frac >= 0.995 {
		return
	}
	gx := cx + 28
	gy := cy - 28
	gw := float32(8)
	gh := float32(56)

	drawGlassCard(screen, gx-2, gy-2, gw+4, gh+4, glassBG, glassBorder)
	barCol := rgba(72, 232, 148, 255)
	if frac < 0.30 {
		barCol = rgba(248, 72, 58, 255)
	} else if frac < 0.60 {
		barCol = rgba(255, 198, 52, 255)
	}
	fillH := gh * float32(frac)
	vector.FillRect(screen, gx, gy+gh-fillH, gw, fillH, barCol, false)
	DrawTextCenteredPT(screen, "PRESA", gx+gw*0.5, gy+gh+5, FontXS, true, barCol)
}

func (r *Renderer) drawTopLeftHUD(screen *ebiten.Image, state *model.GameState3D, theme BiomeTheme) {
	const pad float32 = 16
	const panelW float32 = 252
	const panelH float32 = 104

	drawGlassCard(screen, pad, pad, panelW, panelH, glassBG, withAlpha(theme.AccentColor, 130))
	vector.FillRect(screen, pad+1, pad+10, 3, panelH-20, theme.AccentColor, false)

	floorNum := state.FloorNumber
	if floorNum < 1 {
		floorNum = 1
	}
	biome := model.BiomeForFloor(floorNum)
	if state.Room != nil {
		biome = state.Room.Biome
	}

	x := pad + 14
	y := pad + 10
	DrawTextShadowPT(screen, fmt.Sprintf("Piano %d / %d", floorNum, model.TotalFloors), x, y, FontMD, true, uiTextPrimary)
	DrawTextRightPT(screen, formatTime(state.Stats.RunTimeSeconds), pad+panelW-12, y+2, FontXS, false, uiTextMuted)
	y += 24

	DrawTextShadowPT(screen, TruncateTextPT(biome.NameIT(), FontXS, false, panelW-26), x, y, FontXS, false, brighten(theme.AccentColor, 1.15))
	y += 20

	alt := state.CurrentAltitudeMeters()
	DrawTextShadowPT(screen, fmt.Sprintf("Altitudine: %.0f m", alt), x, y, FontXS, false, rgba(206, 222, 246, 240))
	y += 20

	DrawTextShadowPT(screen, fmt.Sprintf("Monete: %d", state.Player.Coins), x, y, FontSM, true, uiAccentGold)
}

func (r *Renderer) drawBossHPBar(screen *ebiten.Image, boss *model.Boss3D, sw, by float32) {
	barW := float32(460)
	barH := float32(16)
	bx := sw*0.5 - barW*0.5

	drawGlassCard(screen, bx-16, by, barW+32, 66, glassBGStrong, rgba(242, 74, 62, 185))

	name := boss.Name
	if name == "" {
		name = boss.BossType.NameIT()
	}
	header := fmt.Sprintf("%s  •  Fase %d", name, boss.Phase)
	if boss.ShieldActive {
		header += "  [SCUDO]"
	}
	DrawTextCenteredPT(screen, header, sw*0.5, by+8, FontSM, true, uiAccentGold)

	hpY := by + 32
	frac := boss.HPFraction()
	vector.FillRect(screen, bx, hpY, barW, barH, rgba(36, 18, 24, 245), false)
	fillCol := rgba(236, 52, 58, 255)
	if boss.ShieldActive {
		fillCol = uiAccentCyan
	}
	vector.FillRect(screen, bx, hpY, barW*float32(frac), barH, fillCol, false)
	vector.StrokeRect(screen, bx, hpY, barW, barH, 1.0, rgba(255, 224, 150, 180), false)
	DrawTextCenteredPT(screen, fmt.Sprintf("%.0f / %.0f", math.Max(0, boss.HP), boss.MaxHP), sw*0.5, hpY+1, FontXS, true, uiTextPrimary)
}

func (r *Renderer) drawLavaAlertPill(screen *ebiten.Image, state *model.GameState3D, sw, y float32) {
	if state.Room == nil || !state.Player.Alive {
		return
	}
	distM := state.Player.Pos.Y - state.Room.EffectiveLavaY()
	if state.Room.LavaGraceTimer <= 0 && distM > 20.0 {
		return
	}

	var txt string
	var accent color.RGBA
	if state.Room.LavaGraceTimer > 0 {
		txt = fmt.Sprintf("Grazia Lava: %.1fs", state.Room.LavaGraceTimer)
		accent = uiAccentCyan
	} else if distM < 8.0 {
		pulse := 0.5 + 0.5*math.Sin(float64(state.TickCount)*0.25)
		accent = lerpColor(rgba(255, 62, 42, 255), uiAccentGold, pulse)
		txt = fmt.Sprintf("PERICOLO LAVA  -%.1fm", math.Max(0, distM))
	} else {
		accent = rgba(255, 146, 54, 255)
		txt = fmt.Sprintf("Lava vicina  -%.1fm", math.Max(0, distM))
	}

	tw, th := MeasureTextPT(txt, FontXS, true)
	pw := tw + 26
	ph := th + 10
	px := sw*0.5 - pw*0.5
	drawGlassCard(screen, px, y, pw, ph, glassBGStrong, withAlpha(accent, 210))
	DrawTextCenteredPT(screen, txt, sw*0.5, y+5, FontXS, true, accent)
}

func (r *Renderer) drawTopRightStatusPill(screen *ebiten.Image, state *model.GameState3D, sw float32) {
	const pad float32 = 16
	camLabel := "[V] 1ª"
	if state.Camera.ThirdPerson {
		camLabel = "[V] 3ª"
	}
	audioLabel := "[M] Audio"
	if state.Muted {
		audioLabel = "[M] Muto"
	}
	txt := camLabel + "   •   " + audioLabel
	tw, th := MeasureTextPT(txt, FontXS, false)
	pw := tw + 22
	ph := th + 10
	px := sw - pad - pw
	drawGlassCard(screen, px, pad, pw, ph, glassBG, glassBorder)
	DrawTextCenteredPT(screen, txt, px+pw*0.5, pad+5, FontXS, false, uiTextMuted)
}

func (r *Renderer) drawBottomLeftHUD(screen *ebiten.Image, state *model.GameState3D, items model.ItemSystem3D, sh float32) {
	const pad float32 = 16
	pl := state.Player

	// 1. Equipped Weapon Card (with 32x32 Pixel-Art Weapon Icon + [1/2] toggle).
	weapW := float32(264)
	weapH := float32(54)
	wx := pad
	wy := sh - pad - weapH

	activeWeap := pl.ActiveWeapon()
	weapName, weapCol := weaponDisplayInfo(activeWeap, items)
	drawGlassCard(screen, wx, wy, weapW, weapH, glassBG, withAlpha(weapCol, 175))

	// 32x32 Pixel-art weapon icon in bordered slot.
	slotX := wx + 9
	slotY := wy + 9
	drawGlassCard(screen, slotX, slotY, 36, 36, rgba(18, 24, 38, 235), withAlpha(weapCol, 200))
	if icon := assets.GetWeaponIcon(activeWeap); icon != nil {
		drawIconImage(screen, icon, slotX+2, slotY+2, 32)
	}

	slotTag := "[1] Distanza  •  [2] Mischia"
	if pl.ActiveSlot == 1 {
		slotTag = "[2] Mischia  •  [1] Distanza"
	}
	DrawTextShadowPT(screen, TruncateTextPT(weapName, FontSM, true, weapW-62), wx+54, wy+8, FontSM, true, uiTextPrimary)
	DrawTextShadowPT(screen, slotTag, wx+54, wy+30, FontXS, false, uiTextMuted)

	// 2. Smooth HP Bar card right above the weapon card.
	hpW := weapW
	hpH := float32(46)
	hx := pad
	hy := wy - hpH - 8
	drawGlassCard(screen, hx, hy, hpW, hpH, glassBG, glassBorder)

	maxHP := pl.MaxHP
	if maxHP <= 0 {
		maxHP = model.BaseMaxHP
	}
	hpFrac := clamp01(pl.HP / maxHP)
	hpCol := rgba(68, 224, 132, 255)
	if hpFrac < 0.30 {
		hpCol = rgba(245, 66, 56, 255)
	} else if hpFrac < 0.60 {
		hpCol = rgba(252, 188, 48, 255)
	}

	DrawTextShadowPT(screen, fmt.Sprintf("HP  %.0f / %.0f", math.Max(0, pl.HP), maxHP), hx+12, hy+6, FontXS, true, uiTextPrimary)
	if pl.ShieldCharges > 0 {
		DrawTextRightPT(screen, fmt.Sprintf("Scudo x%d", pl.ShieldCharges), hx+hpW-12, hy+6, FontXS, true, uiAccentCyan)
	} else if pl.Stats.PhoenixRevives > 0 && !pl.PhoenixUsed {
		DrawTextRightPT(screen, "Fenice", hx+hpW-12, hy+6, FontXS, true, rgba(255, 168, 52, 255))
	}

	barX := hx + 12
	barY := hy + 26
	barW := hpW - 24
	barH := float32(11)
	vector.FillRect(screen, barX, barY, barW, barH, rgba(30, 36, 52, 245), false)
	vector.FillRect(screen, barX, barY, barW*float32(hpFrac), barH, hpCol, false)
	vector.StrokeRect(screen, barX, barY, barW, barH, 1.0, rgba(220, 232, 248, 90), false)

	// 3. Compact Ability Cooldown chips stacked cleanly above HP bar.
	ay := hy - 30
	drawChip := func(name, key string, cd, maxCD float64, active bool, clr color.RGBA) {
		if ay < 140 {
			return
		}
		chipW := float32(198)
		chipH := float32(24)
		drawGlassCard(screen, hx, ay, chipW, chipH, glassBG, withAlpha(clr, 175))
		fillFrac := 1.0
		if maxCD > 0 && cd > 0 {
			fillFrac = clamp01(1.0 - cd/maxCD)
		}
		alpha := uint8(65)
		if fillFrac >= 0.999 || active {
			alpha = 125
		}
		vector.FillRect(screen, hx+1, ay+1, (chipW-2)*float32(fillFrac), chipH-2, withAlpha(clr, alpha), false)
		DrawTextShadowPT(screen, name, hx+9, ay+4, FontXS, true, uiTextPrimary)
		status := key
		if cd > 0.05 {
			status = fmt.Sprintf("%.1fs", cd)
		} else if active {
			status = "ATTIVO"
		}
		DrawTextRightPT(screen, status, hx+chipW-9, ay+4, FontXS, false, uiTextPrimary)
		ay -= chipH + 5
	}

	if pl.Stats.HasGrapple {
		drawChip("Rampino", "F/MMB", pl.Grapple.Cooldown, model.BaseGrappleCooldown*pl.Stats.CooldownMult, pl.Grapple.Active, uiAccentGold)
	}
	if pl.Stats.HasParachute {
		drawChip("Paracadute", "SPAZIO", 0, 1, pl.ParachuteOpen, uiAccentCyan)
	}
	if pl.Stats.HasAirDash {
		drawChip("Scatto", "SHIFT", pl.DashCooldown, model.BaseAirDashCooldown*pl.Stats.CooldownMult, pl.DashTimer > 0, rgba(76, 168, 255, 255))
	}
	if pl.Stats.HasJetpack {
		drawChip("Propulsore", "SPAZIO", pl.Stats.JetpackFuelMax-pl.JetpackFuel, pl.Stats.JetpackFuelMax, false, rgba(255, 134, 52, 255))
	}
	if pl.Stats.HasBlink {
		drawChip("Lampo", "SHIFT", pl.BlinkCooldown, model.BaseBlinkCooldown*pl.Stats.CooldownMult, false, rgba(196, 102, 255, 255))
	}
}

// drawBottomCenterInventory renders the Isaac / Risk of Rain 2 style horizontal Pixel-Art Inventory Strip.
func (r *Renderer) drawBottomCenterInventory(screen *ebiten.Image, state *model.GameState3D, items model.ItemSystem3D, sw, sh float32) {
	order := state.Player.ItemOrder
	if len(order) == 0 {
		return
	}
	const slotSize float32 = 40
	const gap float32 = 6
	const maxVisible = 12

	shown := len(order)
	extra := 0
	if shown > maxVisible {
		extra = shown - maxVisible
		shown = maxVisible
	}

	totalSlots := shown
	if extra > 0 {
		totalSlots++
	}
	stripW := float32(totalSlots)*slotSize + float32(totalSlots-1)*gap + 14
	stripH := slotSize + 12
	sx := sw*0.5 - stripW*0.5
	sy := sh - 16 - stripH

	drawGlassCard(screen, sx, sy, stripW, stripH, glassBG, glassBorder)

	for i := 0; i < shown; i++ {
		id := order[i]
		count := state.Player.Inventory[id]
		rc := rarityForItem(id, items).Color()
		bx := sx + 7 + float32(i)*(slotSize+gap)
		by := sy + 6

		drawGlassCard(screen, bx, by, slotSize, slotSize, rgba(16, 22, 34, 230), withAlpha(rc, 225))
		if icon := assets.GetItemIcon(id); icon != nil {
			drawIconImage(screen, icon, bx+4, by+4, 32)
		}
		if count > 1 {
			badge := fmt.Sprintf("x%d", count)
			bw, _ := MeasureTextPT(badge, FontXS, true)
			vector.FillRect(screen, bx+slotSize-bw-5, by+slotSize-15, bw+4, 14, rgba(8, 10, 16, 220), false)
			DrawTextRightPT(screen, badge, bx+slotSize-2, by+slotSize-15, FontXS, true, rc)
		}
	}

	if extra > 0 {
		bx := sx + 7 + float32(shown)*(slotSize+gap)
		by := sy + 6
		drawGlassCard(screen, bx, by, slotSize, slotSize, rgba(20, 26, 40, 225), glassBorder)
		DrawTextCenteredPT(screen, fmt.Sprintf("+%d", extra), bx+slotSize*0.5, by+12, FontXS, true, uiTextMuted)
	}
}

func (r *Renderer) drawMiniAltimeter(screen *ebiten.Image, state *model.GameState3D, sw, sh float32) {
	if state.Room == nil {
		return
	}
	const pad float32 = 16
	altW := float32(12)
	altH := float32(150)
	altX := sw - pad - altW
	altY := sh - pad - altH

	drawGlassCard(screen, altX, altY, altW, altH, glassBG, glassBorder)
	roomH := state.Room.Height
	if roomH <= 0 {
		roomH = model.RoomHeight
	}
	lavaFrac := clamp01(state.Room.EffectiveLavaY() / roomH)
	if lavaFrac > 0 {
		lh := (altH - 2) * float32(lavaFrac)
		vector.FillRect(screen, altX+1, altY+altH-1-lh, altW-2, lh, rgba(242, 72, 24, 225), false)
		vector.FillRect(screen, altX+1, altY+altH-1-lh, altW-2, 2, uiAccentGold, false)
	}
	exitFrac := clamp01(state.Room.ExitPortal.Pos.Y / roomH)
	ey := altY + altH - altH*float32(exitFrac)
	exitCol := uiAccentGold
	if state.Room.ExitPortal.Locked {
		exitCol = rgba(242, 56, 56, 255)
	}
	vector.FillRect(screen, altX+2, ey-2, altW-4, 4, exitCol, false)

	pFrac := clamp01(state.Player.Pos.Y / roomH)
	py := altY + altH - altH*float32(pFrac)
	vector.FillRect(screen, altX-2, py-2, altW+4, 4, uiTextPrimary, false)
	DrawTextRightPT(screen, fmt.Sprintf("%.0fm", state.Player.Pos.Y), altX-6, py-7, FontXS, false, uiTextPrimary)
}

func weaponDisplayInfo(id model.WeaponID, items model.ItemSystem3D) (string, color.RGBA) {
	if items != nil {
		if def, ok := items.GetWeapon(id); ok {
			col := def.Color
			if col.A == 0 {
				col = rgba(84, 228, 255, 255)
			}
			return def.NameIT, col
		}
	}
	switch id {
	case model.WeaponKineticBlade:
		return "Lama Cinetica", rgba(84, 238, 255, 255)
	case model.WeaponGravityHammer:
		return "Martello Gravitazionale", rgba(198, 92, 255, 255)
	case model.WeaponPulseGauntlets:
		return "Guanti ad Impulso", rgba(255, 156, 52, 255)
	case model.WeaponScatterCannon:
		return "Cannone a Rosa", rgba(255, 136, 48, 255)
	case model.WeaponRailCarbine:
		return "Carabina a Rotaia", rgba(72, 214, 255, 255)
	default:
		return "Pistola a Schegge", rgba(68, 224, 255, 255)
	}
}

func rarityForItem(id model.ItemID, items model.ItemSystem3D) model.Rarity {
	if items != nil {
		if def, ok := items.GetItem(id); ok {
			return def.Rarity
		}
	}
	for _, entry := range fallbackItemCatalog {
		if entry.ID == id {
			return entry.Rarity
		}
	}
	return model.RarityCommon
}

// matchNotificationItemIcon finds a matching item icon if the notification references a known item name.
func matchNotificationItemIcon(n model.Notification, items model.ItemSystem3D) *ebiten.Image {
	hay := strings.ToLower(n.Title + " " + n.Subtitle)
	if items != nil {
		for _, def := range items.Catalog() {
			if def.NameIT != "" && strings.Contains(hay, strings.ToLower(def.NameIT)) {
				return assets.GetItemIcon(def.ID)
			}
		}
		for _, wdef := range items.Weapons() {
			if wdef.NameIT != "" && strings.Contains(hay, strings.ToLower(wdef.NameIT)) {
				return assets.GetWeaponIcon(wdef.ID)
			}
		}
	}
	for _, def := range fallbackItemCatalog {
		if strings.Contains(hay, strings.ToLower(def.NameIT)) {
			return assets.GetItemIcon(def.ID)
		}
	}
	return nil
}

// drawNotifications renders modern top-right slide-in toast notifications (with pixel-art icon when relevant).
func (r *Renderer) drawNotifications(screen *ebiten.Image, state *model.GameState3D, items model.ItemSystem3D) {
	if len(state.Notifications) == 0 {
		return
	}
	sw := float32(model.ScreenWidth)
	const pad float32 = 16
	const boxW float32 = 318
	const boxH float32 = 54
	y := float32(52)

	maxShow := 3
	start := len(state.Notifications) - maxShow
	if start < 0 {
		start = 0
	}
	for i := start; i < len(state.Notifications); i++ {
		n := state.Notifications[i]
		alpha := 1.0
		if n.Timer < 0.45 {
			alpha = clamp01(n.Timer / 0.45)
		}
		// Subtle slide-in from right edge on spawn.
		elapsed := n.MaxTimer - n.Timer
		slideOff := float32(0)
		if elapsed < 0.18 && n.MaxTimer > 0 {
			u := 1.0 - clamp01(elapsed/0.18)
			slideOff = float32(u*u) * 44.0
		}

		a := clampU8(alpha * 255)
		bx := sw - pad - boxW + slideOff
		clr := n.Color
		if clr.A == 0 {
			clr = uiAccentGold
		}

		drawGlassCard(screen, bx, y, boxW, boxH, rgba(12, 16, 26, clampU8(alpha*220)), withAlpha(clr, clampU8(alpha*210)))
		vector.FillRect(screen, bx+1, y+6, 3, boxH-12, withAlpha(clr, a), false)

		icon := matchNotificationItemIcon(n, items)
		textX := bx + 14
		maxTextW := boxW - 24
		if icon != nil {
			drawGlassCard(screen, bx+10, y+9, 36, 36, rgba(18, 24, 38, clampU8(alpha*230)), withAlpha(clr, clampU8(alpha*200)))
			drawIconImage(screen, icon, bx+12, y+11, 32)
			textX = bx + 54
			maxTextW = boxW - 64
		}

		DrawTextShadowPT(screen, TruncateTextPT(n.Title, FontSM, true, maxTextW), textX, y+8, FontSM, true, withAlpha(clr, a))
		if n.Subtitle != "" {
			DrawTextShadowPT(screen, TruncateTextPT(n.Subtitle, FontXS, false, maxTextW), textX, y+29, FontXS, false, rgba(224, 234, 248, a))
		}
		y += boxH + 8
	}
}

// ensurePreviewRoom creates a lightweight, scenic showcase tower room for the live orbiting
// 3D Home Page background when state.Room is nil.
func (r *Renderer) ensurePreviewRoom() *model.FloorRoom3D {
	if r.previewRoom != nil {
		return r.previewRoom
	}
	room := &model.FloorRoom3D{
		Floor:      1,
		Biome:      model.BiomeStoneFoundations,
		HalfWidth:  model.RoomHalfWidth,
		Height:     model.RoomHeight,
		LavaY:      1.0,
		ExitPortal: model.ExitPortal3D{Pos: model.Vec3{X: 0, Y: 22.5, Z: 0}, Radius: 2.0},
	}
	// Ascending spiral of beveled platforms.
	for i := 0; i < 10; i++ {
		ang := float64(i) * 0.72
		rad := 7.0 + float64(i%3)*1.8
		py := 5.0 + float64(i)*2.0
		pt := model.PlatformNormal
		if i == 3 {
			pt = model.PlatformBounce
		} else if i == 6 {
			pt = model.PlatformIce
		}
		room.Platforms = append(room.Platforms, model.Platform3D{
			ID:         i + 1,
			Bounds:     model.AABB3FromCenterSize(model.Vec3{X: math.Cos(ang) * rad, Y: py, Z: math.Sin(ang) * rad}, model.Vec3{X: 4.4, Y: 0.7, Z: 4.4}),
			Type:       pt,
			OnMainPath: true,
		})
	}
	// Central showcase platform at Y=12 with Slot Machine, Chest & Idol.
	room.Platforms = append(room.Platforms, model.Platform3D{
		ID:         20,
		Bounds:     model.AABB3FromCenterSize(model.Vec3{X: 0, Y: 11.5, Z: 0}, model.Vec3{X: 8.5, Y: 0.8, Z: 8.5}),
		Type:       model.PlatformNormal,
		OnMainPath: true,
	})
	room.Chests = []model.LootChest{
		{ID: 1, Pos: model.Vec3{X: -2.6, Y: 11.9, Z: 1.5}, Yaw: 0.5, GuaranteedMinRarity: model.RarityUltraRare},
	}
	room.SlotMachines = []model.SlotMachine{
		{ID: 2, Pos: model.Vec3{X: 2.6, Y: 11.9, Z: 1.2}, Yaw: -0.4, MaxUses: model.SlotMaxUses},
	}
	room.Idols = []model.ParkourIdol{
		{ID: 3, Pos: model.Vec3{X: 0, Y: 11.9, Z: -2.4}, BobPhase: 0.4},
	}
	room.Obstacles = []model.Obstacle3D{
		{ID: 1, Type: model.ObstacleSweeper, Anchor: model.Vec3{X: 0, Y: 16.5, Z: 0}, Size: model.Vec3{X: 4.2, Y: 0.24, Z: 0.24}, Phase: 0.6, Active: true},
		{ID: 2, Type: model.ObstacleUpdraft, Anchor: model.Vec3{X: -6.5, Y: 8.0, Z: -5.5}, Size: model.Vec3{X: 2.2, Y: 11.0, Z: 2.2}, Active: true},
		{ID: 3, Type: model.ObstacleBumper, Anchor: model.Vec3{X: 6.5, Y: 15.0, Z: -5.0}, Pos: model.Vec3{X: 6.5, Y: 15.0, Z: -5.0}, Size: model.Vec3{X: 1.0, Y: 1.0, Z: 1.0}, Active: true},
	}
	r.previewRoom = room
	return room
}

// drawTitleBackground3D renders a live gently-orbiting 3D preview of the tower room behind the Home Page.
func (r *Renderer) drawTitleBackground3D(screen *ebiten.Image, state *model.GameState3D) {
	room := state.Room
	if room == nil {
		room = r.ensurePreviewRoom()
	}
	t := float64(state.TickCount) / 60.0
	room.ElapsedTime = t
	if len(room.Obstacles) > 0 && room.Obstacles[0].Type == model.ObstacleSweeper {
		room.Obstacles[0].Phase = t * 0.9
	}

	theme := ThemeForBiome(room.Biome)
	screen.Fill(theme.FogColor)
	vector.FillRect(screen, 0, 0, float32(model.ScreenWidth), float32(model.ScreenHeight)*0.45, withAlpha(theme.SkyTopColor, 130), false)

	ang := t * 0.22
	camPos := model.Vec3{
		X: math.Sin(ang) * 15.5,
		Y: 16.5 + 1.8*math.Sin(t*0.35),
		Z: math.Cos(ang) * 15.5,
	}
	lookAt := model.Vec3{X: 0, Y: 13.0, Z: 0}
	toCenter := lookAt.Sub(camPos)
	horiz := math.Sqrt(toCenter.X*toCenter.X + toCenter.Z*toCenter.Z)
	yaw := math.Atan2(toCenter.X, -toCenter.Z)
	pitch := math.Atan2(toCenter.Y, horiz)

	cam := model.DefaultCamera3D()
	cam.Pos = camPos
	cam.Yaw = yaw
	cam.Pitch = pitch
	cam.FOVDeg = 68.0

	p := r.pipe
	p.Reset()
	p.SetEnvironment(room.Biome, room.EffectiveLavaY())
	p.SetCamera(cam, state.TickCount)

	previewState := &model.GameState3D{
		FloorNumber: room.Floor,
		Room:        room,
		Camera:      cam,
		TickCount:   state.TickCount,
	}
	r.drawWorld3D(previewState)
	r.drawEntities3D(previewState)
	p.Flush(screen, r.ensureWhiteTex())

	// Sleek dark glass gradient veil over the live 3D tower preview.
	sw := float32(model.ScreenWidth)
	sh := float32(model.ScreenHeight)
	vector.FillRect(screen, 0, 0, sw, sh, rgba(8, 12, 22, 152), false)
	vector.FillRect(screen, 0, 0, sw, sh*0.32, rgba(6, 10, 18, 86), false)
	vector.FillRect(screen, 0, sh*0.72, sw, sh*0.28, rgba(24, 10, 10, 96), false)
}

func (r *Renderer) drawTitleScreen(screen *ebiten.Image, state *model.GameState3D, items model.ItemSystem3D) {
	// Live orbiting 3D tower preview backdrop!
	r.drawTitleBackground3D(screen, state)

	switch state.MenuScreen {
	case model.MenuControls:
		r.drawMenuControls(screen, state)
	case model.MenuCompendium:
		r.drawMenuCompendium(screen, state, items)
	default:
		r.drawMenuMain(screen, state)
	}
}

func (r *Renderer) drawMenuMain(screen *ebiten.Image, state *model.GameState3D) {
	sw := float32(model.ScreenWidth)
	sh := float32(model.ScreenHeight)
	cx := sw * 0.5

	// Hero Title Block.
	DrawTextCenteredPT(screen, "THE BABEL TOWER", cx, 104, FontTitle, true, rgba(255, 248, 236, 255))
	DrawTextCenteredPT(screen, "Roguelike Parkour 3D", cx, 174, FontLG, false, uiAccentGold)
	DrawTextCenteredPT(screen, "100 Piani  •  5 Boss  •  Sfuggi alla Lava", cx, 214, FontSM, false, uiTextMuted)

	// Accent divider line.
	vector.FillRect(screen, cx-120, 254, 240, 2, withAlpha(uiAccentWarm, 210), false)

	// 4 Clickable Hover-Responsive Glass Buttons.
	btns := menuButtonsForState(state)
	for i, b := range btns {
		drawMenuButton(screen, b, state.MenuHoveredBtn == i)
	}

	// Session record pill if available.
	if state.Stats.BestFloor > 0 {
		bestTxt := fmt.Sprintf("Record Sessione: Piano %d  (%.0f m)", state.Stats.BestFloor, state.Stats.BestAltitudeMeters)
		tw, th := MeasureTextPT(bestTxt, FontSM, true)
		pw := tw + 30
		ph := th + 12
		drawGlassCard(screen, cx-pw*0.5, sh-106, pw, ph, glassBG, withAlpha(uiAccentCyan, 160))
		DrawTextCenteredPT(screen, bestTxt, cx, sh-100, FontSM, true, uiAccentCyan)
	}

	DrawTextCenteredPT(screen, "Clicca un pulsante o premi [INVIO] per iniziare", cx, sh-42, FontXS, false, uiTextMuted)
}

func (r *Renderer) drawMenuControls(screen *ebiten.Image, state *model.GameState3D) {
	sw := float32(model.ScreenWidth)
	cx := sw * 0.5

	DrawTextCenteredPT(screen, "COMANDI E MECCANICHE", cx, 42, FontXL, true, uiTextPrimary)
	DrawTextCenteredPT(screen, "Padroneggia il parkour verticale, il combattimento 3D e i rischi RNG", cx, 90, FontSM, false, uiTextMuted)

	cardW := float32(940)
	cardH := float32(470)
	cardX := cx - cardW*0.5
	cardY := float32(130)
	drawGlassCard(screen, cardX, cardY, cardW, cardH, glassBGStrong, withAlpha(uiAccentCyan, 120))

	colW := cardW*0.5 - 42
	leftX := cardX + 32
	rightX := cx + 18

	// Left Column: Movimento & Parkour
	DrawTextShadowPT(screen, "MOVIMENTO & PARKOUR", leftX, cardY+24, FontMD, true, uiAccentGold)
	vector.FillRect(screen, leftX, cardY+50, colW, 1.5, withAlpha(uiAccentGold, 120), false)

	leftRows := [][2]string{
		{"WASD", "Movimento 3D"},
		{"Mouse", "Visuale libera 360°"},
		{"Spazio", "Salto / Doppio Salto / Wall-Jump"},
		{"W + Spazio", "Arrampicata su pareti lisce"},
		{"Bordo Piattaforma", "Aggrapparsi e Scavalcare (Mantle)"},
		{"Shift", "Corsa / Scatto Aereo (se sbloccato)"},
		{"Ctrl / C", "Scivolata cinetica (Slide)"},
		{"Spazio (in aria)", "Paracadute / Propulsore"},
	}
	ly := cardY + 68
	for _, row := range leftRows {
		DrawTextShadowPT(screen, row[0], leftX, ly, FontSM, true, uiAccentCyan)
		DrawTextRightPT(screen, row[1], leftX+colW, ly, FontSM, false, uiTextPrimary)
		ly += 44
	}

	// Right Column: Combattimento, RNG & Telecamera
	DrawTextShadowPT(screen, "COMBATTIMENTO, RNG & VISUALE", rightX, cardY+24, FontMD, true, uiAccentWarm)
	vector.FillRect(screen, rightX, cardY+50, colW, 1.5, withAlpha(uiAccentWarm, 120), false)

	rightRows := [][2]string{
		{"Click Sinistro", "Spara / Attacca con arma attiva"},
		{"Click Destro", "Attacco Mischia rapido"},
		{"1 / 2", "Cambia Arma (Distanza / Mischia)"},
		{"E", "Apri Casse, Slot (max 3 tiri), Idoli"},
		{"Q / Rotella", "Cambia puntata Slot (10–1000)"},
		{"F / Click Centrale", "Rampino 3D (se sbloccato)"},
		{"V", "Cambia visuale 1ª / 3ª Persona"},
		{"ESC / M", "Pausa  •  Attiva/Disattiva Audio"},
	}
	ry := cardY + 68
	for _, row := range rightRows {
		DrawTextShadowPT(screen, row[0], rightX, ry, FontSM, true, uiAccentGold)
		DrawTextRightPT(screen, row[1], rightX+colW, ry, FontSM, false, uiTextPrimary)
		ry += 44
	}

	// Clickable INDIETRO button.
	btns := menuButtonsForState(state)
	for i, b := range btns {
		drawMenuButton(screen, b, state.MenuHoveredBtn == i)
	}
}

func (r *Renderer) drawMenuCompendium(screen *ebiten.Image, state *model.GameState3D, items model.ItemSystem3D) {
	sw := float32(model.ScreenWidth)
	sh := float32(model.ScreenHeight)
	cx := sw * 0.5

	DrawTextCenteredPT(screen, "COMPENDIO OGGETTI & ARMI", cx, 22, FontXL, true, uiTextPrimary)

	// Gather full 28-item catalog and 6-weapon catalog (always populated even if items == nil).
	var itemList []model.ItemDef
	if items != nil {
		itemList = items.Catalog()
	}
	if len(itemList) == 0 {
		itemList = fallbackItemCatalog
	}

	var weapList []model.WeaponDef
	if items != nil {
		weapList = items.Weapons()
	}
	if len(weapList) == 0 {
		weapList = fallbackWeaponCatalog
	}

	mx, my := ebiten.CursorPosition()
	fmx, fmy := float32(mx), float32(my)

	var hoverTitle, hoverDesc, hoverTag string
	var hoverCol color.RGBA

	// Panel 1: 28 Collectible Items (7 columns x 4 rows).
	const cols = 7
	const cardW float32 = 154
	const cardH float32 = 72
	const gapX float32 = 10
	const gapY float32 = 9
	gridW := float32(cols)*cardW + float32(cols-1)*gapX
	startX := cx - gridW*0.5
	startY := float32(76)

	DrawTextShadowPT(screen, fmt.Sprintf("OGGETTI POTENZIAMENTO (%d)", len(itemList)), startX, startY-22, FontXS, true, uiAccentGold)

	for i, def := range itemList {
		col := i % cols
		row := i / cols
		if row >= 4 {
			break
		}
		x := startX + float32(col)*(cardW+gapX)
		y := startY + float32(row)*(cardH+gapY)
		rc := def.Rarity.Color()
		hovered := fmx >= x && fmx <= x+cardW && fmy >= y && fmy <= y+cardH

		bg := rgba(14, 20, 32, 220)
		border := withAlpha(rc, 160)
		if hovered {
			bg = rgba(26, 36, 58, 244)
			border = rc
			hoverTitle = def.NameIT
			hoverDesc = def.Description
			hoverTag = def.Rarity.String()
			hoverCol = rc
		}
		drawGlassCard(screen, x, y, cardW, cardH, bg, border)

		// 32x32 Pixel-Art Item Icon.
		drawGlassCard(screen, x+8, y+18, 36, 36, rgba(10, 14, 22, 235), withAlpha(rc, 210))
		if icon := assets.GetItemIcon(def.ID); icon != nil {
			drawIconImage(screen, icon, x+10, y+20, 32)
		}

		DrawTextShadowPT(screen, TruncateTextPT(def.NameIT, FontXS, true, cardW-54), x+50, y+14, FontXS, true, uiTextPrimary)
		DrawTextShadowPT(screen, def.Rarity.String(), x+50, y+36, FontXS, false, rc)
	}

	// Panel 2: 6 Weapons Row (6 columns x 1 row).
	weapY := startY + 4*(cardH+gapY) + 28
	const wCols = 6
	wCardW := (gridW - float32(wCols-1)*gapX) / float32(wCols)
	const wCardH float32 = 66

	DrawTextShadowPT(screen, fmt.Sprintf("ARMI (%d)", len(weapList)), startX, weapY-22, FontXS, true, uiAccentCyan)

	for i, wdef := range weapList {
		if i >= wCols {
			break
		}
		x := startX + float32(i)*(wCardW+gapX)
		y := weapY
		wc := wdef.Color
		if wc.A == 0 {
			wc = uiAccentCyan
		}
		hovered := fmx >= x && fmx <= x+wCardW && fmy >= y && fmy <= y+wCardH
		bg := rgba(14, 20, 32, 220)
		border := withAlpha(wc, 165)
		if hovered {
			bg = rgba(26, 36, 58, 244)
			border = wc
			hoverTitle = wdef.NameIT
			hoverDesc = wdef.Description
			if wdef.Category == model.WeaponMelee {
				hoverTag = "Arma Mischia"
			} else {
				hoverTag = "Arma Distanza"
			}
			hoverCol = wc
		}
		drawGlassCard(screen, x, y, wCardW, wCardH, bg, border)
		drawGlassCard(screen, x+8, y+15, 36, 36, rgba(10, 14, 22, 235), withAlpha(wc, 210))
		if icon := assets.GetWeaponIcon(wdef.ID); icon != nil {
			drawIconImage(screen, icon, x+10, y+17, 32)
		}
		DrawTextShadowPT(screen, TruncateTextPT(wdef.NameIT, FontXS, true, wCardW-54), x+50, y+14, FontXS, true, uiTextPrimary)
		cat := "Distanza"
		if wdef.Category == model.WeaponMelee {
			cat = "Mischia"
		}
		DrawTextShadowPT(screen, cat, x+50, y+34, FontXS, false, wc)
	}

	// Hover Tooltip Strip above INDIETRO button.
	tipY := weapY + wCardH + 14
	tipH := float32(52)
	if tipY+tipH > sh-76 {
		tipY = sh - 76 - tipH
	}
	if hoverTitle != "" {
		drawGlassCard(screen, startX, tipY, gridW, tipH, glassBGStrong, withAlpha(hoverCol, 215))
		DrawTextShadowPT(screen, hoverTitle+"  ["+hoverTag+"]", startX+16, tipY+8, FontSM, true, hoverCol)
		DrawTextShadowPT(screen, TruncateTextPT(hoverDesc, FontXS, false, gridW-32), startX+16, tipY+30, FontXS, false, uiTextPrimary)
	} else {
		drawGlassCard(screen, startX, tipY, gridW, tipH, glassBG, glassBorder)
		DrawTextCenteredPT(screen, "Passa il cursore su un oggetto o un'arma per leggerne l'effetto", cx, tipY+17, FontSM, false, uiTextMuted)
	}

	// Clickable INDIETRO button.
	btns := menuButtonsForState(state)
	for i, b := range btns {
		drawMenuButton(screen, b, state.MenuHoveredBtn == i)
	}
}

func (r *Renderer) drawFloorTransition(screen *ebiten.Image, state *model.GameState3D) {
	sw := float32(model.ScreenWidth)
	sh := float32(model.ScreenHeight)
	cx := sw * 0.5
	cy := sh * 0.5

	vector.FillRect(screen, 0, cy-82, sw, 164, rgba(10, 14, 24, 228), false)
	vector.StrokeLine(screen, 0, cy-82, sw, cy-82, 1.5, uiAccentGold, false)
	vector.StrokeLine(screen, 0, cy+82, sw, cy+82, 1.5, uiAccentGold, false)

	biome := model.BiomeForFloor(state.FloorNumber)
	if state.Room != nil {
		biome = state.Room.Biome
	}
	DrawTextCenteredPT(screen, fmt.Sprintf("PIANO %d / %d", state.FloorNumber, model.TotalFloors), cx, cy-54, FontXL, true, uiAccentGold)
	DrawTextCenteredPT(screen, biome.NameIT(), cx, cy+2, FontLG, false, uiTextPrimary)
	if model.IsBossFloor(state.FloorNumber) {
		bossName := model.BossTypeForFloor(state.FloorNumber).NameIT()
		DrawTextCenteredPT(screen, "BOSS DEL PIANO: "+bossName, cx, cy+42, FontMD, true, rgba(255, 82, 68, 255))
	}
}

func (r *Renderer) drawPauseOverlay(screen *ebiten.Image, state *model.GameState3D) {
	sw := float32(model.ScreenWidth)
	sh := float32(model.ScreenHeight)
	cx := sw * 0.5
	cy := sh * 0.5

	vector.FillRect(screen, 0, 0, sw, sh, rgba(8, 12, 22, 178), false)
	boxW := float32(380)
	boxH := float32(316)
	drawGlassCard(screen, cx-boxW*0.5, cy-boxH*0.5, boxW, boxH, glassBGStrong, withAlpha(uiAccentGold, 185))

	DrawTextCenteredPT(screen, "PAUSA", cx, cy-130, FontXL, true, uiAccentGold)

	btns := menuButtonsForState(state)
	for i, b := range btns {
		drawMenuButton(screen, b, state.MenuHoveredBtn == i)
	}
	DrawTextCenteredPT(screen, "[ESC] Riprendi  •  [V] Visuale  •  [M] Audio", cx, cy+boxH*0.5-26, FontXS, false, uiTextMuted)
}

func (r *Renderer) drawEndScreen(screen *ebiten.Image, state *model.GameState3D, victory bool) {
	sw := float32(model.ScreenWidth)
	sh := float32(model.ScreenHeight)
	cx := sw * 0.5

	vector.FillRect(screen, 0, 0, sw, sh, rgba(8, 12, 22, 212), false)

	cardW := float32(620)
	cardH := float32(510)
	cardX := cx - cardW*0.5
	cardY := float32(106)

	accent := rgba(242, 72, 58, 255)
	title := "SCALATA TERMINATA"
	subtitle := state.Stats.DeathCauseIT
	if subtitle == "" {
		subtitle = "Inghiottito dalla Torre di Babele"
	}
	if victory {
		accent = uiAccentGold
		title = "VITTORIA! VETTA DI BABELE"
		subtitle = "Hai conquistato tutti i 100 piani e i 10.000 metri!"
	}

	drawGlassCard(screen, cardX, cardY, cardW, cardH, glassBGStrong, withAlpha(accent, 220))

	DrawTextCenteredPT(screen, title, cx, cardY+22, FontXL, true, accent)
	DrawTextCenteredPT(screen, TruncateTextPT(subtitle, FontSM, false, cardW-48), cx, cardY+72, FontSM, false, uiTextPrimary)
	vector.FillRect(screen, cardX+36, cardY+104, cardW-72, 1.5, rgba(160, 180, 214, 70), false)

	rows := [][2]string{
		{"Piano Raggiunto", fmt.Sprintf("%d / %d", state.FloorNumber, model.TotalFloors)},
		{"Altitudine Massima", fmt.Sprintf("%.0f m", state.Stats.MaxAltitudeMeters)},
		{"Tempo Totale", formatTime(state.Stats.RunTimeSeconds)},
		{"Nemici Sconfitti", fmt.Sprintf("%d", state.Stats.EnemiesKilled)},
		{"Boss Abbattuti", fmt.Sprintf("%d / 5", state.Stats.BossesDefeated)},
		{"Monete Guadagnate", fmt.Sprintf("%d", state.Stats.CoinsEarned)},
		{"Oggetti / Sinergie", fmt.Sprintf("%d / %d", state.Stats.TotalItemsCollected, state.Stats.SynergiesUnlocked)},
		{"Casse / Slot / Idoli", fmt.Sprintf("%d / %d / %d", state.Stats.ChestsOpened, state.Stats.SlotsSpun, state.Stats.IdolsActivated)},
		{"Record Sessione", fmt.Sprintf("Piano %d (%.0f m)", state.Stats.BestFloor, state.Stats.BestAltitudeMeters)},
	}

	ry := cardY + 120
	for _, row := range rows {
		DrawTextShadowPT(screen, row[0], cardX+48, ry, FontSM, false, uiTextMuted)
		DrawTextRightPT(screen, row[1], cardX+cardW-48, ry, FontSM, true, uiTextPrimary)
		ry += 34
	}

	// Clickable NUOVA RUN / MENU PRINCIPALE buttons.
	btns := menuButtonsForState(state)
	for i, b := range btns {
		drawMenuButton(screen, b, state.MenuHoveredBtn == i)
	}
}

func formatTime(secs float64) string {
	if secs < 0 || math.IsNaN(secs) || math.IsInf(secs, 0) {
		secs = 0
	}
	total := int(secs)
	m := total / 60
	s := total % 60
	return fmt.Sprintf("%02d:%02d", m, s)
}

// Fallback metadata tables used when Renderer.Draw is invoked with items == nil (e.g., smoke tests).
var fallbackItemCatalog = []model.ItemDef{
	{ID: model.ItemFeatherDust, NameIT: "Polvere di Piuma", Description: "+3% forza salto.", Rarity: model.RarityCommon},
	{ID: model.ItemSwiftSandals, NameIT: "Sandali Veloci", Description: "+4% velocità di movimento.", Rarity: model.RarityCommon},
	{ID: model.ItemChalkGrip, NameIT: "Gesso da Presa", Description: "+12% durata corsa sui muri.", Rarity: model.RarityCommon},
	{ID: model.ItemIronSole, NameIT: "Suola di Ferro", Description: "+6% resistenza alla spinta.", Rarity: model.RarityCommon},
	{ID: model.ItemSpringCoil, NameIT: "Molla Elastica", Description: "+6% salto da rimbalzo e wall-jump.", Rarity: model.RarityCommon},
	{ID: model.ItemWhetstone, NameIT: "Pietra Cotica", Description: "+10% danno di tutte le armi.", Rarity: model.RarityCommon},

	{ID: model.ItemWindBoots, NameIT: "Stivali del Vento", Description: "+7% velocità e +5% salto.", Rarity: model.RarityUncommon},
	{ID: model.ItemGeckoGloves, NameIT: "Guanti del Geco", Description: "Wall-run prolungato e wall-jump potenziato.", Rarity: model.RarityUncommon},
	{ID: model.ItemWallClaws, NameIT: "Artigli da Parete", Description: "+45% durata arrampicata su pareti lisce.", Rarity: model.RarityUncommon},
	{ID: model.ItemHeavyCloak, NameIT: "Mantello Pesante", Description: "+16% resistenza alla spinta.", Rarity: model.RarityUncommon},
	{ID: model.ItemKineticSpring, NameIT: "Molla Cinetica", Description: "+9% salto e atterraggio ammortizzato.", Rarity: model.RarityUncommon},
	{ID: model.ItemCooldownRune, NameIT: "Runa di Ricarica", Description: "-12% tempo di ricarica abilità.", Rarity: model.RarityUncommon},
	{ID: model.ItemLuckyDice, NameIT: "Dado Fortunato", Description: "+15% fortuna RNG e +20% monete.", Rarity: model.RarityUncommon},

	{ID: model.ItemDoubleJump, NameIT: "Doppio Salto", Description: "+1 salto extra a mezz'aria.", Rarity: model.RarityRare},
	{ID: model.ItemAirDash, NameIT: "Scatto Aereo", Description: "Sblocca lo scatto aereo 3D con Shift.", Rarity: model.RarityRare},
	{ID: model.ItemAnchorBelt, NameIT: "Cintura Ancora", Description: "+30% resistenza spinta e niente danno caduta.", Rarity: model.RarityRare},
	{ID: model.ItemLavaWard, NameIT: "Amuleto Lavico", Description: "Rallenta la salita della lava del 12%.", Rarity: model.RarityRare},
	{ID: model.ItemMagnetCharm, NameIT: "Talismano Magnetico", Description: "Attira monete e oggetti vicini.", Rarity: model.RarityRare},

	{ID: model.ItemAegisShield, NameIT: "Scudo Egida", Description: "Assorbe 1 colpo o spinta per piano.", Rarity: model.RaritySuperRare},
	{ID: model.ItemShockwaveStomp, NameIT: "Onda d'Urto", Description: "Gli atterraggi stordiscono i nemici vicini.", Rarity: model.RaritySuperRare},
	{ID: model.ItemTimeDilator, NameIT: "Dilatatore Temporale", Description: "Rallenta nemici e lava del 18%.", Rarity: model.RaritySuperRare},
	{ID: model.ItemPhoenixEmber, NameIT: "Brace Fenice", Description: "1 salvataggio automatico dalla lava per run.", Rarity: model.RaritySuperRare},
	{ID: model.ItemSkyStrider, NameIT: "Camminatore Celeste", Description: "+1 salto aereo e gravità ridotta (-14%).", Rarity: model.RaritySuperRare},

	{ID: model.ItemGrapplingHook, NameIT: "Rampino", Description: "Aggancia muri, piattaforme o nemici in 3D.", Rarity: model.RarityUltraRare},
	{ID: model.ItemParachute, NameIT: "Paracadute", Description: "Tieni Spazio in aria per planare e sfruttare le correnti.", Rarity: model.RarityUltraRare},
	{ID: model.ItemJetpack, NameIT: "Propulsori", Description: "Spinta verticale continua in aria.", Rarity: model.RarityUltraRare},
	{ID: model.ItemBlinkOrb, NameIT: "Sfera Lampo", Description: "Teletrasporto istantaneo nella direzione di mira.", Rarity: model.RarityUltraRare},
	{ID: model.ItemChronoCrown, NameIT: "Corona del Tempo", Description: "Potenziamento massiccio a velocità, danno e tempo.", Rarity: model.RarityUltraRare},
}

var fallbackWeaponCatalog = []model.WeaponDef{
	{ID: model.WeaponShardPistol, NameIT: "Pistola a Schegge", Description: "Precisa e bilanciata, fuoco rapido a distanza.", Category: model.WeaponRanged, Color: rgba(68, 224, 255, 255)},
	{ID: model.WeaponScatterCannon, NameIT: "Cannone a Rosa", Description: "Rosa ravvicinata di proiettili ad alta spinta.", Category: model.WeaponRanged, Color: rgba(255, 136, 48, 255)},
	{ID: model.WeaponRailCarbine, NameIT: "Carabina a Rotaia", Description: "Dardo magnetico velocissimo a lunga portata.", Category: model.WeaponRanged, Color: rgba(72, 214, 255, 255)},
	{ID: model.WeaponKineticBlade, NameIT: "Lama Cinetica", Description: "Fendente rapido ad arco frontale.", Category: model.WeaponMelee, Color: rgba(84, 238, 255, 255)},
	{ID: model.WeaponGravityHammer, NameIT: "Martello Gravitazionale", Description: "Colpo pesante che scaraventa i nemici.", Category: model.WeaponMelee, Color: rgba(198, 92, 255, 255)},
	{ID: model.WeaponPulseGauntlets, NameIT: "Guanti ad Impulso", Description: "Scarica rapida a doppia onda d'urto.", Category: model.WeaponMelee, Color: rgba(255, 156, 52, 255)},
}
