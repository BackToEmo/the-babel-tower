package enemies

import (
	"image/color"
	"math"

	"the-babel-tower/internal/model"
)

const (
	// Grounded Archetype 1: EnemyCharger (Spintore / Ariete)
	chargerPatrolSpeed      = 2.9
	chargerDetectHoriz      = 11.5
	chargerDetectVert       = 2.8
	chargerTelegraphEarly   = 0.85
	chargerTelegraphLate    = 0.52
	chargerChargeSpeedEarly = 10.5
	chargerChargeSpeedLate  = 14.5
	chargerChargeDur        = 0.68
	chargerRecoverEarly     = 0.85
	chargerRecoverLate      = 0.60
	chargerCooldownEarly    = 1.80
	chargerCooldownLate     = 1.15
	chargerDownBias         = 4.0

	// Grounded Archetype 2: EnemyCrusher (Martello / Frantumatore)
	crusherPatrolSpeed    = 1.65
	crusherDetectHoriz    = 8.2
	crusherDetectVert     = 4.2
	crusherTelegraphEarly = 1.05
	crusherTelegraphLate  = 0.65
	crusherLeapUpVel      = 6.8
	crusherLeapHorizSpd   = 5.6
	crusherSlamMaxDur     = 0.72
	crusherShockRadius    = 4.8
	crusherShockVertHalf  = 2.8
	crusherRecoverEarly   = 1.15
	crusherRecoverLate    = 0.85
	crusherCooldownEarly  = 2.35
	crusherCooldownLate   = 1.55
	crusherDownBias       = 6.5

	// Grounded Archetype 3: EnemyBulwark (Guardia Scudo / Bastione)
	bulwarkPatrolSpeed    = 1.85
	bulwarkTurnSpeed      = 2.4 // rad/s — deliberate so agile players can flank
	bulwarkWatchRange     = 13.0
	bulwarkDetectHoriz    = 7.0
	bulwarkDetectVert     = 2.6
	bulwarkTelegraphEarly = 0.90
	bulwarkTelegraphLate  = 0.55
	bulwarkBashSpeedEarly = 8.0
	bulwarkBashSpeedLate  = 11.0
	bulwarkBashDur        = 0.48
	bulwarkBashHitRadius  = 2.35
	bulwarkRecoverEarly   = 1.00
	bulwarkRecoverLate    = 0.72
	bulwarkCooldownEarly  = 2.10
	bulwarkCooldownLate   = 1.35
	bulwarkDownBias       = 4.5

	// Flying Archetype 4: EnemyWindImp (Soffiatore / Folletto del Vento)
	windImpHoverSpeed     = 4.2
	windImpSwoopRange     = 16.0
	windImpAttackRange    = 9.8
	windImpTelegraphEarly = 0.95
	windImpTelegraphLate  = 0.58
	windImpGustDur        = 0.45
	windImpGustRange      = 8.5
	windImpGustCosHalf    = 0.82 // ~35 deg half-angle cone
	windImpRecoverEarly   = 0.75
	windImpRecoverLate    = 0.52
	windImpCooldownEarly  = 2.50
	windImpCooldownLate   = 1.65
	windImpDownBias       = 6.0

	// Flying Archetype 5: EnemyDrone (Balestriere Aereo / Drone)
	droneStrafeSpeed    = 3.8
	droneDetectRange    = 26.0
	droneTelegraphEarly = 1.10
	droneTelegraphLate  = 0.68
	droneAimLockWindow  = 0.28 // locks final 0.28s for crisp, fair dodging
	droneAttackDur      = 0.20
	droneRecoverEarly   = 0.65
	droneRecoverLate    = 0.45
	droneCooldownEarly  = 2.40
	droneCooldownLate   = 1.55
	droneProjSpeedEarly = 13.5 // m/s on Floor 1 (calm, dodgeable)
	droneProjSpeedLate  = 22.5 // m/s on Floor 100 (intense late-tower threat)
	droneProjRadius     = 0.30
	droneProjLife       = 4.2 // comfortably spans the 48m × 48m shaft
	droneProjDownBias   = 5.5

	// Flying Archetype 6: EnemyWraith (Vortice / Spettro)
	wraithDriftSpeed       = 4.1
	wraithDetectRange      = 17.5
	wraithTriggerRange     = 8.2
	wraithLeashRadius      = 15.0
	wraithTelegraphEarly   = 1.05
	wraithTelegraphLate    = 0.64
	wraithVortexDur        = 1.50
	wraithVortexRadius     = 6.8
	wraithVortexPullEarly  = 15.0 // m/s^2 downward gravity pull on Floor 1
	wraithVortexPullLate   = 23.5 // m/s^2 downward gravity pull on Floor 100
	wraithRecoverEarly     = 0.85
	wraithRecoverLate      = 0.60
	wraithCooldownEarly    = 2.80
	wraithCooldownLate     = 1.95
	wraithDownBias         = 5.5
)

// enemyRuntime stores transient per-enemy AI bookkeeping that does not need to live in model.Enemy3D.
type enemyRuntime struct {
	patrolDir  model.Vec3
	hoverPhase float64
	attackDir  model.Vec3
	hitApplied bool
	didLeap    bool
	slammed    bool
	firedShot  bool
	strafeSign float64
}

// System updates all grounded and flying 3D enemies and enemy projectiles inside FloorRoom3D.
type System struct {
	lastSeed  int64
	lastFloor int
	runtime   map[int]*enemyRuntime
}

// NewSystem creates a new 3D enemy simulation system implementing model.EnemySystem3D.
func NewSystem() *System {
	return &System{
		runtime: make(map[int]*enemyRuntime),
	}
}

// Compile-time interface check.
var _ model.EnemySystem3D = (*System)(nil)

func (s *System) getRuntime(e *model.Enemy3D) *enemyRuntime {
	rt, ok := s.runtime[e.ID]
	if !ok {
		angle := float64((e.ID*37)%360) * math.Pi / 180.0
		dir := model.Vec3{X: math.Cos(angle), Z: math.Sin(angle)}.Normalize()
		if dir.ApproxZero() {
			dir = model.Vec3{X: 1}
		}
		sign := 1.0
		if e.ID%2 == 0 {
			sign = -1.0
		}
		rt = &enemyRuntime{
			patrolDir:  dir,
			hoverPhase: angle,
			strafeSign: sign,
		}
		s.runtime[e.ID] = rt
	}
	return rt
}

