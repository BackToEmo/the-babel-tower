package render

import (
	"image/color"
	"math"

	"the-babel-tower/internal/model"
)

// drawWorld3D submits all architectural 3D geometry for the current FloorRoom3D:
// tower shaft walls with 10m altitude ribs, all 8 PlatformType visuals, animated molten lava plane,
// Exit Portal, Loot Chests, Slot Machines, Parkour Idols, Coins, Item Drops, Projectiles, Grapple Rope, and Particles.
func (r *Renderer) drawWorld3D(state *model.GameState3D) {
	room := state.Room
	if room == nil {
		return
	}
	p := r.pipe
	theme := p.Theme
	hw := room.HalfWidth
	if hw <= 0 {
		hw = model.RoomHalfWidth
	}
	roomH := room.Height
	if roomH <= 0 {
		roomH = model.RoomHeight
	}
	lavaY := room.EffectiveLavaY()
	t := room.ElapsedTime

	r.drawShaftWalls(hw, roomH, lavaY, theme)
	r.drawPlatforms3D(room, theme, t)
	r.drawExitPortal3D(room.ExitPortal, theme, t)
	r.drawChests3D(room.Chests, t)
	r.drawSlotMachines3D(room.SlotMachines, t)
	r.drawParkourIdols3D(room.Idols, t)
	r.drawCoins3D(room.Coins, t)
	r.drawItemDrops3D(room.Items, t)
	r.drawProjectiles3D(room.Projectiles)
	r.drawGrappleRope3D(state)
	r.drawLavaPlane3D(hw, lavaY, theme, t)
	r.drawParticles3D(state.Particles)
}

// drawShaftWalls builds the 30m x 30m vertical tower shaft in 10m altitude bands
// with architectural corner ribs and glowing altitude markers for tactile speed & height feel.
func (r *Renderer) drawShaftWalls(hw, roomH, lavaY float64, theme BiomeTheme) {
	p := r.pipe
	camY := p.CamPos.Y

	// Cull far vertical bands above/below camera to keep triangle budget super lean.
	minBandY := math.Floor(math.Max(lavaY-10.0, camY-45.0)/10.0) * 10.0
	if minBandY < -10.0 {
		minBandY = -10.0
	}
	maxBandY := math.Ceil(math.Min(roomH+10.0, camY+85.0)/10.0) * 10.0

	const bandH = 10.0
	// Subdivide each 30m wall horizontally into 3 panels (10m each) so near-plane clipping & flat shading are crisp.
	const horizSegs = 3
	segW := (hw * 2.0) / float64(horizSegs)

	for y0 := minBandY; y0 < maxBandY; y0 += bandH {
		y1 := y0 + bandH
		bandIdx := int(math.Round(y0 / bandH))
		wallCol := theme.WallColor
		if bandIdx%2 != 0 {
			wallCol = theme.WallBandAlt
		}

		for i := 0; i < horizSegs; i++ {
			a := -hw + float64(i)*segW
			b := a + segW

			// North wall (Z = -hw), inward normal +Z
			p.AddQuad(
				model.Vec3{X: a, Y: y0, Z: -hw},
				model.Vec3{X: b, Y: y0, Z: -hw},
				model.Vec3{X: b, Y: y1, Z: -hw},
				model.Vec3{X: a, Y: y1, Z: -hw},
				wallCol, triDefault,
			)
			// South wall (Z = +hw), inward normal -Z
			p.AddQuad(
				model.Vec3{X: b, Y: y0, Z: hw},
				model.Vec3{X: a, Y: y0, Z: hw},
				model.Vec3{X: a, Y: y1, Z: hw},
				model.Vec3{X: b, Y: y1, Z: hw},
				wallCol, triDefault,
			)
			// West wall (X = -hw), inward normal +X
			p.AddQuad(
				model.Vec3{X: -hw, Y: y0, Z: b},
				model.Vec3{X: -hw, Y: y0, Z: a},
				model.Vec3{X: -hw, Y: y1, Z: a},
				model.Vec3{X: -hw, Y: y1, Z: b},
				wallCol, triDefault,
			)
			// East wall (X = +hw), inward normal -X
			p.AddQuad(
				model.Vec3{X: hw, Y: y0, Z: a},
				model.Vec3{X: hw, Y: y0, Z: b},
				model.Vec3{X: hw, Y: y1, Z: b},
				model.Vec3{X: hw, Y: y1, Z: a},
				wallCol, triDefault,
			)
		}

		// Architectural horizontal altitude band trim every 10m.
		if y0 >= 0 && y0 <= roomH {
			trimH := 0.24
			trimCol := theme.WallRibColor
			flags := triDefault
			if bandIdx%2 == 0 {
				trimCol = lerpColor(theme.WallRibColor, theme.AccentColor, 0.45)
			}
			inset := hw - 0.14
			// North trim strip
			p.AddQuad(
				model.Vec3{X: -hw, Y: y0, Z: -inset},
				model.Vec3{X: hw, Y: y0, Z: -inset},
				model.Vec3{X: hw, Y: y0 + trimH, Z: -inset},
				model.Vec3{X: -hw, Y: y0 + trimH, Z: -inset},
				trimCol, flags,
			)
			// South trim strip
			p.AddQuad(
				model.Vec3{X: hw, Y: y0, Z: inset},
				model.Vec3{X: -hw, Y: y0, Z: inset},
				model.Vec3{X: -hw, Y: y0 + trimH, Z: inset},
				model.Vec3{X: hw, Y: y0 + trimH, Z: inset},
				trimCol, flags,
			)
			// West trim strip
			p.AddQuad(
				model.Vec3{X: -inset, Y: y0, Z: hw},
				model.Vec3{X: -inset, Y: y0, Z: -hw},
				model.Vec3{X: -inset, Y: y0 + trimH, Z: -hw},
				model.Vec3{X: -inset, Y: y0 + trimH, Z: hw},
				trimCol, flags,
			)
			// East trim strip
			p.AddQuad(
				model.Vec3{X: inset, Y: y0, Z: -hw},
				model.Vec3{X: inset, Y: y0, Z: hw},
				model.Vec3{X: inset, Y: y0 + trimH, Z: hw},
				model.Vec3{X: inset, Y: y0 + trimH, Z: -hw},
				trimCol, flags,
			)
		}
	}

	// 4 Tall vertical architectural corner columns spanning visible shaft height.
	colYMid := (minBandY + maxBandY) * 0.5
	colHalfH := (maxBandY - minBandY) * 0.5
	if colHalfH > 1.0 {
		corners := [4][2]float64{
			{-hw + 0.45, -hw + 0.45},
			{hw - 0.45, -hw + 0.45},
			{hw - 0.45, hw - 0.45},
			{-hw + 0.45, hw - 0.45},
		}
		for _, c := range corners {
			p.AddBox(
				model.Vec3{X: c[0], Y: colYMid, Z: c[1]},
				model.Vec3{X: 0.48, Y: colHalfH, Z: 0.48},
				theme.WallRibColor, triDefault,
			)
		}
	}
}

