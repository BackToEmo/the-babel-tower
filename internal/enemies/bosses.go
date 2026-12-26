package enemies

import (
	"fmt"
	"image/color"
	"math"

	"the-babel-tower/internal/model"
)

const (
	// Boss attack kind identifiers per boss archetype.
	colossusAtkShockwave = 0
	colossusAtkCharge    = 1
	colossusAtkBoulder   = 2

	seraphAtkGale   = 0
	seraphAtkBlades = 1
	seraphAtkSwoop  = 2

	forgerAtkBarrage = 0
	forgerAtkAnvil   = 1
	forgerAtkSummon  = 2

	leviathanAtkLavaSurge = 0
	leviathanAtkLeap      = 1
	leviathanAtkMeteors   = 2

	architectAtkTeleport = 0
	architectAtkSpiral   = 1
	architectAtkGravity  = 2
	architectAtkSummon   = 3

	maxBossSummonedDrones = 4
)

// bossRuntime stores transient internal counters for an active Boss3D without expanding model.Boss3D.
type bossRuntime struct {
	orbitAngle     float64
	attackIndex    int
	attackDir      model.Vec3
	targetPos      model.Vec3
	hitApplied     bool
	firedAction    bool
	barrageTimer   float64
	shieldTimer    float64
	lavaSurgeTimer float64
	lavaSurgePeak  float64
	teleportNode   int
	lastPhase      int
	enrageTimer    float64
}

// BossSystem spawns and simulates the 5 scaling Tower Bosses (Floors 20, 40, 60, 80, 100).
type BossSystem struct {
	runtime map[*model.Boss3D]*bossRuntime
}

// NewBossSystem creates a new 3D boss simulation system implementing model.BossSystem3D.
func NewBossSystem() *BossSystem {
	return &BossSystem{
		runtime: make(map[*model.Boss3D]*bossRuntime),
	}
}

// Compile-time interface check.
var _ model.BossSystem3D = (*BossSystem)(nil)

func (bs *BossSystem) getRuntime(b *model.Boss3D) *bossRuntime {
	rt, ok := bs.runtime[b]
	if !ok {
		for k := range bs.runtime {
			if k == nil || !k.Active || k.Defeated {
				delete(bs.runtime, k)
			}
		}
		phase := b.Phase
		if phase < 1 {
			phase = 1
		}
		rt = &bossRuntime{
			lastPhase: phase,
		}
		bs.runtime[b] = rt
	}
	return rt
}

// SpawnBossForFloor creates a fully configured, scaled Boss3D for floors 20, 40, 60, 80, and 100.
// Returns nil on non-boss floors.
func (bs *BossSystem) SpawnBossForFloor(floor int, seed int64) *model.Boss3D {
	bt := model.BossTypeForFloor(floor)
	if bt == model.BossNone {
		return nil
	}

	var maxHP float64
	var radius, height float64
	var homeY float64
	var coins int

	switch bt {
	case model.BossStoneColossus:
		maxHP = 900
		radius = 1.80
		height = 4.20
		homeY = 18.0
		coins = 250
	case model.BossWindSeraph:
		maxHP = 1650
		radius = 1.50
		height = 3.40
		homeY = 32.0
		coins = 450
	case model.BossClockworkForger:
		maxHP = 2600
		radius = 2.00
		height = 4.60
		homeY = 30.0
		coins = 700
	case model.BossObsidianLeviathan:
		maxHP = 3800
		radius = 2.20
		height = 4.80
		homeY = 34.0
		coins = 950
	case model.BossBabelArchitect:
		maxHP = 5500
		radius = 2.10
		height = 5.20
		homeY = 42.0
		coins = 1200
	default:
		return nil
	}

	// Deterministic subtle spawn X/Z offset from seed so arenas feel alive while staying centered.
	angle := float64(math.Abs(float64(seed%360))) * math.Pi / 180.0
	home := model.Vec3{
		X: math.Cos(angle) * 1.5,
		Y: homeY,
		Z: math.Sin(angle) * 1.5,
	}

	return &model.Boss3D{
		Active:         true,
		Defeated:       false,
		BossType:       bt,
		Name:           bt.NameIT(),
		Title:          bt.TitleIT(),
		Level:          floor,
		Phase:          1,
		Pos:            home,
		HomePos:        home,
		Radius:         radius,
		Height:         height,
		HP:             maxHP,
		MaxHP:          maxHP,
		State:          model.EnemyPatrol,
		AttackCooldown: 1.6,
		Jiggle:         model.NewJiggleSpring(110.0, 7.0, 0.55),
		CoinReward:     coins,
	}
}

// Update advances the active floor boss (phase shifts, unique attacks, movement, jiggle, and defeat rewards).
func (bs *BossSystem) Update(state *model.GameState3D, dt float64) {
	if state == nil || state.Room == nil || state.Room.Boss == nil || dt <= 0 {
		return
	}

	room := state.Room
	boss := room.Boss
	if !boss.Active || boss.Defeated {
		delete(bs.runtime, boss)
		return
	}

	// Ensure spring, dimension, label, & phase defaults if boss was constructed externally.
	if boss.Name == "" {
		boss.Name = boss.BossType.NameIT()
	}
	if boss.Title == "" {
		boss.Title = boss.BossType.TitleIT()
	}
	if boss.Radius <= 0 {
		boss.Radius = 1.8
	}
	if boss.Height <= 0 {
		boss.Height = 4.0
	}
	if boss.Jiggle.Stiffness <= 0 {
		boss.Jiggle = model.NewJiggleSpring(110.0, 7.0, 0.55)
	}
	if boss.Phase < 1 {
		boss.Phase = 1
	}
	if boss.HomePos.ApproxZero() && !boss.Pos.ApproxZero() {
		boss.HomePos = boss.Pos
	}

	// Check Boss Defeat condition first!
	if boss.HP <= 0 {
		bs.handleBossDefeat(state, boss)
		delete(bs.runtime, boss)
		return
	}

	rt := bs.getRuntime(boss)

	// Decay visual hit flash.
	if boss.HitFlash > 0 {
		boss.HitFlash -= dt
		if boss.HitFlash < 0 {
			boss.HitFlash = 0
		}
	}

	bossDT := dt * enemyTimeScale(&state.Player)
	if boss.AttackCooldown > 0 {
		boss.AttackCooldown -= bossDT
		if boss.AttackCooldown < 0 {
			boss.AttackCooldown = 0
		}
	}

	// Update shield timer if active.
	if rt.shieldTimer > 0 {
		rt.shieldTimer -= bossDT
		if rt.shieldTimer <= 0 {
			rt.shieldTimer = 0
			boss.ShieldActive = false
			state.QueueSoundAt(model.SoundShieldBreak, boss.Pos, 0.85, 0.9)
		}
	}

	// Evaluate phase transitions from remaining HP fraction.
	bs.updateBossPhase(state, boss, rt)

	// Stunned state (e.g., Stone Colossus slamming into a pillar/wall).
	if boss.State == model.EnemyStunned {
		boss.StateTimer -= bossDT
		boss.Vel.X *= math.Exp(-10.0 * bossDT)
		boss.Vel.Z *= math.Exp(-10.0 * bossDT)
		if boss.BossType == model.BossStoneColossus || boss.BossType == model.BossObsidianLeviathan {
			stepBossGroundedPhysics(room, boss, bossDT)
		}
		if boss.StateTimer <= 0 {
			boss.State = model.EnemyPatrol
			boss.AttackCooldown = 0.9
		}
		boss.Jiggle.Step(dt, model.Vec3{})
		return
	}

	// Dispatch to each boss's unique moveset & combat style.
	switch boss.BossType {
	case model.BossStoneColossus:
		bs.updateStoneColossus(state, boss, rt, bossDT)
	case model.BossWindSeraph:
		bs.updateWindSeraph(state, boss, rt, bossDT)
	case model.BossClockworkForger:
		bs.updateClockworkForger(state, boss, rt, bossDT)
	case model.BossObsidianLeviathan:
		bs.updateObsidianLeviathan(state, boss, rt, bossDT)
	case model.BossBabelArchitect:
		bs.updateBabelArchitect(state, boss, rt, bossDT)
	}

	// Step boss 3D jiggle spring.
	boss.Jiggle.Step(dt, model.Vec3{})
}

