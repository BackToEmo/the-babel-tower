package physics

import (
	"fmt"
	"image/color"
	"math"

	"the-babel-tower/internal/model"
)

const (
	laserOffDuration       = 2.2
	laserTelegraphDuration = 0.8
	laserActiveDuration    = 1.8
	laserTotalCycle        = laserOffDuration + laserTelegraphDuration + laserActiveDuration

	pendulumDamage  = 10.0
	sweeperDamage   = 8.0
	laserGateDamage = 12.0

	bumperMinUpVel  = 10.8
	bumperCooldown  = 0.22
	updraftBaseLift = 28.0
)

// updateObstacles simulates all 5 dynamic 3D obstacle archetypes in room.Obstacles
// (Pendulum, Sweeper, LaserGate, Updraft, Bumper), steps every obstacle's Jiggle spring,
// and resolves player collisions, knockback, damage, lift, and bounce impulses.
func (e *Engine) updateObstacles(state *model.GameState3D, dt float64) {
	room := state.Room
	if room == nil || len(room.Obstacles) == 0 {
		return
	}

	p := &state.Player
	r := playerRadius(p)
	h := playerActiveHeight(p)

	for i := range room.Obstacles {
		obs := &room.Obstacles[i]

		// Ensure default jiggle spring parameters if caller zero-initialized JiggleSpring1D.
		if obs.Jiggle.Stiffness <= 0 {
			obs.Jiggle.Stiffness = 220.0
		}
		if obs.Jiggle.Damping <= 0 {
			obs.Jiggle.Damping = 14.0
		}
		if obs.Jiggle.MaxDisp <= 0 {
			obs.Jiggle.MaxDisp = 0.45
		}
		obs.Jiggle.Step(dt, 0)

		switch obs.Type {
		case model.ObstaclePendulum:
			e.stepObstaclePendulum(state, obs, r, h, room.ElapsedTime)
		case model.ObstacleSweeper:
			e.stepObstacleSweeper(state, obs, r, h, dt)
		case model.ObstacleLaserGate:
			e.stepObstacleLaserGate(state, obs, r, h, dt)
		case model.ObstacleUpdraft:
			e.stepObstacleUpdraft(state, obs, r, dt)
		case model.ObstacleBumper:
			e.stepObstacleBumper(state, obs, r, h, room.ElapsedTime, dt)
		}
	}
}

// stepObstaclePendulum swings the bob smoothly around obs.Anchor and knocks back/damages the player on contact.
func (e *Engine) stepObstaclePendulum(state *model.GameState3D, obs *model.Obstacle3D, playerR, playerH, elapsed float64) {
	p := &state.Player

	amp := obs.Amplitude
	if amp <= 0 {
		amp = 0.85
	}
	spd := obs.Speed
	if spd == 0 {
		spd = 1.8
	}
	armLen := obs.Size.Y
	if armLen <= 0 {
		armLen = 4.5
	}
	bobR := obs.Size.X
	if bobR <= 0 {
		bobR = 0.85
	}

	swingDir := obs.Axis.Horizontal()
	if swingDir.LenSq() < 1e-6 {
		swingDir = model.Vec3{X: 1}
	} else {
		swingDir = swingDir.Normalize()
	}

	phase := obs.Phase + elapsed*spd
	angle := amp * math.Sin(phase)
	obs.Pos = model.Vec3{
		X: obs.Anchor.X + swingDir.X*math.Sin(angle)*armLen,
		Y: obs.Anchor.Y - math.Cos(angle)*armLen,
		Z: obs.Anchor.Z + swingDir.Z*math.Sin(angle)*armLen,
	}
	obs.Active = true

	if p.InvulnTimer > 0 {
		return
	}

	closestY := model.Clamp(obs.Pos.Y, p.Pos.Y, p.Pos.Y+playerH)
	closestPt := model.Vec3{X: p.Pos.X, Y: closestY, Z: p.Pos.Z}
	diff := closestPt.Sub(obs.Pos)
	if diff.Len() > playerR+bobR {
		return
	}

	// Push away from bob blended with pendulum's instantaneous swing velocity direction.
	swingSign := 1.0
	if math.Cos(phase)*spd < 0 {
		swingSign = -1.0
	}
	pushDir := diff.Horizontal()
	if pushDir.LenSq() < 1e-6 {
		pushDir = swingDir.Scale(swingSign)
	} else {
		pushDir = pushDir.Normalize().Add(swingDir.Scale(swingSign * 0.55)).Normalize()
	}

	resist := model.Clamp(p.Stats.KnockbackResist, 0, model.MaxKnockbackResist)
	kb := pushDir.Scale(9.5 * (1.0 - resist))
	kb.Y = math.Max(p.Vel.Y, 4.5*(1.0-resist*0.5))

	e.applyObstacleHit(state, obs, pendulumDamage, kb, 0.75, "Colpito da un Pendolo", color.RGBA{R: 255, G: 130, B: 60, A: 255})
}