// Update advances all grounded/flying enemies, jiggle springs, lava ring-out kills,
// weapon-kill coin drops, and non-player projectiles in state.Room by dt seconds.
func (s *System) Update(state *model.GameState3D, dt float64) {
	if state == nil || state.Room == nil || dt <= 0 {
		return
	}

	room := state.Room
	if s.lastSeed != room.Seed || s.lastFloor != room.Floor {
		clear(s.runtime)
		s.lastSeed = room.Seed
		s.lastFloor = room.Floor
	}

	halfW := effectiveRoomHalfWidth(room)
	roomH := room.Height
	if roomH <= 0 {
		roomH = model.RoomHeight
	}
	lavaY := room.EffectiveLavaY()
	enemyDT := dt * enemyTimeScale(&state.Player)

	for i := range room.Enemies {
		e := &room.Enemies[i]
		if !e.Alive {
			continue
		}

		ensureEnemyDefaults(state, e, room.Floor)

		// Weapon kill check (player damage reduced HP <= 0 during physics step).
		if e.HP <= 0 {
			handleEnemyWeaponDeath(state, e)
			continue
		}

		// Pre-step lava ring-out check (e.g., knocked into lava or rising lava engulfed enemy).
		if e.Pos.Y <= lavaY+0.25 {
			handleEnemyLavaRingOut(state, e)
			continue
		}

		rt := s.getRuntime(e)

		// Decay visual hit flash & cooldown timers.
		if e.HitFlash > 0 {
			e.HitFlash -= dt
			if e.HitFlash < 0 {
				e.HitFlash = 0
			}
		}
		if e.CooldownTimer > 0 {
			e.CooldownTimer -= enemyDT
			if e.CooldownTimer < 0 {
				e.CooldownTimer = 0
			}
		}

		// Stunned state overrides archetype AI until StunTimer expires.
		if e.State == model.EnemyStunned || e.StunTimer > 0 {
			e.State = model.EnemyStunned
			e.StunTimer -= enemyDT
			e.StateTimer = e.StunTimer
			if e.StunTimer <= 0 {
				e.StunTimer = 0
				e.State = model.EnemyPatrol
				e.CooldownTimer = math.Max(e.CooldownTimer, 0.70)
			}
		} else {
			switch e.Type {
			case model.EnemyCharger:
				s.updateCharger(state, e, rt, enemyDT)
			case model.EnemyCrusher:
				s.updateCrusher(state, e, rt, enemyDT)
			case model.EnemyBulwark:
				s.updateBulwark(state, e, rt, enemyDT)
			case model.EnemyWindImp:
				s.updateWindImp(state, e, rt, enemyDT)
			case model.EnemyDrone:
				s.updateDrone(state, e, rt, enemyDT)
			case model.EnemyWraith:
				s.updateWraith(state, e, rt, enemyDT)
			default:
				s.updateCharger(state, e, rt, enemyDT)
			}
		}

		// Apply 3D physics (gravity & platform collisions for grounded; damped aerial motion for flying).
		if e.Flying {
			s.stepFlyingPhysics(room, e, rt, enemyDT, halfW, roomH, lavaY)
		} else {
			s.stepGroundedPhysics(state, room, e, enemyDT, halfW, roomH)
		}

		// Step enemy 3D jiggle spring (squash/stretch on hit, attack, bounce, hover).
		e.Jiggle.Step(dt, model.Vec3{})

		// Post-physics lava ring-out check (grounded enemy knocked off platform or flying enemy dunked).
		if e.Alive && e.Pos.Y <= lavaY+0.25 {
			handleEnemyLavaRingOut(state, e)
		}
	}

	// Update all non-player (enemy & boss) 3D projectiles.
	s.updateEnemyProjectiles(state, dt, halfW, roomH, lavaY)
}

// ============================================================================
// Grounded Enemy Physics & Platform Support
// ============================================================================

func (s *System) stepGroundedPhysics(state *model.GameState3D, room *model.FloorRoom3D, e *model.Enemy3D, dt, halfW, roomH float64) {
	prevY := e.Pos.Y

	// Apply downward gravity (-Y).
	e.Vel.Y -= model.Gravity * dt
	if e.Vel.Y < -model.MaxFallSpeed {
		e.Vel.Y = -model.MaxFallSpeed
	}

	// Integrate position.
	e.Pos = e.Pos.Add(e.Vel.Scale(dt))

	// Clamp within shaft bounds.
	hitShaft := clampInsideShaft(&e.Pos, &e.Vel, e.Radius, halfW)
	if hitShaft && e.State == model.EnemyAttack && e.Type == model.EnemyCharger {
		e.State = model.EnemyRecover
		e.StateTimer = scaleByFloor(chargerRecoverEarly, chargerRecoverLate, room.Floor)
		e.CooldownTimer = scaleByFloor(chargerCooldownEarly, chargerCooldownLate, room.Floor)
		e.Jiggle.AddImpulse(model.Vec3{Y: -4.5})
	}
	if e.Pos.Y > roomH-e.Height {
		e.Pos.Y = roomH - e.Height
		if e.Vel.Y > 0 {
			e.Vel.Y = 0
		}
	}

	// Resolve platform top-surface landing and horizontal pillar collisions.
	grounded := false
	e.PlatformID = -1
	eBounds := e.Bounds()

	for i := range room.Platforms {
		p := &room.Platforms[i]
		if p.Broken {
			continue
		}

		// Horizontal overlap check with generous foot tolerance.
		overXZ := e.Pos.X+e.Radius*0.75 > p.Bounds.Min.X &&
			e.Pos.X-e.Radius*0.75 < p.Bounds.Max.X &&
			e.Pos.Z+e.Radius*0.75 > p.Bounds.Min.Z &&
			e.Pos.Z-e.Radius*0.75 < p.Bounds.Max.Z

		topY := p.Bounds.Max.Y
		if overXZ && e.Vel.Y <= 0 && prevY >= topY-0.35 && e.Pos.Y <= topY+0.12 {
			impactVy := -e.Vel.Y
			e.Pos.Y = topY
			e.PlatformID = p.ID
			grounded = true

			if p.Type == model.PlatformBounce {
				bf := p.BounceFactor
				if bf <= 0 {
					bf = 1.4
				}
				e.Vel.Y = model.JumpVel * bf * 0.72
				e.Jiggle.AddImpulse(model.Vec3{Y: 6.5})
				p.Jiggle.AddImpulse(-5.0)
				grounded = false
				e.PlatformID = -1
			} else {
				e.Vel.Y = 0
				if impactVy > 6.0 {
					e.Jiggle.AddImpulse(model.Vec3{Y: -math.Min(8.0, impactVy*0.45)})
				}
			}
			continue
		}

		// Horizontal push-out from solid pillars/walls if colliding side-on.
		if (p.Type == model.PlatformSolid || p.Type == model.PlatformWallRun) && eBounds.Intersects(p.Bounds) {
			if e.Pos.Y < p.Bounds.Max.Y-0.25 && e.Pos.Y+e.Height > p.Bounds.Min.Y+0.15 {
				pushOutHoriz(e, p.Bounds)
				eBounds = e.Bounds()
			}
		}
	}

	// Ground friction dampens residual knockback velocity when not actively charging/bashing.
	if grounded {
		activeMove := e.State == model.EnemyAttack && (e.Type == model.EnemyCharger || e.Type == model.EnemyBulwark)
		if !activeMove && e.State != model.EnemyPatrol {
			damp := math.Exp(-10.0 * dt)
			e.Vel.X *= damp
			e.Vel.Z *= damp
		}
	}
}