func (bs *BossSystem) updateBossPhase(state *model.GameState3D, boss *model.Boss3D, rt *bossRuntime) {
	frac := boss.HPFraction()
	newPhase := boss.Phase

	switch boss.BossType {
	case model.BossBabelArchitect:
		// 3-Phase Final Boss: 100-66% (P1), 66-33% (P2), 33-0% (P3).
		if frac <= 0.33 {
			newPhase = 3
		} else if frac <= 0.66 {
			newPhase = 2
		}
	case model.BossClockworkForger:
		// Shield phases at 60% and 30% HP.
		if frac <= 0.30 {
			newPhase = 3
		} else if frac <= 0.60 {
			newPhase = 2
		}
	default:
		if frac <= 0.50 {
			newPhase = 2
		}
	}

	if newPhase > rt.lastPhase {
		boss.Phase = newPhase
		rt.lastPhase = newPhase
		boss.Jiggle.AddImpulse(model.Vec3{Y: 7.5})
		state.QueueSoundAt(model.SoundBossPhase, boss.Pos, 1.0, 1.0)
		state.TriggerShake(0.32, 0.34)
		spawnRingParticles(state, boss.Pos.Add(model.Vec3{Y: boss.Height * 0.5}), 8.0, 22, color.RGBA{R: 255, G: 196, B: 48, A: 255})

		switch boss.BossType {
		case model.BossClockworkForger:
			boss.ShieldActive = true
			rt.shieldTimer = 4.5
			state.AddNotification(model.Notification{
				Title:    fmt.Sprintf("%s — FASE %d!", boss.Name, newPhase),
				Subtitle: "Scudo rotante attivato! Schiva le torrette!",
				Color:    color.RGBA{R: 232, G: 158, B: 44, A: 255},
				MaxTimer: 3.0,
			})
		case model.BossBabelArchitect:
			sub := "Sovrano della Gravità: onde gravitazionali e droni!"
			if newPhase == 3 {
				sub = "Apice Furioso: la lava sale verso la vetta!"
			}
			state.AddNotification(model.Notification{
				Title:    fmt.Sprintf("%s — FASE %d!", boss.Name, newPhase),
				Subtitle: sub,
				Color:    color.RGBA{R: 255, G: 210, B: 56, A: 255},
				MaxTimer: 3.2,
			})
		default:
			state.AddNotification(model.Notification{
				Title:    fmt.Sprintf("%s — FASE %d!", boss.Name, newPhase),
				Subtitle: "Il Boss si infuria!",
				Color:    color.RGBA{R: 255, G: 96, B: 48, A: 255},
				MaxTimer: 2.8,
			})
		}
	}
}

// ============================================================================
// Boss 1 (Floor 20): BossStoneColossus — Colosso di Pietra
// Heavy ground titan: radial shockwave, bull charge slam (pillar-stunnable), boulder toss
// ============================================================================