// stepObstacleSweeper rotates a horizontal bar around obs.Anchor so the player can jump over or crouch-slide under.
func (e *Engine) stepObstacleSweeper(state *model.GameState3D, obs *model.Obstacle3D, playerR, playerH, dt float64) {
	p := &state.Player

	spd := obs.Speed
	if spd == 0 {
		spd = 1.6
	}
	obs.Phase += spd * dt
	if obs.Phase > 2*math.Pi {
		obs.Phase -= 2 * math.Pi
	} else if obs.Phase < -2*math.Pi {
		obs.Phase += 2 * math.Pi
	}
	obs.Pos = obs.Anchor
	obs.Active = true

	if p.InvulnTimer > 0 {
		return
	}

	barHalfLen := obs.Size.X
	if barHalfLen <= 0 {
		barHalfLen = 4.2
	}
	barR := obs.Size.Y
	if barR <= 0 {
		barR = 0.22
	}
	barY := obs.Anchor.Y

	// Vertical overlap check: jumping over or crouch-sliding under avoids the bar cleanly.
	if p.Pos.Y >= barY+barR || p.Pos.Y+playerH <= barY-barR {
		return
	}

	dir := model.Vec3{X: math.Cos(obs.Phase), Z: math.Sin(obs.Phase)}
	segA := obs.Anchor.Sub(dir.Scale(barHalfLen))
	segB := obs.Anchor.Add(dir.Scale(barHalfLen))

	closestXZ, distXZ := closestPointOnSegmentXZ(p.Pos, segA, segB)
	if distXZ > playerR+barR {
		return
	}

	// Compute rotational tangent shove + slight outward push + slight downward nudge.
	rel := p.Pos.Sub(obs.Anchor).Horizontal()
	proj := rel.Dot(dir)
	tang := model.Vec3{X: -math.Sin(obs.Phase), Z: math.Cos(obs.Phase)}
	if spd < 0 {
		tang = tang.Neg()
	}
	if proj < 0 {
		tang = tang.Neg()
	}
	away := p.Pos.Sub(closestXZ).Horizontal()
	pushDir := tang
	if away.LenSq() > 1e-6 {
		pushDir = tang.Add(away.Normalize().Scale(0.45)).Normalize()
	}

	resist := model.Clamp(p.Stats.KnockbackResist, 0, model.MaxKnockbackResist)
	kb := pushDir.Scale(10.5 * (1.0 - resist))
	kb.Y = math.Min(p.Vel.Y, -2.5)

	e.applyObstacleHit(state, obs, sweeperDamage, kb, 0.70, "Spazzato via dalla Barra Rotante", color.RGBA{R: 255, G: 195, B: 65, A: 255})
}

