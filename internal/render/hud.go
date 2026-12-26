package render

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"the-babel-tower/internal/model"
)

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

	// Highlight golden grapple brackets when player owns Rampino, off cooldown, and looking within grapple range.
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
			// Show HP bar when damaged or within 22m.
			dist := e.Pos.Dist(p.CamPos)
			if e.HP >= e.MaxHP && dist > 22.0 {
				continue
			}
			sx, sy, depth, vis := p.ProjectPoint(e.Pos.Add(model.Vec3{Y: e.Height + 0.55}))
			if !vis || depth > 55.0 {
				continue
			}
			barW := float32(model.Clamp(620.0/depth, 28.0, 74.0))
			barH := float32(6)
			bx := float32(sx) - barW*0.5
			by := float32(sy) - barH
			frac := clamp01(e.HP / e.MaxHP)

			vector.FillRect(screen, bx-1, by-1, barW+2, barH+2, rgba(10, 12, 18, 200), false)
			fillCol := rgba(242, 68, 56, 255)
			if e.StunTimer > 0 {
				fillCol = rgba(255, 212, 56, 255)
			}
			vector.FillRect(screen, bx, by, barW*float32(frac), barH, fillCol, false)
		}
	}

	// Floating 3D-projected damage numbers.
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
		scale := float32(1.8)
		if dn.Crit {
			scale = 2.4
		}
		DrawTextCentered(screen, dn.Text, float32(sx), float32(sy), scale, clr)
	}
}

func (r *Renderer) drawHUD(screen *ebiten.Image, state *model.GameState3D, items model.ItemSystem3D, theme BiomeTheme) {
	sw := float32(model.ScreenWidth)
	sh := float32(model.ScreenHeight)

	// 1. Lava Danger Edge Vignette when lava is < 8m below player!
	if state.Room != nil && state.Player.Alive && state.Room.LavaGraceTimer <= 0 {
		distM := state.Player.Pos.Y - state.Room.EffectiveLavaY()
		if distM < 8.5 {
			danger := clamp01(1.0 - math.Max(0, distM)/8.5)
			pulse := 0.65 + 0.35*math.Sin(float64(state.TickCount)*0.24)
			alpha := clampU8(danger * pulse * 95.0)
			edgeCol := rgba(255, 58, 22, alpha)
			thick := float32(18 + 26*danger)
			vector.FillRect(screen, 0, 0, sw, thick, edgeCol, false)
			vector.FillRect(screen, 0, sh-thick, sw, thick, edgeCol, false)
			vector.FillRect(screen, 0, 0, thick, sh, edgeCol, false)
			vector.FillRect(screen, sw-thick, 0, thick, sh, edgeCol, false)
		}
	}

	// 2. Minimalist Dynamic Crosshair at screen center.
	if state.Phase == model.PhasePlaying {
		r.drawCrosshair(screen, state, sw*0.5, sh*0.5)
	}

	// 3. Smooth Wall-Climb Stamina Gauge (PEAK-style tactile arc/bar near crosshair).
	r.drawWallClimbStamina(screen, state, sw*0.5, sh*0.5)

	// 4. Contextual Interact Prompt centered below crosshair.
	if state.InteractPrompt != "" && state.Phase == model.PhasePlaying {
		pw, _ := MeasureText(state.InteractPrompt, 1.6)
		boxW := pw + 28
		boxH := float32(30)
		bx := sw*0.5 - boxW*0.5
		by := sh*0.5 + 48
		vector.FillRect(screen, bx, by, boxW, boxH, rgba(14, 16, 24, 215), false)
		vector.StrokeRect(screen, bx, by, boxW, boxH, 1.5, rgba(255, 206, 56, 235), false)
		DrawTextCentered(screen, state.InteractPrompt, sw*0.5, by+9, 1.6, rgba(255, 244, 200, 255))
	}

	// 5. Top-Left: Floor, Biome, Altitude, Timer & Lava Status.
	r.drawTopLeftHUD(screen, state, theme)

	// 6. Top-Center: Boss HP Bar (on Boss Floors) or Locked Portal Warning.
	if state.Room != nil && state.Room.Boss != nil && state.Room.Boss.Active && !state.Room.Boss.Defeated {
		r.drawBossHPBar(screen, state.Room.Boss, sw)
	}

	// 7. Top-Right: Coins counter, Camera mode, Mute, Compact Items & Synergies.
	r.drawTopRightHUD(screen, state, items, sw)

	// 8. Bottom-Left: HP Bar + Active Ability Cooldowns.
	r.drawBottomLeftHUD(screen, state, sh)

	// 9. Bottom-Right: Active Weapons ([1] Ranged / [2] Melee) + Mini Vertical Altimeter.
	r.drawBottomRightHUD(screen, state, items, sw, sh)
}