func (r *Renderer) drawPlatforms3D(room *model.FloorRoom3D, theme BiomeTheme, t float64) {
	p := r.pipe
	camY := p.CamPos.Y

	for i := range room.Platforms {
		plat := &room.Platforms[i]
		center := plat.Bounds.Center()
		half := plat.Bounds.HalfSize()

		// Vertical range cull for 60 FPS on tall 100m shafts.
		if center.Y+half.Y < camY-45.0 || center.Y-half.Y > camY+85.0 {
			continue
		}

		// Handle broken crumbling blocks with a subtle ghostly respawn wireframe outline.
		if plat.Type == model.PlatformCrumble && (plat.Broken || plat.CrumbleState == 2) {
			ghostCol := rgba(245, 165, 70, 95)
			p.AddRing3D(center, model.Vec3Up(), math.Min(half.X, half.Z)*0.78, math.Min(half.X, half.Z)*0.95, 8, ghostCol, triUnlit)
			continue
		}

		// Apply Platform.Jiggle vertical bounce/wobble deformation.
		j := plat.Jiggle.Pos
		if math.Abs(j) > 1e-4 {
			if plat.Type == model.PlatformBounce {
				scaleY := model.Clamp(1.0+j*0.95, 0.55, 1.55)
				scaleXZ := model.Clamp(1.0-j*0.32, 0.78, 1.25)
				half.Y *= scaleY
				half.X *= scaleXZ
				half.Z *= scaleXZ
				center.Y += j * 0.28
			} else {
				center.Y += j * 0.45
			}
		}

		override := plat.ColorOverride.A > 0

		switch plat.Type {
		case model.PlatformNormal:
			sideCol := theme.PlatformSide
			topCol := theme.PlatformTop
			botCol := theme.PlatformBot
			if override {
				sideCol = plat.ColorOverride
				topCol = brighten(plat.ColorOverride, 1.12)
				botCol = brighten(plat.ColorOverride, 0.72)
			}
			p.AddBoxTopColored(center, half, sideCol, topCol, botCol, triDefault)
			// Subtle SUPERHOT top-rim accent cap on main-path or wide platforms.
			if plat.OnMainPath {
				trimHalf := model.Vec3{X: half.X + 0.03, Y: 0.06, Z: half.Z + 0.03}
				trimCenter := model.Vec3{X: center.X, Y: center.Y + half.Y - 0.04, Z: center.Z}
				p.AddBox(trimCenter, trimHalf, lerpColor(topCol, theme.AccentColor, 0.35), triDefault)
			}

		case model.PlatformSolid:
			col := theme.PillarColor
			if override {
				col = plat.ColorOverride
			}
			p.AddBoxTopColored(center, half, col, brighten(col, 1.18), brighten(col, 0.70), triDefault)
			// Architectural cap slab for crisp mantle/ledge readability.
			capH := math.Min(0.18, half.Y*0.18)
			p.AddBox(
				model.Vec3{X: center.X, Y: center.Y + half.Y - capH*0.5, Z: center.Z},
				model.Vec3{X: half.X + 0.06, Y: capH * 0.5, Z: half.Z + 0.06},
				brighten(theme.PlatformTop, 0.96), triDefault,
			)

		case model.PlatformWallRun:
			baseCol := rgba(46, 54, 68, 255)
			stripeCol := theme.AccentColor
			if override {
				stripeCol = plat.ColorOverride
			}
			p.AddBoxTopColored(center, half, baseCol, brighten(stripeCol, 1.05), brighten(baseCol, 0.75), triDefault)
			// Bold high-contrast horizontal speed stripes protruding slightly from panel faces.
			for s := -1; s <= 1; s++ {
				sy := center.Y + float64(s)*half.Y*0.52
				p.AddBox(
					model.Vec3{X: center.X, Y: sy, Z: center.Z},
					model.Vec3{X: half.X + 0.05, Y: 0.14, Z: half.Z + 0.05},
					stripeCol, triUnlit,
				)
			}

		case model.PlatformCrumble:
			sideCol := rgba(212, 136, 62, 255)
			topCol := rgba(242, 178, 92, 255)
			if override {
				sideCol = plat.ColorOverride
				topCol = brighten(plat.ColorOverride, 1.15)
			}
			drawCenter := center
			if plat.CrumbleState == 1 {
				// Rapid deterministic jitter while about to collapse.
				jitter := 0.10
				drawCenter.X += math.Sin(t*62.0+float64(plat.ID)) * jitter
				drawCenter.Z += math.Cos(t*57.0+float64(plat.ID)*1.7) * jitter
				sideCol = rgba(245, 92, 42, 255)
				topCol = rgba(255, 195, 76, 255)
			}
			p.AddBoxTopColored(drawCenter, half, sideCol, topCol, brighten(sideCol, 0.7), triDefault)
			// Crossed glowing crack seams on top face.
			p.AddBox(
				model.Vec3{X: drawCenter.X, Y: drawCenter.Y + half.Y + 0.02, Z: drawCenter.Z},
				model.Vec3{X: half.X * 0.85, Y: 0.02, Z: 0.08},
				rgba(90, 38, 18, 255), triDefault,
			)
			p.AddBox(
				model.Vec3{X: drawCenter.X, Y: drawCenter.Y + half.Y + 0.02, Z: drawCenter.Z},
				model.Vec3{X: 0.08, Y: 0.02, Z: half.Z * 0.85},
				rgba(90, 38, 18, 255), triDefault,
			)

		case model.PlatformBounce:
			// Dark mechanical spring base + glowing lime-cyan bounce cushion.
			baseH := half.Y * 0.55
			p.AddBox(
				model.Vec3{X: center.X, Y: center.Y - half.Y + baseH, Z: center.Z},
				model.Vec3{X: half.X * 0.92, Y: baseH, Z: half.Z * 0.92},
				rgba(42, 52, 66, 255), triDefault,
			)
			pulse := 0.88 + 0.12*math.Sin(t*5.5+float64(plat.ID))
			padCol := brighten(rgba(68, 242, 168, 255), pulse)
			if override {
				padCol = plat.ColorOverride
			}
			padH := half.Y * 0.55
			p.AddBoxTopColored(
				model.Vec3{X: center.X, Y: center.Y + half.Y - padH, Z: center.Z},
				model.Vec3{X: half.X, Y: padH, Z: half.Z},
				padCol, brighten(padCol, 1.18), rgba(28, 140, 96, 255), triDefault,
			)
			// Glowing launch ring above pad.
			ringR := math.Min(half.X, half.Z) * 0.65
			p.AddRing3D(
				model.Vec3{X: center.X, Y: center.Y + half.Y + 0.08, Z: center.Z},
				model.Vec3Up(), ringR*0.72, ringR, 8, rgba(165, 255, 224, 255), triUnlit,
			)

		case model.PlatformMoving:
			// Glowing track rail showing full oscillation path.
			if plat.MoveAmp > 0.1 && !plat.MoveAxis.ApproxZero() {
				axis := plat.MoveAxis.Normalize()
				p0 := plat.OriginCenter.Sub(axis.Scale(plat.MoveAmp))
				p1 := plat.OriginCenter.Add(axis.Scale(plat.MoveAmp))
				p.AddBeam3D(p0, p1, 0.07, rgba(72, 198, 255, 195), triUnlit)
			}
			bodyCol := rgba(118, 134, 158, 255)
			topCol := rgba(215, 232, 248, 255)
			if override {
				bodyCol = plat.ColorOverride
				topCol = brighten(plat.ColorOverride, 1.15)
			}
			p.AddBoxTopColored(center, half, bodyCol, topCol, rgba(45, 92, 132, 255), triDefault)
			// Glowing hover thruster rim on bottom.
			p.AddBox(
				model.Vec3{X: center.X, Y: center.Y - half.Y - 0.05, Z: center.Z},
				model.Vec3{X: half.X * 0.72, Y: 0.05, Z: half.Z * 0.72},
				rgba(56, 218, 255, 255), triUnlit,
			)

		case model.PlatformIce:
			sideCol := rgba(128, 218, 246, 235)
			topCol := rgba(212, 246, 255, 245)
			botCol := rgba(74, 154, 196, 235)
			if override {
				sideCol = plat.ColorOverride
				topCol = brighten(plat.ColorOverride, 1.16)
			}
			p.AddBoxTopColored(center, half, sideCol, topCol, botCol, triDefault)
			// Subtle crystal shine band across top.
			p.AddBox(
				model.Vec3{X: center.X, Y: center.Y + half.Y + 0.02, Z: center.Z},
				model.Vec3{X: half.X * 0.55, Y: 0.02, Z: half.Z * 0.55},
				rgba(242, 252, 255, 255), triUnlit,
			)

		case model.PlatformRamp:
			sideCol := theme.PlatformSide
			topCol := lerpColor(theme.PlatformTop, theme.AccentColor, 0.25)
			if override {
				sideCol = plat.ColorOverride
				topCol = brighten(plat.ColorOverride, 1.15)
			}
			p.AddRamp(plat.Bounds, plat.RampDir, sideCol, topCol, triDefault)
		}
	}
}