func (bs *BossSystem) updateStoneColossus(state *model.GameState3D, boss *model.Boss3D, rt *bossRuntime, dt float64) {
	room := state.Room
	player := &state.Player
	toPlayer := player.Pos.Sub(boss.Pos)
	horizDist := toPlayer.HorizontalLen()
	phaseSpeed := 1.0 + 0.15*float64(boss.Phase-1)

	switch boss.State {
	case model.EnemyIdle, model.EnemyPatrol, model.EnemyChase:
		boss.State = model.EnemyPatrol
		if player.Alive {
			boss.Yaw = turnYawToward(boss.Yaw, yawToward(boss.Pos, player.Pos), 3.0*dt)
			// Lumber steadily toward player on arena platforms.
			dir := toPlayer.Horizontal().Normalize()
			boss.Vel.X = model.LerpFloat(boss.Vel.X, dir.X*3.2*phaseSpeed, math.Min(1.0, 5.0*dt))
			boss.Vel.Z = model.LerpFloat(boss.Vel.Z, dir.Z*3.2*phaseSpeed, math.Min(1.0, 5.0*dt))

			if boss.AttackCooldown <= 0 {
				// Cycle through all 3 signature attacks so every move gets showcased.
				atk := rt.attackIndex % 3
				rt.attackIndex++
				if horizDist < 5.5 && atk == colossusAtkBoulder {
					atk = colossusAtkShockwave
				}
				boss.AttackKind = atk
				boss.State = model.EnemyTelegraph
				rt.hitApplied = false
				rt.firedAction = false
				rt.attackDir = dir
				if rt.attackDir.ApproxZero() {
					rt.attackDir = model.ForwardFromYaw(boss.Yaw)
				}
				rt.targetPos = player.Pos

				switch atk {
				case colossusAtkShockwave:
					boss.StateTimer = 0.95 / phaseSpeed
					boss.Jiggle.AddImpulse(model.Vec3{Y: 7.5})
				case colossusAtkCharge:
					boss.StateTimer = 0.90 / phaseSpeed
					boss.Jiggle.AddImpulse(rt.attackDir.Neg().Scale(6.0))
				case colossusAtkBoulder:
					boss.StateTimer = 0.85 / phaseSpeed
					boss.Jiggle.AddImpulse(model.Vec3{Y: 5.0})
				}
				state.QueueSoundAt(model.SoundBossRoar, boss.Pos, 0.9, 0.85)
			}
		}

	case model.EnemyTelegraph:
		boss.Vel.X *= math.Exp(-10.0 * dt)
		boss.Vel.Z *= math.Exp(-10.0 * dt)
		if player.Alive && boss.StateTimer > 0.24 {
			boss.Yaw = yawToward(boss.Pos, player.Pos)
			dir := player.Pos.Sub(boss.Pos).Horizontal()
			if !dir.ApproxZero() {
				rt.attackDir = dir.Normalize()
			}
			rt.targetPos = player.Pos
		}
		boss.StateTimer -= dt
		if boss.StateTimer <= 0 {
			boss.State = model.EnemyAttack
			switch boss.AttackKind {
			case colossusAtkShockwave:
				boss.StateTimer = 0.35
			case colossusAtkCharge:
				boss.StateTimer = 1.25
				boss.Jiggle.AddImpulse(rt.attackDir.Scale(8.0))
				state.QueueSoundAt(model.SoundDash, boss.Pos, 1.0, 0.65)
			case colossusAtkBoulder:
				boss.StateTimer = 0.32
			}
		}

	case model.EnemyAttack:
		boss.StateTimer -= dt
		switch boss.AttackKind {
		case colossusAtkShockwave:
			if !rt.firedAction {
				rt.firedAction = true
				boss.Jiggle.AddImpulse(model.Vec3{Y: -10.5})
				state.TriggerShake(0.30, 0.35)
				state.QueueSoundAt(model.SoundBounce, boss.Pos, 1.0, 0.52)
				spawnRingParticles(state, boss.Pos.Add(model.Vec3{Y: 0.3}), 10.5, 24, color.RGBA{R: 245, G: 130, B: 52, A: 255})

				// Grounded shockwave: jump/mantle over (> 1.8m above boss feet) to dodge!
				if player.Alive {
					delta := player.Pos.Sub(boss.Pos)
					if delta.HorizontalLen() <= 10.5 && delta.Y >= -2.0 && delta.Y <= 1.8 {
						applyPlayerHit(state, 22.0, delta.Horizontal(), 15.0, 4.0, boss.Pos, boss.Name)
					}
				}
			}

		case colossusAtkCharge:
			boss.Vel.X = rt.attackDir.X * 14.0 * phaseSpeed
			boss.Vel.Z = rt.attackDir.Z * 14.0 * phaseSpeed
			boss.Yaw = yawToward(boss.Pos, boss.Pos.Add(rt.attackDir))

			if !rt.hitApplied && player.Alive && boss.Bounds().Expand(0.35).Intersects(player.Bounds()) {
				rt.hitApplied = true
				applyPlayerHit(state, 26.0, rt.attackDir, 17.5, 4.5, boss.Pos, boss.Name)
			}

			// Check pillar / shaft wall slam -> vulnerable stun!
			if hitPillarOrWall(room, boss) {
				boss.State = model.EnemyStunned
				boss.StateTimer = 2.8
				boss.Vel.X = -rt.attackDir.X * 3.0
				boss.Vel.Z = -rt.attackDir.Z * 3.0
				boss.Jiggle.AddImpulse(model.Vec3{Y: -9.5})
				state.TriggerShake(0.32, 0.38)
				state.QueueSoundAt(model.SoundEnemyStun, boss.Pos, 1.0, 0.8)
				spawnBurstParticles(state, boss.Pos.Add(model.Vec3{Y: 2.0}), 18, color.RGBA{R: 255, G: 215, B: 70, A: 255}, 7.0)
				state.AddNotification(model.Notification{
					Title:    "COLOSSO STORDITO!",
					Subtitle: "Schiantato contro un pilastro: colpisci ora!",
					Color:    color.RGBA{R: 255, G: 205, B: 60, A: 255},
					MaxTimer: 2.4,
				})
				return
			}

		case colossusAtkBoulder:
			if !rt.firedAction {
				rt.firedAction = true
				origin := boss.Pos.Add(model.Vec3{Y: boss.Height * 0.72})
				count := 1
				if boss.Phase >= 2 {
					count = 2
				}
				baseDir := rt.targetPos.Add(model.Vec3{Y: 1.0}).Sub(origin).Normalize()
				if baseDir.ApproxZero() {
					baseDir = model.ForwardFromYaw(boss.Yaw)
				}
				for i := 0; i < count; i++ {
					spread := 0.0
					if count == 2 {
						spread = (float64(i)*2.0 - 1.0) * 0.14
					}
					dir := rotateY(baseDir, spread).Normalize()
					spawnEnemyProjectile(
						state, -100-int(boss.BossType),
						origin.Add(dir.Scale(boss.Radius+0.4)),
						dir.Scale(16.5),
						0.65, 18.0, 13.5, 4.5, 4.2,
						color.RGBA{R: 214, G: 132, B: 78, A: 255},
					)
				}
				boss.Jiggle.AddImpulse(baseDir.Neg().Scale(5.5))
				state.QueueSoundAt(model.SoundWeaponRanged, origin, 1.0, 0.55)
			}
		}

		if boss.StateTimer <= 0 {
			boss.State = model.EnemyRecover
			boss.StateTimer = 0.95 / phaseSpeed
			boss.AttackCooldown = 1.65 / phaseSpeed
		}

	case model.EnemyRecover:
		boss.Vel.X *= math.Exp(-8.0 * dt)
		boss.Vel.Z *= math.Exp(-8.0 * dt)
		boss.StateTimer -= dt
		if boss.StateTimer <= 0 {
			boss.State = model.EnemyPatrol
		}
	}

	stepBossGroundedPhysics(room, boss, dt)
}

// ============================================================================
// Boss 2 (Floor 40): BossWindSeraph — Serafino del Vento
// Fast aerial boss: circling gale gusts, triple wind-blade projectiles, diving swoop
// ============================================================================