func (r *Renderer) drawCrosshair(screen *ebiten.Image, state *model.GameState3D, cx, cy float32) {
	kind := r.detectCrosshairState(state)
	clr := rgba(250, 252, 255, 235)
	gap := float32(6)
	arm := float32(7)

	switch kind {
	case crosshairEnemyAim:
		clr = rgba(255, 68, 52, 255)
		gap = 4
		arm = 9
	case crosshairMeleeRange:
		clr = rgba(255, 192, 48, 255)
		gap = 5
		arm = 10
	case crosshairGrappleLock:
		clr = rgba(255, 218, 66, 255)
		gap = 8
		arm = 8
	}

	shadow := rgba(10, 12, 18, 190)
	// Shadow cross for universal readability on light & dark biomes.
	vector.StrokeLine(screen, cx-gap-arm, cy+1, cx-gap, cy+1, 3, shadow, false)
	vector.StrokeLine(screen, cx+gap, cy+1, cx+gap+arm, cy+1, 3, shadow, false)
	vector.StrokeLine(screen, cx+1, cy-gap-arm, cx+1, cy-gap, 3, shadow, false)
	vector.StrokeLine(screen, cx+1, cy+gap, cx+1, cy+gap+arm, 3, shadow, false)

	// Main crisp crosshair ticks + center pip.
	vector.StrokeLine(screen, cx-gap-arm, cy, cx-gap, cy, 2, clr, false)
	vector.StrokeLine(screen, cx+gap, cy, cx+gap+arm, cy, 2, clr, false)
	vector.StrokeLine(screen, cx, cy-gap-arm, cx, cy-gap, 2, clr, false)
	vector.StrokeLine(screen, cx, cy+gap, cx, cy+gap+arm, 2, clr, false)
	vector.FillRect(screen, cx-1.5, cy-1.5, 3, 3, clr, false)

	if kind == crosshairGrappleLock {
		// Corner lock brackets indicating Rampino grapple lock!
		b := float32(15)
		vector.StrokeRect(screen, cx-b, cy-b, b*2, b*2, 1.5, withAlpha(clr, 185), false)
	}
}

func (r *Renderer) drawWallClimbStamina(screen *ebiten.Image, state *model.GameState3D, cx, cy float32) {
	pl := state.Player
	maxStam := pl.MaxWallClimbStamina()
	if maxStam <= 0 {
		return
	}
	frac := clamp01(pl.WallClimbStamina / maxStam)
	// Clean PEAK-style stamina gauge appears only when climbing or regenerating.
	if !pl.WallClimbing && frac >= 0.995 {
		return
	}
	gx := cx + 28
	gy := cy - 28
	gw := float32(10)
	gh := float32(56)

	vector.FillRect(screen, gx-2, gy-2, gw+4, gh+4, rgba(12, 14, 22, 205), false)
	barCol := rgba(72, 232, 148, 255)
	if frac < 0.30 {
		barCol = rgba(248, 72, 58, 255)
	} else if frac < 0.60 {
		barCol = rgba(255, 198, 52, 255)
	}
	fillH := gh * float32(frac)
	vector.FillRect(screen, gx, gy+gh-fillH, gw, fillH, barCol, false)
	vector.StrokeRect(screen, gx, gy, gw, gh, 1.2, rgba(235, 240, 248, 210), false)
	DrawTextShadow(screen, "PRESA", gx-6, gy+gh+5, 1.0, barCol)
}

