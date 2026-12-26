package physics

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"the-babel-tower/internal/model"
)

// updateCombat handles weapon slot switching, melee 3D arc sweeps + knockback,
// ranged multi-pellet projectile firing, projectile stepping/collisions, and enemy lava ring-outs.
func (e *Engine) updateCombat(state *model.GameState3D, input model.InputState3D, items model.ItemSystem3D, rng *rand.Rand, dt float64) {
	p := &state.Player

	// Weapon slot toggle (0 = Ranged, 1 = Melee).
	if input.SwitchWeaponPressed {
		p.ActiveSlot = 1 - p.ActiveSlot
		p.WeaponJiggle.AddImpulse(model.Vec3{Y: -2.4, Z: 1.4})
	}

	// Quick Melee (Right-Click / F) always swings equipped Melee weapon.
	if input.MeleePressed && p.AttackCooldown <= 0 {
		w := lookupWeapon(items, p.MeleeWeapon, model.WeaponMelee)
		e.performMeleeAttack(state, w, rng)
	} else if (input.PrimaryFirePressed || input.PrimaryFireHeld) && p.AttackCooldown <= 0 {
		if p.ActiveSlot == 1 {
			w := lookupWeapon(items, p.MeleeWeapon, model.WeaponMelee)
			e.performMeleeAttack(state, w, rng)
		} else {
			w := lookupWeapon(items, p.RangedWeapon, model.WeaponRanged)
			e.performRangedAttack(state, w, rng)
		}
	}

	// Step all active player projectiles (FromPlayer == true).
	e.updatePlayerProjectiles(state, dt, rng)

	// Check for enemy lava ring-out kills (+50% RING-OUT coin bonus!).
	e.checkEnemyLavaRingOuts(state)
}

