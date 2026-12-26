package enemies

import (
	"math"
	"strings"
	"testing"

	"the-babel-tower/internal/model"
)

func newTestState(floor int, playerPos model.Vec3) *model.GameState3D {
	room := &model.FloorRoom3D{
		Floor:     floor,
		Biome:     model.BiomeForFloor(floor),
		HalfWidth: model.RoomHalfWidth,
		Height:    model.RoomHeight,
		SpawnPos:  model.Vec3{X: 0, Y: 10, Z: 0},
		ExitPortal: model.ExitPortal3D{
			Pos:    model.Vec3{X: 0, Y: 98.5, Z: 0},
			Radius: 1.8,
			Locked: model.IsBossFloor(floor),
		},
		LavaY: model.BaseLavaStartY,
		Platforms: []model.Platform3D{
			{
				ID:     1,
				Bounds: model.AABB3{Min: model.Vec3{X: -8, Y: 9.4, Z: -8}, Max: model.Vec3{X: 8, Y: 10.0, Z: 8}},
				Type:   model.PlatformNormal,
			},
		},
	}
	return &model.GameState3D{
		Phase:       model.PhasePlaying,
		FloorNumber: floor,
		Room:        room,
		Player:      model.NewPlayer3D(0, playerPos),
		Camera:      model.DefaultCamera3D(),
	}
}

func stepEnemySys(sys *System, state *model.GameState3D, ticks int) {
	for i := 0; i < ticks; i++ {
		if state.Player.InvulnTimer > 0 {
			state.Player.InvulnTimer = math.Max(0, state.Player.InvulnTimer-model.FixedDT)
		}
		sys.Update(state, model.FixedDT)
	}
}

func stepBossAndEnemySys(bs *BossSystem, es *System, state *model.GameState3D, ticks int) {
	for i := 0; i < ticks; i++ {
		if state.Player.InvulnTimer > 0 {
			state.Player.InvulnTimer = math.Max(0, state.Player.InvulnTimer-model.FixedDT)
		}
		bs.Update(state, model.FixedDT)
		if es != nil {
			es.Update(state, model.FixedDT)
		}
	}
}

// ============================================================================
// Grounded Enemies Tests (Charger, Crusher, Bulwark)
// ============================================================================

func TestEnemyChargerTelegraphChargeAndKnockback(t *testing.T) {
	sys := NewSystem()
	state := newTestState(5, model.Vec3{X: 4.5, Y: 10.0, Z: 0})
	charger := NewEnemyForFloor(1, model.EnemyCharger, 5, model.Vec3{X: 0, Y: 10.0, Z: 0}, 1)
	state.Room.Enemies = []model.Enemy3D{charger}

	sawTelegraph := false
	sawAttack := false
	sawRecover := false
	initialHP := state.Player.HP

	for i := 0; i < 120; i++ {
		sys.Update(state, model.FixedDT)
		switch state.Room.Enemies[0].State {
		case model.EnemyTelegraph:
			sawTelegraph = true
		case model.EnemyAttack:
			sawAttack = true
		case model.EnemyRecover:
			sawRecover = true
		}
	}

	if !sawTelegraph || !sawAttack || !sawRecover {
		t.Fatalf("expected Charger FSM transitions telegraph=%v attack=%v recover=%v", sawTelegraph, sawAttack, sawRecover)
	}
	if state.Player.HP >= initialHP {
		t.Fatalf("expected Charger to damage player; HP=%v initial=%v", state.Player.HP, initialHP)
	}
	if state.Player.Vel.X <= 0 {
		t.Fatalf("expected horizontal outward knockback (+X), got vel=%+v", state.Player.Vel)
	}
	if state.Player.Vel.Y >= 0 {
		t.Fatalf("expected downward-biased knockback (-Y), got vel=%+v", state.Player.Vel)
	}
}

func TestEnemyCrusherShockwaveSlam(t *testing.T) {
	sys := NewSystem()
	state := newTestState(22, model.Vec3{X: 3.2, Y: 10.0, Z: 0})
	crusher := NewEnemyForFloor(2, model.EnemyCrusher, 22, model.Vec3{X: 0, Y: 10.0, Z: 0}, 1)
	state.Room.Enemies = []model.Enemy3D{crusher}

	sawTelegraph := false
	sawAttack := false
	sawRecover := false
	initialHP := state.Player.HP

	for i := 0; i < 160; i++ {
		sys.Update(state, model.FixedDT)
		e := state.Room.Enemies[0]
		switch e.State {
		case model.EnemyTelegraph:
			sawTelegraph = true
		case model.EnemyAttack:
			sawAttack = true
		case model.EnemyRecover:
			sawRecover = true
		}
	}

	if !sawTelegraph || !sawAttack || !sawRecover {
		t.Fatalf("Crusher missing FSM state: telegraph=%v attack=%v recover=%v", sawTelegraph, sawAttack, sawRecover)
	}
	if state.Player.HP >= initialHP {
		t.Fatalf("expected Crusher 3D shockwave slam to hit player; HP=%v", state.Player.HP)
	}
	if state.Player.Vel.Y >= 0 {
		t.Fatalf("expected Crusher shockwave to apply downward (-Y) knockback, got vel=%+v", state.Player.Vel)
	}
}