func (r *Renderer) drawTopLeftHUD(screen *ebiten.Image, state *model.GameState3D, theme BiomeTheme) {
	const pad float32 = 16
	const panelW float32 = 258
	const panelH float32 = 108

	vector.FillRect(screen, pad, pad, panelW, panelH, rgba(14, 16, 24, 192), false)
	vector.StrokeRect(screen, pad, pad, panelW, panelH, 1.5, withAlpha(theme.AccentColor, 200), false)

	floorNum := state.FloorNumber
	if floorNum < 1 {
		floorNum = 1
	}
	biome := model.BiomeForFloor(floorNum)
	if state.Room != nil {
		biome = state.Room.Biome
	}

	x := pad + 12
	y := pad + 10
	DrawTextShadow(screen, fmt.Sprintf("PIANO %d/%d", floorNum, model.TotalFloors), x, y, 2.0, theme.HUDHeaderTint)
	DrawTextRight(screen, formatTime(state.Stats.RunTimeSeconds), pad+panelW-10, y+3, 1.3, rgba(200, 210, 225, 235))
	y += 22

	DrawTextShadow(screen, TruncateText(biome.NameIT(), 1.2, panelW-24), x, y, 1.2, rgba(235, 240, 248, 245))
	y += 16

	alt := state.CurrentAltitudeMeters()
	DrawTextShadow(screen, fmt.Sprintf("ALTITUDINE: %.0fm / 10000m", alt), x, y, 1.2, rgba(200, 218, 242, 240))
	y += 18

	// Lava proximity / grace status bar.
	if state.Room != nil {
		distM := state.Player.Pos.Y - state.Room.EffectiveLavaY()
		lavaTxt := fmt.Sprintf("LAVA: -%.1fm", math.Max(0, distM))
		lavaCol := rgba(255, 152, 54, 255)
		if state.Room.LavaGraceTimer > 0 {
			lavaTxt = fmt.Sprintf("GRAZIA LAVA: %.1fs", state.Room.LavaGraceTimer)
			lavaCol = rgba(98, 220, 255, 255)
		} else if distM < 8.0 {
			pulse := 0.5 + 0.5*math.Sin(float64(state.TickCount)*0.25)
			lavaCol = lerpColor(rgba(255, 58, 42, 255), rgba(255, 224, 80, 255), pulse)
			lavaTxt = fmt.Sprintf("PERICOLO LAVA! -%.1fm", math.Max(0, distM))
		}
		vector.FillRect(screen, x, y, panelW-24, 22, rgba(36, 20, 20, 225), false)
		vector.StrokeRect(screen, x, y, panelW-24, 22, 1.2, withAlpha(lavaCol, 200), false)
		DrawTextCentered(screen, lavaTxt, pad+panelW*0.5, y+6, 1.3, lavaCol)
	}
}

func (r *Renderer) drawBossHPBar(screen *ebiten.Image, boss *model.Boss3D, sw float32) {
	barW := float32(470)
	barH := float32(20)
	bx := sw*0.5 - barW*0.5
	by := float32(18)

	// Backing plaque.
	vector.FillRect(screen, bx-14, by-6, barW+28, 62, rgba(16, 12, 20, 215), false)
	vector.StrokeRect(screen, bx-14, by-6, barW+28, 62, 1.5, rgba(242, 68, 56, 220), false)

	name := boss.Name
	if name == "" {
		name = boss.BossType.NameIT()
	}
	title := boss.Title
	if title == "" {
		title = boss.BossType.TitleIT()
	}
	header := fmt.Sprintf("BOSS: %s  [FASE %d]", name, boss.Phase)
	if boss.ShieldActive {
		header += " [SCUDO]"
	}
	DrawTextCentered(screen, header, sw*0.5, by, 1.6, rgba(255, 216, 86, 255))
	DrawTextCentered(screen, title, sw*0.5, by+16, 1.1, rgba(210, 198, 220, 235))

	hpY := by + 30
	frac := boss.HPFraction()
	vector.FillRect(screen, bx, hpY, barW, barH, rgba(42, 18, 22, 255), false)
	fillCol := rgba(232, 46, 54, 255)
	if boss.ShieldActive {
		fillCol = rgba(76, 198, 255, 255)
	}
	vector.FillRect(screen, bx, hpY, barW*float32(frac), barH, fillCol, false)
	vector.StrokeRect(screen, bx, hpY, barW, barH, 1.5, rgba(255, 224, 150, 225), false)
	DrawTextCentered(screen, fmt.Sprintf("%.0f / %.0f HP", math.Max(0, boss.HP), boss.MaxHP), sw*0.5, hpY+5, 1.3, rgba(255, 255, 255, 255))
}