// stepObstacleLaserGate cycles OFF (2.2s) -> TELEGRAPH (0.8s) -> ACTIVE (1.8s) and damages on active beam contact.
func (e *Engine) stepObstacleLaserGate(state *model.GameState3D, obs *model.Obstacle3D, playerR, playerH, dt float64) {
	p := &state.Player

	spd := obs.Speed
	if spd <= 0 {
		spd = 1.0
	}
	obs.CycleTimer += dt * spd
	obs.CycleTimer = math.Mod(obs.CycleTimer, laserTotalCycle)
	if obs.CycleTimer < 0 {
		obs.CycleTimer += laserTotalCycle
	}
	obs.Pos = obs.Anchor

	switch {
	case obs.CycleTimer < laserOffDuration:
		obs.Telegraphing = false
		obs.Active = false
	case obs.CycleTimer < laserOffDuration+laserTelegraphDuration:
		obs.Telegraphing = true
		obs.Active = false
	default:
		obs.Telegraphing = false
		obs.Active = true
	}

	if !obs.Active || p.InvulnTimer > 0 {
		return
	}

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
	beamThick := obs.Size.Z
	if beamThick <= 0 {
		beamThick = 0.24
	}
	beamVertHalf := obs.Size.Y
	if beamVertHalf <= 0 {
		beamVertHalf = 0.28
	}

	p1 := obs.Anchor.Sub(beamAxis.Scale(halfLen))
	p2 := obs.Anchor.Add(beamAxis.Scale(halfLen))
	playerCenter := p.Pos.Add(model.Vec3{Y: playerH * 0.5})
	closestOnBeam := closestPointOnSegment3D(playerCenter, p1, p2)

	// Check horizontal & vertical contact (supports both single laser beam and tall vertical laser curtain).
	hit := false
	if math.Abs(beamAxis.Y) < 0.25 && beamVertHalf > 0.35 {
		// Tall curtain/multi-beam gate spanning [Anchor.Y - beamVertHalf, Anchor.Y + beamVertHalf].
		vertOverlap := p.Pos.Y < obs.Anchor.Y+beamVertHalf && p.Pos.Y+playerH > obs.Anchor.Y-beamVertHalf
		horizDist := playerCenter.Sub(closestOnBeam).HorizontalLen()
		hit = vertOverlap && horizDist <= playerR+beamThick
	} else {
		closestPlayerY := model.Clamp(closestOnBeam.Y, p.Pos.Y, p.Pos.Y+playerH)
		closestPlayerPt := model.Vec3{X: p.Pos.X, Y: closestPlayerY, Z: p.Pos.Z}
		hit = closestPlayerPt.Dist(closestOnBeam) <= playerR+math.Max(beamThick, beamVertHalf)
	}
	if !hit {
		return
	}

	pushDir := playerCenter.Sub(closestOnBeam).Horizontal()
	if pushDir.LenSq() < 1e-6 {
		// Fallback perpendicular to beam axis in XZ.
		pushDir = model.Vec3{X: -beamAxis.Z, Z: beamAxis.X}
		if pushDir.LenSq() < 1e-6 {
			pushDir = model.ForwardFromYaw(p.Yaw).Neg()
		}
	}
	pushDir = pushDir.Normalize()

	resist := model.Clamp(p.Stats.KnockbackResist, 0, model.MaxKnockbackResist)
	kb := pushDir.Scale(9.0 * (1.0 - resist))
	kb.Y = math.Max(p.Vel.Y, 3.8*(1.0-resist*0.5))

	e.applyObstacleHit(state, obs, laserGateDamage, kb, 0.80, "Folgorato dalla Barriera Laser", color.RGBA{R: 255, G: 65, B: 85, A: 255})
}