func TestEnemyBulwarkFrontalShieldFlankingBreakAndBash(t *testing.T) {
	sys := NewSystem()
	state := newTestState(35, model.Vec3{X: 0, Y: 10.0, Z: -3.5})
	bulwark := NewEnemyForFloor(3, model.EnemyBulwark, 35, model.Vec3{X: 0, Y: 10.0, Z: 0}, 1)
	bulwark.Yaw = 0 // faces -Z (toward player)
	state.Room.Enemies = []model.Enemy3D{bulwark}

	// 1. Frontal hit should be mitigated to 25%.
	if !IsFrontalShieldHit(&state.Room.Enemies[0], model.Vec3{X: 0, Y: 10.0, Z: -4.0}) {
		t.Fatal("expected hit from -Z to register as frontal shield hit when Yaw=0")
	}
	frontDmg := ApplyEnemyDamage(state, &state.Room.Enemies[0], 40.0, model.Vec3{Z: 5.0}, model.Vec3{X: 0, Y: 10.0, Z: -4.0}, false)
	if math.Abs(frontDmg-10.0) > 1e-6 {
		t.Fatalf("expected 25%% frontal damage (10), got %.2f", frontDmg)
	}

	// 2. Flanking hit from behind (+Z) should deal full 100% damage.
	if IsFrontalShieldHit(&state.Room.Enemies[0], model.Vec3{X: 0, Y: 10.0, Z: 4.0}) {
		t.Fatal("expected hit from behind (+Z) NOT to be blocked by frontal shield")
	}
	backDmg := ApplyEnemyDamage(state, &state.Room.Enemies[0], 40.0, model.Vec3{Z: -5.0}, model.Vec3{X: 0, Y: 10.0, Z: 4.0}, false)
	if math.Abs(backDmg-40.0) > 1e-6 {
		t.Fatalf("expected 100%% flank damage (40), got %.2f", backDmg)
	}

	// 3. Shield-bash attack should hit player and shove outward (-Z) + downward.
	initialHP := state.Player.HP
	stepEnemySys(sys, state, 120)
	if state.Player.HP >= initialHP {
		t.Fatalf("expected Bulwark shield bash to hit player; HP=%v", state.Player.HP)
	}
	if state.Player.Vel.Z >= 0 {
		t.Fatalf("expected Bulwark bash to push player toward -Z, got vel=%+v", state.Player.Vel)
	}

	// 4. Shield-breaker weapon (breaksShield=true) stuns Bulwark and deals full damage frontally.
	state.Room.Enemies[0].State = model.EnemyPatrol
	state.Room.Enemies[0].Yaw = 0
	breakDmg := ApplyEnemyDamage(state, &state.Room.Enemies[0], 50.0, model.Vec3{Z: 10.0}, model.Vec3{X: 0, Y: 10.0, Z: -4.0}, true)
	if math.Abs(breakDmg-50.0) > 1e-6 {
		t.Fatalf("expected shield-breaker to deal full 50 damage, got %.2f", breakDmg)
	}
	if state.Room.Enemies[0].State != model.EnemyStunned || state.Room.Enemies[0].StunTimer <= 0 {
		t.Fatalf("expected Bulwark to become stunned after shield break, state=%v timer=%v", state.Room.Enemies[0].State, state.Room.Enemies[0].StunTimer)
	}
}

// ============================================================================
// Flying Enemies Tests (WindImp, Drone, Wraith)
// ============================================================================

func TestEnemyWindImpGustAndParachuteDamping(t *testing.T) {
	sys := NewSystem()
	state := newTestState(15, model.Vec3{X: 0, Y: 10.0, Z: 0})
	imp := NewEnemyForFloor(4, model.EnemyWindImp, 15, model.Vec3{X: 4.0, Y: 12.2, Z: 0}, -1)
	state.Room.Enemies = []model.Enemy3D{imp}

	initialHP := state.Player.HP
	stepEnemySys(sys, state, 110)

	if !state.Room.Enemies[0].Flying {
		t.Fatal("expected WindImp.Flying == true")
	}
	if state.Player.HP >= initialHP {
		t.Fatalf("expected WindImp gust to damage player; HP=%v", state.Player.HP)
	}
	if state.Player.Vel.Y >= 0 {
		t.Fatalf("expected downward-angled wind gust (-Y), got vel=%+v", state.Player.Vel)
	}
	noChuteVelLen := state.Player.Vel.Len()

	// Now verify Parachute dampens WindImp knockback significantly.
	state2 := newTestState(15, model.Vec3{X: 0, Y: 10.0, Z: 0})
	state2.Player.ParachuteOpen = true
	imp2 := NewEnemyForFloor(4, model.EnemyWindImp, 15, model.Vec3{X: 4.0, Y: 12.2, Z: 0}, -1)
	state2.Room.Enemies = []model.Enemy3D{imp2}
	stepEnemySys(NewSystem(), state2, 110)
	if state2.Player.Vel.Len() >= noChuteVelLen*0.75 {
		t.Fatalf("expected ParachuteOpen to reduce WindImp knockback (chute=%.2f vs bare=%.2f)", state2.Player.Vel.Len(), noChuteVelLen)
	}
}

func TestEnemyDroneAimLockFiresProjectileAndHitsPlayer(t *testing.T) {
	sys := NewSystem()
	state := newTestState(30, model.Vec3{X: 0, Y: 10.0, Z: 0})
	drone := NewEnemyForFloor(5, model.EnemyDrone, 30, model.Vec3{X: 8.0, Y: 13.5, Z: 0}, -1)
	state.Room.Enemies = []model.Enemy3D{drone}

	// Preserve a dummy player projectile to make sure EnemySystem never deletes player shots.
	state.Room.Projectiles = append(state.Room.Projectiles, model.Projectile3D{
		ID:         999,
		Pos:        model.Vec3{X: -10, Y: 20, Z: 0},
		Vel:        model.Vec3{X: 1},
		Radius:     0.2,
		FromPlayer: true,
		Life:       2.0,
		Active:     true,
	})

	sawEnemyProj := false
	initialHP := state.Player.HP
	for i := 0; i < 150; i++ {
		sys.Update(state, model.FixedDT)
		for _, p := range state.Room.Projectiles {
			if !p.FromPlayer && p.Active {
				sawEnemyProj = true
			}
		}
	}

	if !sawEnemyProj {
		t.Fatal("expected EnemyDrone to fire a non-player Projectile3D")
	}
	if state.Player.HP >= initialHP {
		t.Fatalf("expected Drone plasma bolt to hit stationary player; HP=%v", state.Player.HP)
	}
	if state.Player.Vel.Y >= 0 {
		t.Fatalf("expected downward-biased Drone bolt knockback, got vel=%+v", state.Player.Vel)
	}

	// Verify player projectile remained untouched.
	foundPlayerProj := false
	for _, p := range state.Room.Projectiles {
		if p.ID == 999 && p.FromPlayer {
			foundPlayerProj = true
		}
	}
	if !foundPlayerProj {
		t.Fatal("expected FromPlayer projectile to remain untouched by EnemySystem")
	}
}