func (e *Engine) performMeleeAttack(state *model.GameState3D, w model.WeaponDef, rng *rand.Rand) {
	p := &state.Player
	room := state.Room
	if room == nil {
		return
	}

	fireRate := w.FireRate * math.Max(0.2, p.Stats.FireRateMult)
	if fireRate <= 0 {
		fireRate = 1.8
	}
	p.AttackCooldown = 1.0 / fireRate
	p.MeleeSwingTimer = 0.24

	p.WeaponJiggle.AddImpulse(w.RecoilKick)
	p.ViewJiggle.AddImpulse(model.Vec3{X: 0.7, Y: -0.5, Z: -0.9})
	state.QueueSound(model.SoundWeaponMelee)

	origin := p.EyePos()
	aimDir := model.ForwardFromYawPitch(p.Yaw, p.Pitch).Normalize()
	reach := w.Range
	if reach <= 0 {
		reach = 3.2
	}
	dmg := w.Damage * math.Max(0.1, p.Stats.DamageMult)

	// Cone cosine threshold (~75° half-angle for generous 3D melee cleave; wider for heavy hammer).
	minDot := 0.25
	if w.ID == model.WeaponGravityHammer {
		minDot = -0.10
	}

	hitSomething := false

	// 1. Check all alive enemies within 3D forward arc / close sphere.
	for i := range room.Enemies {
		en := &room.Enemies[i]
		if !en.Alive {
			continue
		}
		enCenter := en.Pos.Add(model.Vec3{Y: en.Height * 0.5})
		toEn := enCenter.Sub(origin)
		dist := toEn.Len()
		if dist > reach+en.Radius {
			continue
		}
		dir := aimDir
		if dist > 1e-4 {
			dir = toEn.Scale(1.0 / dist)
		}
		// Always hit if overlapping point-blank (< 1.5m), otherwise require forward arc.
		if dist > 1.5+en.Radius && dir.Dot(aimDir) < minDot {
			continue
		}

		// Strong 3D knockback capable of launching enemies off platforms into rising lava!
		kbHoriz := aimDir.Horizontal()
		if kbHoriz.LenSq() < 1e-6 {
			kbHoriz = dir.Horizontal()
		}
		kbHoriz = kbHoriz.Normalize()
		upBoost := 4.5
		if w.ID == model.WeaponGravityHammer {
			upBoost = 6.8
		}
		kbVec := kbHoriz.Scale(w.Knockback).Add(model.Vec3{Y: upBoost})

		// Gravity Hammer shatters Bulwark frontal shield!
		isHammer := w.ID == model.WeaponGravityHammer
		e.damageEnemy(state, en, dmg, kbVec, isHammer)
		hitSomething = true
	}

	// 2. Check active Boss.
	if room.Boss != nil && room.Boss.Active && !room.Boss.Defeated {
		b := room.Boss
		bCenter := b.Pos.Add(model.Vec3{Y: b.Height * 0.5})
		toB := bCenter.Sub(origin)
		dist := toB.Len()
		if dist <= reach+b.Radius+0.35 {
			dir := aimDir
			if dist > 1e-4 {
				dir = toB.Scale(1.0 / dist)
			}
			if dist <= 1.8+b.Radius || dir.Dot(aimDir) >= minDot {
				e.damageBoss(state, b, dmg, w.ID == model.WeaponGravityHammer)
				hitSomething = true
			}
		}
	}

	// 3. Kinetic Blade / Pulse Gauntlets can deflect nearby incoming enemy projectiles!
	if w.ID == model.WeaponKineticBlade || w.ID == model.WeaponPulseGauntlets {
		for i := range room.Projectiles {
			proj := &room.Projectiles[i]
			if !proj.Active || proj.FromPlayer {
				continue
			}
			if proj.Pos.Dist(origin) <= reach+0.6 {
				proj.FromPlayer = true
				proj.OwnerID = p.ID
				proj.Vel = aimDir.Scale(math.Max(proj.Vel.Len()*1.35, 34.0))
				proj.Damage *= 1.5
				proj.Life = 2.0
				proj.Color = color.RGBA{R: 90, G: 245, B: 255, A: 255}
				hitSomething = true
				spawnBurstParticles(state, proj.Pos, proj.Color, 6, 4.0)
			}
		}
	}

	// Spawn a melee slash particle arc in front of the player.
	slashPos := origin.Add(aimDir.Scale(1.6))
	spawnBurstParticles(state, slashPos, w.Color, 5, 3.2)

	if hitSomething {
		state.QueueSound(model.SoundWeaponHit)
		state.TriggerShake(0.10, 0.14)
	}
}

func (e *Engine) performRangedAttack(state *model.GameState3D, w model.WeaponDef, rng *rand.Rand) {
	p := &state.Player
	room := state.Room
	if room == nil {
		return
	}

	fireRate := w.FireRate * math.Max(0.2, p.Stats.FireRateMult)
	if fireRate <= 0 {
		fireRate = 3.0
	}
	p.AttackCooldown = 1.0 / fireRate

	origin := p.EyePos()
	aimDir := model.ForwardFromYawPitch(p.Yaw, p.Pitch).Normalize()
	right := model.RightFromYaw(p.Yaw)
	up := right.Cross(aimDir).Normalize()

	pellets := w.Pellets
	if pellets < 1 {
		pellets = 1
	}
	projSpeed := w.ProjSpeed
	if projSpeed <= 0 {
		projSpeed = 52.0
	}
	maxLife := w.Range / projSpeed
	if maxLife <= 0.15 {
		maxLife = 1.2
	}
	dmg := w.Damage * math.Max(0.1, p.Stats.DamageMult)

	// Spawn offset slightly forward and right of eye so bolts emerge cleanly.
	muzzlePos := origin.Add(aimDir.Scale(0.65)).Add(right.Scale(0.16)).Add(model.Vec3{Y: -0.08})

	for i := 0; i < pellets; i++ {
		dir := aimDir
		if w.SpreadRad > 0 {
			sx := (rng.Float64()*2 - 1) * w.SpreadRad
			sy := (rng.Float64()*2 - 1) * w.SpreadRad
			dir = aimDir.Add(right.Scale(sx)).Add(up.Scale(sy)).Normalize()
		}
		room.Projectiles = append(room.Projectiles, model.Projectile3D{
			ID:         state.AllocID(),
			Pos:        muzzlePos,
			Vel:        dir.Scale(projSpeed),
			Radius:     0.18,
			FromPlayer: true,
			OwnerID:    p.ID,
			Damage:     dmg,
			Knockback:  w.Knockback,
			Life:       maxLife,
			MaxLife:    maxLife,
			Color:      w.Color,
			Active:     true,
		})
	}

	// Recoil kick into WeaponJiggle, ViewJiggle, and RecoilPitch.
	p.WeaponJiggle.AddImpulse(w.RecoilKick)
	p.ViewJiggle.AddImpulse(model.Vec3{Y: 0.45, Z: -0.55})
	p.RecoilPitch = model.Clamp(p.RecoilPitch+0.025, 0, 0.14)
	state.QueueSound(model.SoundWeaponRanged)
	spawnBurstParticles(state, muzzlePos, w.Color, 3, 2.2)
}