func (r *Renderer) drawExitPortal3D(portal model.ExitPortal3D, theme BiomeTheme, t float64) {
	p := r.pipe
	rad := portal.Radius
	if rad <= 0 {
		rad = 1.8
	}
	center := portal.Pos.Add(model.Vec3{Y: rad * 0.95})

	var frameCol, coreCol, beaconCol color.RGBA
	if portal.Locked {
		pulse := 0.75 + 0.25*math.Sin(t*6.0)
		frameCol = brighten(rgba(190, 32, 42, 255), pulse)
		coreCol = rgba(255, 62, 54, 210)
		beaconCol = rgba(235, 45, 45, 110)
	} else {
		pulse := 0.85 + 0.15*math.Sin(t*4.5)
		frameCol = brighten(rgba(255, 206, 54, 255), pulse)
		coreCol = rgba(76, 235, 255, 235)
		beaconCol = rgba(255, 224, 96, 120)
	}

	// Portal pedestal base.
	p.AddPrism(portal.Pos.Add(model.Vec3{Y: 0.16}), rad*1.15, 0.32, 8, t*0.2, theme.PlatformTop, triDefault)
	// Outer octagonal portal arch ring (facing camera XZ or fixed Z).
	p.AddRing3D(center, model.Vec3{Z: 1}, rad*0.78, rad*1.08, 12, frameCol, triUnlit)
	p.AddRing3D(center, model.Vec3{X: 1}, rad*0.86, rad*1.02, 12, brighten(frameCol, 0.9), triUnlit)

	// Spinning faceted core crystal.
	coreR := rad * (0.44 + 0.06*math.Sin(t*5.0))
	p.AddOctahedron(center, coreR, coreR*1.25, coreR, t*1.9, coreCol, triUnlit)

	// Lock crossbars when boss is still alive.
	if portal.Locked {
		p.AddBeam3D(
			center.Add(model.Vec3{X: -rad * 0.75, Y: -rad * 0.75}),
			center.Add(model.Vec3{X: rad * 0.75, Y: rad * 0.75}),
			0.11, rgba(255, 72, 62, 255), triUnlit,
		)
		p.AddBeam3D(
			center.Add(model.Vec3{X: -rad * 0.75, Y: rad * 0.75}),
			center.Add(model.Vec3{X: rad * 0.75, Y: -rad * 0.75}),
			0.11, rgba(255, 72, 62, 255), triUnlit,
		)
	}

	// Tall vertical light beacon visible while climbing the tower shaft!
	p.AddBeam3D(
		center.Add(model.Vec3{Y: rad * 0.6}),
		center.Add(model.Vec3{Y: -18.0}),
		0.14, beaconCol, triUnlit,
	)
}