// stepObstacleUpdraft smoothly lifts the player upward inside the thermal air column,
// with extra lift when ParachuteOpen, and emits subtle rising wind particles.
func (e *Engine) stepObstacleUpdraft(state *model.GameState3D, obs *model.Obstacle3D, playerR, dt float64) {
	p := &state.Player

	obs.Pos = obs.Anchor
	obs.Active = true

	radius := obs.Size.X
	if radius <= 0 {
		radius = 2.4
	}
	height := obs.Size.Y
	if height <= 0 {
		height = 12.0
	}
	// Support both net-lift values (e.g. 6..18) and total upward accelerations (>= Gravity+6).
	liftAccel := updraftBaseLift
	if obs.Speed > 0 {
		if obs.Speed < model.Gravity+6.0 {
			liftAccel = model.Gravity + math.Max(10.0, obs.Speed*1.2)
		} else {
			liftAccel = obs.Speed
		}
	}

	// Spawn subtle rising wind particles periodically.
	if (state.TickCount+uint64(maxInt(0, obs.ID)))%7 == 0 {
		ang := float64((state.TickCount*13+uint64(maxInt(1, obs.ID)*7))%360) * (math.Pi / 180.0)
		rad := radius * (0.25 + 0.65*math.Abs(math.Sin(ang*1.7)))
		state.SpawnParticle(model.Particle3D{
			Pos: model.Vec3{
				X: obs.Anchor.X + math.Cos(ang)*rad,
				Y: obs.Anchor.Y + 0.4,
				Z: obs.Anchor.Z + math.Sin(ang)*rad,
			},
			Vel:      model.Vec3{Y: 6.8},
			Size:     0.15,
			Color:    color.RGBA{R: 185, G: 238, B: 255, A: 205},
			Life:     0.75,
			MaxLife:  0.75,
			Gravity:  -2.0,
			Additive: true,
		})
	}

	dx := p.Pos.X - obs.Anchor.X
	dz := p.Pos.Z - obs.Anchor.Z
	effR := radius + playerR
	if dx*dx+dz*dz > effR*effR {
		return
	}
	if p.Pos.Y < obs.Anchor.Y-0.5 || p.Pos.Y > obs.Anchor.Y+height {
		return
	}

	maxLiftVel := 9.6
	accel := liftAccel
	if p.ParachuteOpen {
		maxLiftVel = 14.8
		accel = liftAccel * 1.45
	}
	if p.Vel.Y < maxLiftVel {
		p.Vel.Y = math.Min(maxLiftVel, p.Vel.Y+accel*dt)
	}
	if p.Vel.Y > 0.4 && p.Grounded {
		p.Grounded = false
		p.StandingPlatID = -1
	}
}

// stepObstacleBumper bounces the player outward & upward on contact with the floating repulsor sphere.
func (e *Engine) stepObstacleBumper(state *model.GameState3D, obs *model.Obstacle3D, playerR, playerH, elapsed, dt float64) {
	p := &state.Player

	if obs.Pos.ApproxZero() && !obs.Anchor.ApproxZero() {
		obs.Pos = obs.Anchor
	}
	if !obs.Anchor.ApproxZero() && obs.Amplitude > 0 && obs.Speed > 0 {
		obs.Pos = model.Vec3{
			X: obs.Anchor.X,
			Y: obs.Anchor.Y + math.Sin(obs.Phase+elapsed*obs.Speed)*obs.Amplitude,
			Z: obs.Anchor.Z,
		}
	}
	obs.Active = true

	if obs.CycleTimer > 0 {
		obs.CycleTimer = math.Max(0, obs.CycleTimer-dt)
		return
	}

	bumperR := obs.Size.X
	if bumperR <= 0 {
		bumperR = 0.95
	}

	closestY := model.Clamp(obs.Pos.Y, p.Pos.Y, p.Pos.Y+playerH)
	closestPt := model.Vec3{X: p.Pos.X, Y: closestY, Z: p.Pos.Z}
	toPlayer := closestPt.Sub(obs.Pos)
	if toPlayer.Len() > playerR+bumperR {
		return
	}

	outDir := toPlayer.Horizontal()
	if outDir.LenSq() < 1e-6 {
		outDir = model.ForwardFromYaw(p.Yaw).Neg()
		if outDir.LenSq() < 1e-6 {
			outDir = model.Vec3{X: 1}
		}
	} else {
		outDir = outDir.Normalize()
	}

	p.Vel.X = outDir.X * 11.2
	p.Vel.Z = outDir.Z * 11.2
	p.Vel.Y = math.Max(p.Vel.Y, bumperMinUpVel)
	p.Grounded = false
	p.StandingPlatID = -1
	p.Sliding = false
	p.WallRunning = false
	p.WallClimbing = false
	p.ParachuteOpen = false
	p.JumpsRemaining = p.Stats.ExtraJumps

	obs.CycleTimer = bumperCooldown
	obs.Jiggle.AddImpulse(10.5)
	p.ViewJiggle.AddImpulse(model.Vec3{Y: 2.8})
	p.BodyJiggle.AddImpulse(outDir.Scale(2.8).Add(model.Vec3{Y: 3.2}))
	state.TriggerShake(0.12, 0.14)
	state.QueueSoundAt(model.SoundBounce, obs.Pos, 1.0, 1.15)
	spawnBurstParticles(state, obs.Pos, color.RGBA{R: 85, G: 235, B: 255, A: 255}, 10, 5.5)
}