func (e *Engine) updatePlayerProjectiles(state *model.GameState3D, dt float64, rng *rand.Rand) {
	room := state.Room
	if room == nil || len(room.Projectiles) == 0 {
		return
	}

	halfW := roomHalfWidth(room)
	maxH := roomHeight(room)

	for i := range room.Projectiles {
		proj := &room.Projectiles[i]
		if !proj.Active || !proj.FromPlayer {
			continue
		}

		proj.Life -= dt
		if proj.Life <= 0 {
			proj.Active = false
			continue
		}

		stepVec := proj.Vel.Scale(dt)
		stepDist := stepVec.Len()
		nextPos := proj.Pos.Add(stepVec)

		// Check shaft wall / ceiling / lava bounds.
		if math.Abs(nextPos.X) >= halfW || math.Abs(nextPos.Z) >= halfW || nextPos.Y >= maxH || nextPos.Y <= room.EffectiveLavaY() {
			spawnBurstParticles(state, nextPos, proj.Color, 4, 3.0)
			proj.Active = false
			continue
		}

		// Check enemy hit (segment-sphere check so fast projectiles never tunnel!).
		hitTarget := false
		for j := range room.Enemies {
			en := &room.Enemies[j]
			if !en.Alive {
				continue
			}
			enCenter := en.Pos.Add(model.Vec3{Y: en.Height * 0.5})
			hitRad := en.Radius + proj.Radius + 0.18
			if segmentSphereDistSq(proj.Pos, nextPos, enCenter) <= hitRad*hitRad {
				kbDir := proj.Vel.Horizontal()
				if kbDir.LenSq() < 1e-6 {
					kbDir = proj.Vel
				}
				kbVec := kbDir.Normalize().Scale(proj.Knockback).Add(model.Vec3{Y: 2.6})
				e.damageEnemy(state, en, proj.Damage, kbVec, false)
				spawnBurstParticles(state, enCenter, proj.Color, 6, 4.2)
				state.QueueSoundAt(model.SoundWeaponHit, enCenter, 0.85, 1.05)
				proj.Active = false
				hitTarget = true
				break
			}
		}
		if hitTarget {
			continue
		}

		// Check Boss hit.
		if room.Boss != nil && room.Boss.Active && !room.Boss.Defeated {
			b := room.Boss
			bCenter := b.Pos.Add(model.Vec3{Y: b.Height * 0.5})
			hitRad := b.Radius + proj.Radius + 0.25
			if segmentSphereDistSq(proj.Pos, nextPos, bCenter) <= hitRad*hitRad {
				e.damageBoss(state, b, proj.Damage, false)
				spawnBurstParticles(state, nextPos, proj.Color, 7, 4.8)
				state.QueueSoundAt(model.SoundWeaponHit, bCenter, 0.95, 0.95)
				proj.Active = false
				continue
			}
		}

		// Check world platform collision along segment.
		if stepDist > 1e-5 {
			hit := raycastWorld(room, proj.Pos, stepVec.Scale(1.0/stepDist), stepDist)
			if hit.hit {
				spawnBurstParticles(state, hit.point, proj.Color, 4, 2.8)
				proj.Active = false
				continue
			}
		}

		proj.Pos = nextPos
	}

	// Compact inactive projectiles to keep slice tiny.
	n := 0
	for _, proj := range room.Projectiles {
		if proj.Active {
			room.Projectiles[n] = proj
			n++
		}
	}
	room.Projectiles = room.Projectiles[:n]
}