func (r *Renderer) drawChests3D(chests []model.LootChest, t float64) {
	p := r.pipe
	camY := p.CamPos.Y

	for i := range chests {
		c := &chests[i]
		if math.Abs(c.Pos.Y-camY) > 75.0 {
			continue
		}
		trimCol := c.GuaranteedMinRarity.Color()
		if c.Opened && c.HasSpawnedItem {
			trimCol = c.SpawnedRarity.Color()
		}
		fwd := model.ForwardFromYaw(c.Yaw)
		right := model.RightFromYaw(c.Yaw)
		up := model.Vec3Up()

		// Squash-stretch from LidJiggle.
		j := c.LidJiggle.Pos
		squashY := model.Clamp(1.0+j*0.28, 0.75, 1.35)
		squashXZ := model.Clamp(1.0-j*0.14, 0.85, 1.20)

		baseHalf := model.Vec3{X: 0.62 * squashXZ, Y: 0.34 * squashY, Z: 0.42 * squashXZ}
		baseCenter := c.Pos.Add(model.Vec3{Y: baseHalf.Y})

		bodyCol := rgba(86, 62, 46, 255)
		p.AddOrientedBox(baseCenter, baseHalf, right, up, fwd, bodyCol, triDefault)
		// Glowing rarity trim band around chest.
		p.AddOrientedBox(
			baseCenter,
			model.Vec3{X: baseHalf.X + 0.03, Y: 0.08, Z: baseHalf.Z + 0.03},
			right, up, fwd, trimCol, triUnlit,
		)

		// Lid pivoted around rear edge (-fwd).
		openAngle := 0.0
		if c.Opened {
			openAngle = 1.15 + j*0.85
		} else {
			openAngle = math.Max(0, j*0.6)
		}
		openAngle = model.Clamp(openAngle, 0, 1.85)
		ca, sa := math.Cos(openAngle), math.Sin(openAngle)
		// Rotate lid's up & fwd backward around right axis.
		lidUp := up.Scale(ca).Sub(fwd.Scale(sa))
		lidFwd := fwd.Scale(ca).Add(up.Scale(sa))

		hinge := c.Pos.Add(model.Vec3{Y: baseHalf.Y * 2.0}).Sub(fwd.Scale(baseHalf.Z))
		lidHalf := model.Vec3{X: baseHalf.X * 1.02, Y: 0.16, Z: baseHalf.Z}
		lidCenter := hinge.Add(lidFwd.Scale(lidHalf.Z)).Add(lidUp.Scale(lidHalf.Y))
		p.AddOrientedBox(lidCenter, lidHalf, right, lidUp, lidFwd, brighten(bodyCol, 1.18), triDefault)
		// Front lock clasp
		claspPos := lidCenter.Add(lidFwd.Scale(lidHalf.Z + 0.03))
		p.AddOrientedBox(claspPos, model.Vec3{X: 0.11, Y: 0.10, Z: 0.04}, right, lidUp, lidFwd, trimCol, triUnlit)

		// Subtle pulsing beacon above unopened chest.
		if !c.Opened {
			bob := 0.12 * math.Sin(t*3.5+float64(c.ID))
			p.AddOctahedron(c.Pos.Add(model.Vec3{Y: 1.45 + bob}), 0.16, 0.24, 0.16, t*2.0, trimCol, triUnlit)
		}
	}
}