func TestEnemyWraithGravityVortexPullsDownward(t *testing.T) {
	sys := NewSystem()
	state := newTestState(55, model.Vec3{X: 0, Y: 14.0, Z: 0})
	wraith := NewEnemyForFloor(6, model.EnemyWraith, 55, model.Vec3{X: 2.5, Y: 15.0, Z: 0}, -1)
	state.Room.Enemies = []model.Enemy3D{wraith}

	sawAttack := false
	minPlayerVelY := 0.0
	for i := 0; i < 120; i++ {
		sys.Update(state, model.FixedDT)
		if state.Room.Enemies[0].State == model.EnemyAttack {
			sawAttack = true
		}
		if state.Player.Vel.Y < minPlayerVelY {
			minPlayerVelY = state.Player.Vel.Y
		}
	}

	if !sawAttack {
		t.Fatal("expected EnemyWraith to enter EnemyAttack gravity vortex")
	}
	if minPlayerVelY > -10.0 {
		t.Fatalf("expected strong downward gravity vortex pull (-Y), got minPlayerVelY=%.2f", minPlayerVelY)
	}
}

// ============================================================================
// Lava Ring-Out, Weapon Coin Drops, Aegis Counter, Knockback Resist & Jiggle
// ============================================================================

func TestGroundedEnemyLavaRingOutBonusCoinsAndNotification(t *testing.T) {
	sys := NewSystem()
	state := newTestState(10, model.Vec3{X: 0, Y: 10.0, Z: 0})
	state.Room.LavaY = 4.0
	startCoins := state.Player.Coins

	// Place enemy just beyond platform edge (X=10 > platform Max.X=8) with outward knockback so gravity drops it into lava.
	e := NewEnemyForFloor(10, model.EnemyCharger, 10, model.Vec3{X: 9.5, Y: 9.0, Z: 0}, -1)
	e.Vel = model.Vec3{X: 4.0, Y: -2.0, Z: 0}
	expectedBonus := int(math.Round(float64(e.CoinReward) * 1.5))
	state.Room.Enemies = []model.Enemy3D{e}

	stepEnemySys(sys, state, 90)

	if state.Room.Enemies[0].Alive {
		t.Fatalf("expected enemy to die in lava ring-out, pos=%+v lavaY=%.2f", state.Room.Enemies[0].Pos, state.Room.LavaY)
	}
	gained := state.Player.Coins - startCoins
	if gained != expectedBonus {
		t.Fatalf("expected +50%% lava ring-out bonus coins = %d, got %d", expectedBonus, gained)
	}
	if state.Stats.EnemiesKilled != 1 {
		t.Fatalf("expected EnemiesKilled=1, got %d", state.Stats.EnemiesKilled)
	}
	foundToast := false
	for _, n := range state.Notifications {
		if strings.Contains(strings.ToUpper(n.Title), "RING-OUT") {
			foundToast = true
			break
		}
	}
	if !foundToast {
		t.Fatalf("expected RING-OUT notification, got %+v", state.Notifications)
	}
}

func TestWeaponKillSpawnsCoinDrops(t *testing.T) {
	sys := NewSystem()
	state := newTestState(12, model.Vec3{X: 0, Y: 10.0, Z: 0})
	e := NewEnemyForFloor(11, model.EnemyCrusher, 12, model.Vec3{X: 2.0, Y: 10.0, Z: 0}, 1)
	wantReward := e.CoinReward
	e.HP = 0 // simulates player weapon kill from internal/physics
	state.Room.Enemies = []model.Enemy3D{e}

	sys.Update(state, model.FixedDT)

	if state.Room.Enemies[0].Alive {
		t.Fatal("expected enemy with HP <= 0 to become Alive=false")
	}
	if state.Stats.EnemiesKilled != 1 {
		t.Fatalf("expected EnemiesKilled=1, got %d", state.Stats.EnemiesKilled)
	}
	totalDropped := 0
	for _, c := range state.Room.Coins {
		totalDropped += c.Value
	}
	if totalDropped != wantReward {
		t.Fatalf("expected CoinDrops sum=%d, got %d (%d coins)", wantReward, totalDropped, len(state.Room.Coins))
	}
}

func TestAegisShieldSynAegisCounterAndKnockbackResist(t *testing.T) {
	sys := NewSystem()
	state := newTestState(20, model.Vec3{X: 0, Y: 10.0, Z: 0})
	state.Player.ShieldCharges = 1
	state.Player.Stats.SynAegisCounter = true
	nearby := NewEnemyForFloor(20, model.EnemyCharger, 20, model.Vec3{X: 3.0, Y: 10.0, Z: 0}, 1)
	state.Room.Enemies = []model.Enemy3D{nearby}

	// Fire a projectile straight at the player's torso.
	spawnEnemyProjectile(state, 99, model.Vec3{X: -0.6, Y: 10.8, Z: 0}, model.Vec3{X: 20.0}, 0.35, 25.0, 18.0, 6.0, 2.0, model.RarityCommon.Color())
	sys.Update(state, model.FixedDT)

	if state.Player.HP != model.BaseMaxHP {
		t.Fatalf("expected Aegis shield to block all damage, HP=%.1f", state.Player.HP)
	}
	if state.Player.ShieldCharges != 0 {
		t.Fatalf("expected ShieldCharges decremented to 0, got %d", state.Player.ShieldCharges)
	}
	if state.Room.Enemies[0].State != model.EnemyStunned || state.Room.Enemies[0].StunTimer <= 0 {
		t.Fatalf("expected SynAegisCounter to stun nearby enemy, state=%v timer=%.2f", state.Room.Enemies[0].State, state.Room.Enemies[0].StunTimer)
	}
	if state.Room.Enemies[0].Jiggle.Vel.Len() == 0 && state.Room.Enemies[0].Jiggle.Pos.Len() == 0 {
		t.Fatal("expected SynAegisCounter knockback to excite enemy Jiggle spring")
	}

	// Now test KnockbackResist and i-frames.
	state.Player.InvulnTimer = 0
	state.Player.Stats.KnockbackResist = 0.75
	spawnEnemyProjectile(state, 99, model.Vec3{X: -0.5, Y: 10.8, Z: 0}, model.Vec3{X: 20.0}, 0.35, 10.0, 20.0, 8.0, 2.0, model.RarityCommon.Color())
	sys.Update(state, model.FixedDT)
	// With 0.75 resist, 20 m/s horizontal -> 5 m/s, 8 m/s down -> -2 m/s.
	if math.Abs(state.Player.Vel.X-5.0) > 0.25 {
		t.Fatalf("expected resisted horizontal knockback ~5.0, got %.2f", state.Player.Vel.X)
	}
	if math.Abs(state.Player.Vel.Y-(-2.0)) > 0.25 {
		t.Fatalf("expected resisted downward knockback ~-2.0, got %.2f", state.Player.Vel.Y)
	}

	// Immediate second hit should be ignored by i-frames!
	hpAfterFirst := state.Player.HP
	spawnEnemyProjectile(state, 99, model.Vec3{X: -0.5, Y: 10.8, Z: 0}, model.Vec3{X: 20.0}, 0.35, 50.0, 20.0, 8.0, 2.0, model.RarityCommon.Color())
	sys.Update(state, model.FixedDT)
	if state.Player.HP != hpAfterFirst {
		t.Fatalf("expected i-frames to block immediate follow-up hit: HP %.1f != %.1f", state.Player.HP, hpAfterFirst)
	}
}