// damageEnemy applies damage, knockback, hit flash, jiggle wobble, floating damage number, and death coin drops.
func (e *Engine) damageEnemy(state *model.GameState3D, en *model.Enemy3D, dmg float64, kbVec model.Vec3, armorBreak bool) {
	if !en.Alive {
		return
	}
	// Bulwark frontal shield reduction unless stunned or shattered by heavy hammer.
	effDmg := dmg
	if en.Type == model.EnemyBulwark && en.State != model.EnemyStunned {
		if armorBreak {
			// Gravity Hammer shatters the frontal shield and stuns the Bulwark.
			en.State = model.EnemyStunned
			en.StunTimer = 2.2
			state.QueueSoundAt(model.SoundShieldBreak, en.Pos, 0.95, 1.0)
			spawnBurstParticles(state, en.Pos.Add(model.Vec3{Y: en.Height * 0.55}), color.RGBA{R: 120, G: 225, B: 255, A: 255}, 10, 5.0)
		} else {
			enFwd := model.ForwardFromYaw(en.Yaw)
			fromPlayer := state.Player.Pos.Sub(en.Pos).Horizontal().Normalize()
			if enFwd.Dot(fromPlayer) > 0.45 {
				effDmg *= 0.35
			}
		}
	}

	en.HP -= effDmg
	en.HitFlash = 0.16
	en.Vel = en.Vel.Add(kbVec)
	en.Jiggle.AddImpulse(kbVec.Normalize().Scale(4.5).Add(model.Vec3{Y: 2.0}))

	state.SpawnDamageNumber(model.DamageNumber3D{
		Pos:   en.Pos.Add(model.Vec3{Y: en.Height + 0.35}),
		Vel:   model.Vec3{Y: 2.0},
		Text:  fmt.Sprintf("-%.0f", effDmg),
		Color: color.RGBA{R: 255, G: 235, B: 110, A: 255},
		Crit:  armorBreak,
	})
	state.QueueSoundAt(model.SoundEnemyHit, en.Pos, 0.85, 1.0)

	if en.HP <= 0 {
		en.HP = 0
		en.Alive = false
		state.Stats.EnemiesKilled++
		spawnBurstParticles(state, en.Pos.Add(model.Vec3{Y: en.Height * 0.5}), color.RGBA{R: 255, G: 95, B: 60, A: 255}, 12, 6.0)
		state.QueueSoundAt(model.SoundEnemyDeath, en.Pos, 1.0, 1.0)
		spawnEnemyCoinDrop(state, en.Pos.Add(model.Vec3{Y: 0.6}), en.CoinReward, 1.0)
	}
}