func (r *Renderer) drawSlotMachines3D(slots []model.SlotMachine, t float64) {
	p := r.pipe
	camY := p.CamPos.Y

	reelColors := [5]color.RGBA{
		model.RarityCommon.Color(),
		model.RarityUncommon.Color(),
		model.RarityRare.Color(),
		model.RaritySuperRare.Color(),
		model.RarityUltraRare.Color(),
	}

	for i := range slots {
		s := &slots[i]
		if math.Abs(s.Pos.Y-camY) > 75.0 {
			continue
		}
		fwd := model.ForwardFromYaw(s.Yaw)
		right := model.RightFromYaw(s.Yaw)
		up := model.Vec3Up()

		// Main cabinet chassis (1.4m wide, 2.2m tall, 0.95m deep).
		chassisCenter := s.Pos.Add(model.Vec3{Y: 1.10})
		p.AddOrientedBox(chassisCenter, model.Vec3{X: 0.72, Y: 1.10, Z: 0.48}, right, up, fwd, rgba(52, 42, 68, 255), triDefault)
		// Gold side trims.
		gold := rgba(250, 202, 52, 255)
		p.AddOrientedBox(chassisCenter.Add(right.Scale(0.73)), model.Vec3{X: 0.05, Y: 1.05, Z: 0.45}, right, up, fwd, gold, triDefault)
		p.AddOrientedBox(chassisCenter.Sub(right.Scale(0.73)), model.Vec3{X: 0.05, Y: 1.05, Z: 0.45}, right, up, fwd, gold, triDefault)
		// Front coin tray.
		trayPos := s.Pos.Add(model.Vec3{Y: 0.42}).Add(fwd.Scale(0.55))
		p.AddOrientedBox(trayPos, model.Vec3{X: 0.56, Y: 0.14, Z: 0.16}, right, up, fwd, rgba(34, 30, 44, 255), triDefault)

		// Recessed reel window bezel + 3 spinning color-coded reels.
		reelBase := s.Pos.Add(model.Vec3{Y: 1.38}).Add(fwd.Scale(0.46))
		p.AddOrientedBox(reelBase, model.Vec3{X: 0.60, Y: 0.34, Z: 0.06}, right, up, fwd, rgba(20, 18, 28, 255), triDefault)

		for k := 0; k < 3; k++ {
			rxOff := float64(k-1) * 0.36
			ang := s.ReelAngles[k]
			if s.Spinning {
				ang += t * (14.0 + float64(k)*3.5)
			}
			// Pick visible face color based on quantized reel angle.
			idx := int(math.Abs(math.Floor(ang/(math.Pi*0.4)))) % len(reelColors)
			rc := reelColors[idx]
			ca, sa := math.Cos(ang), math.Sin(ang)
			rUp := up.Scale(ca).Add(fwd.Scale(sa))
			rFwd := fwd.Scale(ca).Sub(up.Scale(sa))
			reelCenter := reelBase.Add(right.Scale(rxOff)).Add(fwd.Scale(0.06))
			p.AddOrientedBox(reelCenter, model.Vec3{X: 0.14, Y: 0.22, Z: 0.14}, right, rUp, rFwd, rc, triUnlit)
		}

		// Glowing top beacon dome (pulses faster while spinning!).
		beaconRate := 3.5
		if s.Spinning {
			beaconRate = 18.0
		}
		beaconPulse := 0.72 + 0.28*math.Sin(t*beaconRate+float64(s.ID))
		beaconCol := brighten(rgba(255, 196, 46, 255), beaconPulse)
		if s.LastResult == model.SlotResultJackpot {
			beaconCol = brighten(rgba(255, 240, 120, 255), 1.1)
		}
		p.AddOctahedron(s.Pos.Add(model.Vec3{Y: 2.48}), 0.26, 0.26, 0.26, t*2.5, beaconCol, triUnlit)

		// Mechanical pull-lever on right side driven by LeverJiggle!
		leverPivot := s.Pos.Add(model.Vec3{Y: 1.25}).Add(right.Scale(0.78))
		leverAng := -0.35 + s.LeverJiggle.Pos*2.2
		if s.Spinning {
			leverAng += 0.95 * math.Sin(s.SpinTimer*5.0)
		}
		leverDir := up.Scale(math.Cos(leverAng)).Add(fwd.Scale(math.Sin(leverAng)))
		leverTip := leverPivot.Add(leverDir.Scale(0.78))
		p.AddBeam3D(leverPivot, leverTip, 0.045, rgba(210, 218, 230, 255), triDefault)
		p.AddOctahedron(leverTip, 0.13, 0.13, 0.13, t, rgba(242, 56, 62, 255), triUnlit)
	}
}