func pushOutHoriz(e *model.Enemy3D, b model.AABB3) {
	penLeft := (e.Pos.X + e.Radius) - b.Min.X
	penRight := b.Max.X - (e.Pos.X - e.Radius)
	penBack := (e.Pos.Z + e.Radius) - b.Min.Z
	penFront := b.Max.Z - (e.Pos.Z - e.Radius)

	minPen := penLeft
	axis := 0
	if penRight < minPen {
		minPen = penRight
		axis = 1
	}
	if penBack < minPen {
		minPen = penBack
		axis = 2
	}
	if penFront < minPen {
		axis = 3
	}

	switch axis {
	case 0:
		e.Pos.X = b.Min.X - e.Radius
		if e.Vel.X > 0 {
			e.Vel.X = 0
		}
	case 1:
		e.Pos.X = b.Max.X + e.Radius
		if e.Vel.X < 0 {
			e.Vel.X = 0
		}
	case 2:
		e.Pos.Z = b.Min.Z - e.Radius
		if e.Vel.Z > 0 {
			e.Vel.Z = 0
		}
	case 3:
		e.Pos.Z = b.Max.Z + e.Radius
		if e.Vel.Z < 0 {
			e.Vel.Z = 0
		}
	}
}

// ============================================================================
// Flying Enemy Physics & Hover Jiggle
// ============================================================================

func (s *System) stepFlyingPhysics(room *model.FloorRoom3D, e *model.Enemy3D, rt *enemyRuntime, dt, halfW, roomH, lavaY float64) {
	rt.hoverPhase += dt * 3.4

	// Subtle continuous hover jiggle so flying enemies feel buoyant and alive.
	if e.State != model.EnemyStunned {
		e.Jiggle.AddImpulse(model.Vec3{
			Y: math.Sin(rt.hoverPhase) * 1.4 * dt,
		})
	}

	// Integrate velocity and apply smooth aerial damping so knockback decays naturally.
	e.Pos = e.Pos.Add(e.Vel.Scale(dt))
	damp := math.Exp(-3.2 * dt)
	e.Vel = e.Vel.Scale(damp)

	// Keep inside horizontal shaft walls & ceiling.
	clampInsideShaft(&e.Pos, &e.Vel, e.Radius, halfW)
	if e.Pos.Y > roomH-e.Height-0.5 {
		e.Pos.Y = roomH - e.Height - 0.5
		if e.Vel.Y > 0 {
			e.Vel.Y = 0
		}
	}

	// Unless actively blasted downward by player knockback or stunned, avoid drifting into lava.
	minHoverY := lavaY + 2.6
	if e.State != model.EnemyStunned && e.Vel.Y > -5.5 && e.Pos.Y < minHoverY {
		e.Vel.Y += (minHoverY - e.Pos.Y) * 8.0 * dt
	}
}

// patrolOnPlatform steers a grounded enemy smoothly across its current platform without walking off edges.
func patrolOnPlatform(room *model.FloorRoom3D, e *model.Enemy3D, rt *enemyRuntime, speed, dt float64) {
	plat := findPlatformByID(room, e.PlatformID)
	if rt.patrolDir.HorizontalLen() < 0.1 {
		rt.patrolDir = model.Vec3{X: 1}
	}
	dir := rt.patrolDir.Horizontal().Normalize()

	if plat != nil {
		// Look slightly ahead to stay safely on the platform during idle patrol.
		probe := e.Pos.Add(dir.Scale(e.Radius + 0.45))
		if !isPointOverPlatform(plat, probe.X, probe.Z, e.Radius*0.4) {
			// Turn back toward platform center + rotate slightly for 2D/3D variety.
			center := plat.Bounds.Center()
			toCenter := center.Sub(e.Pos).Horizontal()
			if toCenter.LenSq() > 0.04 {
				dir = toCenter.Normalize()
			} else {
				dir = dir.Neg()
			}
			rt.patrolDir = dir
		}
	}

	targetVx := dir.X * speed
	targetVz := dir.Z * speed
	blend := math.Min(1.0, 8.0*dt)
	e.Vel.X = model.LerpFloat(e.Vel.X, targetVx, blend)
	e.Vel.Z = model.LerpFloat(e.Vel.Z, targetVz, blend)
	e.Yaw = yawToward(e.Pos, e.Pos.Add(dir))
}

// ============================================================================
// Archetype 1: EnemyCharger (Spintore / Ariete) — Grounded Horizontal Ram
// ============================================================================