// damageBoss applies damage, stunned crit, hit flash, jiggle wobble, and full boss defeat rewards + ExitPortal unlock.
func (e *Engine) damageBoss(state *model.GameState3D, b *model.Boss3D, dmg float64, armorBreak bool) {
	if !b.Active || b.Defeated {
		return
	}
	effDmg := dmg
	isStunCrit := b.State == model.EnemyStunned
	if isStunCrit {
		effDmg *= 1.5
	}
	if b.ShieldActive && !armorBreak && !isStunCrit {
		effDmg *= 0.35
	}
	b.HP -= effDmg
	b.HitFlash = 0.14
	b.Jiggle.AddImpulse(model.Vec3{Y: -3.2, Z: 2.2})

	state.SpawnDamageNumber(model.DamageNumber3D{
		Pos:   b.Pos.Add(model.Vec3{Y: b.Height + 0.5}),
		Vel:   model.Vec3{Y: 2.2},
		Text:  fmt.Sprintf("-%.0f", effDmg),
		Color: color.RGBA{R: 255, G: 195, B: 70, A: 255},
		Crit:  armorBreak || isStunCrit,
	})
	state.QueueSoundAt(model.SoundEnemyHit, b.Pos, 0.95, 0.85)

	if b.HP <= 0 {
		b.HP = 0
		b.Active = false
		b.Defeated = true
		b.ShieldActive = false
		b.LavaPulseOffset = 0
		state.Stats.BossesDefeated++

		reward := b.CoinReward
		if reward <= 0 {
			reward = 250
		}

		if state.Room != nil {
			state.Room.ExitPortal.Locked = false

			// Spawn guaranteed Boss Reward LootChest (Super Rare on F20/F40, Ultra Rare on F60/F80/F100).
			minRarity := model.RaritySuperRare
			floorLevel := b.Level
			if floorLevel <= 0 {
				floorLevel = state.FloorNumber
			}
			if floorLevel >= 60 {
				minRarity = model.RarityUltraRare
			}
			chestPos := findBossRewardChestPos(state.Room, b.Pos, state.Player.Pos)
			state.Room.Chests = append(state.Room.Chests, model.LootChest{
				ID:                  state.AllocID(),
				Pos:                 chestPos,
				GuaranteedMinRarity: minRarity,
				LidJiggle:           model.NewJiggleSpring1D(150.0, 6.2, 0.40),
			})

			// 16-coin boss shower burst!
			spawnBossCoinShower(state, b.Pos.Add(model.Vec3{Y: 1.2}), reward, 16)
		}

		spawnBurstParticles(state, b.Pos.Add(model.Vec3{Y: b.Height * 0.5}), color.RGBA{R: 255, G: 210, B: 60, A: 255}, 24, 9.0)
		state.QueueSound(model.SoundBossDefeat)
		state.TriggerShake(0.45, 0.35)
		state.AddNotification(model.Notification{
			Title:    "BOSS SCONFITTO!",
			Subtitle: fmt.Sprintf("%s abbattuto — Portale sbloccato e Cassa del Boss!", b.Name),
			Color:    color.RGBA{R: 255, G: 205, B: 50, A: 255},
			MaxTimer: 4.0,
		})
	}
}

func spawnBossCoinShower(state *model.GameState3D, origin model.Vec3, totalValue, count int) {
	if state.Room == nil || count <= 0 {
		return
	}
	if totalValue < count {
		totalValue = count
	}
	perCoin := totalValue / count
	rem := totalValue % count
	for i := 0; i < count; i++ {
		ang := float64(i) * (2.0 * math.Pi / float64(count))
		val := perCoin
		if i == 0 {
			val += rem
		}
		spd := 2.6 + float64(i%3)*0.9
		state.Room.Coins = append(state.Room.Coins, model.CoinDrop{
			ID:    state.AllocID(),
			Pos:   origin,
			Vel:   model.Vec3{X: math.Cos(ang) * spd, Y: 5.2 + float64(i%4)*1.1, Z: math.Sin(ang) * spd},
			Value: val,
		})
	}
}