// ============================================================================
// 5 Scaling Tower Bosses Tests (Floors 20, 40, 60, 80, 100)
// ============================================================================

func TestSpawnBossForFloorScalingAndNonBossNil(t *testing.T) {
	bs := NewBossSystem()
	if b := bs.SpawnBossForFloor(1, 42); b != nil {
		t.Fatalf("expected nil boss on floor 1, got %+v", b)
	}
	if b := bs.SpawnBossForFloor(39, 42); b != nil {
		t.Fatalf("expected nil boss on floor 39, got %+v", b)
	}

	wantTypes := []model.BossType{
		model.BossStoneColossus,
		model.BossWindSeraph,
		model.BossClockworkForger,
		model.BossObsidianLeviathan,
		model.BossBabelArchitect,
	}

	prevHP := 0.0
	prevLevel := 0
	prevCoins := 0
	for i, floor := range model.BossFloors {
		b := bs.SpawnBossForFloor(floor, 12345)
		if b == nil {
			t.Fatalf("expected non-nil boss on floor %d", floor)
		}
		if b.BossType != wantTypes[i] {
			t.Fatalf("floor %d: BossType=%v, want %v", floor, b.BossType, wantTypes[i])
		}
		if !b.Active || b.Defeated {
			t.Fatalf("floor %d: boss should start active & undefeated", floor)
		}
		if b.Level != floor || b.Level <= prevLevel {
			t.Fatalf("floor %d: expected strictly scaling Level, got %d (prev %d)", floor, b.Level, prevLevel)
		}
		if b.MaxHP <= prevHP || b.HP != b.MaxHP {
			t.Fatalf("floor %d: expected strictly scaling HP, got %.0f (prev %.0f)", floor, b.MaxHP, prevHP)
		}
		if b.CoinReward <= prevCoins {
			t.Fatalf("floor %d: expected strictly scaling CoinReward, got %d (prev %d)", floor, b.CoinReward, prevCoins)
		}
		if b.Name == "" || b.Title == "" {
			t.Fatalf("floor %d: boss missing Italian Name/Title", floor)
		}
		prevHP = b.MaxHP
		prevLevel = b.Level
		prevCoins = b.CoinReward
	}
}

func TestBossStoneColossusMovesetAndPillarStun(t *testing.T) {
	bs := NewBossSystem()
	es := NewSystem()
	state := newTestState(20, model.Vec3{X: 6.0, Y: 18.0, Z: 0})
	state.Room.Platforms = []model.Platform3D{
		{
			ID:     1,
			Bounds: model.AABB3{Min: model.Vec3{X: -14, Y: 17.4, Z: -14}, Max: model.Vec3{X: 14, Y: 18.0, Z: 14}},
			Type:   model.PlatformNormal,
		},
		// Solid pillar placed along the boss's charge path toward player.
		{
			ID:     2,
			Bounds: model.AABB3{Min: model.Vec3{X: 4.0, Y: 18.0, Z: -1.2}, Max: model.Vec3{X: 6.0, Y: 25.0, Z: 1.2}},
			Type:   model.PlatformSolid,
		},
	}
	boss := bs.SpawnBossForFloor(20, 7)
	boss.Pos = model.Vec3{X: -2.0, Y: 18.0, Z: 0}
	boss.HomePos = boss.Pos
	boss.AttackCooldown = 0.05
	state.Room.Boss = boss

	sawShockwave := false
	sawChargeStun := false
	sawBoulder := false

	for i := 0; i < 650; i++ {
		if state.Player.InvulnTimer > 0 {
			state.Player.InvulnTimer = math.Max(0, state.Player.InvulnTimer-model.FixedDT)
		}
		state.Player.HP = model.BaseMaxHP // keep player alive while cycling boss moves
		// Keep player far enough for boulder toss after stun.
		if sawChargeStun {
			state.Player.Pos = model.Vec3{X: 10.0, Y: 18.0, Z: 8.0}
		}
		bs.Update(state, model.FixedDT)
		if boss.State == model.EnemyAttack && boss.AttackKind == colossusAtkShockwave {
			sawShockwave = true
		}
		if boss.State == model.EnemyStunned {
			sawChargeStun = true
		}
		for _, p := range state.Room.Projectiles {
			if !p.FromPlayer && p.Active {
				sawBoulder = true
			}
		}
		es.Update(state, model.FixedDT)
	}

	if !sawShockwave {
		t.Fatal("expected BossStoneColossus to perform radial ground shockwave")
	}
	if !sawChargeStun {
		t.Fatal("expected BossStoneColossus bull charge to stun on slamming into a pillar")
	}
	if !sawBoulder {
		t.Fatal("expected BossStoneColossus to toss stone boulder projectiles")
	}
}

