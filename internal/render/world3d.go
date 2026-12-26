package render

import (
	"image/color"
	"math"

	"the-babel-tower/internal/assets"
	"the-babel-tower/internal/model"
)

// drawWorld3D submits all architectural 3D geometry for the current FloorRoom3D:
// 48m x 48m tower shaft walls with 10m altitude ribs, beveled .obj platforms & pillars,
// all 5 dynamic 3D parkour obstacles, Exit Portal, Loot Chests, Slot Machines, Parkour Idols,
// Coins, Item Drops, Projectiles, Grapple Rope, animated molten lava plane, and 3D particles.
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
	r.drawObstacles3D(room.Obstacles, theme, t)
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

// drawShaftWalls builds the 48m x 48m vertical tower shaft in 10m altitude bands
// with architectural corner pillars and glowing altitude markers for tactile speed & height feel.
func (r *Renderer) drawShaftWalls(hw, roomH, lavaY float64, theme BiomeTheme) {
	p := r.pipe
	camY := p.CamPos.Y

	// Cull far vertical bands above/below camera to keep triangle budget lean.
	minBandY := math.Floor(math.Max(lavaY-10.0, camY-48.0)/10.0) * 10.0
	if minBandY < -10.0 {
		minBandY = -10.0
	}
	maxBandY := math.Ceil(math.Min(roomH+10.0, camY+90.0)/10.0) * 10.0

	const bandH = 10.0
	// Subdivide each 48m wall horizontally into 4 panels (12m each) for crisp near-clipping & lighting.
	const horizSegs = 4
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
			trimH := 0.26
			trimCol := theme.WallRibColor
			if bandIdx%2 == 0 {
				trimCol = lerpColor(theme.WallRibColor, theme.AccentColor, 0.45)
			}
			inset := hw - 0.14
			p.AddQuad(
				model.Vec3{X: -hw, Y: y0, Z: -inset},
				model.Vec3{X: hw, Y: y0, Z: -inset},
				model.Vec3{X: hw, Y: y0 + trimH, Z: -inset},
				model.Vec3{X: -hw, Y: y0 + trimH, Z: -inset},
				trimCol, triDefault,
			)
			p.AddQuad(
				model.Vec3{X: hw, Y: y0, Z: inset},
				model.Vec3{X: -hw, Y: y0, Z: inset},
				model.Vec3{X: -hw, Y: y0 + trimH, Z: inset},
				model.Vec3{X: hw, Y: y0 + trimH, Z: inset},
				trimCol, triDefault,
			)
			p.AddQuad(
				model.Vec3{X: -inset, Y: y0, Z: hw},
				model.Vec3{X: -inset, Y: y0, Z: -hw},
				model.Vec3{X: -inset, Y: y0 + trimH, Z: -hw},
				model.Vec3{X: -inset, Y: y0 + trimH, Z: hw},
				trimCol, triDefault,
			)
			p.AddQuad(
				model.Vec3{X: inset, Y: y0, Z: -hw},
				model.Vec3{X: inset, Y: y0, Z: hw},
				model.Vec3{X: inset, Y: y0 + trimH, Z: hw},
				model.Vec3{X: inset, Y: y0 + trimH, Z: -hw},
				trimCol, triDefault,
			)
		}
	}

	// 4 Tall architectural corner pillars spanning visible shaft height.
	colYMid := (minBandY + maxBandY) * 0.5
	colH := maxBandY - minBandY
	if colH > 2.0 {
		pillarMesh, hasPillar := assets.GetMesh("pillar_column")
		corners := [4][2]float64{
			{-hw + 0.55, -hw + 0.55},
			{hw - 0.55, -hw + 0.55},
			{hw - 0.55, hw - 0.55},
			{-hw + 0.55, hw - 0.55},
		}
		for _, c := range corners {
			pos := model.Vec3{X: c[0], Y: colYMid, Z: c[1]}
			if hasPillar && pillarMesh != nil {
				p.AddMesh(pillarMesh, pos, model.Vec3{X: 1.15, Y: colH, Z: 1.15}, 0, 0, 0, theme.WallRibColor, 0)
			} else {
				p.AddBox(pos, model.Vec3{X: 0.55, Y: colH * 0.5, Z: 0.55}, theme.WallRibColor, triDefault)
			}
		}
	}
}

