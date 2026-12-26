package render

import (
	"image/color"
	"math"

	"the-babel-tower/internal/model"
)

// drawEntities3D renders all 6 enemy archetypes and any active Floor Boss in FloorRoom3D.
func (r *Renderer) drawEntities3D(state *model.GameState3D) {
	room := state.Room
	if room == nil {
		return
	}
	t := room.ElapsedTime
	for i := range room.Enemies {
		e := &room.Enemies[i]
		if !e.Alive {
			continue
		}
		if math.Abs(e.Pos.Y-r.pipe.CamPos.Y) > 85.0 {
			continue
		}
		r.drawEnemy3D(e, t)
	}
	if room.Boss != nil && room.Boss.Active && !room.Boss.Defeated {
		r.drawBoss3D(room.Boss, t)
	}
}

func (r *Renderer) drawEnemy3D(e *model.Enemy3D, t float64) {
	p := r.pipe
	fwd := model.ForwardFromYaw(e.Yaw)
	right := model.RightFromYaw(e.Yaw)
	up := model.Vec3Up()

	// Squash/stretch from Enemy3D.Jiggle.
	jY := model.Clamp(1.0+e.Jiggle.Pos.Y*0.65, 0.65, 1.45)
	jXZ := model.Clamp(1.0-e.Jiggle.Pos.Y*0.30, 0.75, 1.35)
	rad := e.Radius
	if rad <= 0 {
		rad = 0.65
	}
	h := e.Height
	if h <= 0 {
		h = 1.6
	}

	basePos := e.Pos.Add(model.Vec3{X: e.Jiggle.Pos.X * 0.45, Z: e.Jiggle.Pos.Z * 0.45})
	center := basePos.Add(model.Vec3{Y: h * 0.5 * jY})

	hitFlash := e.HitFlash > 0
	telegraph := e.State == model.EnemyTelegraph
	attacking := e.State == model.EnemyAttack
	stunned := e.State == model.EnemyStunned || e.StunTimer > 0

	pickCol := func(normalCol color.RGBA) color.RGBA {
		if hitFlash {
			return rgba(255, 255, 255, 255)
		}
		if telegraph {
			pulse := 0.5 + 0.5*math.Sin(t*24.0)
			return lerpColor(normalCol, rgba(255, 238, 120, 255), 0.55*pulse)
		}
		return normalCol
	}

	switch e.Type {
	case model.EnemyCharger:
		// Crimson angular bull-ram with swept forward ivory/gold horns.
		bodyCol := pickCol(rgba(228, 46, 42, 255))
		hornCol := pickCol(rgba(255, 224, 130, 255))
		hunch := 0.0
		if telegraph {
			hunch = -0.18
		}
		bCenter := center.Add(model.Vec3{Y: hunch})
		p.AddOrientedBox(bCenter, model.Vec3{X: rad * 0.85 * jXZ, Y: h * 0.36 * jY, Z: rad * 1.10 * jXZ}, right, up, fwd, bodyCol, triDefault)
		// Head wedge + glowing eyes.
		head := bCenter.Add(fwd.Scale(rad * 0.95)).Add(up.Scale(h * 0.14))
		p.AddOrientedBox(head, model.Vec3{X: rad * 0.52, Y: h * 0.22, Z: rad * 0.48}, right, up, fwd, brighten(bodyCol, 0.85), triDefault)
		// Swept forward horns!
		for _, s := range []float64{-1, 1} {
			hBase := head.Add(right.Scale(s * rad * 0.42))
			hTip := hBase.Add(fwd.Scale(rad * 0.85)).Add(up.Scale(0.28)).Add(right.Scale(s * 0.18))
			p.AddCylinder(hBase, hTip, 0.11, 0.02, 4, hornCol, triDefault)
		}

	case model.EnemyCrusher:
		// Heavy amber-slate blocky juggernaut with oversized smasher fists & magma core.
		armorCol := pickCol(rgba(116, 102, 92, 255))
		coreCol := pickCol(rgba(255, 138, 36, 255))
		p.AddOrientedBox(center, model.Vec3{X: rad * 1.05 * jXZ, Y: h * 0.46 * jY, Z: rad * 0.95 * jXZ}, right, up, fwd, armorCol, triDefault)
		p.AddOrientedBox(center.Add(fwd.Scale(rad*0.86)), model.Vec3{X: rad * 0.45, Y: h * 0.22, Z: 0.14}, right, up, fwd, coreCol, triUnlit)
		armLift := 0.0
		if telegraph {
			armLift = 0.65
		} else if attacking {
			armLift = -0.35
		}
		for _, s := range []float64{-1, 1} {
			fist := center.Add(right.Scale(s * rad * 1.32)).Add(up.Scale(armLift))
			p.AddOrientedBox(fist, model.Vec3{X: rad * 0.42, Y: h * 0.34, Z: rad * 0.44}, right, up, fwd, brighten(armorCol, 1.15), triDefault)
		}
		if attacking {
			p.AddRing3D(basePos.Add(model.Vec3{Y: 0.12}), up, rad*1.2, rad*2.8, 12, rgba(255, 165, 48, 225), triUnlit)
		}

	case model.EnemyBulwark:
		// Steel-blue sentinel with wide glowing hexagonal energy shield in front.
		bodyCol := pickCol(rgba(74, 104, 146, 255))
		shieldCol := pickCol(rgba(68, 224, 255, 225))
		p.AddOrientedBox(center, model.Vec3{X: rad * 0.92 * jXZ, Y: h * 0.48 * jY, Z: rad * 0.78 * jXZ}, right, up, fwd, bodyCol, triDefault)
		p.AddOrientedBox(center.Add(up.Scale(h*0.44)), model.Vec3{X: rad * 0.42, Y: 0.22, Z: rad * 0.42}, right, up, fwd, rgba(235, 240, 248, 255), triDefault)
		// Frontal hexagonal energy shield!
		shieldPos := center.Add(fwd.Scale(rad * 1.12))
		p.AddOrientedBox(shieldPos, model.Vec3{X: rad * 1.35, Y: h * 0.50, Z: 0.10}, right, up, fwd, shieldCol, triUnlit)
		p.AddOrientedBox(shieldPos.Add(fwd.Scale(0.08)), model.Vec3{X: rad * 0.85, Y: h * 0.32, Z: 0.05}, right, up, fwd, rgba(255, 228, 110, 255), triUnlit)

	case model.EnemyWindImp:
		// Hovering cyan diamond imp with flapping wing-fins.
		hover := 0.20 * math.Sin(t*5.0+float64(e.ID))
		hc := center.Add(model.Vec3{Y: hover})
		coreCol := pickCol(rgba(52, 226, 248, 255))
		wingCol := pickCol(rgba(215, 248, 255, 255))
		p.AddOctahedron(hc, rad*0.72*jXZ, h*0.48*jY, rad*0.72*jXZ, e.Yaw, coreCol, triDefault)
		flap := math.Sin(t*14.0+float64(e.ID)) * 0.42
		for _, s := range []float64{-1, 1} {
			wPos := hc.Add(right.Scale(s * rad * 1.15)).Add(up.Scale(flap * 0.35))
			p.AddOrientedBox(wPos, model.Vec3{X: rad * 0.70, Y: 0.08, Z: rad * 0.38}, right, up, fwd, wingCol, triDefault)
		}

	case model.EnemyDrone:
		// Twin-ring hovering crimson turret drone with targeting laser on telegraph.
		hover := 0.14 * math.Sin(t*4.0+float64(e.ID))
		hc := center.Add(model.Vec3{Y: hover})
		coreCol := pickCol(rgba(220, 48, 62, 255))
		ringCol := pickCol(rgba(64, 70, 86, 255))
		p.AddOctahedron(hc, rad*0.64*jXZ, rad*0.64*jY, rad*0.64*jXZ, t*2.5, coreCol, triUnlit)
		p.AddRing3D(hc, model.Vec3{X: math.Sin(t * 2.4), Y: 1, Z: math.Cos(t * 2.4)}, rad*0.86, rad*1.08, 10, ringCol, triDefault)
		p.AddRing3D(hc, model.Vec3{X: math.Cos(t * 3.1), Y: 0.3, Z: math.Sin(t * 3.1)}, rad*1.05, rad*1.20, 10, coreCol, triUnlit)
		if telegraph {
			// Aimed red laser telegraph line toward TargetPos!
			target := e.TargetPos
			if target.ApproxZero() {
				target = hc.Add(fwd.Scale(14.0))
			}
			p.AddBeam3D(hc, target, 0.045, rgba(255, 52, 52, 235), triUnlit)
		}

	case model.EnemyWraith:
		// Floating violet-obsidian octahedron with orbiting jagged shadow blades.
		hover := 0.25 * math.Sin(t*3.5+float64(e.ID))
		hc := center.Add(model.Vec3{Y: hover})
		coreCol := pickCol(rgba(156, 56, 242, 255))
		bladeCol := pickCol(rgba(48, 28, 72, 255))
		p.AddOctahedron(hc, rad*0.75*jXZ, h*0.58*jY, rad*0.75*jXZ, -t*1.8, coreCol, triDefault)
		p.AddOctahedron(hc, rad*0.36, h*0.30, rad*0.36, t*3.4, rgba(255, 92, 210, 255), triUnlit)
		for k := 0; k < 4; k++ {
			ang := t*2.6 + float64(k)*(math.Pi*0.5)
			bp := hc.Add(model.Vec3{X: math.Cos(ang) * rad * 1.25, Y: 0.15 * math.Sin(ang * 2), Z: math.Sin(ang) * rad * 1.25})
			p.AddOctahedron(bp, 0.16, 0.42, 0.16, ang, bladeCol, triDefault)
		}
		if attacking {
			p.AddRing3D(hc, up, rad*1.4, rad*2.6, 12, rgba(188, 72, 255, 220), triUnlit)
		}
	}

	// Telegraph warning halo around any enemy winding up an attack.
	if telegraph {
		p.AddRing3D(center.Add(model.Vec3{Y: h * 0.55}), up, rad*0.65, rad*0.95, 10, rgba(255, 216, 54, 245), triUnlit)
	}

	// Orbiting golden stun stars when stunned!
	if stunned {
		for k := 0; k < 3; k++ {
			ang := t*6.5 + float64(k)*(2*math.Pi/3.0)
			sp := center.Add(model.Vec3{
				X: math.Cos(ang) * rad * 0.9,
				Y: h*0.58 + 0.1,
				Z: math.Sin(ang) * rad * 0.9,
			})
			p.AddOctahedron(sp, 0.12, 0.12, 0.12, ang, rgba(255, 232, 72, 255), triUnlit)
		}
	}
}