func (s *System) updateCharger(state *model.GameState3D, e *model.Enemy3D, rt *enemyRuntime, dt float64) {
	room := state.Room
	floor := room.Floor
	player := &state.Player
	toPlayer := player.Pos.Sub(e.Pos)
	horizDist := toPlayer.HorizontalLen()
	vertDist := math.Abs(toPlayer.Y)
	moveScale := enemyMoveScale(floor)

	switch e.State {
	case model.EnemyIdle, model.EnemyPatrol, model.EnemyChase:
		e.State = model.EnemyPatrol
		patrolOnPlatform(room, e, rt, chargerPatrolSpeed*moveScale, dt)

		if player.Alive && e.CooldownTimer <= 0 && horizDist <= chargerDetectHoriz && vertDist <= chargerDetectVert {
			telegraphDur := scaleByFloor(chargerTelegraphEarly, chargerTelegraphLate, floor)
			e.State = model.EnemyTelegraph
			e.StateTimer = telegraphDur
			e.TelegraphTime = telegraphDur
			e.TargetPos = player.Pos
			rt.attackDir = toPlayer.Horizontal().Normalize()
			if rt.attackDir.ApproxZero() {
				rt.attackDir = model.ForwardFromYaw(e.Yaw)
			}
			rt.hitApplied = false
			e.Yaw = yawToward(e.Pos, player.Pos)
			e.Vel.X *= 0.2
			e.Vel.Z *= 0.2
			e.Jiggle.AddImpulse(model.Vec3{Y: -5.2})
			state.QueueSoundAt(model.SoundEnemyTelegraph, e.Pos, 0.85, 1.0)
			spawnBurstParticles(state, e.Pos.Add(model.Vec3{Y: e.Height * 0.6}), 6, color.RGBA{R: 255, G: 85, B: 45, A: 255}, 3.5)
		}

	case model.EnemyTelegraph:
		// Brake while telegraphing and lock aim before launch so the charge is clearly readable.
		e.Vel.X *= math.Exp(-14.0 * dt)
		e.Vel.Z *= math.Exp(-14.0 * dt)
		if e.StateTimer > 0.22 && player.Alive {
			dir := player.Pos.Sub(e.Pos).Horizontal()
			if dir.LenSq() > 0.04 {
				rt.attackDir = dir.Normalize()
				e.Yaw = yawToward(e.Pos, player.Pos)
				e.TargetPos = player.Pos
			}
		}
		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyAttack
			e.StateTimer = chargerChargeDur
			e.Jiggle.AddImpulse(rt.attackDir.Scale(6.5).Add(model.Vec3{Y: 2.5}))
			state.QueueSoundAt(model.SoundDash, e.Pos, 0.8, 0.85)
		}

	case model.EnemyAttack:
		// Charge horizontally to shove the player off toward lava.
		chargeSpeed := scaleByFloor(chargerChargeSpeedEarly, chargerChargeSpeedLate, floor)
		e.Vel.X = rt.attackDir.X * chargeSpeed
		e.Vel.Z = rt.attackDir.Z * chargeSpeed
		e.Yaw = yawToward(e.Pos, e.Pos.Add(rt.attackDir))

		if !rt.hitApplied && player.Alive && e.Bounds().Expand(0.25).Intersects(player.Bounds()) {
			rt.hitApplied = true
			downBias := chargerDownBias * downBiasFloorScale(floor)
			applyPlayerHit(state, e.Damage, rt.attackDir, e.KnockbackPow, downBias, e.Pos, e.Type.NameIT())
			e.Jiggle.AddImpulse(rt.attackDir.Neg().Scale(5.5))
			e.State = model.EnemyRecover
			e.StateTimer = scaleByFloor(chargerRecoverEarly, chargerRecoverLate, floor)
			e.CooldownTimer = scaleByFloor(chargerCooldownEarly, chargerCooldownLate, floor)
			e.Vel.X *= 0.25
			e.Vel.Z *= 0.25
			return
		}

		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyRecover
			e.StateTimer = scaleByFloor(chargerRecoverEarly, chargerRecoverLate, floor)
			e.CooldownTimer = scaleByFloor(chargerCooldownEarly, chargerCooldownLate, floor)
		}

	case model.EnemyRecover:
		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyPatrol
		}
	}
}

// ============================================================================
// Archetype 2: EnemyCrusher (Martello / Frantumatore) — 3D Shockwave Slam
// ============================================================================

func (s *System) updateCrusher(state *model.GameState3D, e *model.Enemy3D, rt *enemyRuntime, dt float64) {
	room := state.Room
	floor := room.Floor
	player := &state.Player
	toPlayer := player.Pos.Sub(e.Pos)
	horizDist := toPlayer.HorizontalLen()
	vertDist := math.Abs(toPlayer.Y)
	moveScale := enemyMoveScale(floor)

	switch e.State {
	case model.EnemyIdle, model.EnemyPatrol, model.EnemyChase:
		e.State = model.EnemyPatrol
		patrolOnPlatform(room, e, rt, crusherPatrolSpeed*moveScale, dt)

		if player.Alive && e.CooldownTimer <= 0 && horizDist <= crusherDetectHoriz && vertDist <= crusherDetectVert {
			telegraphDur := scaleByFloor(crusherTelegraphEarly, crusherTelegraphLate, floor)
			e.State = model.EnemyTelegraph
			e.StateTimer = telegraphDur
			e.TelegraphTime = telegraphDur
			e.TargetPos = player.Pos
			rt.didLeap = false
			rt.slammed = false
			rt.hitApplied = false
			rt.attackDir = toPlayer.Horizontal().Normalize()
			e.Yaw = yawToward(e.Pos, player.Pos)
			e.Vel.X *= 0.15
			e.Vel.Z *= 0.15
			e.Jiggle.AddImpulse(model.Vec3{Y: 6.0})
			state.QueueSoundAt(model.SoundEnemyTelegraph, e.Pos, 0.9, 0.78)
			spawnRingParticles(state, e.Pos.Add(model.Vec3{Y: 0.3}), crusherShockRadius*0.6, 10, color.RGBA{R: 255, G: 175, B: 45, A: 255})
		}

	case model.EnemyTelegraph:
		e.Vel.X *= math.Exp(-12.0 * dt)
		e.Vel.Z *= math.Exp(-12.0 * dt)
		if player.Alive && e.StateTimer > 0.22 {
			e.Yaw = yawToward(e.Pos, player.Pos)
			dir := player.Pos.Sub(e.Pos).Horizontal()
			if dir.LenSq() > 0.04 {
				rt.attackDir = dir.Normalize()
			}
		}
		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyAttack
			e.StateTimer = crusherSlamMaxDur
			rt.didLeap = true
			e.Vel.Y = crusherLeapUpVel
			e.Vel.X = rt.attackDir.X * crusherLeapHorizSpd * moveScale
			e.Vel.Z = rt.attackDir.Z * crusherLeapHorizSpd * moveScale
			e.Jiggle.AddImpulse(model.Vec3{Y: 5.5})
		}

	case model.EnemyAttack:
		e.StateTimer -= dt
		// Slam downward quickly past apex.
		if e.Vel.Y < 0 {
			e.Vel.Y -= model.Gravity * 0.85 * dt
		}

		// Trigger 3D shockwave slam on landing (or once attack timer expires).
		landed := rt.didLeap && e.PlatformID >= 0 && e.Vel.Y <= 0 && e.StateTimer < crusherSlamMaxDur-0.12
		if !rt.slammed && (landed || e.StateTimer <= 0) {
			rt.slammed = true
			e.Vel.X *= 0.1
			e.Vel.Z *= 0.1
			e.Jiggle.AddImpulse(model.Vec3{Y: -9.0})
			state.QueueSoundAt(model.SoundBounce, e.Pos, 0.95, 0.62)
			state.TriggerShake(0.22, 0.26)
			spawnRingParticles(state, e.Pos.Add(model.Vec3{Y: 0.25}), crusherShockRadius, 18, color.RGBA{R: 255, G: 160, B: 38, A: 255})

			if player.Alive {
				delta := player.Pos.Sub(e.Pos)
				if delta.HorizontalLen() <= crusherShockRadius && math.Abs(delta.Y) <= crusherShockVertHalf {
					pushDir := delta.Horizontal().Normalize()
					if pushDir.ApproxZero() {
						pushDir = rt.attackDir
					}
					downBias := crusherDownBias * downBiasFloorScale(floor)
					applyPlayerHit(state, e.Damage, pushDir, e.KnockbackPow, downBias, e.Pos, e.Type.NameIT())
				}
			}

			e.State = model.EnemyRecover
			e.StateTimer = scaleByFloor(crusherRecoverEarly, crusherRecoverLate, floor)
			e.CooldownTimer = scaleByFloor(crusherCooldownEarly, crusherCooldownLate, floor)
		}

	case model.EnemyRecover:
		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyPatrol
		}
	}
}