func (r *Renderer) drawTopRightHUD(screen *ebiten.Image, state *model.GameState3D, items model.ItemSystem3D, sw float32) {
	const pad float32 = 16
	const panelW float32 = 248
	rx := sw - pad - panelW

	// Coins & camera/audio badge plaque.
	vector.FillRect(screen, rx, pad, panelW, 56, rgba(14, 16, 24, 192), false)
	vector.StrokeRect(screen, rx, pad, panelW, 56, 1.5, rgba(250, 202, 52, 205), false)

	DrawTextShadow(screen, fmt.Sprintf("MONETE: %d", state.Player.Coins), rx+12, pad+10, 2.0, rgba(255, 214, 62, 255))
	camLabel := "[V] 1ª PERSONA"
	if state.Camera.ThirdPerson {
		camLabel = "[V] 3ª PERSONA"
	}
	DrawTextShadow(screen, camLabel, rx+12, pad+36, 1.1, rgba(175, 212, 242, 235))
	audioLabel := "[M] ON"
	audioCol := rgba(120, 224, 148, 235)
	if state.Muted {
		audioLabel = "[M] OFF"
		audioCol = rgba(242, 108, 96, 235)
	}
	DrawTextRight(screen, audioLabel, rx+panelW-10, pad+36, 1.1, audioCol)

	// Compact collected items & synergies summary panel.
	y := pad + 64
	if len(state.Player.ItemOrder) > 0 || len(state.Player.ActiveSynergies) > 0 {
		maxShownItems := 6
		itemLines := len(state.Player.ItemOrder)
		if itemLines > maxShownItems {
			itemLines = maxShownItems + 1
		}
		synLines := len(state.Player.ActiveSynergies)
		if synLines > 3 {
			synLines = 3
		}
		boxH := float32(28 + itemLines*14)
		if synLines > 0 {
			boxH += float32(18 + synLines*14)
		}
		vector.FillRect(screen, rx, y, panelW, boxH, rgba(14, 16, 24, 178), false)
		vector.StrokeRect(screen, rx, y, panelW, boxH, 1.2, rgba(96, 112, 142, 190), false)

		iy := y + 8
		DrawTextShadow(screen, fmt.Sprintf("OGGETTI (%d)", state.Stats.TotalItemsCollected), rx+10, iy, 1.2, rgba(220, 230, 246, 245))
		iy += 16

		for idx, id := range state.Player.ItemOrder {
			if idx >= maxShownItems {
				rem := len(state.Player.ItemOrder) - maxShownItems
				DrawText(screen, fmt.Sprintf("+ altri %d oggetti...", rem), rx+10, iy, 1.0, rgba(168, 178, 200, 230))
				iy += 14
				break
			}
			count := state.Player.Inventory[id]
			name := string(id)
			rc := model.RarityCommon.Color()
			if items != nil {
				if def, ok := items.GetItem(id); ok {
					name = def.NameIT
					rc = def.Rarity.Color()
				}
			}
			vector.FillRect(screen, rx+10, iy+1, 6, 6, rc, false)
			DrawText(screen, TruncateText(name, 1.0, panelW-58), rx+20, iy, 1.0, rgba(235, 240, 248, 240))
			if count > 1 {
				DrawTextRight(screen, fmt.Sprintf("x%d", count), rx+panelW-10, iy, 1.0, rc)
			}
			iy += 14
		}

		if synLines > 0 {
			iy += 4
			DrawTextShadow(screen, "SINERGIE ATTIVE", rx+10, iy, 1.1, rgba(255, 206, 62, 255))
			iy += 14
			for i := 0; i < synLines; i++ {
				sid := state.Player.ActiveSynergies[i]
				sname := string(sid)
				if items != nil {
					if sdef, ok := items.GetSynergy(sid); ok {
						sname = sdef.NameIT
					}
				}
				DrawText(screen, "✦ "+TruncateText(sname, 1.0, panelW-30), rx+10, iy, 1.0, rgba(255, 232, 132, 250))
				iy += 14
			}
		}
	}
}