func (r *Renderer) drawParkourIdols3D(idols []model.ParkourIdol, t float64) {
	p := r.pipe
	camY := p.CamPos.Y

	for i := range idols {
		id := &idols[i]
		if math.Abs(id.Pos.Y-camY) > 75.0 {
			continue
		}
		bob := 0.22 * math.Sin(t*2.4+id.BobPhase)
		totemPos := id.Pos.Add(model.Vec3{Y: 1.45 + bob}).Add(id.BobJiggle.Pos)

		// Stone pedestal base.
		p.AddPrism(id.Pos.Add(model.Vec3{Y: 0.22}), 0.65, 0.44, 6, id.Yaw, rgba(92, 96, 112, 255), triDefault)

		// Mystical color reflects unused (gold-cyan) vs used (emerald buff / crimson debuff).
		coreCol := rgba(64, 224, 245, 255)
		shardCol := rgba(255, 212, 72, 255)
		if id.Used {
			if id.WasBuff {
				coreCol = rgba(72, 232, 132, 255)
				shardCol = rgba(162, 255, 192, 255)
			} else {
				coreCol = rgba(242, 62, 68, 255)
				shardCol = rgba(255, 132, 78, 255)
			}
		}

		// Floating faceted central monolith obelisk.
		p.AddOctahedron(totemPos, 0.42, 0.92, 0.42, id.Yaw+t*0.8, coreCol, triDefault)
		p.AddOctahedron(totemPos, 0.26, 0.56, 0.26, -(id.Yaw + t*1.6), shardCol, triUnlit)

		// 3 Orbiting crystal shards with jiggle sway.
		for k := 0; k < 3; k++ {
			ang := t*2.1 + float64(k)*(2*math.Pi/3.0) + id.BobPhase
			orbitR := 0.92 + 0.14*math.Sin(t*3.2+float64(k))
			sp := totemPos.Add(model.Vec3{
				X: math.Cos(ang) * orbitR,
				Y: 0.22 * math.Sin(ang*2.0),
				Z: math.Sin(ang) * orbitR,
			})
			p.AddOctahedron(sp, 0.14, 0.28, 0.14, ang*1.5, shardCol, triUnlit)
		}
	}
}