// ============================================================================
// Archetype 3: EnemyBulwark (Guardia Scudo / Bastione) — Armored Shield Basher
// ============================================================================

func (s *System) updateBulwark(state *model.GameState3D, e *model.Enemy3D, rt *enemyRuntime, dt float64) {
	room := state.Room
	floor := room.Floor
	player := &state.Player
	toPlayer := player.Pos.Sub(e.Pos)
	horizDist := toPlayer.HorizontalLen()
	vertDist := math.Abs(toPlayer.Y)
	moveScale := enemyMoveScale(floor)

	switch e.State {
	case model.EnemyIdle, model.EnemyPatrol, model.EnemyChase:
		e.State = model.EnemyPatrol
		if player.Alive && horizDist <= bulwarkWatchRange && vertDist <= 4.0 {
			// Turn shield steadily toward player (slow turn rate allows flanking!).
			targetYaw := yawToward(e.Pos, player.Pos)
			e.Yaw = turnYawToward(e.Yaw, targetYaw, bulwarkTurnSpeed*dt)

			// Advance slowly on its platform while keeping feet safe.
			plat := findPlatformByID(room, e.PlatformID)
			fwd := model.ForwardFromYaw(e.Yaw)
			probe := e.Pos.Add(fwd.Scale(e.Radius + 0.5))
			if plat == nil || isPointOverPlatform(plat, probe.X, probe.Z, e.Radius*0.35) {
				e.Vel.X = model.LerpFloat(e.Vel.X, fwd.X*bulwarkPatrolSpeed*moveScale, math.Min(1.0, 6.0*dt))
				e.Vel.Z = model.LerpFloat(e.Vel.Z, fwd.Z*bulwarkPatrolSpeed*moveScale, math.Min(1.0, 6.0*dt))
			} else {
				e.Vel.X *= math.Exp(-10.0 * dt)
				e.Vel.Z *= math.Exp(-10.0 * dt)
			}

			if e.CooldownTimer <= 0 && horizDist <= bulwarkDetectHoriz && vertDist <= bulwarkDetectVert {
				telegraphDur := scaleByFloor(bulwarkTelegraphEarly, bulwarkTelegraphLate, floor)
				e.State = model.EnemyTelegraph
				e.StateTimer = telegraphDur
				e.TelegraphTime = telegraphDur
				rt.attackDir = model.ForwardFromYaw(e.Yaw)
				rt.hitApplied = false
				e.Jiggle.AddImpulse(rt.attackDir.Neg().Scale(4.0))
				state.QueueSoundAt(model.SoundEnemyTelegraph, e.Pos, 0.85, 0.72)
			}
		} else {
			patrolOnPlatform(room, e, rt, bulwarkPatrolSpeed*moveScale, dt)
		}

	case model.EnemyTelegraph:
		e.Vel.X *= math.Exp(-12.0 * dt)
		e.Vel.Z *= math.Exp(-12.0 * dt)
		if player.Alive && e.StateTimer > 0.22 {
			e.Yaw = turnYawToward(e.Yaw, yawToward(e.Pos, player.Pos), bulwarkTurnSpeed*1.15*dt)
			rt.attackDir = model.ForwardFromYaw(e.Yaw)
		}
		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyAttack
			e.StateTimer = bulwarkBashDur
			e.Jiggle.AddImpulse(rt.attackDir.Scale(6.0))
			state.QueueSoundAt(model.SoundWeaponMelee, e.Pos, 0.9, 0.75)
		}

	case model.EnemyAttack:
		bashSpeed := scaleByFloor(bulwarkBashSpeedEarly, bulwarkBashSpeedLate, floor)
		e.Vel.X = rt.attackDir.X * bashSpeed
		e.Vel.Z = rt.attackDir.Z * bashSpeed

		if !rt.hitApplied && player.Alive {
			delta := player.Pos.Sub(e.Pos)
			if delta.HorizontalLen() <= bulwarkBashHitRadius+player.Radius && math.Abs(delta.Y) <= e.Height+0.5 {
				rt.hitApplied = true
				downBias := bulwarkDownBias * downBiasFloorScale(floor)
				applyPlayerHit(state, e.Damage, rt.attackDir, e.KnockbackPow, downBias, e.Pos, e.Type.NameIT())
				e.Jiggle.AddImpulse(rt.attackDir.Neg().Scale(4.5))
				spawnBurstParticles(state, e.Pos.Add(rt.attackDir.Scale(e.Radius)).Add(model.Vec3{Y: 1.0}), 10, color.RGBA{R: 120, G: 215, B: 255, A: 255}, 5.5)
				e.State = model.EnemyRecover
				e.StateTimer = scaleByFloor(bulwarkRecoverEarly, bulwarkRecoverLate, floor)
				e.CooldownTimer = scaleByFloor(bulwarkCooldownEarly, bulwarkCooldownLate, floor)
				return
			}
		}

		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyRecover
			e.StateTimer = scaleByFloor(bulwarkRecoverEarly, bulwarkRecoverLate, floor)
			e.CooldownTimer = scaleByFloor(bulwarkCooldownEarly, bulwarkCooldownLate, floor)
		}

	case model.EnemyRecover:
		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyPatrol
		}
	}
}