func (r *Renderer) drawBottomLeftHUD(screen *ebiten.Image, state *model.GameState3D, sh float32) {
	const pad float32 = 16
	pl := state.Player

	// HP Bar panel at bottom-left.
	hpW := float32(256)
	hpH := float32(46)
	hx := pad
	hy := sh - pad - hpH

	vector.FillRect(screen, hx, hy, hpW, hpH, rgba(14, 16, 24, 198), false)
	vector.StrokeRect(screen, hx, hy, hpW, hpH, 1.5, rgba(120, 140, 170, 195), false)

	maxHP := pl.MaxHP
	if maxHP <= 0 {
		maxHP = model.BaseMaxHP
	}
	hpFrac := clamp01(pl.HP / maxHP)
	hpCol := rgba(68, 224, 128, 255)
	if hpFrac < 0.30 {
		hpCol = rgba(245, 62, 54, 255)
	} else if hpFrac < 0.60 {
		hpCol = rgba(252, 188, 46, 255)
	}

	barX := hx + 10
	barY := hy + 20
	barW := hpW - 20
	barH := float32(16)
	DrawTextShadow(screen, fmt.Sprintf("SALUTE  %.0f / %.0f", math.Max(0, pl.HP), maxHP), barX, hy+6, 1.2, rgba(240, 246, 255, 255))
	if pl.ShieldCharges > 0 {
		DrawTextRight(screen, fmt.Sprintf("SCUDO x%d", pl.ShieldCharges), hx+hpW-10, hy+6, 1.1, rgba(82, 228, 255, 255))
	} else if pl.Stats.PhoenixRevives > 0 && !pl.PhoenixUsed {
		DrawTextRight(screen, "FENICE", hx+hpW-10, hy+6, 1.1, rgba(255, 168, 48, 255))
	}

	vector.FillRect(screen, barX, barY, barW, barH, rgba(32, 36, 48, 255), false)
	vector.FillRect(screen, barX, barY, barW*float32(hpFrac), barH, hpCol, false)
	vector.StrokeRect(screen, barX, barY, barW, barH, 1.0, rgba(220, 232, 245, 200), false)

	// Compact Ability Cooldown chips stacked cleanly above the HP bar.
	ay := hy - 30
	drawChip := func(name, key string, cd, maxCD float64, active bool, clr color.RGBA) {
		if ay < 140 {
			return
		}
		chipW := float32(190)
		chipH := float32(24)
		vector.FillRect(screen, hx, ay, chipW, chipH, rgba(14, 16, 24, 190), false)
		fillFrac := 1.0
		if maxCD > 0 && cd > 0 {
			fillFrac = clamp01(1.0 - cd/maxCD)
		}
		alpha := uint8(95)
		if fillFrac >= 0.999 || active {
			alpha = 155
		}
		vector.FillRect(screen, hx, ay, chipW*float32(fillFrac), chipH, withAlpha(clr, alpha), false)
		vector.StrokeRect(screen, hx, ay, chipW, chipH, 1.2, withAlpha(clr, 215), false)
		DrawTextShadow(screen, name, hx+8, ay+7, 1.2, rgba(248, 250, 255, 255))
		status := key
		if cd > 0.05 {
			status = fmt.Sprintf("%.1fs", cd)
		} else if active {
			status = "ATTIVO"
		}
		DrawTextRight(screen, status, hx+chipW-8, ay+7, 1.1, rgba(240, 246, 255, 235))
		ay -= chipH + 5
	}

	if pl.Stats.HasGrapple {
		drawChip("RAMPINO", "E/F/MMB", pl.Grapple.Cooldown, model.BaseGrappleCooldown*pl.Stats.CooldownMult, pl.Grapple.Active, rgba(255, 198, 48, 255))
	}
	if pl.Stats.HasParachute {
		drawChip("PARACADUTE", "SPAZIO", 0, 1, pl.ParachuteOpen, rgba(96, 224, 255, 255))
	}
	if pl.Stats.HasAirDash {
		drawChip("SCATTO", "SHIFT", pl.DashCooldown, model.BaseAirDashCooldown*pl.Stats.CooldownMult, pl.DashTimer > 0, rgba(72, 164, 255, 255))
	}
	if pl.Stats.HasJetpack {
		drawChip("PROPULSORE", "SPAZIO", pl.Stats.JetpackFuelMax-pl.JetpackFuel, pl.Stats.JetpackFuelMax, false, rgba(255, 128, 48, 255))
	}
	if pl.Stats.HasBlink {
		drawChip("LAMPO", "SHIFT/K", pl.BlinkCooldown, model.BaseBlinkCooldown*pl.Stats.CooldownMult, false, rgba(196, 98, 255, 255))
	}
}

