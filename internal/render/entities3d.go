package render

import (
	"image/color"
	"math"

	"the-babel-tower/internal/assets"
	"the-babel-tower/internal/model"
)

// drawEntities3D renders all 6 enemy archetypes and any active Floor Boss in FloorRoom3D
// using smooth Gouraud-shaded .obj meshes with hit-flash, telegraph rings, and jiggle springs.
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

func enemyMeshName(t model.EnemyType) string {
	switch t {
	case model.EnemyCharger:
		return "enemy_charger"
	case model.EnemyCrusher:
		return "enemy_crusher"
	case model.EnemyBulwark:
		return "enemy_bulwark"
	case model.EnemyWindImp:
		return "enemy_windimp"
	case model.EnemyDrone:
		return "enemy_drone"
	case model.EnemyWraith:
		return "enemy_wraith"
	default:
		return "enemy_charger"
	}
}

func enemyBaseColor(t model.EnemyType) (color.RGBA, float64) {
	switch t {
	case model.EnemyCharger:
		return rgba(228, 52, 46, 255), 0.12
	case model.EnemyCrusher:
		return rgba(154, 118, 92, 255), 0.10
	case model.EnemyBulwark:
		return rgba(78, 118, 168, 255), 0.14
	case model.EnemyWindImp:
		return rgba(56, 224, 248, 255), 0.28
	case model.EnemyDrone:
		return rgba(224, 54, 68, 255), 0.30
	case model.EnemyWraith:
		return rgba(164, 64, 246, 255), 0.32
	default:
		return rgba(220, 80, 60, 255), 0.12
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
	if e.Flying {
		basePos.Y += 0.20 * math.Sin(t*4.5+float64(e.ID))
	}
	center := basePos.Add(model.Vec3{Y: h * 0.5 * jY})

	hitFlash := e.HitFlash > 0
	telegraph := e.State == model.EnemyTelegraph
	attacking := e.State == model.EnemyAttack
	stunned := e.State == model.EnemyStunned || e.StunTimer > 0

	bodyCol, emissive := enemyBaseColor(e.Type)
	if hitFlash {
		bodyCol = rgba(255, 255, 255, 255)
		emissive = 0.92
	} else if telegraph {
		pulse := 0.5 + 0.5*math.Sin(t*24.0)
		bodyCol = lerpColor(bodyCol, rgba(255, 238, 120, 255), 0.52*pulse)
		emissive += 0.30 * pulse
	}

	// Render sculpted .obj mesh (Y in [0,1], radius ~0.5, facing -Z).
	meshScale := model.Vec3{X: rad * 2.15 * jXZ, Y: h * 1.05 * jY, Z: rad * 2.15 * jXZ}
	if mesh, ok := assets.GetMesh(enemyMeshName(e.Type)); ok && mesh != nil {
		p.AddMeshBasis(mesh, basePos, meshScale, right, up, fwd, bodyCol, emissive)
	} else {
		p.AddOrientedBox(center, model.Vec3{X: rad * jXZ, Y: h * 0.48 * jY, Z: rad * jXZ}, right, up, fwd, bodyCol, triDefault)
	}

	// Archetype-specific glowing VFX & combat tells.
	switch e.Type {
	case model.EnemyCrusher:
		if attacking {
			p.AddRing3D(basePos.Add(model.Vec3{Y: 0.12}), up, rad*1.2, rad*2.8, 12, rgba(255, 165, 48, 225), triUnlit)
		}
	case model.EnemyBulwark:
		// Translucent frontal energy shield barrier.
		shieldPos := center.Add(fwd.Scale(rad * 1.10))
		shieldCol := rgba(72, 224, 255, 195)
		if hitFlash {
			shieldCol = rgba(255, 255, 255, 240)
		}
		p.AddOrientedBox(shieldPos, model.Vec3{X: rad * 1.25, Y: h * 0.46, Z: 0.08}, right, up, fwd, shieldCol, triUnlit)
	case model.EnemyDrone:
		if telegraph {
			target := e.TargetPos
			if target.ApproxZero() {
				target = center.Add(fwd.Scale(14.0))
			}
			p.AddBeam3D(center, target, 0.045, rgba(255, 52, 52, 235), triUnlit)
		}
	case model.EnemyWraith:
		if attacking {
			p.AddRing3D(center, up, rad*1.4, rad*2.6, 12, rgba(188, 72, 255, 220), triUnlit)
		}
	}

	// Telegraph warning halo around any enemy winding up an attack.
	if telegraph {
		p.AddRing3D(center.Add(model.Vec3{Y: h * 0.55}), up, rad*0.65, rad*0.95, 10, rgba(255, 216, 54, 245), triUnlit)
	}

	// Orbiting golden stun stars when stunned.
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

func bossMeshName(bt model.BossType) string {
	switch bt {
	case model.BossStoneColossus:
		return "boss_colossus"
	case model.BossWindSeraph:
		return "boss_seraph"
	case model.BossClockworkForger:
		return "boss_forger"
	case model.BossObsidianLeviathan:
		return "boss_leviathan"
	case model.BossBabelArchitect:
		return "boss_architect"
	default:
		return "boss_colossus"
	}
}

func bossVisualStyle(bt model.BossType) (baseCol, accentCol color.RGBA, emissive float64) {
	switch bt {
	case model.BossStoneColossus:
		return rgba(176, 154, 130, 255), rgba(255, 86, 36, 255), 0.10
	case model.BossWindSeraph:
		return rgba(226, 248, 238, 255), rgba(68, 232, 162, 255), 0.25
	case model.BossClockworkForger:
		return rgba(192, 138, 76, 255), rgba(62, 222, 255, 255), 0.18
	case model.BossObsidianLeviathan:
		return rgba(68, 42, 98, 255), rgba(255, 62, 92, 255), 0.22
	case model.BossBabelArchitect:
		return rgba(246, 244, 238, 255), rgba(255, 208, 56, 255), 0.30
	default:
		return rgba(180, 160, 140, 255), rgba(255, 100, 50, 255), 0.15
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

	hoverY := 0.0
	if b.BossType == model.BossWindSeraph || b.BossType == model.BossBabelArchitect {
		hoverY = 0.42 * math.Sin(t*2.4)
	}
	basePos := b.Pos.Add(model.Vec3{X: b.Jiggle.Pos.X * 0.5, Y: hoverY, Z: b.Jiggle.Pos.Z * 0.5})
	center := basePos.Add(model.Vec3{Y: h * 0.5 * jY})

	hitFlash := b.HitFlash > 0
	telegraph := b.State == model.EnemyTelegraph
	phaseBoost := 1.0 + float64(b.Phase-1)*0.10

	bodyCol, accentCol, emissive := bossVisualStyle(b.BossType)
	bodyCol = brighten(bodyCol, phaseBoost)
	if hitFlash {
		bodyCol = rgba(255, 255, 255, 255)
		emissive = 0.94
	} else if telegraph {
		pulse := 0.5 + 0.5*math.Sin(t*22.0)
		bodyCol = lerpColor(bodyCol, rgba(255, 235, 110, 255), 0.48*pulse)
		emissive += 0.28 * pulse
	}

	// Render sculpted .obj boss mesh (Y in [0,1], radius ~0.5, facing -Z).
	bossScale := model.Vec3{X: rad * 2.1 * jXZ, Y: h * 1.06 * jY, Z: rad * 2.1 * jXZ}
	if mesh, ok := assets.GetMesh(bossMeshName(b.BossType)); ok && mesh != nil {
		p.AddMeshBasis(mesh, basePos, bossScale, right, up, fwd, bodyCol, emissive)
	} else {
		p.AddOrientedBox(center, model.Vec3{X: rad * 0.85 * jXZ, Y: h * 0.45 * jY, Z: rad * 0.75 * jXZ}, right, up, fwd, bodyCol, triDefault)
	}

	// Boss-specific luminous aura & signature accents.
	switch b.BossType {
	case model.BossStoneColossus:
		// Glowing crimson weak-point core on back.
		p.AddOctahedron(center.Sub(fwd.Scale(rad*0.78)), 0.65, 0.85, 0.45, t*1.5, accentCol, triUnlit)
	case model.BossWindSeraph:
		p.AddRing3D(center.Add(up.Scale(h*0.44)), up, rad*0.55, rad*0.72, 14, rgba(255, 218, 76, 255), triUnlit)
	case model.BossClockworkForger:
		p.AddRing3D(center, fwd, rad*1.08, rad*1.30, 14, accentCol, triUnlit)
	case model.BossObsidianLeviathan:
		p.AddOctahedron(center.Add(fwd.Scale(rad*1.05)), 0.55, 0.42, 0.68, b.Yaw, accentCol, triUnlit)
	case model.BossBabelArchitect:
		cyan := rgba(82, 238, 255, 255)
		p.AddRing3D(center, model.Vec3{X: math.Sin(t * 1.1), Y: math.Cos(t * 1.1), Z: 0.2}, rad*1.12, rad*1.26, 16, accentCol, triUnlit)
		p.AddRing3D(center, model.Vec3{X: 0.2, Y: math.Sin(t * 1.5), Z: math.Cos(t * 1.5)}, rad*1.42, rad*1.54, 16, cyan, triUnlit)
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