// ============================================================================
// Archetype 4: EnemyWindImp (Soffiatore / Folletto del Vento) — Aerial Wind Gust
// ============================================================================

func (s *System) updateWindImp(state *model.GameState3D, e *model.Enemy3D, rt *enemyRuntime, dt float64) {
	floor := state.Room.Floor
	player := &state.Player
	toPlayer := player.Pos.Add(model.Vec3{Y: 0.9}).Sub(e.Pos)
	dist := toPlayer.Len()
	hoverSpeed := windImpHoverSpeed * enemyMoveScale(floor)

	switch e.State {
	case model.EnemyIdle, model.EnemyPatrol, model.EnemyChase:
		if player.Alive && dist <= windImpSwoopRange {
			e.State = model.EnemyChase
			e.Yaw = yawToward(e.Pos, player.Pos)

			// Swoop to hover slightly above and ~6m horizontally from the player.
			awayHoriz := e.Pos.Sub(player.Pos).Horizontal().Normalize()
			if awayHoriz.ApproxZero() {
				awayHoriz = model.Vec3{X: 1}
			}
			desired := player.Pos.Add(awayHoriz.Scale(6.0)).Add(model.Vec3{
				X: math.Cos(rt.hoverPhase*0.7) * 1.6,
				Y: 2.2 + math.Sin(rt.hoverPhase)*0.6,
				Z: math.Sin(rt.hoverPhase*0.7) * 1.6,
			})
			steer := desired.Sub(e.Pos)
			if steer.Len() > 0.25 {
				e.Vel = e.Vel.Add(steer.Normalize().Scale(hoverSpeed * 3.2 * dt))
			}

			if e.CooldownTimer <= 0 && dist <= windImpAttackRange {
				telegraphDur := scaleByFloor(windImpTelegraphEarly, windImpTelegraphLate, floor)
				e.State = model.EnemyTelegraph
				e.StateTimer = telegraphDur
				e.TelegraphTime = telegraphDur
				e.TargetPos = player.Pos.Add(model.Vec3{Y: 0.9})
				rt.attackDir = e.TargetPos.Sub(e.Pos).Normalize()
				rt.hitApplied = false
				e.Jiggle.AddImpulse(model.Vec3{Y: 4.5})
				state.QueueSoundAt(model.SoundEnemyTelegraph, e.Pos, 0.85, 1.35)
				spawnRingParticles(state, e.Pos, 2.0, 10, color.RGBA{R: 80, G: 235, B: 255, A: 255})
			}
		} else {
			e.State = model.EnemyPatrol
			desired := e.HomePos.Add(model.Vec3{
				X: math.Cos(rt.hoverPhase*0.65) * 2.4,
				Y: math.Sin(rt.hoverPhase*1.1) * 0.75,
				Z: math.Sin(rt.hoverPhase*0.65) * 2.4,
			})
			steer := desired.Sub(e.Pos)
			if steer.Len() > 0.15 {
				e.Vel = e.Vel.Add(steer.Normalize().Scale(hoverSpeed * 2.5 * dt))
				e.Yaw = yawToward(e.Pos, desired)
			}
		}

	case model.EnemyTelegraph:
		if player.Alive && e.StateTimer > 0.24 {
			e.TargetPos = player.Pos.Add(model.Vec3{Y: 0.9})
			dir := e.TargetPos.Sub(e.Pos)
			if !dir.ApproxZero() {
				rt.attackDir = dir.Normalize()
			}
			e.Yaw = yawToward(e.Pos, player.Pos)
		}
		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyAttack
			e.StateTimer = windImpGustDur
			e.Jiggle.AddImpulse(rt.attackDir.Neg().Scale(5.5))
			state.QueueSoundAt(model.SoundDash, e.Pos, 0.9, 1.4)
		}

	case model.EnemyAttack:
		// Emit downward-angled wind gust cone particles.
		gustDir := rt.attackDir
		if gustDir.Y > -0.25 {
			gustDir.Y = -0.35
			gustDir = gustDir.Normalize()
		}
		state.SpawnParticle(model.Particle3D{
			Pos:      e.Pos.Add(gustDir.Scale(0.9)),
			Vel:      gustDir.Scale(15.0),
			Size:     0.28,
			Color:    color.RGBA{R: 96, G: 240, B: 255, A: 255},
			Life:     0.35,
			MaxLife:  0.35,
			Additive: true,
		})

		if !rt.hitApplied && player.Alive {
			toP := player.Pos.Add(model.Vec3{Y: 0.9}).Sub(e.Pos)
			d := toP.Len()
			if d > 0.01 && d <= windImpGustRange && toP.Normalize().Dot(gustDir) >= windImpGustCosHalf {
				rt.hitApplied = true
				kb := e.KnockbackPow
				down := windImpDownBias * downBiasFloorScale(floor)
				if player.ParachuteOpen {
					// Parachute dampens Wind Imp gusts by 60% as designed.
					kb *= 0.40
					down *= 0.40
				}
				applyPlayerHit(state, e.Damage, gustDir.Horizontal(), kb, down, e.Pos, e.Type.NameIT())
			}
		}

		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyRecover
			e.StateTimer = scaleByFloor(windImpRecoverEarly, windImpRecoverLate, floor)
			e.CooldownTimer = scaleByFloor(windImpCooldownEarly, windImpCooldownLate, floor)
		}

	case model.EnemyRecover:
		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyPatrol
		}
	}
}