func (bs *BossSystem) updateWindSeraph(state *model.GameState3D, boss *model.Boss3D, rt *bossRuntime, dt float64) {
	room := state.Room
	player := &state.Player
	halfW := effectiveRoomHalfWidth(room)
	orbitRadius := math.Min(halfW*0.55, 13.5)
	phaseSpeed := 1.0 + 0.16*float64(boss.Phase-1)
	rt.orbitAngle += dt * 0.95 * phaseSpeed

	switch boss.State {
	case model.EnemyIdle, model.EnemyPatrol, model.EnemyChase:
		boss.State = model.EnemyPatrol
		targetY := model.Clamp(player.Pos.Y+5.0, math.Max(14.0, room.EffectiveLavaY()+8.0), room.Height-10.0)
		desired := model.Vec3{
			X: math.Cos(rt.orbitAngle) * orbitRadius,
			Y: targetY + math.Sin(rt.orbitAngle*2.0)*1.5,
			Z: math.Sin(rt.orbitAngle) * orbitRadius,
		}
		steer := desired.Sub(boss.Pos)
		if steer.Len() > 0.2 {
			boss.Vel = boss.Vel.Lerp(steer.Normalize().Scale(10.0*phaseSpeed), math.Min(1.0, 4.5*dt))
		}
		boss.Yaw = yawToward(boss.Pos, player.Pos)
		boss.Jiggle.AddImpulse(model.Vec3{Y: math.Sin(rt.orbitAngle*3.0) * 1.8 * dt})

		if player.Alive && boss.AttackCooldown <= 0 {
			atk := rt.attackIndex % 3
			rt.attackIndex++
			boss.AttackKind = atk
			boss.State = model.EnemyTelegraph
			rt.hitApplied = false
			rt.firedAction = false
			rt.targetPos = player.Pos.Add(model.Vec3{Y: 1.0})
			rt.attackDir = rt.targetPos.Sub(boss.Pos).Normalize()

			switch atk {
			case seraphAtkGale:
				boss.StateTimer = 0.85 / phaseSpeed
			case seraphAtkBlades:
				boss.StateTimer = 0.80 / phaseSpeed
			case seraphAtkSwoop:
				boss.StateTimer = 0.90 / phaseSpeed
			}
			boss.Jiggle.AddImpulse(model.Vec3{Y: 5.5})
			state.QueueSoundAt(model.SoundBossRoar, boss.Pos, 0.9, 1.35)
		}

	case model.EnemyTelegraph:
		boss.Vel = boss.Vel.Scale(math.Exp(-5.0 * dt))
		if player.Alive && boss.StateTimer > 0.24 {
			rt.targetPos = player.Pos.Add(model.Vec3{Y: 1.0})
			dir := rt.targetPos.Sub(boss.Pos)
			if !dir.ApproxZero() {
				rt.attackDir = dir.Normalize()
			}
			boss.Yaw = yawToward(boss.Pos, player.Pos)
		}
		boss.StateTimer -= dt
		if boss.StateTimer <= 0 {
			boss.State = model.EnemyAttack
			switch boss.AttackKind {
			case seraphAtkGale:
				boss.StateTimer = 0.55
				state.QueueSoundAt(model.SoundDash, boss.Pos, 1.0, 1.35)
			case seraphAtkBlades:
				boss.StateTimer = 0.30
			case seraphAtkSwoop:
				boss.StateTimer = 0.90
				boss.Vel = rt.attackDir.Scale(19.5 * phaseSpeed)
				boss.Jiggle.AddImpulse(rt.attackDir.Scale(7.0))
				state.QueueSoundAt(model.SoundDash, boss.Pos, 1.0, 1.15)
			}
		}

	case model.EnemyAttack:
		boss.StateTimer -= dt
		switch boss.AttackKind {
		case seraphAtkGale:
			gustDir := rt.attackDir
			if gustDir.Y > -0.25 {
				gustDir.Y = -0.35
				gustDir = gustDir.Normalize()
			}
			spawnBurstParticles(state, boss.Pos.Add(gustDir.Scale(1.8)), 4, color.RGBA{R: 92, G: 245, B: 235, A: 255}, 14.0)
			if !rt.hitApplied && player.Alive {
				toP := player.Pos.Add(model.Vec3{Y: 0.9}).Sub(boss.Pos)
				if toP.Len() <= 15.5 && toP.Normalize().Dot(gustDir) >= 0.72 {
					rt.hitApplied = true
					kb := 16.5
					down := 5.5
					if player.ParachuteOpen {
						kb *= 0.45
						down *= 0.45
					}
					applyPlayerHit(state, 16.0, gustDir.Horizontal(), kb, down, boss.Pos, boss.Name)
				}
			}

		case seraphAtkBlades:
			if !rt.firedAction {
				rt.firedAction = true
				origin := boss.Pos.Add(model.Vec3{Y: boss.Height * 0.5})
				baseDir := rt.targetPos.Sub(origin).Normalize()
				if baseDir.ApproxZero() {
					baseDir = model.ForwardFromYaw(boss.Yaw)
				}
				// Triple wind-blade fan in Phase 1, 5-blade fan in Phase 2!
				blades := 3
				if boss.Phase >= 2 {
					blades = 5
				}
				half := (blades - 1) / 2
				for i := -half; i <= half; i++ {
					angle := float64(i) * 0.24
					dir := rotateY(baseDir, angle).Normalize()
					spawnEnemyProjectile(
						state, -100-int(boss.BossType),
						origin.Add(dir.Scale(boss.Radius+0.35)),
						dir.Scale(19.0),
						0.45, 18.0, 14.0, 5.0, 4.2,
						color.RGBA{R: 72, G: 245, B: 225, A: 255},
					)
				}
				boss.Jiggle.AddImpulse(baseDir.Neg().Scale(5.0))
				state.QueueSoundAt(model.SoundWeaponRanged, origin, 0.95, 1.35)
			}

		case seraphAtkSwoop:
			if !rt.hitApplied && player.Alive && boss.Bounds().Expand(0.45).Intersects(player.Bounds()) {
				rt.hitApplied = true
				applyPlayerHit(state, 22.0, rt.attackDir.Horizontal(), 17.0, 5.5, boss.Pos, boss.Name)
			}
		}

		if boss.StateTimer <= 0 {
			boss.State = model.EnemyRecover
			boss.StateTimer = 1.00 / phaseSpeed
			boss.AttackCooldown = 1.55 / phaseSpeed
		}

	case model.EnemyRecover:
		boss.Vel = boss.Vel.Scale(math.Exp(-5.5 * dt))
		boss.StateTimer -= dt
		if boss.StateTimer <= 0 {
			boss.State = model.EnemyPatrol
		}
	}

	stepBossAerialPhysics(room, boss, dt)
}

// ============================================================================
// Boss 3 (Floor 60): BossClockworkForger — Forgiatore Meccanico
// Rotating twin bolt barrage, temporary shield phase, EnemyDrone summons, heated anvil shockwave
// ============================================================================

func (bs *BossSystem) updateClockworkForger(state *model.GameState3D, boss *model.Boss3D, rt *bossRuntime, dt float64) {
	room := state.Room
	player := &state.Player
	halfW := effectiveRoomHalfWidth(room)
	anchorRadius := math.Min(halfW*0.18, 4.2)
	phaseSpeed := 1.0 + 0.14*float64(boss.Phase-1)
	rt.orbitAngle += dt * 0.70

	// Gently track forge altitude near player while anchored around central forge tower.
	targetY := model.Clamp(player.Pos.Y+3.0, math.Max(16.0, room.EffectiveLavaY()+9.0), room.Height-12.0)
	anchor := model.Vec3{
		X: boss.HomePos.X + math.Cos(rt.orbitAngle)*anchorRadius,
		Y: targetY,
		Z: boss.HomePos.Z + math.Sin(rt.orbitAngle)*anchorRadius,
	}
	boss.Vel = anchor.Sub(boss.Pos).Scale(2.5)

	switch boss.State {
	case model.EnemyIdle, model.EnemyPatrol, model.EnemyChase:
		boss.State = model.EnemyPatrol
		if player.Alive {
			boss.Yaw = turnYawToward(boss.Yaw, yawToward(boss.Pos, player.Pos), 2.8*dt)
			if boss.AttackCooldown <= 0 {
				atk := rt.attackIndex % 3
				rt.attackIndex++
				// Periodically activate rotary shield on every 3rd cycle in Phase 2+.
				if boss.Phase >= 2 && rt.attackIndex%3 == 0 && !boss.ShieldActive {
					boss.ShieldActive = true
					rt.shieldTimer = 3.8
					state.QueueSoundAt(model.SoundShieldBreak, boss.Pos, 0.9, 1.2)
				}
				boss.AttackKind = atk
				boss.State = model.EnemyTelegraph
				rt.firedAction = false
				rt.barrageTimer = 0
				switch atk {
				case forgerAtkBarrage:
					boss.StateTimer = 0.78 / phaseSpeed
				case forgerAtkAnvil:
					boss.StateTimer = 0.88 / phaseSpeed
					boss.Jiggle.AddImpulse(model.Vec3{Y: 7.0})
				case forgerAtkSummon:
					boss.StateTimer = 0.80 / phaseSpeed
					boss.Jiggle.AddImpulse(model.Vec3{Y: 4.5})
				}
				state.QueueSoundAt(model.SoundBossRoar, boss.Pos, 0.9, 0.72)
			}
		}

	case model.EnemyTelegraph:
		boss.StateTimer -= dt
		if boss.StateTimer <= 0 {
			boss.State = model.EnemyAttack
			switch boss.AttackKind {
			case forgerAtkBarrage:
				boss.StateTimer = 1.40
			case forgerAtkAnvil:
				boss.StateTimer = 0.35
			case forgerAtkSummon:
				boss.StateTimer = 0.40
			}
		}

	case model.EnemyAttack:
		boss.StateTimer -= dt
		switch boss.AttackKind {
		case forgerAtkBarrage:
			// Rotate continuously while firing twin opposing brass/amber plasma bolts!
			boss.Yaw = model.WrapAngle(boss.Yaw + 2.1*phaseSpeed*dt)
			rt.barrageTimer -= dt
			if rt.barrageTimer <= 0 {
				rt.barrageTimer = 0.32 / phaseSpeed
				origin := boss.Pos.Add(model.Vec3{Y: boss.Height * 0.52})
				for side := 0; side < 2; side++ {
					ang := boss.Yaw + float64(side)*math.Pi
					dir := model.ForwardFromYaw(ang)
					// Slight vertical aim assist toward player altitude.
					dy := model.Clamp((player.Pos.Y+1.0-origin.Y)*0.08, -0.35, 0.35)
					dir.Y = dy
					dir = dir.Normalize()
					spawnEnemyProjectile(
						state, -100-int(boss.BossType),
						origin.Add(dir.Scale(boss.Radius+0.4)),
						dir.Scale(20.5),
						0.42, 20.0, 14.5, 5.0, 4.0,
						color.RGBA{R: 255, G: 175, B: 45, A: 255},
					)
				}
				boss.Jiggle.AddImpulse(model.Vec3{Y: -2.2})
				state.QueueSoundAt(model.SoundWeaponRanged, origin, 0.85, 0.92)
			}

		case forgerAtkAnvil:
			if !rt.firedAction {
				rt.firedAction = true
				boss.Jiggle.AddImpulse(model.Vec3{Y: -10.5})
				state.TriggerShake(0.32, 0.36)
				state.QueueSoundAt(model.SoundBounce, boss.Pos, 1.0, 0.48)
				spawnRingParticles(state, boss.Pos.Add(model.Vec3{Y: 0.4}), 12.0, 26, color.RGBA{R: 255, G: 135, B: 38, A: 255})

				if player.Alive {
					delta := player.Pos.Sub(boss.Pos)
					if delta.HorizontalLen() <= 12.0 && math.Abs(delta.Y) <= 4.2 {
						applyPlayerHit(state, 26.0, delta.Horizontal(), 18.0, 6.0, boss.Pos, boss.Name)
					}
				}
			}

		case forgerAtkSummon:
			if !rt.firedAction {
				rt.firedAction = true
				summoned := summonBossDrones(state, boss, 2)
				if summoned > 0 {
					boss.Jiggle.AddImpulse(model.Vec3{Y: 5.5})
					state.QueueSoundAt(model.SoundEnemyTelegraph, boss.Pos, 1.0, 1.1)
				}
			}
		}

		if boss.StateTimer <= 0 {
			boss.State = model.EnemyRecover
			boss.StateTimer = 0.90 / phaseSpeed
			boss.AttackCooldown = 1.50 / phaseSpeed
		}

	case model.EnemyRecover:
		boss.StateTimer -= dt
		if boss.StateTimer <= 0 {
			boss.State = model.EnemyPatrol
		}
	}

	stepBossAerialPhysics(room, boss, dt)
}