func (e *Engine) applyObstacleHit(state *model.GameState3D, obs *model.Obstacle3D, dmg float64, kb model.Vec3, invuln float64, deathCause string, particleCol color.RGBA) {
	p := &state.Player

	p.HP -= dmg
	if p.HP <= 0 {
		p.HP = 0
		state.Stats.DeathCauseIT = deathCause
	}
	p.Vel = kb
	p.Grounded = false
	p.StandingPlatID = -1
	p.Sliding = false
	p.WallRunning = false
	p.WallClimbing = false
	p.InvulnTimer = math.Max(p.InvulnTimer, invuln)
	p.KnockbackTimer = math.Max(p.KnockbackTimer, 0.24)

	obs.Jiggle.AddImpulse(6.5)
	p.ViewJiggle.AddImpulse(model.Vec3{Y: -2.2, Z: -1.4})
	p.BodyJiggle.AddImpulse(kb.Scale(0.25))
	state.TriggerShake(0.18, 0.20)
	state.QueueSoundAt(model.SoundEnemyHit, obs.Pos, 1.0, 0.92)
	spawnBurstParticles(state, p.Pos.Add(model.Vec3{Y: 1.0}), particleCol, 10, 5.2)
	state.SpawnDamageNumber(model.DamageNumber3D{
		Pos:   p.Pos.Add(model.Vec3{Y: 1.9}),
		Vel:   model.Vec3{Y: 2.0},
		Text:  fmt.Sprintf("-%.0f", dmg),
		Color: particleCol,
	})
}

func closestPointOnSegmentXZ(pt, a, b model.Vec3) (model.Vec3, float64) {
	abx := b.X - a.X
	abz := b.Z - a.Z
	lenSq := abx*abx + abz*abz
	var t float64
	if lenSq > 1e-9 {
		t = ((pt.X-a.X)*abx + (pt.Z-a.Z)*abz) / lenSq
		t = model.Clamp(t, 0, 1)
	}
	c := model.Vec3{X: a.X + abx*t, Y: a.Y, Z: a.Z + abz*t}
	dx := pt.X - c.X
	dz := pt.Z - c.Z
	return c, math.Sqrt(dx*dx + dz*dz)
}

func closestPointOnSegment3D(pt, a, b model.Vec3) model.Vec3 {
	ab := b.Sub(a)
	lenSq := ab.LenSq()
	if lenSq < 1e-9 {
		return a
	}
	t := model.Clamp(pt.Sub(a).Dot(ab)/lenSq, 0, 1)
	return a.Add(ab.Scale(t))
}