func findBossRewardChestPos(room *model.FloorRoom3D, bossPos, playerPos model.Vec3) model.Vec3 {
	// Prefer a non-broken, non-moving platform nearest to boss/player so the chest sits solidly on an arena deck.
	bestDist := 1e18
	found := false
	var bestPos model.Vec3
	for i := range room.Platforms {
		plat := &room.Platforms[i]
		if plat.Broken || plat.Type == model.PlatformMoving || plat.Type == model.PlatformCrumble || plat.Type == model.PlatformWallRun {
			continue
		}
		size := plat.Bounds.Size()
		if size.X < 2.0 || size.Z < 2.0 {
			continue
		}
		c := plat.Bounds.Center()
		topCenter := model.Vec3{X: c.X, Y: plat.Bounds.Max.Y, Z: c.Z}
		d := topCenter.DistSq(playerPos)
		if d < bestDist {
			bestDist = d
			bestPos = topCenter
			found = true
		}
	}
	if found {
		return bestPos
	}
	halfW := roomHalfWidth(room) - 1.5
	return model.Vec3{
		X: model.Clamp(bossPos.X, -halfW, halfW),
		Y: math.Max(bossPos.Y, room.EffectiveLavaY()+1.5),
		Z: model.Clamp(bossPos.Z, -halfW, halfW),
	}
}

// checkEnemyLavaRingOuts awards +50% RING-OUT coins when an enemy falls into the rising lava.
func (e *Engine) checkEnemyLavaRingOuts(state *model.GameState3D) {
	room := state.Room
	if room == nil {
		return
	}
	lavaY := room.EffectiveLavaY()
	for i := range room.Enemies {
		en := &room.Enemies[i]
		if !en.Alive || en.Pos.Y > lavaY+0.15 {
			continue
		}
		en.Alive = false
		en.HP = 0
		state.Stats.EnemiesKilled++

		baseCoins := en.CoinReward
		if baseCoins <= 0 {
			baseCoins = 10
		}
		bonus := int(math.Round(float64(baseCoins) * 1.5 * math.Max(1.0, state.Player.Stats.CoinMult)))
		state.Player.Coins += bonus
		state.Stats.CoinsEarned += bonus

		state.SpawnDamageNumber(model.DamageNumber3D{
			Pos:   en.Pos.Add(model.Vec3{Y: 1.4}),
			Vel:   model.Vec3{Y: 2.6},
			Text:  fmt.Sprintf("RING-OUT! +%d", bonus),
			Color: color.RGBA{R: 255, G: 185, B: 45, A: 255},
			Crit:  true,
		})
		spawnBurstParticles(state, en.Pos.Add(model.Vec3{Y: 0.4}), color.RGBA{R: 255, G: 110, B: 30, A: 255}, 10, 5.5)
		state.QueueSound(model.SoundCoinPickup)
	}
}

func spawnEnemyCoinDrop(state *model.GameState3D, pos model.Vec3, totalValue int, mult float64) {
	if state.Room == nil {
		return
	}
	if totalValue <= 0 {
		totalValue = 10
	}
	val := int(math.Round(float64(totalValue) * mult))
	if val < 1 {
		val = 1
	}
	// Split into 3-5 bouncy coins for juicy pickup feel.
	count := 3
	if val >= 40 {
		count = 5
	}
	perCoin := val / count
	rem := val % count
	for i := 0; i < count; i++ {
		angle := float64(i) * (2.0 * math.Pi / float64(count))
		cVal := perCoin
		if i == 0 {
			cVal += rem
		}
		if cVal <= 0 {
			continue
		}
		state.Room.Coins = append(state.Room.Coins, model.CoinDrop{
			ID:    state.AllocID(),
			Pos:   pos,
			Vel:   model.Vec3{X: math.Cos(angle) * 2.4, Y: 4.8 + float64(i%2)*1.2, Z: math.Sin(angle) * 2.4},
			Value: cVal,
		})
	}
}