// ============================================================================
// Boss 4 (Floor 80): BossObsidianLeviathan — Leviatano d'Ossidiana
// Pulses LavaPulseOffset raising the lava floor, leaps across arena platforms, fires meteor volleys
// ============================================================================

func (bs *BossSystem) updateObsidianLeviathan(state *model.GameState3D, boss *model.Boss3D, rt *bossRuntime, dt float64) {
	room := state.Room
	player := &state.Player
	phaseSpeed := 1.0 + 0.16*float64(boss.Phase-1)

	// Smoothly update active LavaPulseOffset surge curve!
	if rt.lavaSurgeTimer > 0 {
		rt.lavaSurgeTimer -= dt
		const totalDur = 6.0
		elapsed := totalDur - rt.lavaSurgeTimer
		var targetOffset float64
		switch {
		case elapsed < 1.2:
			// Rise smoothly to peak.
			targetOffset = rt.lavaSurgePeak * (elapsed / 1.2)
		case elapsed < 4.6:
			// Hold high with fiery ripple, forcing high-ground parkour.
			targetOffset = rt.lavaSurgePeak + math.Sin(elapsed*5.0)*0.45
		default:
			// Recede cleanly back to 0.
			rem := model.Clamp(rt.lavaSurgeTimer/1.4, 0, 1)
			targetOffset = rt.lavaSurgePeak * rem
		}
		boss.LavaPulseOffset = math.Max(0, targetOffset)
		if rt.lavaSurgeTimer <= 0 {
			rt.lavaSurgeTimer = 0
			boss.LavaPulseOffset = 0
		}
	} else if boss.LavaPulseOffset > 0 {
		boss.LavaPulseOffset = math.Max(0, boss.LavaPulseOffset-8.0*dt)
	}

	switch boss.State {
	case model.EnemyIdle, model.EnemyPatrol, model.EnemyChase:
		boss.State = model.EnemyPatrol
		if player.Alive {
			boss.Yaw = turnYawToward(boss.Yaw, yawToward(boss.Pos, player.Pos), 3.4*dt)
			if boss.AttackCooldown <= 0 {
				atk := rt.attackIndex % 3
				rt.attackIndex++
				boss.AttackKind = atk
				boss.State = model.EnemyTelegraph
				rt.hitApplied = false
				rt.firedAction = false
				rt.targetPos = player.Pos

				switch atk {
				case leviathanAtkLavaSurge:
					boss.StateTimer = 0.85 / phaseSpeed
					boss.Jiggle.AddImpulse(model.Vec3{Y: 8.5})
					state.AddNotification(model.Notification{
						Title:    "ONDATA DI LAVA!",
						Subtitle: "Il Leviatano solleva la lava — raggiungi le piattaforme alte!",
						Color:    color.RGBA{R: 255, G: 78, B: 42, A: 255},
						MaxTimer: 2.8,
					})
				case leviathanAtkLeap:
					boss.StateTimer = 0.72 / phaseSpeed
					boss.Jiggle.AddImpulse(model.Vec3{Y: -6.5})
				case leviathanAtkMeteors:
					boss.StateTimer = 0.78 / phaseSpeed
					boss.Jiggle.AddImpulse(model.Vec3{Y: 6.0})
				}
				state.QueueSoundAt(model.SoundBossRoar, boss.Pos, 1.0, 0.65)
			}
		}

	case model.EnemyTelegraph:
		boss.Vel.X *= math.Exp(-10.0 * dt)
		boss.Vel.Z *= math.Exp(-10.0 * dt)
		if player.Alive && boss.StateTimer > 0.20 {
			boss.Yaw = yawToward(boss.Pos, player.Pos)
			rt.targetPos = player.Pos
		}
		boss.StateTimer -= dt
		if boss.StateTimer <= 0 {
			boss.State = model.EnemyAttack
			switch boss.AttackKind {
			case leviathanAtkLavaSurge:
				boss.StateTimer = 0.50
			case leviathanAtkLeap:
				boss.StateTimer = 1.15
				// Leap smoothly across the 48m arena platforms toward player's platform/position.
				dest := findArenaLeapDestination(room, boss.Pos, rt.targetPos)
				flightT := 1.00
				diff := dest.Sub(boss.Pos)
				boss.Vel = model.Vec3{
					X: model.Clamp(diff.X/flightT, -22.0, 22.0),
					Y: model.Clamp((diff.Y+0.5*model.Gravity*flightT*flightT)/flightT, 10.0, 24.0),
					Z: model.Clamp(diff.Z/flightT, -22.0, 22.0),
				}
				boss.Jiggle.AddImpulse(model.Vec3{Y: 8.5})
				state.QueueSoundAt(model.SoundJump, boss.Pos, 1.0, 0.55)
			case leviathanAtkMeteors:
				boss.StateTimer = 0.45
			}
		}

	case model.EnemyAttack:
		boss.StateTimer -= dt
		switch boss.AttackKind {
		case leviathanAtkLavaSurge:
			if !rt.firedAction {
				rt.firedAction = true
				rt.lavaSurgeTimer = 6.0
				rt.lavaSurgePeak = 12.0
				if boss.Phase >= 2 {
					rt.lavaSurgePeak = 16.0
				}
				boss.LavaPulseOffset = 1.5 // immediate upward pulse response
				state.TriggerShake(0.40, 0.40)
				spawnBurstParticles(state, boss.Pos, 22, color.RGBA{R: 255, G: 68, B: 36, A: 255}, 9.0)
			}

		case leviathanAtkLeap:
			if boss.StateTimer <= 0.12 && !rt.firedAction {
				rt.firedAction = true
				boss.Jiggle.AddImpulse(model.Vec3{Y: -10.0})
				state.TriggerShake(0.30, 0.34)
				state.QueueSoundAt(model.SoundBounce, boss.Pos, 1.0, 0.55)
				spawnRingParticles(state, boss.Pos.Add(model.Vec3{Y: 0.3}), 7.8, 20, color.RGBA{R: 215, G: 68, B: 255, A: 255})
				if player.Alive {
					delta := player.Pos.Sub(boss.Pos)
					if delta.HorizontalLen() <= 7.8 && math.Abs(delta.Y) <= 3.5 {
						applyPlayerHit(state, 26.0, delta.Horizontal(), 19.5, 7.0, boss.Pos, boss.Name)
					}
				}
			}

		case leviathanAtkMeteors:
			if !rt.firedAction {
				rt.firedAction = true
				origin := boss.Pos.Add(model.Vec3{Y: boss.Height * 0.85})
				count := 4
				if boss.Phase >= 2 {
					count = 6
				}
				for i := 0; i < count; i++ {
					ang := (2.0 * math.Pi * float64(i)) / float64(count)
					target := rt.targetPos.Add(model.Vec3{
						X: math.Cos(ang) * 2.6,
						Y: 0.5,
						Z: math.Sin(ang) * 2.6,
					})
					dir := target.Sub(origin).Normalize()
					if dir.ApproxZero() {
						dir = model.Vec3{Y: -1}
					}
					spawnEnemyProjectile(
						state, -100-int(boss.BossType),
						origin.Add(dir.Scale(boss.Radius+0.3)),
						dir.Scale(21.5),
						0.60, 24.0, 16.5, 8.0, 4.2,
						color.RGBA{R: 255, G: 64, B: 92, A: 255},
					)
				}
				boss.Jiggle.AddImpulse(model.Vec3{Y: -6.0})
				state.QueueSoundAt(model.SoundWeaponRanged, origin, 1.0, 0.62)
			}
		}

		if boss.StateTimer <= 0 {
			boss.State = model.EnemyRecover
			boss.StateTimer = 0.90 / phaseSpeed
			boss.AttackCooldown = 1.45 / phaseSpeed
		}

	case model.EnemyRecover:
		boss.Vel.X *= math.Exp(-8.0 * dt)
		boss.Vel.Z *= math.Exp(-8.0 * dt)
		boss.StateTimer -= dt
		if boss.StateTimer <= 0 {
			boss.State = model.EnemyPatrol
		}
	}

	stepBossGroundedPhysics(room, boss, dt)
}