func (r *Renderer) drawPlatforms3D(room *model.FloorRoom3D, theme BiomeTheme, t float64) {
	p := r.pipe
	camY := p.CamPos.Y
	platMesh, hasPlatMesh := assets.GetMesh("platform_beveled")
	pillarMesh, hasPillarMesh := assets.GetMesh("pillar_column")

	drawBeveled := func(center, half model.Vec3, col, topCol, botCol color.RGBA, emissive float64) {
		if hasPlatMesh && platMesh != nil {
			p.AddMesh(platMesh, center, half.Scale(2.0), 0, 0, 0, col, emissive)
		} else {
			p.AddBoxTopColored(center, half, col, topCol, botCol, triDefault)
		}
	}

	for i := range room.Platforms {
		plat := &room.Platforms[i]
		center := plat.Bounds.Center()
		half := plat.Bounds.HalfSize()

		// Vertical range cull for smooth 60 FPS on tall 100m shafts.
		if center.Y+half.Y < camY-48.0 || center.Y-half.Y > camY+90.0 {
			continue
		}

		// Handle broken crumbling blocks with a subtle ghostly respawn ring.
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
			baseCol := theme.PlatformTop
			sideCol := theme.PlatformSide
			botCol := theme.PlatformBot
			if override {
				baseCol = plat.ColorOverride
				sideCol = plat.ColorOverride
				botCol = brighten(plat.ColorOverride, 0.72)
			}
			drawBeveled(center, half, baseCol, baseCol, botCol, 0)
			// Subtle top-rim accent strip on main-path platforms for visual parkour flow.
			if plat.OnMainPath {
				trimHalf := model.Vec3{X: half.X * 0.96, Y: 0.055, Z: half.Z * 0.96}
				trimCenter := model.Vec3{X: center.X, Y: center.Y + half.Y + 0.01, Z: center.Z}
				p.AddBox(trimCenter, trimHalf, lerpColor(sideCol, theme.AccentColor, 0.42), triDefault)
			}

		case model.PlatformSolid:
			col := theme.PillarColor
			if override {
				col = plat.ColorOverride
			}
			if hasPillarMesh && pillarMesh != nil {
				p.AddMesh(pillarMesh, center, half.Scale(2.0), 0, 0, 0, col, 0)
			} else {
				p.AddBoxTopColored(center, half, col, brighten(col, 1.18), brighten(col, 0.70), triDefault)
			}
			// Architectural cap slab for crisp mantle/ledge readability.
			capH := math.Min(0.18, half.Y*0.18)
			drawBeveled(
				model.Vec3{X: center.X, Y: center.Y + half.Y - capH*0.45, Z: center.Z},
				model.Vec3{X: half.X + 0.05, Y: capH * 0.5, Z: half.Z + 0.05},
				brighten(theme.PlatformTop, 0.96), theme.PlatformTop, theme.PlatformBot, 0,
			)

		case model.PlatformWallRun:
			baseCol := rgba(50, 58, 76, 255)
			stripeCol := theme.AccentColor
			if override {
				stripeCol = plat.ColorOverride
			}
			drawBeveled(center, half, baseCol, brighten(stripeCol, 1.05), brighten(baseCol, 0.75), 0)
			// Bold high-contrast horizontal speed stripes protruding slightly from panel faces.
			for s := -1; s <= 1; s++ {
				sy := center.Y + float64(s)*half.Y*0.52
				p.AddBox(
					model.Vec3{X: center.X, Y: sy, Z: center.Z},
					model.Vec3{X: half.X + 0.05, Y: 0.13, Z: half.Z + 0.05},
					stripeCol, triUnlit,
				)
			}

		case model.PlatformCrumble:
			sideCol := rgba(218, 142, 66, 255)
			topCol := rgba(246, 184, 96, 255)
			if override {
				sideCol = plat.ColorOverride
				topCol = brighten(plat.ColorOverride, 1.15)
			}
			drawCenter := center
			emissive := 0.0
			if plat.CrumbleState == 1 {
				jitter := 0.10
				drawCenter.X += math.Sin(t*62.0+float64(plat.ID)) * jitter
				drawCenter.Z += math.Cos(t*57.0+float64(plat.ID)*1.7) * jitter
				sideCol = rgba(248, 96, 44, 255)
				topCol = rgba(255, 198, 76, 255)
				emissive = 0.25
			}
			drawBeveled(drawCenter, half, sideCol, topCol, brighten(sideCol, 0.7), emissive)
			// Crossed crack seams on top face.
			p.AddBox(
				model.Vec3{X: drawCenter.X, Y: drawCenter.Y + half.Y + 0.02, Z: drawCenter.Z},
				model.Vec3{X: half.X * 0.82, Y: 0.02, Z: 0.08},
				rgba(88, 36, 16, 255), triDefault,
			)
			p.AddBox(
				model.Vec3{X: drawCenter.X, Y: drawCenter.Y + half.Y + 0.02, Z: drawCenter.Z},
				model.Vec3{X: 0.08, Y: 0.02, Z: half.Z * 0.82},
				rgba(88, 36, 16, 255), triDefault,
			)

		case model.PlatformBounce:
			baseH := half.Y * 0.55
			drawBeveled(
				model.Vec3{X: center.X, Y: center.Y - half.Y + baseH, Z: center.Z},
				model.Vec3{X: half.X * 0.92, Y: baseH, Z: half.Z * 0.92},
				rgba(42, 52, 68, 255), rgba(56, 68, 86, 255), rgba(28, 34, 46, 255), 0,
			)
			pulse := 0.88 + 0.12*math.Sin(t*5.5+float64(plat.ID))
			padCol := brighten(rgba(68, 242, 168, 255), pulse)
			if override {
				padCol = plat.ColorOverride
			}
			padH := half.Y * 0.55
			drawBeveled(
				model.Vec3{X: center.X, Y: center.Y + half.Y - padH, Z: center.Z},
				model.Vec3{X: half.X, Y: padH, Z: half.Z},
				padCol, brighten(padCol, 1.18), rgba(28, 140, 96, 255), 0.35,
			)
			ringR := math.Min(half.X, half.Z) * 0.65
			p.AddRing3D(
				model.Vec3{X: center.X, Y: center.Y + half.Y + 0.08, Z: center.Z},
				model.Vec3Up(), ringR*0.72, ringR, 10, rgba(165, 255, 224, 255), triUnlit,
			)

		case model.PlatformMoving:
			if plat.MoveAmp > 0.1 && !plat.MoveAxis.ApproxZero() {
				axis := plat.MoveAxis.Normalize()
				p0 := plat.OriginCenter.Sub(axis.Scale(plat.MoveAmp))
				p1 := plat.OriginCenter.Add(axis.Scale(plat.MoveAmp))
				p.AddBeam3D(p0, p1, 0.07, rgba(72, 198, 255, 195), triUnlit)
			}
			bodyCol := rgba(138, 158, 184, 255)
			topCol := rgba(215, 232, 248, 255)
			if override {
				bodyCol = plat.ColorOverride
				topCol = brighten(plat.ColorOverride, 1.15)
			}
			drawBeveled(center, half, bodyCol, topCol, rgba(45, 92, 132, 255), 0.08)
			p.AddBox(
				model.Vec3{X: center.X, Y: center.Y - half.Y - 0.05, Z: center.Z},
				model.Vec3{X: half.X * 0.72, Y: 0.05, Z: half.Z * 0.72},
				rgba(56, 218, 255, 255), triUnlit,
			)

		case model.PlatformIce:
			sideCol := rgba(146, 226, 252, 242)
			topCol := rgba(218, 248, 255, 248)
			botCol := rgba(74, 154, 196, 235)
			if override {
				sideCol = plat.ColorOverride
				topCol = brighten(plat.ColorOverride, 1.16)
			}
			drawBeveled(center, half, sideCol, topCol, botCol, 0.22)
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

// drawObstacles3D renders all 5 dynamic 3D parkour obstacles using smooth Gouraud .obj meshes
// and crisp energy telegraphs.
func (r *Renderer) drawObstacles3D(obstacles []model.Obstacle3D, theme BiomeTheme, t float64) {
	if len(obstacles) == 0 {
		return
	}
	p := r.pipe
	camY := p.CamPos.Y

	pendMesh, hasPend := assets.GetMesh("obstacle_pendulum")
	bladeMesh, hasBlade := assets.GetMesh("obstacle_blade")
	bumpMesh, hasBump := assets.GetMesh("obstacle_bumper")
	ventMesh, hasVent := assets.GetMesh("obstacle_vent")
	pillarMesh, hasPillar := assets.GetMesh("pillar_column")

	for i := range obstacles {
		obs := &obstacles[i]
		refY := obs.Anchor.Y
		if obs.Pos.Y != 0 {
			refY = obs.Pos.Y
		}
		if math.Abs(refY-camY) > 85.0 {
			continue
		}

		switch obs.Type {
		case model.ObstaclePendulum:
			bobPos := obs.Pos
			if bobPos.ApproxZero() {
				armLen := obs.Size.Y
				if armLen <= 0 {
					armLen = 4.5
				}
				bobPos = obs.Anchor.Sub(model.Vec3{Y: armLen})
			}
			bobR := obs.Size.X
			if bobR <= 0 {
				bobR = 0.85
			}
			armVec := bobPos.Sub(obs.Anchor)
			armLen := armVec.Len()
			if armLen < 0.2 {
				armLen = 4.5
			}
			// Overhead anchor mount + steel cable.
			p.AddPrism(obs.Anchor, 0.34, 0.28, 6, 0, rgba(72, 80, 96, 255), triDefault)
			p.AddBeam3D(obs.Anchor, bobPos, 0.065, rgba(168, 178, 194, 255), triDefault)

			// Sculpted pendulum mesh hanging from Anchor to bobPos.
			upDir := obs.Anchor.Sub(bobPos).Normalize()
			ref := model.Vec3{Z: -1}
			if math.Abs(upDir.Dot(ref)) > 0.92 {
				ref = model.Vec3{X: 1}
			}
			rightDir := upDir.Cross(ref).Normalize()
			fwdDir := upDir.Cross(rightDir).Normalize()
			orbCol := rgba(214, 52, 46, 255)
			if hasPend && pendMesh != nil {
				p.AddMeshBasis(pendMesh, obs.Anchor, model.Vec3{X: bobR * 2.35, Y: armLen, Z: bobR * 2.35}, rightDir, upDir, fwdDir, orbCol, 0.16)
			} else {
				p.AddOctahedron(bobPos, bobR, bobR, bobR, t*2.0, orbCol, triDefault)
			}
			// Glowing crimson danger halo around the swinging wrecking orb.
			p.AddRing3D(bobPos, upDir, bobR*0.88, bobR*1.08, 10, rgba(255, 108, 56, 235), triUnlit)

		case model.ObstacleSweeper:
			barHalfLen := obs.Size.X
			if barHalfLen <= 0 {
				barHalfLen = 4.2
			}
			barR := obs.Size.Y
			if barR <= 0 {
				barR = 0.22
			}
			hubPos := obs.Anchor
			// Central hub pedestal.
			if hasPillar && pillarMesh != nil {
				p.AddMesh(pillarMesh, hubPos.Sub(model.Vec3{Y: 0.35}), model.Vec3{X: 0.78, Y: 1.05, Z: 0.78}, 0, 0, 0, rgba(64, 72, 88, 255), 0.08)
			} else {
				p.AddPrism(hubPos.Sub(model.Vec3{Y: 0.35}), 0.42, 1.05, 8, 0, rgba(64, 72, 88, 255), triDefault)
			}
			p.AddOctahedron(hubPos.Add(model.Vec3{Y: 0.28}), 0.24, 0.24, 0.24, obs.Phase, rgba(255, 198, 54, 255), triUnlit)

			// Rotating sculpted blade aligned with physics dir = (cos(Phase), 0, sin(Phase)).
			dir := model.Vec3{X: math.Cos(obs.Phase), Z: math.Sin(obs.Phase)}
			up := model.Vec3Up()
			// Right-handed basis: right x up == -fwd => fwd = up x right.
			fwd := up.Cross(dir).Normalize()
			bladeCol := rgba(242, 152, 42, 255)
			if hasBlade && bladeMesh != nil {
				p.AddMeshBasis(bladeMesh, hubPos, model.Vec3{X: barHalfLen * 1.72, Y: barR * 2.5, Z: barR * 2.8}, dir, up, fwd, bladeCol, 0.24)
			} else {
				segA := hubPos.Sub(dir.Scale(barHalfLen))
				segB := hubPos.Add(dir.Scale(barHalfLen))
				p.AddBeam3D(segA, segB, barR, bladeCol, triUnlit)
			}
			// Bright glowing tip markers so jump/slide timing is effortlessly readable.
			tipA := hubPos.Sub(dir.Scale(barHalfLen * 0.96))
			tipB := hubPos.Add(dir.Scale(barHalfLen * 0.96))
			p.AddOctahedron(tipA, barR*0.9, barR*0.9, barR*0.9, obs.Phase, rgba(255, 224, 86, 255), triUnlit)
			p.AddOctahedron(tipB, barR*0.9, barR*0.9, barR*0.9, obs.Phase, rgba(255, 224, 86, 255), triUnlit)

		case model.ObstacleLaserGate:
			beamAxis := obs.Axis
			if beamAxis.LenSq() < 1e-6 {
				beamAxis = model.Vec3{X: 1}
			} else {
				beamAxis = beamAxis.Normalize()
			}
			halfLen := obs.Size.X
			if halfLen <= 0 {
				halfLen = 2.6
			}
			beamVertHalf := obs.Size.Y
			if beamVertHalf <= 0 {
				beamVertHalf = 1.2
			}
			pylonH := beamVertHalf*2.0 + 0.8
			pA := obs.Anchor.Sub(beamAxis.Scale(halfLen))
			pB := obs.Anchor.Add(beamAxis.Scale(halfLen))

			pylonCol := rgba(56, 62, 78, 255)
			tipCol := rgba(92, 112, 138, 255)
			if obs.Telegraphing {
				flick := 0.5 + 0.5*math.Sin(t*36.0)
				tipCol = lerpColor(rgba(255, 168, 42, 255), rgba(255, 246, 150, 255), flick)
			} else if obs.Active {
				tipCol = rgba(255, 62, 46, 255)
			}

			for _, pyPos := range [2]model.Vec3{pA, pB} {
				if hasPillar && pillarMesh != nil {
					p.AddMesh(pillarMesh, pyPos, model.Vec3{X: 0.44, Y: pylonH, Z: 0.44}, 0, 0, 0, pylonCol, 0.05)
				} else {
					p.AddBox(pyPos, model.Vec3{X: 0.22, Y: pylonH * 0.5, Z: 0.22}, pylonCol, triDefault)
				}
				p.AddOctahedron(pyPos.Add(model.Vec3{Y: pylonH * 0.52}), 0.22, 0.26, 0.22, t*3.0, tipCol, triUnlit)
			}

			if obs.Telegraphing {
				// Rapid flickering warning sightlines before firing!
				if math.Sin(t*42.0) > -0.35 {
					warnCol := rgba(255, 206, 62, 215)
					for _, dy := range [3]float64{-beamVertHalf * 0.65, 0, beamVertHalf * 0.65} {
						off := model.Vec3{Y: dy}
						p.AddBeam3D(pA.Add(off), pB.Add(off), 0.045, warnCol, triUnlit)
					}
				}
			} else if obs.Active {
				// Intense red-orange energy beams with bright white-yellow core!
				outerCol := rgba(255, 68, 38, 235)
				coreCol := rgba(255, 236, 165, 255)
				for _, dy := range [3]float64{-beamVertHalf * 0.68, 0, beamVertHalf * 0.68} {
					off := model.Vec3{Y: dy}
					p.AddBeam3D(pA.Add(off), pB.Add(off), 0.14, outerCol, triUnlit)
					p.AddBeam3D(pA.Add(off), pB.Add(off), 0.055, coreCol, triUnlit)
				}
			}

		case model.ObstacleUpdraft:
			radius := obs.Size.X
			if radius <= 0 {
				radius = 2.4
			}
			height := obs.Size.Y
			if height <= 0 {
				height = 12.0
			}
			ventCol := rgba(86, 114, 138, 255)
			if hasVent && ventMesh != nil {
				p.AddMesh(ventMesh, obs.Anchor, model.Vec3{X: radius * 1.35, Y: 0.95, Z: radius * 1.35}, t*0.4, 0, 0, ventCol, 0.18)
			} else {
				p.AddPrism(obs.Anchor.Add(model.Vec3{Y: 0.25}), radius*0.75, 0.5, 8, 0, ventCol, triDefault)
			}
			// Glowing turquoise vent core ring at nozzle.
			p.AddRing3D(obs.Anchor.Add(model.Vec3{Y: 0.45}), model.Vec3Up(), radius*0.28, radius*0.58, 12, rgba(112, 240, 255, 225), triUnlit)

			// 4 Rising translucent cyan/white wind rings ascending through the thermal column!
			const numRings = 4
			for k := 0; k < numRings; k++ {
				frac := math.Mod(t*0.55+float64(k)/float64(numRings), 1.0)
				ry := obs.Anchor.Y + 0.6 + frac*(height-0.6)
				fade := math.Sin(frac * math.Pi)
				ringR := radius * (0.52 + 0.36*frac)
				col := rgba(176, 244, 255, clampU8(fade*195))
				p.AddRing3D(model.Vec3{X: obs.Anchor.X, Y: ry, Z: obs.Anchor.Z}, model.Vec3Up(), ringR*0.84, ringR, 12, col, triUnlit)
			}

		case model.ObstacleBumper:
			bPos := obs.Pos
			if bPos.ApproxZero() {
				bPos = obs.Anchor
			}
			bumperR := obs.Size.X
			if bumperR <= 0 {
				bumperR = 1.0
			}
			j := model.Clamp(1.0+obs.Jiggle.Pos*0.65, 0.72, 1.55)
			pulse := 0.94 + 0.06*math.Sin(t*6.0+float64(obs.ID))
			sc := bumperR * 1.9 * j * pulse
			bumpCol := rgba(196, 84, 255, 255)
			if obs.Jiggle.Pos > 0.08 {
				bumpCol = rgba(112, 244, 255, 255)
			}
			if hasBump && bumpMesh != nil {
				p.AddMesh(bumpMesh, bPos, model.Vec3{X: sc, Y: sc * 1.15, Z: sc}, t*1.4, 0, 0, bumpCol, 0.38)
			} else {
				p.AddOctahedron(bPos, bumperR*j, bumperR*j, bumperR*j, t*1.8, bumpCol, triUnlit)
			}
			// Equatorial energy repulsor ring.
			p.AddRing3D(bPos, model.Vec3Up(), bumperR*1.02*j, bumperR*1.18*j, 12, rgba(128, 242, 255, 235), triUnlit)
			_ = theme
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

	// Sculpted portal arch mesh (base at Y=0).
	if archMesh, ok := assets.GetMesh("portal_arch"); ok && archMesh != nil {
		p.AddMesh(archMesh, portal.Pos, model.Vec3{X: rad * 2.2, Y: rad * 2.15, Z: rad * 1.8}, 0, 0, 0, frameCol, 0.30)
	} else {
		p.AddPrism(portal.Pos.Add(model.Vec3{Y: 0.16}), rad*1.15, 0.32, 8, t*0.2, theme.PlatformTop, triDefault)
		p.AddRing3D(center, model.Vec3{Z: 1}, rad*0.78, rad*1.08, 12, frameCol, triUnlit)
	}

	// Spinning faceted core crystal inside the arch.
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

	// Tall vertical light beacon visible while climbing the tower shaft.
	p.AddBeam3D(
		center.Add(model.Vec3{Y: rad * 0.6}),
		center.Add(model.Vec3{Y: -18.0}),
		0.14, beaconCol, triUnlit,
	)
}

func (r *Renderer) drawChests3D(chests []model.LootChest, t float64) {
	p := r.pipe
	camY := p.CamPos.Y
	baseMesh, hasBase := assets.GetMesh("chest_base")
	lidMesh, hasLid := assets.GetMesh("chest_lid")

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

		j := c.LidJiggle.Pos
		squashY := model.Clamp(1.0+j*0.28, 0.75, 1.35)
		squashXZ := model.Clamp(1.0-j*0.14, 0.85, 1.20)

		bodyCol := rgba(112, 76, 52, 255)
		if hasBase && baseMesh != nil {
			p.AddMeshBasis(baseMesh, c.Pos, model.Vec3{X: 1.26 * squashXZ, Y: 1.32 * squashY, Z: 1.15 * squashXZ}, right, up, fwd, bodyCol, 0.06)
			// Glowing rarity accent strip on chest front.
			p.AddOrientedBox(
				c.Pos.Add(model.Vec3{Y: 0.42 * squashY}).Add(fwd.Scale(0.41 * squashXZ)),
				model.Vec3{X: 0.48 * squashXZ, Y: 0.07, Z: 0.04},
				right, up, fwd, trimCol, triUnlit,
			)
		} else {
			baseHalf := model.Vec3{X: 0.62 * squashXZ, Y: 0.34 * squashY, Z: 0.42 * squashXZ}
			p.AddOrientedBox(c.Pos.Add(model.Vec3{Y: baseHalf.Y}), baseHalf, right, up, fwd, bodyCol, triDefault)
		}

		// Lid pivoted around rear top hinge (-fwd).
		openAngle := 0.0
		if c.Opened {
			openAngle = 1.15 + j*0.85
		} else {
			openAngle = math.Max(0, j*0.6)
		}
		openAngle = model.Clamp(openAngle, 0, 1.85)
		ca, sa := math.Cos(openAngle), math.Sin(openAngle)
		lidUp := up.Scale(ca).Sub(fwd.Scale(sa))
		lidFwd := fwd.Scale(ca).Add(up.Scale(sa))

		hinge := c.Pos.Add(model.Vec3{Y: 0.68 * squashY}).Sub(fwd.Scale(0.40 * squashXZ))
		if hasLid && lidMesh != nil {
			p.AddMeshBasis(lidMesh, hinge, model.Vec3{X: 1.28 * squashXZ, Y: 1.30, Z: 1.15 * squashXZ}, right, lidUp, lidFwd, brighten(bodyCol, 1.16), 0.08)
		} else {
			lidHalf := model.Vec3{X: 0.63 * squashXZ, Y: 0.16, Z: 0.42 * squashXZ}
			lidCenter := hinge.Add(lidFwd.Scale(lidHalf.Z)).Add(lidUp.Scale(lidHalf.Y))
			p.AddOrientedBox(lidCenter, lidHalf, right, lidUp, lidFwd, brighten(bodyCol, 1.18), triDefault)
		}

		// Subtle pulsing rarity beacon above unopened chest.
		if !c.Opened {
			bob := 0.12 * math.Sin(t*3.5+float64(c.ID))
			p.AddOctahedron(c.Pos.Add(model.Vec3{Y: 1.50 + bob}), 0.16, 0.24, 0.16, t*2.0, trimCol, triUnlit)
		}
	}
}

func (r *Renderer) drawSlotMachines3D(slots []model.SlotMachine, t float64) {
	p := r.pipe
	camY := p.CamPos.Y
	slotMesh, hasSlot := assets.GetMesh("slot_machine")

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
		exhausted := s.Exhausted()

		bodyCol := rgba(86, 62, 118, 255)
		emissive := 0.12
		if exhausted {
			bodyCol = rgba(52, 54, 62, 255)
			emissive = 0.0
		}

		if hasSlot && slotMesh != nil {
			p.AddMeshBasis(slotMesh, s.Pos, model.Vec3{X: 2.05, Y: 2.35, Z: 1.75}, right, up, fwd, bodyCol, emissive)
		} else {
			chassisCenter := s.Pos.Add(model.Vec3{Y: 1.10})
			p.AddOrientedBox(chassisCenter, model.Vec3{X: 0.72, Y: 1.10, Z: 0.48}, right, up, fwd, bodyCol, triDefault)
		}

		// 3 spinning color-coded reels on the front face.
		reelBase := s.Pos.Add(model.Vec3{Y: 1.38}).Add(fwd.Scale(0.56))
		for k := 0; k < 3; k++ {
			rxOff := float64(k-1) * 0.34
			ang := s.ReelAngles[k]
			if s.Spinning {
				ang += t * (14.0 + float64(k)*3.5)
			}
			idx := int(math.Abs(math.Floor(ang/(math.Pi*0.4)))) % len(reelColors)
			rc := reelColors[idx]
			if exhausted {
				rc = brighten(rc, 0.35)
			}
			ca, sa := math.Cos(ang), math.Sin(ang)
			rUp := up.Scale(ca).Add(fwd.Scale(sa))
			rFwd := fwd.Scale(ca).Sub(up.Scale(sa))
			reelCenter := reelBase.Add(right.Scale(rxOff)).Add(fwd.Scale(0.04))
			p.AddOrientedBox(reelCenter, model.Vec3{X: 0.13, Y: 0.20, Z: 0.12}, right, rUp, rFwd, rc, triUnlit)
		}

		// Top beacon dome (dimmed when exhausted).
		if !exhausted {
			beaconRate := 3.5
			if s.Spinning {
				beaconRate = 18.0
			}
			beaconPulse := 0.75 + 0.25*math.Sin(t*beaconRate+float64(s.ID))
			beaconCol := brighten(rgba(255, 196, 46, 255), beaconPulse)
			if s.LastResult == model.SlotResultJackpot {
				beaconCol = brighten(rgba(255, 240, 120, 255), 1.1)
			}
			p.AddOctahedron(s.Pos.Add(model.Vec3{Y: 2.48}), 0.24, 0.24, 0.24, t*2.5, beaconCol, triUnlit)
		}

		// Mechanical pull-lever on right side driven by LeverJiggle.
		leverPivot := s.Pos.Add(model.Vec3{Y: 1.25}).Add(right.Scale(0.86))
		leverAng := -0.35 + s.LeverJiggle.Pos*2.2
		if s.Spinning {
			leverAng += 0.95 * math.Sin(s.SpinTimer*5.0)
		}
		leverDir := up.Scale(math.Cos(leverAng)).Add(fwd.Scale(math.Sin(leverAng)))
		leverTip := leverPivot.Add(leverDir.Scale(0.76))
		knobCol := rgba(242, 56, 62, 255)
		if exhausted {
			knobCol = rgba(96, 98, 108, 255)
		}
		p.AddBeam3D(leverPivot, leverTip, 0.045, rgba(210, 218, 230, 255), triDefault)
		p.AddOctahedron(leverTip, 0.13, 0.13, 0.13, t, knobCol, triUnlit)
	}
}

func (r *Renderer) drawParkourIdols3D(idols []model.ParkourIdol, t float64) {
	p := r.pipe
	camY := p.CamPos.Y
	idolMesh, hasIdol := assets.GetMesh("parkour_idol")

	for i := range idols {
		id := &idols[i]
		if math.Abs(id.Pos.Y-camY) > 75.0 {
			continue
		}
		bob := 0.20 * math.Sin(t*2.4+id.BobPhase)
		basePos := id.Pos.Add(model.Vec3{Y: bob * 0.5}).Add(id.BobJiggle.Pos)
		totemCenter := basePos.Add(model.Vec3{Y: 1.35})

		coreCol := rgba(68, 224, 245, 255)
		shardCol := rgba(255, 212, 72, 255)
		emissive := 0.28
		if id.Used {
			if id.WasBuff {
				coreCol = rgba(72, 232, 132, 255)
				shardCol = rgba(162, 255, 192, 255)
			} else {
				coreCol = rgba(242, 62, 68, 255)
				shardCol = rgba(255, 132, 78, 255)
			}
			emissive = 0.20
		}

		if hasIdol && idolMesh != nil {
			p.AddMesh(idolMesh, basePos, model.Vec3{X: 1.15, Y: 2.35, Z: 1.15}, id.Yaw+t*0.45, 0, 0, coreCol, emissive)
		} else {
			p.AddPrism(id.Pos.Add(model.Vec3{Y: 0.22}), 0.65, 0.44, 6, id.Yaw, rgba(92, 96, 112, 255), triDefault)
			p.AddOctahedron(totemCenter, 0.42, 0.92, 0.42, id.Yaw+t*0.8, coreCol, triDefault)
		}

		// 3 Orbiting crystal shards with jiggle sway.
		for k := 0; k < 3; k++ {
			ang := t*2.1 + float64(k)*(2*math.Pi/3.0) + id.BobPhase
			orbitR := 0.92 + 0.14*math.Sin(t*3.2+float64(k))
			sp := totemCenter.Add(model.Vec3{
				X: math.Cos(ang) * orbitR,
				Y: 0.22 * math.Sin(ang*2.0),
				Z: math.Sin(ang) * orbitR,
			})
			p.AddOctahedron(sp, 0.14, 0.26, 0.14, ang*1.5, shardCol, triUnlit)
		}
	}
}

func (r *Renderer) drawCoins3D(coins []model.CoinDrop, t float64) {
	p := r.pipe
	camPos := p.CamPos
	gold := rgba(255, 212, 52, 255)
	coinMesh, hasCoin := assets.GetMesh("coin")

	for i := range coins {
		c := &coins[i]
		if c.Collected {
			continue
		}
		if c.Pos.DistSq(camPos) > 58.0*58.0 {
			continue
		}
		ang := c.SpinPhase + t*4.0
		pos := c.Pos.Add(model.Vec3{Y: 0.34 + 0.08*math.Sin(t*4.5+c.SpinPhase)})
		if hasCoin && coinMesh != nil {
			p.AddMesh(coinMesh, pos, model.Vec3{X: 0.48, Y: 0.48, Z: 0.48}, ang, 0, 0, gold, 0.45)
		} else {
			fwd := model.ForwardFromYaw(ang)
			right := model.RightFromYaw(ang)
			p.AddOrientedBox(pos, model.Vec3{X: 0.24, Y: 0.24, Z: 0.05}, right, model.Vec3Up(), fwd, gold, triUnlit)
		}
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
	if p.CamPos.Y-lavaY > 105.0 {
		return
	}

	const gridN = 10
	step := (hw * 2.0) / float64(gridN)

	var pts [gridN + 1][gridN + 1]model.Vec3
	for iz := 0; iz <= gridN; iz++ {
		z := -hw + float64(iz)*step
		for ix := 0; ix <= gridN; ix++ {
			x := -hw + float64(ix)*step
			wave := 0.26*math.Sin(x*0.36+t*2.1) + 0.22*math.Cos(z*0.34-t*1.7) + 0.14*math.Sin((x+z)*0.22+t*3.0)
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
			u := clamp01((avgWave + 0.55) / 1.10)
			var col color.RGBA
			if u < 0.55 {
				col = lerpColor(deepMagma, hotOrange, u/0.55)
			} else {
				col = lerpColor(hotOrange, crestGold, (u-0.55)/0.45)
			}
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