func TestBossWindSeraphAerialMoveset(t *testing.T) {
	bs := NewBossSystem()
	es := NewSystem()
	state := newTestState(40, model.Vec3{X: 0, Y: 28.0, Z: 0})
	boss := bs.SpawnBossForFloor(40, 11)
	boss.AttackCooldown = 0.05
	state.Room.Boss = boss

	sawGale := false
	sawBlades := false
	sawSwoop := false
	maxProjCount := 0

	for i := 0; i < 550; i++ {
		state.Player.HP = model.BaseMaxHP
		state.Player.InvulnTimer = 0
		bs.Update(state, model.FixedDT)
		if boss.State == model.EnemyAttack {
			switch boss.AttackKind {
			case seraphAtkGale:
				sawGale = true
			case seraphAtkBlades:
				sawBlades = true
			case seraphAtkSwoop:
				sawSwoop = true
			}
		}
		enemyProjs := 0
		for _, p := range state.Room.Projectiles {
			if !p.FromPlayer && p.Active {
				enemyProjs++
			}
		}
		if enemyProjs > maxProjCount {
			maxProjCount = enemyProjs
		}
		es.Update(state, model.FixedDT)
	}

	if !sawGale || !sawBlades || !sawSwoop {
		t.Fatalf("expected WindSeraph to execute all 3 moves: gale=%v blades=%v swoop=%v", sawGale, sawBlades, sawSwoop)
	}
	if maxProjCount < 3 {
		t.Fatalf("expected WindSeraph triple wind-blade volley (>=3 projectiles), got max %d", maxProjCount)
	}
}

func TestBossClockworkForgerShieldBarrageAndDroneSummon(t *testing.T) {
	bs := NewBossSystem()
	es := NewSystem()
	state := newTestState(60, model.Vec3{X: 6.0, Y: 28.0, Z: 0})
	boss := bs.SpawnBossForFloor(60, 19)
	boss.AttackCooldown = 0.05
	state.Room.Boss = boss

	sawBarrageProj := false
	sawAnvil := false
	sawShield := false
	summonedDrones := 0

	// Drop HP below 60% partway through to trigger Shield Phase 2 as well.
	for i := 0; i < 520; i++ {
		state.Player.HP = model.BaseMaxHP
		state.Player.InvulnTimer = 0
		if i == 120 {
			ApplyBossDamage(state, boss, boss.MaxHP*0.45, model.Vec3{X: -1})
		}
		bs.Update(state, model.FixedDT)
		if boss.ShieldActive {
			sawShield = true
		}
		if boss.State == model.EnemyAttack && boss.AttackKind == forgerAtkAnvil {
			sawAnvil = true
		}
		for _, p := range state.Room.Projectiles {
			if !p.FromPlayer && p.Active {
				sawBarrageProj = true
			}
		}
		drones := 0
		for _, e := range state.Room.Enemies {
			if e.Type == model.EnemyDrone && e.Alive {
				drones++
			}
		}
		if drones > summonedDrones {
			summonedDrones = drones
		}
		es.Update(state, model.FixedDT)
	}

	if !sawBarrageProj {
		t.Fatal("expected BossClockworkForger rotating twin bolt barrage projectiles")
	}
	if !sawAnvil {
		t.Fatal("expected BossClockworkForger heated anvil shockwave")
	}
	if !sawShield {
		t.Fatal("expected BossClockworkForger to activate temporary ShieldActive phase at <= 60% HP")
	}
	if summonedDrones < 2 {
		t.Fatalf("expected BossClockworkForger to summon >=2 EnemyDrone helpers, got %d", summonedDrones)
	}
}

func TestBossObsidianLeviathanLavaPulseLeapAndMeteors(t *testing.T) {
	bs := NewBossSystem()
	es := NewSystem()
	state := newTestState(80, model.Vec3{X: 7.0, Y: 36.0, Z: 0})
	state.Room.LavaY = 6.0
	state.Room.Platforms = []model.Platform3D{
		{
			ID:     1,
			Bounds: model.AABB3{Min: model.Vec3{X: -6, Y: 33.4, Z: -6}, Max: model.Vec3{X: 6, Y: 34.0, Z: 6}},
			Type:   model.PlatformNormal,
		},
		{
			ID:     2,
			Bounds: model.AABB3{Min: model.Vec3{X: 4, Y: 35.4, Z: -4}, Max: model.Vec3{X: 11, Y: 36.0, Z: 4}},
			Type:   model.PlatformNormal,
		},
	}
	boss := bs.SpawnBossForFloor(80, 29)
	boss.Pos = model.Vec3{X: 0, Y: 34.0, Z: 0}
	boss.AttackCooldown = 0.05
	state.Room.Boss = boss

	maxLavaPulse := 0.0
	sawLeap := false
	sawMeteors := false

	for i := 0; i < 600; i++ {
		state.Player.HP = model.BaseMaxHP
		state.Player.InvulnTimer = 0
		bs.Update(state, model.FixedDT)
		if boss.LavaPulseOffset > maxLavaPulse {
			maxLavaPulse = boss.LavaPulseOffset
		}
		if boss.State == model.EnemyAttack && boss.AttackKind == leviathanAtkLeap {
			sawLeap = true
		}
		if boss.State == model.EnemyAttack && boss.AttackKind == leviathanAtkMeteors {
			for _, p := range state.Room.Projectiles {
				if !p.FromPlayer && p.Active {
					sawMeteors = true
				}
			}
		}
		es.Update(state, model.FixedDT)
	}

	if maxLavaPulse < 10.0 {
		t.Fatalf("expected ObsidianLeviathan to pulse LavaPulseOffset >= 10m, got %.2f", maxLavaPulse)
	}
	if !sawLeap {
		t.Fatal("expected ObsidianLeviathan to perform arena leap")
	}
	if !sawMeteors {
		t.Fatal("expected ObsidianLeviathan to fire meteor volleys")
	}
}