func (r *Renderer) drawBoss3D(b *model.Boss3D, t float64) {
	p := r.pipe
	fwd := model.ForwardFromYaw(b.Yaw)
	right := model.RightFromYaw(b.Yaw)
	up := model.Vec3Up()

	rad := b.Radius
	if rad <= 0 {
		rad = 2.6
	}
	h := b.Height
	if h <= 0 {
		h = 5.4
	}

	jY := model.Clamp(1.0+b.Jiggle.Pos.Y*0.45, 0.72, 1.35)
	jXZ := model.Clamp(1.0-b.Jiggle.Pos.Y*0.22, 0.82, 1.25)
	center := b.Pos.Add(model.Vec3{X: b.Jiggle.Pos.X * 0.5, Y: h * 0.5 * jY, Z: b.Jiggle.Pos.Z * 0.5})

	hitFlash := b.HitFlash > 0
	telegraph := b.State == model.EnemyTelegraph
	phaseBoost := 1.0 + float64(b.Phase-1)*0.12

	pick := func(c color.RGBA) color.RGBA {
		if hitFlash {
			return rgba(255, 255, 255, 255)
		}
		if telegraph {
			pulse := 0.5 + 0.5*math.Sin(t*22.0)
			return lerpColor(c, rgba(255, 235, 110, 255), 0.50*pulse)
		}
		return brighten(c, phaseBoost)
	}

	switch b.BossType {
	case model.BossStoneColossus:
		// Floor 20 — Towering sandstone titan with articulated boulder arms & glowing crimson weak core.
		stone := pick(rgba(164, 146, 126, 255))
		magma := pick(rgba(255, 86, 36, 255))
		p.AddOrientedBox(center, model.Vec3{X: rad * 0.82 * jXZ, Y: h * 0.42 * jY, Z: rad * 0.68 * jXZ}, right, up, fwd, stone, triDefault)
		// Head monolith & glowing visor.
		head := center.Add(up.Scale(h * 0.48))
		p.AddOrientedBox(head, model.Vec3{X: rad * 0.42, Y: h * 0.16, Z: rad * 0.42}, right, up, fwd, brighten(stone, 1.12), triDefault)
		p.AddOrientedBox(head.Add(fwd.Scale(rad*0.43)), model.Vec3{X: rad * 0.34, Y: 0.24, Z: 0.12}, right, up, fwd, magma, triUnlit)
		// Glowing crimson weak core on back!
		p.AddOctahedron(center.Sub(fwd.Scale(rad*0.78)), 0.72, 0.95, 0.45, t*1.5, rgba(255, 52, 48, 255), triUnlit)
		// Articulated mega-arms & floating pauldrons.
		armSwing := math.Sin(t*3.2) * 0.55
		if telegraph {
			armSwing = 1.65
		}
		for _, s := range []float64{-1, 1} {
			sh := center.Add(right.Scale(s * rad * 1.15)).Add(up.Scale(h * 0.22))
			p.AddOctahedron(sh, 0.78, 0.62, 0.78, t*s, brighten(stone, 0.86), triDefault)
			fist := sh.Add(up.Scale(-h*0.32 + armSwing)).Add(fwd.Scale(rad * 0.35))
			p.AddCylinder(sh, fist, 0.42, 0.56, 6, stone, triDefault)
		}

	case model.BossWindSeraph:
		// Floor 40 — Radiant emerald-white celestial entity with 6 sweeping geometric wing blades & halo.
		bodyCol := pick(rgba(232, 248, 240, 255))
		wingCol := pick(rgba(64, 224, 152, 255))
		gold := pick(rgba(255, 218, 76, 255))
		hover := 0.45 * math.Sin(t*2.8)
		hc := center.Add(model.Vec3{Y: hover})
		p.AddOctahedron(hc, rad*0.58*jXZ, h*0.48*jY, rad*0.58*jXZ, t*0.8, bodyCol, triDefault)
		p.AddRing3D(hc.Add(up.Scale(h*0.44)), up, rad*0.55, rad*0.72, 12, gold, triUnlit)
		// 6 Sweeping wing blades (3 per side).
		for tier := -1; tier <= 1; tier++ {
			flap := math.Sin(t*5.5+float64(tier)*0.8) * 0.45
			for _, s := range []float64{-1, 1} {
				wPos := hc.Add(right.Scale(s * (rad * 1.35 + float64(tier)*0.25))).Add(up.Scale(float64(tier)*0.95 + flap))
				p.AddOrientedBox(wPos, model.Vec3{X: rad * 0.95, Y: 0.16, Z: 0.52}, right, up, fwd, wingCol, triUnlit)
			}
		}

	case model.BossClockworkForger:
		// Floor 60 — Bronze-and-chrome industrial titan with counter-rotating gear rings & furnace core.
		bronze := pick(rgba(176, 124, 68, 255))
		chrome := pick(rgba(206, 218, 232, 255))
		furnace := pick(rgba(56, 218, 255, 255))
		p.AddPrism(center, rad*0.85*jXZ, h*0.72*jY, 8, b.Yaw, bronze, triDefault)
		p.AddOctahedron(center.Add(fwd.Scale(rad*0.72)), 0.72, 0.72, 0.42, t*3.0, furnace, triUnlit)
		// Twin counter-rotating mechanical gear rings.
		p.AddRing3D(center, fwd, rad*1.12, rad*1.42, 14, chrome, triDefault)
		p.AddRing3D(center, up, rad*1.05, rad*1.32, 14, bronze, triDefault)
		// Twin hydraulic piston arms.
		for _, s := range []float64{-1, 1} {
			piston := math.Sin(t*6.0+s*math.Pi*0.5) * 0.85
			a0 := center.Add(right.Scale(s * rad * 1.05))
			a1 := a0.Add(fwd.Scale(rad*0.95 + piston))
			p.AddCylinder(a0, a1, 0.46, 0.34, 6, chrome, triDefault)
			p.AddOctahedron(a1, 0.55, 0.55, 0.55, t*4.0, furnace, triUnlit)
		}

	case model.BossObsidianLeviathan:
		// Floor 80 — Serpentine obsidian dragon-serpent with segmented trailing body spires & magma jaws.
		obs := pick(rgba(48, 32, 72, 255))
		crimson := pick(rgba(248, 56, 86, 255))
		// Head + jaws.
		p.AddOrientedBox(center.Add(fwd.Scale(rad*0.5)), model.Vec3{X: rad * 0.68, Y: rad * 0.56, Z: rad * 0.92}, right, up, fwd, obs, triDefault)
		p.AddOctahedron(center.Add(fwd.Scale(rad*1.25)), 0.58, 0.42, 0.72, b.Yaw, crimson, triUnlit)
		// 5 Undulating serpentine body segments trailing behind!
		for k := 1; k <= 5; k++ {
			kf := float64(k)
			sway := math.Sin(t*3.8-kf*0.75) * 1.15
			bob := math.Cos(t*2.9-kf*0.65) * 0.65
			segPos := center.Sub(fwd.Scale(kf * 1.45)).Add(right.Scale(sway)).Add(up.Scale(bob))
			scale := 1.0 - kf*0.12
			p.AddOctahedron(segPos, rad*0.56*scale, rad*0.52*scale, rad*0.72*scale, b.Yaw, obs, triDefault)
			// Glowing dorsal magma fin.
			p.AddOctahedron(segPos.Add(up.Scale(rad*0.65*scale)), 0.16, 0.58*scale, 0.42*scale, b.Yaw, crimson, triUnlit)
		}

	case model.BossBabelArchitect:
		// Floor 100 — Transcendent white-marble & radiant-gold hyper-monolith with 3 orthogonal astrolabe rings!
		marble := pick(rgba(246, 244, 238, 255))
		gold := pick(rgba(255, 206, 52, 255))
		cyan := pick(rgba(82, 238, 255, 255))
		hover := 0.55 * math.Sin(t*2.2)
		hc := center.Add(model.Vec3{Y: hover})
		p.AddOctahedron(hc, rad*0.72*jXZ, h*0.56*jY, rad*0.72*jXZ, t*0.9, marble, triDefault)
		p.AddOctahedron(hc, rad*0.38, h*0.30, rad*0.38, -t*2.4, cyan, triUnlit)
		// 3 Orthogonal spinning golden astrolabe rings.
		p.AddRing3D(hc, model.Vec3{X: math.Sin(t * 1.1), Y: math.Cos(t * 1.1), Z: 0.2}, rad*1.15, rad*1.32, 16, gold, triUnlit)
		p.AddRing3D(hc, model.Vec3{X: 0.2, Y: math.Sin(t * 1.5), Z: math.Cos(t * 1.5)}, rad*1.45, rad*1.60, 16, gold, triUnlit)
		p.AddRing3D(hc, model.Vec3{X: math.Cos(t * 1.9), Y: 0.25, Z: math.Sin(t * 1.9)}, rad*1.75, rad*1.88, 16, cyan, triUnlit)
		// Crown shards orbiting overhead.
		for k := 0; k < 6; k++ {
			ang := t*1.8 + float64(k)*(math.Pi/3.0)
			cp := hc.Add(model.Vec3{X: math.Cos(ang) * rad * 1.1, Y: h*0.55 + 0.3*math.Sin(t*3+float64(k)), Z: math.Sin(ang) * rad * 1.1})
			p.AddOctahedron(cp, 0.24, 0.56, 0.24, ang, gold, triUnlit)
		}
	}

	// Boss Energy Shield Sphere (orthogonal glowing rings when ShieldActive).
	if b.ShieldActive {
		shCol := rgba(86, 224, 255, 210)
		shR := math.Max(rad, h*0.42) * 1.22
		p.AddRing3D(center, up, shR*0.92, shR, 16, shCol, triUnlit)
		p.AddRing3D(center, right, shR*0.92, shR, 16, shCol, triUnlit)
		p.AddRing3D(center, fwd, shR*0.92, shR, 16, shCol, triUnlit)
	}

	// Dramatic attack telegraph ring beneath boss.
	if telegraph {
		pulseR := rad * (1.4 + 0.35*math.Sin(t*18.0))
		p.AddRing3D(b.Pos.Add(model.Vec3{Y: 0.25}), up, pulseR*0.85, pulseR, 16, rgba(255, 76, 48, 240), triUnlit)
	}
}