func (r *Renderer) drawBottomRightHUD(screen *ebiten.Image, state *model.GameState3D, items model.ItemSystem3D, sw, sh float32) {
	const pad float32 = 16
	pl := state.Player

	// Mini vertical altimeter (0m -> 100m) right edge.
	altW := float32(20)
	altH := float32(165)
	altX := sw - pad - altW
	altY := sh - pad - altH - 76

	vector.FillRect(screen, altX, altY, altW, altH, rgba(14, 16, 24, 195), false)
	vector.StrokeRect(screen, altX, altY, altW, altH, 1.2, rgba(120, 136, 162, 200), false)
	if state.Room != nil {
		roomH := state.Room.Height
		if roomH <= 0 {
			roomH = model.RoomHeight
		}
		lavaFrac := clamp01(state.Room.EffectiveLavaY() / roomH)
		if lavaFrac > 0 {
			lh := altH * float32(lavaFrac)
			vector.FillRect(screen, altX+1, altY+altH-lh, altW-2, lh, rgba(242, 72, 24, 235), false)
			vector.FillRect(screen, altX+1, altY+altH-lh, altW-2, 3, rgba(255, 224, 88, 255), false)
		}
		exitFrac := clamp01(state.Room.ExitPortal.Pos.Y / roomH)
		ey := altY + altH - altH*float32(exitFrac)
		exitCol := rgba(255, 214, 56, 255)
		if state.Room.ExitPortal.Locked {
			exitCol = rgba(242, 56, 56, 255)
		}
		vector.FillRect(screen, altX+2, ey-2, altW-4, 4, exitCol, false)

		pFrac := clamp01(pl.Pos.Y / roomH)
		py := altY + altH - altH*float32(pFrac)
		vector.FillRect(screen, altX-3, py-2, altW+6, 4, rgba(255, 255, 255, 255), false)
		DrawTextRight(screen, fmt.Sprintf("%.0fm", pl.Pos.Y), altX-6, py-4, 1.1, rgba(245, 248, 255, 255))
	}

	// Active Weapons indicator ([1] Ranged + [2] Melee).
	panelW := float32(252)
	panelH := float32(64)
	wx := sw - pad - panelW
	wy := sh - pad - panelH

	rangedName, rangedCol := weaponDisplayInfo(pl.RangedWeapon, items)
	meleeName, meleeCol := weaponDisplayInfo(pl.MeleeWeapon, items)

	drawWeaponRow := func(slotIdx int, keyTag, name string, accent color.RGBA, ry float32) {
		active := pl.ActiveSlot == slotIdx
		bg := rgba(14, 16, 24, 180)
		border := rgba(76, 86, 108, 175)
		textCol := rgba(175, 186, 206, 225)
		if active {
			bg = rgba(26, 32, 46, 225)
			border = accent
			textCol = rgba(250, 252, 255, 255)
		}
		vector.FillRect(screen, wx, ry, panelW, 28, bg, false)
		vector.StrokeRect(screen, wx, ry, panelW, 28, 1.5, border, false)
		vector.FillRect(screen, wx+4, ry+4, 4, 20, accent, false)
		DrawTextShadow(screen, keyTag, wx+14, ry+9, 1.2, accent)
		DrawTextShadow(screen, TruncateText(name, 1.2, panelW-56), wx+44, ry+9, 1.2, textCol)
	}

	drawWeaponRow(0, "[1]", rangedName, rangedCol, wy)
	drawWeaponRow(1, "[2]", meleeName, meleeCol, wy+34)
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

func (r *Renderer) drawNotifications(screen *ebiten.Image, state *model.GameState3D) {
	if len(state.Notifications) == 0 {
		return
	}
	cx := float32(model.ScreenWidth) * 0.5
	y := float32(94)
	maxShow := 3
	start := len(state.Notifications) - maxShow
	if start < 0 {
		start = 0
	}
	for i := start; i < len(state.Notifications); i++ {
		n := state.Notifications[i]
		alpha := 1.0
		if n.Timer < 0.5 {
			alpha = clamp01(n.Timer / 0.5)
		}
		a := clampU8(alpha * 255)
		boxW := float32(410)
		boxH := float32(46)
		bx := cx - boxW*0.5
		clr := n.Color
		if clr.A == 0 {
			clr = rgba(255, 212, 64, 255)
		}
		vector.FillRect(screen, bx, y, boxW, boxH, rgba(14, 16, 24, clampU8(alpha*218)), false)
		vector.StrokeRect(screen, bx, y, boxW, boxH, 1.5, withAlpha(clr, a), false)
		DrawTextCentered(screen, n.Title, cx, y+8, 1.5, withAlpha(clr, a))
		if n.Subtitle != "" {
			DrawTextCentered(screen, TruncateText(n.Subtitle, 1.1, boxW-20), cx, y+27, 1.1, rgba(235, 240, 248, a))
		}
		y += boxH + 8
	}
}

func (r *Renderer) drawTitleScreen(screen *ebiten.Image, state *model.GameState3D) {
	sw := float32(model.ScreenWidth)
	sh := float32(model.ScreenHeight)
	cx := sw * 0.5

	// Crisp SUPERHOT / PEAK inspired geometric vertical backdrop.
	screen.Fill(rgba(22, 24, 34, 255))
	vector.FillRect(screen, 0, 0, sw, sh*0.52, rgba(30, 34, 48, 255), false)

	// Architectural central tower monolith silhouette rising from lava glow.
	vector.FillRect(screen, cx-165, 30, 330, sh-30, rgba(36, 40, 56, 255), false)
	vector.StrokeRect(screen, cx-165, 30, 330, sh-30, 2, rgba(235, 78, 48, 140), false)
	for i := 0; i < 10; i++ {
		by := float32(60 + i*64)
		vector.FillRect(screen, cx-145, by, 290, 4, rgba(56, 64, 88, 180), false)
	}
	// Glowing molten lava horizon at bottom.
	vector.FillRect(screen, 0, sh-68, sw, 68, rgba(215, 56, 18, 235), false)
	vector.FillRect(screen, 0, sh-72, sw, 6, rgba(255, 206, 62, 255), false)

	// Bold Title.
	DrawTextCentered(screen, "THE BABEL TOWER 3D", cx, 62, 4.6, rgba(255, 246, 230, 255))
	DrawTextCentered(screen, "PARKOUR ROGUELIKE VERTICALE  •  100 PIANI  •  10.000 METRI", cx, 114, 1.5, rgba(255, 198, 62, 255))
	DrawTextCentered(screen, "Sconfiggi i 5 Boss, sfida Slot Machine e Idoli, sfuggi alla lava!", cx, 140, 1.25, rgba(206, 218, 238, 240))

	// Italian Controls Card.
	cardW := float32(780)
	cardH := float32(342)
	cardX := cx - cardW*0.5
	cardY := float32(180)
	vector.FillRect(screen, cardX, cardY, cardW, cardH, rgba(12, 14, 22, 224), false)
	vector.StrokeRect(screen, cardX, cardY, cardW, cardH, 2, rgba(235, 78, 48, 215), false)

	DrawTextCentered(screen, "COMANDI DI SCALATA E COMBATTIMENTO", cx, cardY+16, 1.7, rgba(255, 208, 72, 255))

	leftCol := []string{
		"[WASD]        Movimento 3D",
		"[MOUSE]       Visuale 360°",
		"[SPAZIO]      Salto / Doppio Salto / Wall-Jump",
		"[W + SPAZIO]  Arrampicata su Pareti Lisce",
		"[BORDO]       Aggrapparsi e Scavalcare (Mantle)",
		"[SHIFT]       Corsa / Scatto Aereo",
		"[CTRL / C]    Scivolata Cinetica (Slide)",
	}
	rightCol := []string{
		"[CLICK SX]    Spara / Attacca",
		"[CLICK DX]    Attacco Mischia Rapido",
		"[1 / 2]       Cambia Arma (Distanza / Mischia)",
		"[E / F]       Casse, Slot, Idoli / Rampino (F/MMB)",
		"[Q / ROTELLA] Cambia Puntata Slot (10-1000)",
		"[V]           Visuale 1ª / 3ª Persona",
		"[M] Audio   |   [ESC] Pausa   |   [R] Riavvia",
	}

	ly := cardY + 54
	for _, line := range leftCol {
		DrawTextShadow(screen, line, cardX+24, ly, 1.25, rgba(232, 238, 248, 255))
		ly += 34
	}
	ry := cardY + 54
	for _, line := range rightCol {
		DrawTextShadow(screen, line, cx+14, ry, 1.25, rgba(232, 238, 248, 255))
		ry += 34
	}

	if state.Stats.BestFloor > 0 {
		bestTxt := fmt.Sprintf("RECORD SESSIONE: PIANO %d (%.0fm)", state.Stats.BestFloor, state.Stats.BestAltitudeMeters)
		DrawTextCentered(screen, bestTxt, cx, cardY+cardH-32, 1.4, rgba(96, 224, 255, 255))
	}

	// Pulsing start prompt.
	pulse := 0.55 + 0.45*math.Sin(float64(state.TickCount)*0.10)
	DrawTextCentered(screen, "PREMI INVIO O SPAZIO PER INIZIARE LA SCALATA", cx, 558, 2.2, brighten(rgba(255, 218, 72, 255), 0.7+0.3*pulse))
}

func (r *Renderer) drawFloorTransition(screen *ebiten.Image, state *model.GameState3D) {
	sw := float32(model.ScreenWidth)
	sh := float32(model.ScreenHeight)
	cx := sw * 0.5
	cy := sh * 0.5

	vector.FillRect(screen, 0, cy-76, sw, 152, rgba(12, 14, 22, 225), false)
	vector.StrokeLine(screen, 0, cy-76, sw, cy-76, 2, rgba(255, 206, 56, 240), false)
	vector.StrokeLine(screen, 0, cy+76, sw, cy+76, 2, rgba(255, 206, 56, 240), false)

	biome := model.BiomeForFloor(state.FloorNumber)
	if state.Room != nil {
		biome = state.Room.Biome
	}
	DrawTextCentered(screen, fmt.Sprintf("PIANO %d / %d", state.FloorNumber, model.TotalFloors), cx, cy-46, 3.2, rgba(255, 214, 68, 255))
	DrawTextCentered(screen, biome.NameIT(), cx, cy+6, 1.9, rgba(240, 245, 255, 255))
	if model.IsBossFloor(state.FloorNumber) {
		bossName := model.BossTypeForFloor(state.FloorNumber).NameIT()
		DrawTextCentered(screen, "ATTENZIONE BOSS: "+bossName, cx, cy+42, 1.6, rgba(255, 76, 64, 255))
	}
}

func (r *Renderer) drawPauseOverlay(screen *ebiten.Image) {
	sw := float32(model.ScreenWidth)
	sh := float32(model.ScreenHeight)
	cx := sw * 0.5
	cy := sh * 0.5

	vector.FillRect(screen, 0, 0, sw, sh, rgba(10, 12, 18, 178), false)
	boxW := float32(440)
	boxH := float32(210)
	vector.FillRect(screen, cx-boxW*0.5, cy-boxH*0.5, boxW, boxH, rgba(18, 22, 34, 245), false)
	vector.StrokeRect(screen, cx-boxW*0.5, cy-boxH*0.5, boxW, boxH, 2, rgba(255, 206, 56, 235), false)

	DrawTextCentered(screen, "PAUSA", cx, cy-78, 3.4, rgba(255, 218, 76, 255))
	DrawTextCentered(screen, "[ESC / P]  Riprendi Scalata", cx, cy-12, 1.6, rgba(235, 242, 255, 255))
	DrawTextCentered(screen, "[V]  Cambia Visuale (1ª / 3ª Persona)", cx, cy+22, 1.4, rgba(162, 220, 255, 245))
	DrawTextCentered(screen, "[R]  Ricomincia Corsa", cx, cy+54, 1.5, rgba(255, 138, 112, 255))
}

func (r *Renderer) drawEndScreen(screen *ebiten.Image, state *model.GameState3D, victory bool) {
	sw := float32(model.ScreenWidth)
	sh := float32(model.ScreenHeight)
	cx := sw * 0.5

	vector.FillRect(screen, 0, 0, sw, sh, rgba(10, 12, 18, 210), false)

	cardW := float32(640)
	cardH := float32(450)
	cardX := cx - cardW*0.5
	cardY := float32(118)

	accent := rgba(242, 68, 54, 255)
	title := "SCALATA TERMINATA"
	subtitle := state.Stats.DeathCauseIT
	if subtitle == "" {
		subtitle = "Inghiottito dalla Torre di Babele"
	}
	if victory {
		accent = rgba(255, 212, 56, 255)
		title = "VITTORIA! VETTA DI BABELE"
		subtitle = "Hai conquistato tutti i 100 piani e i 10.000 metri!"
	}

	vector.FillRect(screen, cardX, cardY, cardW, cardH, rgba(16, 18, 28, 245), false)
	vector.StrokeRect(screen, cardX, cardY, cardW, cardH, 2.5, accent, false)

	DrawTextCentered(screen, title, cx, cardY+24, 2.8, accent)
	DrawTextCentered(screen, TruncateText(subtitle, 1.35, cardW-40), cx, cardY+66, 1.35, rgba(232, 238, 248, 245))
	vector.StrokeLine(screen, cardX+32, cardY+96, cardX+cardW-32, cardY+96, 1.5, rgba(78, 88, 112, 220), false)

	rows := [][2]string{
		{"Piano Raggiunto", fmt.Sprintf("%d / %d", state.FloorNumber, model.TotalFloors)},
		{"Altitudine Massima", fmt.Sprintf("%.0f m", state.Stats.MaxAltitudeMeters)},
		{"Tempo Totale", formatTime(state.Stats.RunTimeSeconds)},
		{"Nemici Sconfitti", fmt.Sprintf("%d", state.Stats.EnemiesKilled)},
		{"Boss Abbattuti", fmt.Sprintf("%d / 5", state.Stats.BossesDefeated)},
		{"Monete Guadagnate", fmt.Sprintf("%d", state.Stats.CoinsEarned)},
		{"Oggetti / Sinergie", fmt.Sprintf("%d / %d", state.Stats.TotalItemsCollected, state.Stats.SynergiesUnlocked)},
		{"Casse / Slot / Idoli", fmt.Sprintf("%d / %d / %d", state.Stats.ChestsOpened, state.Stats.SlotsSpun, state.Stats.IdolsActivated)},
		{"Record Sessione", fmt.Sprintf("Piano %d (%.0fm)", state.Stats.BestFloor, state.Stats.BestAltitudeMeters)},
	}

	ry := cardY + 114
	for _, row := range rows {
		DrawTextShadow(screen, row[0], cardX+48, ry, 1.4, rgba(182, 196, 220, 255))
		DrawTextRight(screen, row[1], cardX+cardW-48, ry, 1.4, rgba(250, 252, 255, 255))
		ry += 28
	}

	DrawTextCentered(screen, "PREMI [R] O [INVIO] PER UNA NUOVA CORSA", cx, cardY+cardH-38, 1.7, rgba(255, 218, 76, 255))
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