func TestBossBabelArchitectThreePhasesAndEnragedFinale(t *testing.T) {
	bs := NewBossSystem()
	es := NewSystem()
	state := newTestState(100, model.Vec3{X: 0, Y: 40.0, Z: 0})
	boss := bs.SpawnBossForFloor(100, 100)
	boss.AttackCooldown = 0.05
	state.Room.Boss = boss

	initialPos := boss.Pos
	sawTeleport := false
	sawSpiral := false
	sawGravity := false
	sawDrones := false
	maxPhase3LavaPulse := 0.0

	// Phase 1: Teleport + Spiral.
	for i := 0; i < 240; i++ {
		state.Player.HP = model.BaseMaxHP
		bs.Update(state, model.FixedDT)
		if boss.Pos.Dist(initialPos) > 5.0 {
			sawTeleport = true
		}
		if boss.State == model.EnemyAttack && boss.AttackKind == architectAtkSpiral {
			sawSpiral = true
		}
		es.Update(state, model.FixedDT)
	}

	// Transition to Phase 2 (50% HP): Gravity wave + Drone summons.
	boss.HP = boss.MaxHP * 0.50
	for i := 0; i < 360; i++ {
		state.Player.HP = model.BaseMaxHP
		bs.Update(state, model.FixedDT)
		if boss.State == model.EnemyAttack && boss.AttackKind == architectAtkGravity {
			sawGravity = true
		}
		for _, e := range state.Room.Enemies {
			if e.Type == model.EnemyDrone {
				sawDrones = true
			}
		}
		es.Update(state, model.FixedDT)
	}
	if boss.Phase != 2 {
		t.Fatalf("expected Architect Phase 2 at 50%% HP, got %d", boss.Phase)
	}

	// Transition to Phase 3 (20% HP): Enraged lava-pressure finale.
	boss.HP = boss.MaxHP * 0.20
	for i := 0; i < 180; i++ {
		state.Player.HP = model.BaseMaxHP
		bs.Update(state, model.FixedDT)
		if boss.LavaPulseOffset > maxPhase3LavaPulse {
			maxPhase3LavaPulse = boss.LavaPulseOffset
		}
		es.Update(state, model.FixedDT)
	}
	if boss.Phase != 3 {
		t.Fatalf("expected Architect Phase 3 at 20%% HP, got %d", boss.Phase)
	}
	if !sawTeleport || !sawSpiral || !sawGravity || !sawDrones {
		t.Fatalf("Architect missing moves: teleport=%v spiral=%v gravity=%v drones=%v", sawTeleport, sawSpiral, sawGravity, sawDrones)
	}
	if maxPhase3LavaPulse < 7.5 {
		t.Fatalf("expected Architect Phase 3 enraged LavaPulseOffset >= 7.5m, got %.2f", maxPhase3LavaPulse)
	}
}

func TestBossDefeatUnlocksPortalSpawnsCoinsChestAndToast(t *testing.T) {
	bs := NewBossSystem()
	for _, floor := range model.BossFloors {
		state := newTestState(floor, model.Vec3{X: 0, Y: 20.0, Z: 0})
		state.Room.ExitPortal.Locked = true
		boss := bs.SpawnBossForFloor(floor, 77)
		state.Room.Boss = boss

		// Deal lethal damage to trigger Boss Defeat on next Update.
		ApplyBossDamage(state, boss, boss.MaxHP+500, model.Vec3{Z: -1})
		bs.Update(state, model.FixedDT)

		if boss.Active || !boss.Defeated {
			t.Fatalf("floor %d: expected boss Active=false Defeated=true", floor)
		}
		if state.Room.ExitPortal.Locked {
			t.Fatalf("floor %d: expected ExitPortal.Locked=false after boss defeat", floor)
		}
		if state.Stats.BossesDefeated != 1 {
			t.Fatalf("floor %d: expected BossesDefeated=1, got %d", floor, state.Stats.BossesDefeated)
		}

		coinSum := 0
		for _, c := range state.Room.Coins {
			coinSum += c.Value
		}
		if coinSum != boss.CoinReward || len(state.Room.Coins) < 10 {
			t.Fatalf("floor %d: expected coin shower sum=%d (>=10 coins), got sum=%d (%d coins)", floor, boss.CoinReward, coinSum, len(state.Room.Coins))
		}

		if len(state.Room.Chests) != 1 {
			t.Fatalf("floor %d: expected 1 guaranteed boss LootChest, got %d", floor, len(state.Room.Chests))
		}
		chest := state.Room.Chests[0]
		wantMinRarity := model.RaritySuperRare
		if floor >= 60 {
			wantMinRarity = model.RarityUltraRare
		}
		if chest.GuaranteedMinRarity < wantMinRarity {
			t.Fatalf("floor %d: expected chest min rarity >= %v, got %v", floor, wantMinRarity, chest.GuaranteedMinRarity)
		}

		foundDefeatSFX := false
		for _, sfx := range state.SoundQueue {
			if sfx.Type == model.SoundBossDefeat {
				foundDefeatSFX = true
			}
		}
		if !foundDefeatSFX {
			t.Fatalf("floor %d: expected SoundBossDefeat queued", floor)
		}
		if len(state.Notifications) == 0 {
			t.Fatalf("floor %d: expected Italian victory toast notification", floor)
		}
	}
}