// ============================================================================
// Archetype 5: EnemyDrone (Balestriere Aereo / Drone) — Aim-Lock Plasma Bolt
// ============================================================================

func (s *System) updateDrone(state *model.GameState3D, e *model.Enemy3D, rt *enemyRuntime, dt float64) {
	floor := state.Room.Floor
	player := &state.Player
	toPlayer := player.Pos.Add(model.Vec3{Y: 1.0}).Sub(e.Pos)
	dist := toPlayer.Len()
	strafeSpeed := droneStrafeSpeed * enemyMoveScale(floor)

	switch e.State {
	case model.EnemyIdle, model.EnemyPatrol, model.EnemyChase:
		e.State = model.EnemyPatrol
		// Orbit / strafe smoothly in 3D air around HomePos.
		desired := e.HomePos.Add(model.Vec3{
			X: math.Cos(rt.hoverPhase*0.55*rt.strafeSign) * 3.2,
			Y: math.Sin(rt.hoverPhase*0.9) * 0.85,
			Z: math.Sin(rt.hoverPhase*0.55*rt.strafeSign) * 3.2,
		})
		steer := desired.Sub(e.Pos)
		if steer.Len() > 0.15 {
			e.Vel = e.Vel.Add(steer.Normalize().Scale(strafeSpeed * 2.6 * dt))
		}
		if player.Alive {
			e.Yaw = yawToward(e.Pos, player.Pos)
		}

		if player.Alive && e.CooldownTimer <= 0 && dist <= droneDetectRange {
			telegraphDur := scaleByFloor(droneTelegraphEarly, droneTelegraphLate, floor)
			e.State = model.EnemyTelegraph
			e.StateTimer = telegraphDur
			e.TelegraphTime = telegraphDur
			e.TargetPos = player.Pos.Add(model.Vec3{Y: 1.0})
			rt.firedShot = false
			e.Jiggle.AddImpulse(model.Vec3{Y: 2.8})
			state.QueueSoundAt(model.SoundEnemyTelegraph, e.Pos, 0.8, 1.25)
		}

	case model.EnemyTelegraph:
		// Strafe laterally while tracking; lock aim during the final droneAimLockWindow seconds.
		right := model.RightFromYaw(e.Yaw)
		e.Vel = e.Vel.Add(right.Scale(rt.strafeSign * strafeSpeed * 2.2 * dt))

		if e.StateTimer > droneAimLockWindow && player.Alive {
			e.TargetPos = player.Pos.Add(model.Vec3{Y: 1.0})
			e.Yaw = yawToward(e.Pos, e.TargetPos)
		}
		// Subtle aim-laser spark along locked sightline.
		aimDir := e.TargetPos.Sub(e.Pos).Normalize()
		if !aimDir.ApproxZero() {
			state.SpawnParticle(model.Particle3D{
				Pos:      e.Pos.Add(aimDir.Scale(1.2)),
				Vel:      aimDir.Scale(4.0),
				Size:     0.12,
				Color:    color.RGBA{R: 255, G: 55, B: 75, A: 255},
				Life:     0.12,
				MaxLife:  0.12,
				Additive: true,
			})
		}

		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyAttack
			e.StateTimer = droneAttackDur
		}

	case model.EnemyAttack:
		if !rt.firedShot {
			rt.firedShot = true
			muzzle := e.Pos.Add(model.Vec3{Y: e.Height * 0.5})
			dir := e.TargetPos.Sub(muzzle).Normalize()
			if dir.ApproxZero() {
				dir = model.ForwardFromYaw(e.Yaw)
			}
			projSpeed := scaleByFloor(droneProjSpeedEarly, droneProjSpeedLate, floor)
			downBias := droneProjDownBias * downBiasFloorScale(floor)
			spawnEnemyProjectile(
				state,
				e.ID,
				muzzle.Add(dir.Scale(e.Radius+0.25)),
				dir.Scale(projSpeed),
				droneProjRadius,
				e.Damage,
				e.KnockbackPow,
				downBias,
				droneProjLife,
				color.RGBA{R: 255, G: 78, B: 52, A: 255},
			)
			e.Jiggle.AddImpulse(dir.Neg().Scale(5.0))
			state.QueueSoundAt(model.SoundWeaponRanged, muzzle, 0.85, 0.82)
		}

		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyRecover
			e.StateTimer = scaleByFloor(droneRecoverEarly, droneRecoverLate, floor)
			e.CooldownTimer = scaleByFloor(droneCooldownEarly, droneCooldownLate, floor)
			rt.strafeSign = -rt.strafeSign
		}

	case model.EnemyRecover:
		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyPatrol
		}
	}
}

// ============================================================================
// Archetype 6: EnemyWraith (Vortice / Spettro) — Downward Gravity Vortex Pull
// ============================================================================