// ============================================================================
// Boss 5 (Floor 100): BossBabelArchitect — Architetto di Babele (3-Phase Final Boss)
// Teleporting aerial rings, radial gravity-push waves, drone summons, rapid projectile spirals,
// and enraged lava-pressure finale in Phase 3!
// ============================================================================

func (bs *BossSystem) updateBabelArchitect(state *model.GameState3D, boss *model.Boss3D, rt *bossRuntime, dt float64) {
	room := state.Room
	player := &state.Player
	halfW := effectiveRoomHalfWidth(room)
	ringRadius := math.Min(halfW*0.58, 14.0)
	phaseSpeed := 1.0 + 0.18*float64(boss.Phase-1)
	rt.orbitAngle += dt * 1.0 * phaseSpeed

	// Phase 3 Enraged Lava-Pressure Finale: continuously pulses LavaPulseOffset high!
	if boss.Phase >= 3 {
		rt.enrageTimer += dt
		targetPulse := 10.5 + 3.5*math.Sin(rt.enrageTimer*1.6)
		boss.LavaPulseOffset = model.LerpFloat(boss.LavaPulseOffset, targetPulse, math.Min(1.0, 2.5*dt))
	}

	// Hover smoothly around current anchor with regal vertical bobbing.
	hoverTarget := boss.HomePos.Add(model.Vec3{
		X: math.Cos(rt.orbitAngle) * 2.2,
		Y: math.Sin(rt.orbitAngle*1.7) * 1.2,
		Z: math.Sin(rt.orbitAngle) * 2.2,
	})
	boss.Vel = hoverTarget.Sub(boss.Pos).Scale(3.2)

	switch boss.State {
	case model.EnemyIdle, model.EnemyPatrol, model.EnemyChase:
		boss.State = model.EnemyPatrol
		if player.Alive {
			boss.Yaw = yawToward(boss.Pos, player.Pos)
			if boss.AttackCooldown <= 0 {
				// Choose from Phase-appropriate final-boss arsenal.
				var atk int
				switch boss.Phase {
				case 1:
					if rt.attackIndex%2 == 0 {
						atk = architectAtkTeleport
					} else {
						atk = architectAtkSpiral
					}
				case 2:
					seq := [3]int{architectAtkGravity, architectAtkSpiral, architectAtkSummon}
					atk = seq[rt.attackIndex%len(seq)]
				default:
					seq := [4]int{architectAtkTeleport, architectAtkSpiral, architectAtkGravity, architectAtkSummon}
					atk = seq[rt.attackIndex%len(seq)]
				}
				rt.attackIndex++

				boss.AttackKind = atk
				boss.State = model.EnemyTelegraph
				rt.firedAction = false
				rt.hitApplied = false
				rt.targetPos = player.Pos.Add(model.Vec3{Y: 1.0})
				boss.StateTimer = 0.72 / phaseSpeed
				boss.Jiggle.AddImpulse(model.Vec3{Y: 6.5})
				state.QueueSoundAt(model.SoundBossRoar, boss.Pos, 0.95, 1.15)
			}
		}

	case model.EnemyTelegraph:
		if player.Alive && boss.StateTimer > 0.20 {
			boss.Yaw = yawToward(boss.Pos, player.Pos)
			rt.targetPos = player.Pos.Add(model.Vec3{Y: 1.0})
		}
		boss.StateTimer -= dt
		if boss.StateTimer <= 0 {
			boss.State = model.EnemyAttack
			switch boss.AttackKind {
			case architectAtkTeleport:
				boss.StateTimer = 0.35
			case architectAtkSpiral:
				boss.StateTimer = 0.55
			case architectAtkGravity:
				boss.StateTimer = 0.40
			case architectAtkSummon:
				boss.StateTimer = 0.40
			}
		}

	case model.EnemyAttack:
		boss.StateTimer -= dt
		switch boss.AttackKind {
		case architectAtkTeleport:
			if !rt.firedAction {
				rt.firedAction = true
				spawnRingParticles(state, boss.Pos.Add(model.Vec3{Y: 2.2}), 4.5, 16, color.RGBA{R: 255, G: 215, B: 64, A: 255})

				// Teleport across 4 aerial golden ring anchors spanning the 48m summit arena.
				rt.teleportNode = (rt.teleportNode + 1) % 4
				ringAng := float64(rt.teleportNode)*(math.Pi*0.5) + math.Pi*0.25
				altY := model.Clamp(player.Pos.Y+6.5, math.Max(18.0, room.EffectiveLavaY()+10.0), room.Height-10.0)
				if boss.Phase >= 3 {
					altY = model.Clamp(math.Max(altY, boss.Pos.Y+5.0), 22.0, room.Height-8.0)
				}
				dest := model.Vec3{
					X: math.Cos(ringAng) * ringRadius,
					Y: altY,
					Z: math.Sin(ringAng) * ringRadius,
				}
				boss.Pos = dest
				boss.HomePos = dest
				boss.Yaw = yawToward(boss.Pos, player.Pos)
				boss.Jiggle.AddImpulse(model.Vec3{Y: 7.5})
				state.QueueSoundAt(model.SoundBlink, dest, 1.0, 1.0)
				spawnRingParticles(state, dest.Add(model.Vec3{Y: 2.2}), 5.5, 20, color.RGBA{R: 255, G: 225, B: 96, A: 255})

				// Fire an immediate golden lance toward the player after arriving.
				origin := dest.Add(model.Vec3{Y: boss.Height * 0.5})
				dir := rt.targetPos.Sub(origin).Normalize()
				if dir.ApproxZero() {
					dir = model.ForwardFromYaw(boss.Yaw)
				}
				spawnEnemyProjectile(
					state, -100-int(boss.BossType),
					origin.Add(dir.Scale(boss.Radius+0.4)),
					dir.Scale(23.5),
					0.45, 22.0, 15.5, 6.0, 4.0,
					color.RGBA{R: 255, G: 215, B: 64, A: 255},
				)
			}

		case architectAtkSpiral:
			if !rt.firedAction {
				rt.firedAction = true
				origin := boss.Pos.Add(model.Vec3{Y: boss.Height * 0.55})
				bolts := 6 + 2*(boss.Phase-1) // 6 -> 8 -> 10 golden spiral bolts
				baseYaw := boss.Yaw + rt.orbitAngle
				dyBase := model.Clamp((rt.targetPos.Y-origin.Y)*0.05, -0.40, 0.20)
				for i := 0; i < bolts; i++ {
					ang := baseYaw + (2.0*math.Pi*float64(i))/float64(bolts)
					dir := model.Vec3{
						X: math.Sin(ang),
						Y: dyBase - 0.08*math.Sin(float64(i)*1.3),
						Z: -math.Cos(ang),
					}.Normalize()
					spawnEnemyProjectile(
						state, -100-int(boss.BossType),
						origin.Add(dir.Scale(boss.Radius+0.4)),
						dir.Scale(22.0),
						0.42, 22.0, 15.0, 6.0, 4.0,
						color.RGBA{R: 255, G: 205, B: 56, A: 255},
					)
				}
				boss.Jiggle.AddImpulse(model.Vec3{Y: -6.5})
				state.QueueSoundAt(model.SoundWeaponRanged, origin, 1.0, 1.15)
			}

		case architectAtkGravity:
			if !rt.firedAction {
				rt.firedAction = true
				boss.Jiggle.AddImpulse(model.Vec3{Y: -9.0})
				state.TriggerShake(0.32, 0.36)
				state.QueueSoundAt(model.SoundBossPhase, boss.Pos, 0.95, 0.78)
				spawnRingParticles(state, boss.Pos.Add(model.Vec3{Y: 1.5}), 14.5, 26, color.RGBA{R: 210, G: 130, B: 255, A: 255})

				if player.Alive {
					delta := player.Pos.Sub(boss.Pos)
					if delta.Len() <= 14.5 {
						applyPlayerHit(state, 24.0, delta.Horizontal(), 20.0, 8.5, boss.Pos, boss.Name)
					}
				}
			}

		case architectAtkSummon:
			if !rt.firedAction {
				rt.firedAction = true
				summoned := summonBossDrones(state, boss, 2)
				if summoned > 0 {
					boss.Jiggle.AddImpulse(model.Vec3{Y: 5.0})
					state.QueueSoundAt(model.SoundEnemyTelegraph, boss.Pos, 1.0, 1.2)
				}
			}
		}

		if boss.StateTimer <= 0 {
			boss.State = model.EnemyRecover
			boss.StateTimer = 0.75 / phaseSpeed
			boss.AttackCooldown = 1.20 / phaseSpeed
		}

	case model.EnemyRecover:
		boss.StateTimer -= dt
		if boss.StateTimer <= 0 {
			boss.State = model.EnemyPatrol
		}
	}

	stepBossAerialPhysics(room, boss, dt)
}