func (r *Renderer) drawCoins3D(coins []model.CoinDrop, t float64) {
	p := r.pipe
	camPos := p.CamPos
	gold := rgba(255, 210, 48, 255)
	glint := rgba(255, 246, 175, 255)

	for i := range coins {
		c := &coins[i]
		if c.Collected {
			continue
		}
		if c.Pos.DistSq(camPos) > 55.0*55.0 {
			continue
		}
		ang := c.SpinPhase + t*4.2
		fwd := model.ForwardFromYaw(ang)
		right := model.RightFromYaw(ang)
		up := model.Vec3Up()
		pos := c.Pos.Add(model.Vec3{Y: 0.32 + 0.08*math.Sin(t*4.5+c.SpinPhase)})
		p.AddOrientedBox(pos, model.Vec3{X: 0.24, Y: 0.24, Z: 0.05}, right, up, fwd, gold, triUnlit)
		p.AddOrientedBox(pos, model.Vec3{X: 0.13, Y: 0.13, Z: 0.065}, right, up, fwd, glint, triUnlit)
	}
}

func (r *Renderer) drawItemDrops3D(items []model.ItemDrop3D, t float64) {
	p := r.pipe
	camY := p.CamPos.Y

	for i := range items {
		it := &items[i]
		if it.Collected || math.Abs(it.Pos.Y-camY) > 75.0 {
			continue
		}
		rc := it.Rarity.Color()
		bob := 0.20 * math.Sin(t*3.2+it.BobPhase)
		pos := it.Pos.Add(model.Vec3{Y: 0.72 + bob})
		p.AddOctahedron(pos, 0.34, 0.48, 0.34, t*2.4+it.BobPhase, rc, triUnlit)
		p.AddRing3D(pos, model.Vec3{X: math.Sin(t * 1.6), Y: 1, Z: math.Cos(t * 1.6)}, 0.46, 0.56, 10, brighten(rc, 1.25), triUnlit)
	}
}