func (s *System) updateWraith(state *model.GameState3D, e *model.Enemy3D, rt *enemyRuntime, dt float64) {
	floor := state.Room.Floor
	player := &state.Player
	toPlayer := player.Pos.Add(model.Vec3{Y: 1.0}).Sub(e.Pos)
	dist := toPlayer.Len()
	driftSpeed := wraithDriftSpeed * enemyMoveScale(floor)

	switch e.State {
	case model.EnemyIdle, model.EnemyPatrol, model.EnemyChase:
		if player.Alive && dist <= wraithDetectRange {
			e.State = model.EnemyChase
			e.Yaw = yawToward(e.Pos, player.Pos)

			// Drift steadily toward player within leash radius of HomePos.
			desired := player.Pos.Add(model.Vec3{Y: 1.8})
			fromHome := desired.Sub(e.HomePos)
			if fromHome.Len() > wraithLeashRadius {
				desired = e.HomePos.Add(fromHome.Normalize().Scale(wraithLeashRadius))
			}
			steer := desired.Sub(e.Pos)
			if steer.Len() > 0.2 {
				e.Vel = e.Vel.Add(steer.Normalize().Scale(driftSpeed * 2.8 * dt))
			}

			if e.CooldownTimer <= 0 && dist <= wraithTriggerRange {
				telegraphDur := scaleByFloor(wraithTelegraphEarly, wraithTelegraphLate, floor)
				e.State = model.EnemyTelegraph
				e.StateTimer = telegraphDur
				e.TelegraphTime = telegraphDur
				rt.hitApplied = false
				e.Jiggle.AddImpulse(model.Vec3{Y: -4.5})
				state.QueueSoundAt(model.SoundEnemyTelegraph, e.Pos, 0.9, 0.65)
				spawnRingParticles(state, e.Pos.Add(model.Vec3{Y: 0.6}), wraithVortexRadius*0.5, 12, color.RGBA{R: 186, G: 78, B: 255, A: 255})
			}
		} else {
			e.State = model.EnemyPatrol
			desired := e.HomePos.Add(model.Vec3{
				X: math.Cos(rt.hoverPhase*0.45) * 2.8,
				Y: math.Sin(rt.hoverPhase*0.85) * 1.1,
				Z: math.Sin(rt.hoverPhase*0.45) * 2.8,
			})
			steer := desired.Sub(e.Pos)
			if steer.Len() > 0.15 {
				e.Vel = e.Vel.Add(steer.Normalize().Scale(driftSpeed * 2.0 * dt))
				e.Yaw = yawToward(e.Pos, desired)
			}
		}

	case model.EnemyTelegraph:
		if player.Alive {
			e.Yaw = yawToward(e.Pos, player.Pos)
		}
		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyAttack
			e.StateTimer = wraithVortexDur
			e.Jiggle.AddImpulse(model.Vec3{Y: 5.5})
			state.QueueSoundAt(model.SoundBossRoar, e.Pos, 0.55, 1.45)
		}

	case model.EnemyAttack:
		// Emit continuous swirling downward gravity vortex.
		swirlAngle := rt.hoverPhase * 3.5
		state.SpawnParticle(model.Particle3D{
			Pos: e.Pos.Add(model.Vec3{
				X: math.Cos(swirlAngle) * 2.2,
				Y: 0.8,
				Z: math.Sin(swirlAngle) * 2.2,
			}),
			Vel:      model.Vec3{X: -math.Cos(swirlAngle) * 2.0, Y: -6.5, Z: -math.Sin(swirlAngle) * 2.0},
			Size:     0.22,
			Color:    color.RGBA{R: 192, G: 84, B: 255, A: 255},
			Life:     0.40,
			MaxLife:  0.40,
			Additive: true,
		})

		if player.Alive {
			delta := player.Pos.Sub(e.Pos)
			if delta.Len() <= wraithVortexRadius {
				kbResist := model.Clamp(player.Stats.KnockbackResist, 0, model.MaxKnockbackResist)
				pullScale := 1.0 - kbResist
				vortexPull := scaleByFloor(wraithVortexPullEarly, wraithVortexPullLate, floor)

				// Continuous downward gravity vortex pull (-Y toward lava) & inward drag.
				player.Vel.Y -= vortexPull * pullScale * dt
				if player.Vel.Y < -model.MaxFallSpeed {
					player.Vel.Y = -model.MaxFallSpeed
				}
				inward := delta.Horizontal().Neg().Normalize()
				player.Vel.X += inward.X * 5.0 * pullScale * dt
				player.Vel.Z += inward.Z * 5.0 * pullScale * dt

				// Apply one initial gravity-pulse hit (respects i-frames & Aegis shield).
				if !rt.hitApplied {
					rt.hitApplied = true
					downBias := wraithDownBias * downBiasFloorScale(floor)
					applyPlayerHit(state, e.Damage, delta.Horizontal(), e.KnockbackPow, downBias, e.Pos, e.Type.NameIT())
				}
			}
		}

		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyRecover
			e.StateTimer = scaleByFloor(wraithRecoverEarly, wraithRecoverLate, floor)
			e.CooldownTimer = scaleByFloor(wraithCooldownEarly, wraithCooldownLate, floor)
		}

	case model.EnemyRecover:
		e.StateTimer -= dt
		if e.StateTimer <= 0 {
			e.State = model.EnemyPatrol
		}
	}
}

// ============================================================================
// Non-Player (Enemy & Boss) 3D Projectile Simulation
// ============================================================================

func (s *System) updateEnemyProjectiles(state *model.GameState3D, dt, halfW, roomH, lavaY float64) {
	room := state.Room
	if len(room.Projectiles) == 0 {
		return
	}

	player := &state.Player
	pBounds := player.Bounds()

	kept := room.Projectiles[:0]
	for i := range room.Projectiles {
		proj := room.Projectiles[i]
		// Preserve player projectiles untouched for internal/physics.
		if proj.FromPlayer {
			kept = append(kept, proj)
			continue
		}
		if !proj.Active {
			continue
		}

		proj.Life -= dt
		if proj.Life <= 0 {
			continue
		}

		proj.Pos = proj.Pos.Add(proj.Vel.Scale(dt))

		// Shaft wall, ceiling, or lava surface collision.
		if math.Abs(proj.Pos.X) >= halfW-proj.Radius ||
			math.Abs(proj.Pos.Z) >= halfW-proj.Radius ||
			proj.Pos.Y <= lavaY ||
			proj.Pos.Y >= roomH {
			spawnBurstParticles(state, proj.Pos, 4, proj.Color, 3.0)
			continue
		}

		// Platform geometry collision.
		hitGeom := false
		for j := range room.Platforms {
			plat := &room.Platforms[j]
			if plat.Broken {
				continue
			}
			if plat.Bounds.IntersectsSphere(proj.Pos, proj.Radius) {
				hitGeom = true
				break
			}
		}
		if hitGeom {
			spawnBurstParticles(state, proj.Pos, 5, proj.Color, 3.5)
			continue
		}

		// Player collision with downward-biased knockback.
		if player.Alive && pBounds.IntersectsSphere(proj.Pos, proj.Radius) {
			applyPlayerHit(
				state,
				proj.Damage,
				proj.Vel.Horizontal().Normalize(),
				proj.Knockback,
				proj.DownBias,
				proj.Pos,
				"Proiettile Nemico",
			)
			spawnBurstParticles(state, proj.Pos, 6, proj.Color, 4.5)
			continue
		}

		kept = append(kept, proj)
	}
	room.Projectiles = kept
}