// lookupWeapon fetches a WeaponDef from ItemSystem3D with safe built-in defaults if items == nil or unknown.
func lookupWeapon(items model.ItemSystem3D, id model.WeaponID, fallbackCat model.WeaponCategory) model.WeaponDef {
	if items != nil {
		if def, ok := items.GetWeapon(id); ok {
			return def
		}
	}
	switch id {
	case model.WeaponGravityHammer:
		return model.WeaponDef{
			ID: model.WeaponGravityHammer, NameIT: "Martello Gravitazionale", Category: model.WeaponMelee,
			Damage: 74, FireRate: 0.95, Range: 3.6, Knockback: 23.0, Pellets: 1,
			Color: color.RGBA{R: 255, G: 165, B: 45, A: 255}, RecoilKick: model.Vec3{Y: -3.2, Z: 2.2},
		}
	case model.WeaponPulseGauntlets:
		return model.WeaponDef{
			ID: model.WeaponPulseGauntlets, NameIT: "Guanti ad Impulso", Category: model.WeaponMelee,
			Damage: 24, FireRate: 3.4, Range: 2.9, Knockback: 11.0, Pellets: 1,
			Color: color.RGBA{R: 75, G: 235, B: 255, A: 255}, RecoilKick: model.Vec3{Y: 1.2, Z: 2.0},
		}
	case model.WeaponScatterCannon:
		return model.WeaponDef{
			ID: model.WeaponScatterCannon, NameIT: "Cannone a Rosa", Category: model.WeaponRanged,
			Damage: 16, FireRate: 1.35, Range: 26.0, Knockback: 6.0, ProjSpeed: 48.0, Pellets: 6, SpreadRad: 0.12,
			Color: color.RGBA{R: 255, G: 120, B: 55, A: 255}, RecoilKick: model.Vec3{Y: 2.2, Z: -3.4},
		}
	case model.WeaponRailCarbine:
		return model.WeaponDef{
			ID: model.WeaponRailCarbine, NameIT: "Carabina a Rotaia", Category: model.WeaponRanged,
			Damage: 84, FireRate: 1.10, Range: 82.0, Knockback: 18.0, ProjSpeed: 88.0, Pellets: 1, SpreadRad: 0.0,
			Color: color.RGBA{R: 160, G: 120, B: 255, A: 255}, RecoilKick: model.Vec3{Y: 1.8, Z: -3.0},
		}
	case model.WeaponShardPistol:
		return model.WeaponDef{
			ID: model.WeaponShardPistol, NameIT: "Pistola a Schegge", Category: model.WeaponRanged,
			Damage: 24, FireRate: 4.0, Range: 56.0, Knockback: 8.5, ProjSpeed: 58.0, Pellets: 1, SpreadRad: 0.01,
			Color: color.RGBA{R: 80, G: 220, B: 255, A: 255}, RecoilKick: model.Vec3{Y: 1.1, Z: -1.8},
		}
	default:
		if fallbackCat == model.WeaponRanged {
			return model.WeaponDef{
				ID: model.WeaponShardPistol, NameIT: "Pistola a Schegge", Category: model.WeaponRanged,
				Damage: 24, FireRate: 4.0, Range: 56.0, Knockback: 8.5, ProjSpeed: 58.0, Pellets: 1, SpreadRad: 0.01,
				Color: color.RGBA{R: 80, G: 220, B: 255, A: 255}, RecoilKick: model.Vec3{Y: 1.1, Z: -1.8},
			}
		}
		return model.WeaponDef{
			ID: model.WeaponKineticBlade, NameIT: "Lama Cinetica", Category: model.WeaponMelee,
			Damage: 34, FireRate: 2.0, Range: 3.3, Knockback: 15.0, Pellets: 1,
			Color: color.RGBA{R: 110, G: 240, B: 255, A: 255}, RecoilKick: model.Vec3{X: -1.6, Y: -1.2, Z: 2.2},
		}
	}
}

// segmentSphereDistSq returns the squared minimum distance between line segment [a, b] and point c.
func segmentSphereDistSq(a, b, c model.Vec3) float64 {
	ab := b.Sub(a)
	lenSq := ab.LenSq()
	if lenSq < 1e-12 {
		return a.DistSq(c)
	}
	t := model.Clamp(c.Sub(a).Dot(ab)/lenSq, 0, 1)
	closest := a.Add(ab.Scale(t))
	return closest.DistSq(c)
}