// ============================================================================
// Boss Defeat Rewards & Shared Boss Helpers
// ============================================================================

func (bs *BossSystem) handleBossDefeat(state *model.GameState3D, boss *model.Boss3D) {
	room := state.Room
	boss.HP = 0
	boss.Active = false
	boss.Defeated = true
	boss.ShieldActive = false
	boss.LavaPulseOffset = 0
	boss.Vel = model.Vec3{}

	// 1. Unlock the Exit Portal!
	room.ExitPortal.Locked = false
	state.Stats.BossesDefeated++

	// 2. Celebratory shower of high-value CoinDrops totaling boss.CoinReward!
	reward := boss.CoinReward
	if reward <= 0 {
		reward = 250
	}
	coinOrigin := boss.Pos.Add(model.Vec3{Y: boss.Height * 0.55})
	spawnCoinBurst(state, coinOrigin, reward, 16, 6.2, 10.5)

	// 3. Guaranteed Super Rare (F20/F40) or Ultra Rare (F60/F80/F100) LootChest near arena center!
	minRarity := model.RaritySuperRare
	if boss.Level >= 60 {
		minRarity = model.RarityUltraRare
	}
	chestPos := findBossRewardChestPos(room, boss)
	room.Chests = append(room.Chests, model.LootChest{
		ID:                  state.AllocID(),
		Pos:                 chestPos,
		Yaw:                 yawToward(chestPos, state.Player.Pos),
		Opened:              false,
		GuaranteedMinRarity: minRarity,
		LidJiggle:           model.NewJiggleSpring1D(150.0, 6.2, 0.40),
	})

	// 4. Particles, Audio & Italian Victory Toast!
	spawnBurstParticles(state, coinOrigin, 28, model.RarityUltraRare.Color(), 9.5)
	spawnRingParticles(state, boss.Pos.Add(model.Vec3{Y: 1.0}), 10.0, 24, color.RGBA{R: 255, G: 230, B: 96, A: 255})
	state.QueueSound(model.SoundBossDefeat)
	if boss.Level >= model.TotalFloors {
		state.QueueSound(model.SoundVictory)
	}
	state.TriggerShake(0.45, 0.42)
	state.AddNotification(model.Notification{
		Title:    fmt.Sprintf("BOSS SCONFITTO: %s!", boss.Name),
		Subtitle: fmt.Sprintf("Portale sbloccato! +%d Monete e Cassa %s!", reward, minRarity.String()),
		Color:    model.RarityUltraRare.Color(),
		MaxTimer: 4.5,
	})
}