func TestProjectilePlatformCollisionTimeDilatorAndSafety(t *testing.T) {
	es := NewSystem()
	bs := NewBossSystem()

	// Nil and non-positive dt safety.
	es.Update(nil, model.FixedDT)
	bs.Update(nil, model.FixedDT)
	state := newTestState(10, model.Vec3{X: 0, Y: 10.0, Z: 0})
	es.Update(state, 0)
	es.Update(state, -0.1)
	bs.Update(state, 0)

	// Enemy projectile colliding with a solid pillar should deactivate cleanly.
	state.Room.Platforms = append(state.Room.Platforms, model.Platform3D{
		ID:     2,
		Bounds: model.AABB3{Min: model.Vec3{X: 3.0, Y: 10.0, Z: -1.5}, Max: model.Vec3{X: 4.5, Y: 15.0, Z: 1.5}},
		Type:   model.PlatformSolid,
	})
	spawnEnemyProjectile(state, 50, model.Vec3{X: 2.0, Y: 12.0, Z: 0}, model.Vec3{X: 20.0}, 0.3, 15.0, 10.0, 4.0, 2.0, model.RarityCommon.Color())
	stepEnemySys(es, state, 15)
	for _, p := range state.Room.Projectiles {
		if !p.FromPlayer && p.Active {
			t.Fatalf("expected projectile to collide with solid pillar and deactivate, pos=%+v", p.Pos)
		}
	}

	// Time Dilator slows enemy timers.
	sNormal := newTestState(5, model.Vec3{X: 4.0, Y: 10.0, Z: 0})
	sNormal.Room.Enemies = []model.Enemy3D{NewEnemyForFloor(1, model.EnemyCharger, 5, model.Vec3{X: 0, Y: 10.0, Z: 0}, 1)}
	sSlow := newTestState(5, model.Vec3{X: 4.0, Y: 10.0, Z: 0})
	sSlow.Player.Inventory[model.ItemTimeDilator] = 2 // 36% slow -> 0.64x speed
	sSlow.Room.Enemies = []model.Enemy3D{NewEnemyForFloor(1, model.EnemyCharger, 5, model.Vec3{X: 0, Y: 10.0, Z: 0}, 1)}

	esNormal := NewSystem()
	esSlow := NewSystem()
	stepEnemySys(esNormal, sNormal, 20)
	stepEnemySys(esSlow, sSlow, 20)
	if sSlow.Room.Enemies[0].StateTimer <= sNormal.Room.Enemies[0].StateTimer {
		t.Fatalf("expected TimeDilator to slow enemy telegraph timer (slow=%.3f vs normal=%.3f)",
			sSlow.Room.Enemies[0].StateTimer, sNormal.Room.Enemies[0].StateTimer)
	}

	// External boss defeat (e.g. from physics.damageBoss) must clean up BossSystem.runtime.
	bossState := newTestState(20, model.Vec3{X: 0, Y: 18.0, Z: 0})
	boss := bs.SpawnBossForFloor(20, 9)
	bossState.Room.Boss = boss
	bs.Update(bossState, model.FixedDT)
	if len(bs.runtime) != 1 {
		t.Fatalf("expected 1 active boss runtime entry, got %d", len(bs.runtime))
	}
	boss.Active = false
	boss.Defeated = true
	bs.Update(bossState, model.FixedDT)
	if len(bs.runtime) != 0 {
		t.Fatalf("expected BossSystem.runtime cleaned up after external defeat, got %d entries", len(bs.runtime))
	}
}

func TestV2ProgressivePacingTelegraphsProjectileSpeedAndKnockback(t *testing.T) {
	// 1. Verify telegraph durations sit in [0.80s, 1.15s] on Floor 1 and tighten to [0.50s, 0.70s] on Floor 100.
	type telegraphCase struct {
		name      string
		et        model.EnemyType
		playerPos model.Vec3
		enemyPos  model.Vec3
		platID    int
	}
	cases := []telegraphCase{
		{"Charger", model.EnemyCharger, model.Vec3{X: 4.0, Y: 10.0, Z: 0}, model.Vec3{X: 0, Y: 10.0, Z: 0}, 1},
		{"Crusher", model.EnemyCrusher, model.Vec3{X: 3.5, Y: 10.0, Z: 0}, model.Vec3{X: 0, Y: 10.0, Z: 0}, 1},
		{"Bulwark", model.EnemyBulwark, model.Vec3{X: 0, Y: 10.0, Z: -3.5}, model.Vec3{X: 0, Y: 10.0, Z: 0}, 1},
		{"WindImp", model.EnemyWindImp, model.Vec3{X: 0, Y: 10.0, Z: 0}, model.Vec3{X: 4.0, Y: 12.2, Z: 0}, -1},
		{"Drone", model.EnemyDrone, model.Vec3{X: 0, Y: 10.0, Z: 0}, model.Vec3{X: 8.0, Y: 13.5, Z: 0}, -1},
		{"Wraith", model.EnemyWraith, model.Vec3{X: 0, Y: 14.0, Z: 0}, model.Vec3{X: 3.0, Y: 15.0, Z: 0}, -1},
	}

	measureTelegraph := func(tc telegraphCase, floor int) float64 {
		sys := NewSystem()
		state := newTestState(floor, tc.playerPos)
		e := NewEnemyForFloor(1, tc.et, floor, tc.enemyPos, tc.platID)
		state.Room.Enemies = []model.Enemy3D{e}
		for i := 0; i < 60; i++ {
			sys.Update(state, model.FixedDT)
			if state.Room.Enemies[0].State == model.EnemyTelegraph {
				return state.Room.Enemies[0].TelegraphTime
			}
		}
		t.Fatalf("%s on floor %d never entered EnemyTelegraph", tc.name, floor)
		return 0
	}

	for _, tc := range cases {
		t1 := measureTelegraph(tc, 1)
		t50 := measureTelegraph(tc, 50)
		t100 := measureTelegraph(tc, 100)
		if t1 < 0.80 || t1 > 1.15 {
			t.Fatalf("%s Floor 1 telegraph=%.2fs outside readable early band [0.80, 1.15]", tc.name, t1)
		}
		if t100 < 0.50 || t100 > 0.70 {
			t.Fatalf("%s Floor 100 telegraph=%.2fs outside late band [0.50, 0.70]", tc.name, t100)
		}
		if !(t1 > t50 && t50 > t100) {
			t.Fatalf("%s telegraph should tighten smoothly with floor: F1=%.2f F50=%.2f F100=%.2f", tc.name, t1, t50, t100)
		}
	}

	// 2. Verify Drone projectile speeds scale calmly from [12, 16] m/s on Floor 1 to [20, 24] m/s on Floor 100.
	measureDroneProjSpeed := func(floor int) float64 {
		sys := NewSystem()
		state := newTestState(floor, model.Vec3{X: 0, Y: 10.0, Z: 0})
		drone := NewEnemyForFloor(5, model.EnemyDrone, floor, model.Vec3{X: 10.0, Y: 13.5, Z: 0}, -1)
		state.Room.Enemies = []model.Enemy3D{drone}
		for i := 0; i < 140; i++ {
			sys.Update(state, model.FixedDT)
			for _, p := range state.Room.Projectiles {
				if !p.FromPlayer && p.Active {
					return p.Vel.Len()
				}
			}
		}
		t.Fatalf("Drone on floor %d never fired a projectile", floor)
		return 0
	}

	spd1 := measureDroneProjSpeed(1)
	spd50 := measureDroneProjSpeed(50)
	spd100 := measureDroneProjSpeed(100)
	if spd1 < 12.0 || spd1 > 16.0 {
		t.Fatalf("Floor 1 Drone projectile speed=%.2f m/s outside calm early range [12, 16]", spd1)
	}
	if spd100 < 20.0 || spd100 > 24.0 {
		t.Fatalf("Floor 100 Drone projectile speed=%.2f m/s outside late range [20, 24]", spd100)
	}
	if !(spd1 < spd50 && spd50 < spd100) {
		t.Fatalf("Drone projectile speed should scale smoothly: F1=%.2f F50=%.2f F100=%.2f", spd1, spd50, spd100)
	}

	// 3. Verify knockback impulse scales gently on Floor 1 up to strong lava-shove threat on Floor 100.
	allTypes := []model.EnemyType{
		model.EnemyCharger, model.EnemyCrusher, model.EnemyBulwark,
		model.EnemyWindImp, model.EnemyDrone, model.EnemyWraith,
	}
	for _, et := range allTypes {
		e1 := NewEnemyForFloor(1, et, 1, model.Vec3{}, 1)
		e50 := NewEnemyForFloor(2, et, 50, model.Vec3{}, 1)
		e100 := NewEnemyForFloor(3, et, 100, model.Vec3{}, 1)
		if !(e1.KnockbackPow < e50.KnockbackPow && e50.KnockbackPow < e100.KnockbackPow) {
			t.Fatalf("%v KnockbackPow should scale with floor: F1=%.1f F50=%.1f F100=%.1f",
				et, e1.KnockbackPow, e50.KnockbackPow, e100.KnockbackPow)
		}
	}
}