func (r *Renderer) drawProjectiles3D(projs []model.Projectile3D) {
	p := r.pipe
	for i := range projs {
		pr := &projs[i]
		if !pr.Active {
			continue
		}
		col := pr.Color
		if col.A == 0 {
			if pr.FromPlayer {
				col = rgba(72, 232, 255, 255)
			} else {
				col = rgba(255, 76, 56, 255)
			}
		}
		rad := pr.Radius
		if rad < 0.14 {
			rad = 0.14
		}
		p.AddOctahedron(pr.Pos, rad, rad, rad, 0, col, triUnlit)
		// Motion streak tail.
		if !pr.Vel.ApproxZero() {
			tail := pr.Pos.Sub(pr.Vel.Normalize().Scale(math.Min(1.6, rad*6.0)))
			p.AddBeam3D(tail, pr.Pos, rad*0.42, brighten(col, 1.15), triUnlit)
		}
	}
}

func (r *Renderer) drawGrappleRope3D(state *model.GameState3D) {
	pl := state.Player
	if !pl.Grapple.Active {
		return
	}
	p := r.pipe
	// Origin from right/left hand depending on 1st vs 3rd person.
	var origin model.Vec3
	if state.Camera.Blend <= 0.15 {
		origin = p.ViewToWorld(model.Vec3{X: -0.26, Y: -0.18, Z: 0.45})
	} else {
		origin = pl.Pos.Add(model.Vec3{Y: 1.35}).Add(pl.Right().Scale(-0.35))
	}
	p.AddBeam3D(origin, pl.Grapple.Anchor, 0.045, rgba(255, 212, 72, 255), triUnlit)
	p.AddOctahedron(pl.Grapple.Anchor, 0.24, 0.24, 0.24, float64(state.TickCount)*0.15, rgba(84, 240, 255, 255), triUnlit)
}

func (r *Renderer) drawLavaPlane3D(hw, lavaY float64, theme BiomeTheme, t float64) {
	p := r.pipe
	// Skip lava if camera is way high above it and looking upward (actually draw whenever within 95m below).
	if p.CamPos.Y-lavaY > 98.0 {
		return
	}

	const gridN = 10
	step := (hw * 2.0) / float64(gridN)

	// Compute wavy magma vertex heights on the stack (11x11 = 121 points, zero heap alloc!).
	var pts [gridN + 1][gridN + 1]model.Vec3
	for iz := 0; iz <= gridN; iz++ {
		z := -hw + float64(iz)*step
		for ix := 0; ix <= gridN; ix++ {
			x := -hw + float64(ix)*step
			wave := 0.26*math.Sin(x*0.42+t*2.1) + 0.22*math.Cos(z*0.38-t*1.7) + 0.14*math.Sin((x+z)*0.25+t*3.0)
			pts[iz][ix] = model.Vec3{X: x, Y: lavaY + wave, Z: z}
		}
	}

	deepMagma := rgba(196, 36, 12, 255)
	hotOrange := theme.LavaColor
	crestGold := rgba(255, 224, 78, 255)

	for iz := 0; iz < gridN; iz++ {
		for ix := 0; ix < gridN; ix++ {
			p00 := pts[iz][ix]
			p10 := pts[iz][ix+1]
			p11 := pts[iz+1][ix+1]
			p01 := pts[iz+1][ix]

			avgWave := ((p00.Y + p10.Y + p11.Y + p01.Y) * 0.25) - lavaY
			// Map wave height [-0.62, +0.62] into glowing magma color gradient.
			u := clamp01((avgWave + 0.55) / 1.10)
			var col color.RGBA
			if u < 0.55 {
				col = lerpColor(deepMagma, hotOrange, u/0.55)
			} else {
				col = lerpColor(hotOrange, crestGold, (u-0.55)/0.45)
			}
			// Upward-facing CCW quad (+Y normal).
			p.AddQuad(p01, p11, p10, p00, col, triUnlit|triDoubleSided)
		}
	}
}

func (r *Renderer) drawParticles3D(particles []model.Particle3D) {
	p := r.pipe
	for i := range particles {
		pt := &particles[i]
		if pt.Life <= 0 || pt.MaxLife <= 0 {
			continue
		}
		frac := clamp01(pt.Life / pt.MaxLife)
		size := pt.Size * (0.4 + 0.6*frac)
		if size < 0.03 {
			size = 0.03
		}
		col := pt.Color
		col.A = clampU8(float64(col.A) * frac)
		p.AddBillboardDiamond(pt.Pos, size, col, triUnlit)
	}
}