func summonBossDrones(state *model.GameState3D, boss *model.Boss3D, count int) int {
	room := state.Room
	aliveDrones := 0
	for i := range room.Enemies {
		if room.Enemies[i].Alive && room.Enemies[i].Type == model.EnemyDrone {
			aliveDrones++
		}
	}
	spawned := 0
	halfW := effectiveRoomHalfWidth(room)
	for i := 0; i < count && aliveDrones+spawned < maxBossSummonedDrones; i++ {
		side := 1.0
		if i%2 == 1 {
			side = -1.0
		}
		pos := boss.Pos.Add(model.Vec3{
			X: side * (boss.Radius + 2.8),
			Y: 2.2,
			Z: float64(i%2)*1.5 - 0.75,
		})
		clampInsideShaft(&pos, nil, 0.6, halfW)
		drone := NewEnemyForFloor(state.AllocID(), model.EnemyDrone, room.Floor, pos, -1)
		drone.Jiggle.AddImpulse(model.Vec3{Y: 5.5})
		room.Enemies = append(room.Enemies, drone)
		spawnBurstParticles(state, pos, 10, color.RGBA{R: 255, G: 110, B: 56, A: 255}, 4.5)
		spawned++
	}
	return spawned
}

func stepBossGroundedPhysics(room *model.FloorRoom3D, boss *model.Boss3D, dt float64) {
	halfW := effectiveRoomHalfWidth(room)
	roomH := room.Height
	if roomH <= 0 {
		roomH = model.RoomHeight
	}
	prevY := boss.Pos.Y
	boss.Vel.Y -= model.Gravity * dt
	if boss.Vel.Y < -model.MaxFallSpeed {
		boss.Vel.Y = -model.MaxFallSpeed
	}
	boss.Pos = boss.Pos.Add(boss.Vel.Scale(dt))
	clampInsideShaft(&boss.Pos, &boss.Vel, boss.Radius, halfW)
	if boss.Pos.Y > roomH-boss.Height {
		boss.Pos.Y = roomH - boss.Height
		if boss.Vel.Y > 0 {
			boss.Vel.Y = 0
		}
	}

	// Land on intact platforms.
	for i := range room.Platforms {
		p := &room.Platforms[i]
		if p.Broken {
			continue
		}
		overXZ := boss.Pos.X+boss.Radius*0.75 > p.Bounds.Min.X &&
			boss.Pos.X-boss.Radius*0.75 < p.Bounds.Max.X &&
			boss.Pos.Z+boss.Radius*0.75 > p.Bounds.Min.Z &&
			boss.Pos.Z-boss.Radius*0.75 < p.Bounds.Max.Z
		topY := p.Bounds.Max.Y
		if overXZ && boss.Vel.Y <= 0 && prevY >= topY-0.5 && boss.Pos.Y <= topY+0.15 {
			boss.Pos.Y = topY
			boss.Vel.Y = 0
			break
		}
	}

	// Bosses never accidentally die to their own arena lava floor.
	minArenaY := math.Max(0.0, room.EffectiveLavaY()+1.5)
	if boss.Pos.Y < minArenaY {
		boss.Pos.Y = minArenaY
		if boss.Vel.Y < 0 {
			boss.Vel.Y = 0
		}
	}
}

func stepBossAerialPhysics(room *model.FloorRoom3D, boss *model.Boss3D, dt float64) {
	halfW := effectiveRoomHalfWidth(room)
	roomH := room.Height
	if roomH <= 0 {
		roomH = model.RoomHeight
	}
	boss.Pos = boss.Pos.Add(boss.Vel.Scale(dt))
	clampInsideShaft(&boss.Pos, &boss.Vel, boss.Radius, halfW)

	minY := math.Max(4.0, room.EffectiveLavaY()+4.0)
	maxY := roomH - boss.Height - 1.0
	if maxY < minY {
		maxY = minY
	}
	if boss.Pos.Y < minY {
		boss.Pos.Y = minY
		if boss.Vel.Y < 0 {
			boss.Vel.Y = 0
		}
	} else if boss.Pos.Y > maxY {
		boss.Pos.Y = maxY
		if boss.Vel.Y > 0 {
			boss.Vel.Y = 0
		}
	}
}

func hitPillarOrWall(room *model.FloorRoom3D, boss *model.Boss3D) bool {
	halfW := effectiveRoomHalfWidth(room)
	limit := halfW - boss.Radius - 0.15
	if math.Abs(boss.Pos.X) >= limit || math.Abs(boss.Pos.Z) >= limit {
		return true
	}
	bBox := boss.Bounds().Expand(0.15)
	for i := range room.Platforms {
		p := &room.Platforms[i]
		if p.Broken {
			continue
		}
		if p.Type == model.PlatformSolid && bBox.Intersects(p.Bounds) {
			if boss.Pos.Y < p.Bounds.Max.Y-0.5 {
				return true
			}
		}
	}
	return false
}

func findArenaLeapDestination(room *model.FloorRoom3D, from, playerPos model.Vec3) model.Vec3 {
	bestPos := playerPos
	bestScore := math.MaxFloat64
	found := false
	for i := range room.Platforms {
		p := &room.Platforms[i]
		if p.Broken || p.Type == model.PlatformWallRun {
			continue
		}
		topCenter := model.Vec3{
			X: (p.Bounds.Min.X + p.Bounds.Max.X) * 0.5,
			Y: p.Bounds.Max.Y,
			Z: (p.Bounds.Min.Z + p.Bounds.Max.Z) * 0.5,
		}
		if topCenter.Dist(from) < 3.0 {
			continue
		}
		d := topCenter.Dist(playerPos)
		if d < bestScore {
			bestScore = d
			bestPos = topCenter
			found = true
		}
	}
	if !found {
		return playerPos
	}
	return bestPos
}

func findBossRewardChestPos(room *model.FloorRoom3D, boss *model.Boss3D) model.Vec3 {
	anchor := model.Vec3{X: 0, Y: boss.HomePos.Y, Z: 0}
	bestDist := math.MaxFloat64
	var bestPos model.Vec3
	found := false
	for i := range room.Platforms {
		p := &room.Platforms[i]
		if p.Broken || p.Type == model.PlatformWallRun || p.Type == model.PlatformCrumble {
			continue
		}
		topCenter := model.Vec3{
			X: (p.Bounds.Min.X + p.Bounds.Max.X) * 0.5,
			Y: p.Bounds.Max.Y,
			Z: (p.Bounds.Min.Z + p.Bounds.Max.Z) * 0.5,
		}
		d := topCenter.Dist(anchor)
		if d < bestDist {
			bestDist = d
			bestPos = topCenter
			found = true
		}
	}
	if found {
		return bestPos
	}
	y := math.Max(1.0, boss.Pos.Y)
	return model.Vec3{X: 0, Y: y, Z: 0}
}

func rotateY(v model.Vec3, rad float64) model.Vec3 {
	c := math.Cos(rad)
	s := math.Sin(rad)
	return model.Vec3{
		X: v.X*c + v.Z*s,
		Y: v.Y,
		Z: -v.X*s + v.Z*c,
	}
}