func TestV2FortyEightMeterShaftBoundsClamping(t *testing.T) {
	if model.RoomHalfWidth != 24.0 {
		t.Fatalf("expected v2 model.RoomHalfWidth=24.0, got %.1f", model.RoomHalfWidth)
	}

	sys := NewSystem()
	state := newTestState(10, model.Vec3{X: 0, Y: 10.0, Z: 0})
	state.Room.HalfWidth = 0 // Verify fallback to model.RoomHalfWidth (24.0m)
	state.Room.Platforms = []model.Platform3D{
		{
			ID:     1,
			Bounds: model.AABB3{Min: model.Vec3{X: -24, Y: 9.4, Z: -24}, Max: model.Vec3{X: 24, Y: 10.0, Z: 24}},
			Type:   model.PlatformNormal,
		},
	}

	// Place grounded enemy at X=20 (valid in 48m shaft) and flying enemy past X=30 (must clamp at 24 - radius).
	grounded := NewEnemyForFloor(1, model.EnemyCharger, 10, model.Vec3{X: 20.0, Y: 10.0, Z: 0}, 1)
	flying := NewEnemyForFloor(2, model.EnemyDrone, 10, model.Vec3{X: 30.0, Y: 18.0, Z: -30.0}, -1)
	state.Room.Enemies = []model.Enemy3D{grounded, flying}

	// Spawn a projectile at X=21 moving slowly so it remains valid inside 48m shaft (not killed at old 16m bound).
	spawnEnemyProjectile(state, 2, model.Vec3{X: 21.0, Y: 18.0, Z: 0}, model.Vec3{X: 1.0}, 0.3, 10, 8, 2, 2.0, model.RarityCommon.Color())

	sys.Update(state, model.FixedDT)

	if state.Room.Enemies[0].Pos.X < 19.5 || state.Room.Enemies[0].Pos.X > 20.5 {
		t.Fatalf("expected grounded enemy at X=20 to remain freely inside 48m shaft, got X=%.2f", state.Room.Enemies[0].Pos.X)
	}
	wantFlyLimit := model.RoomHalfWidth - state.Room.Enemies[1].Radius
	if math.Abs(state.Room.Enemies[1].Pos.X-wantFlyLimit) > 1e-4 || math.Abs(state.Room.Enemies[1].Pos.Z-(-wantFlyLimit)) > 1e-4 {
		t.Fatalf("expected flying enemy clamped to ±%.2f, got pos=%+v", wantFlyLimit, state.Room.Enemies[1].Pos)
	}
	if len(state.Room.Projectiles) != 1 || !state.Room.Projectiles[0].Active {
		t.Fatalf("expected enemy projectile at X=21 to remain active inside 48m shaft, got %+v", state.Room.Projectiles)
	}

	// Verify Boss aerial physics & Babel Architect teleport stay inside 48m shaft and utilize wider arena.
	bs := NewBossSystem()
	bossState := newTestState(100, model.Vec3{X: 0, Y: 40.0, Z: 0})
	boss := bs.SpawnBossForFloor(100, 42)
	boss.Pos = model.Vec3{X: 30.0, Y: 42.0, Z: 0}
	bossState.Room.Boss = boss
	bs.Update(bossState, model.FixedDT)
	wantBossLimit := model.RoomHalfWidth - boss.Radius
	if boss.Pos.X > wantBossLimit+1e-4 {
		t.Fatalf("expected boss clamped within 48m shaft (<=%.2f), got X=%.2f", wantBossLimit, boss.Pos.X)
	}
}


