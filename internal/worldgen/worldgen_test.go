package worldgen

import (
	"math"
	"math/rand"
	"reflect"
	"testing"

	"the-babel-tower/internal/model"
)

// stubRoller is a deterministic ItemRoller3D test double respecting minRarity.
type stubRoller struct{}

func (stubRoller) RollDrop(floor int, luck float64, minRarity model.Rarity, rng *rand.Rand) (model.ItemID, model.Rarity) {
	r := minRarity
	if rng != nil && rng.Float64() < 0.25 && r < model.RarityUltraRare {
		r++
	}
	switch r {
	case model.RarityCommon:
		return model.ItemFeatherDust, r
	case model.RarityUncommon:
		return model.ItemWallClaws, r
	case model.RarityRare:
		return model.ItemDoubleJump, r
	case model.RaritySuperRare:
		return model.ItemAegisShield, r
	default:
		return model.ItemGrapplingHook, model.RarityUltraRare
	}
}

func platformByID(room *model.FloorRoom3D, id int) (model.Platform3D, bool) {
	for _, p := range room.Platforms {
		if p.ID == id {
			return p, true
		}
	}
	return model.Platform3D{}, false
}

func findSupportingPlatform(room *model.FloorRoom3D, pos model.Vec3) (model.Platform3D, bool) {
	for _, p := range room.Platforms {
		if PointToAABBEdgeGapXZ(pos, p.Bounds) <= 0.15 && math.Abs(pos.Y-p.Bounds.Max.Y) <= 0.15 {
			return p, true
		}
	}
	return model.Platform3D{}, false
}

func TestAll100FloorsReachableMultipleSeeds(t *testing.T) {
	gen := NewGenerator()
	roller := stubRoller{}
	seeds := []int64{42, 1337, 20260401, -999999, 7777777}

	for _, seed := range seeds {
		for floor := 1; floor <= model.TotalFloors; floor++ {
			room := gen.GenerateFloor(floor, seed, roller)
			if room == nil {
				t.Fatalf("seed=%d floor=%d: returned nil room", seed, floor)
			}
			if room.Floor != floor {
				t.Fatalf("seed=%d floor=%d: room.Floor=%d", seed, floor, room.Floor)
			}
			if room.Biome != model.BiomeForFloor(floor) {
				t.Fatalf("seed=%d floor=%d: wrong biome %v", seed, floor, room.Biome)
			}
			if room.HalfWidth != model.RoomHalfWidth || room.Height != model.RoomHeight {
				t.Fatalf("seed=%d floor=%d: unexpected dimensions halfW=%v height=%v", seed, floor, room.HalfWidth, room.Height)
			}

			// Verify Start Platform exists at Y=0 and supports SpawnPos.
			startPlat, ok := platformByID(room, 1)
			if !ok {
				t.Fatalf("seed=%d floor=%d: missing start platform (ID=1)", seed, floor)
			}
			if math.Abs(startPlat.Bounds.Max.Y) > 1e-6 {
				t.Fatalf("seed=%d floor=%d: start platform top=%v want 0", seed, floor, startPlat.Bounds.Max.Y)
			}
			if PointToAABBEdgeGapXZ(room.SpawnPos, startPlat.Bounds) > 0.01 || math.Abs(room.SpawnPos.Y) > 1e-6 {
				t.Fatalf("seed=%d floor=%d: SpawnPos %+v not resting on start platform %+v", seed, floor, room.SpawnPos, startPlat.Bounds)
			}

			// Verify Exit Portal altitude is near top (96..100m).
			if room.ExitPortal.Pos.Y < 96.0 || room.ExitPortal.Pos.Y > 100.5 {
				t.Fatalf("seed=%d floor=%d: ExitPortal.Pos.Y=%v out of [96, 100.5]", seed, floor, room.ExitPortal.Pos.Y)
			}
			if math.Abs(room.ExitPortal.Pos.X) > room.HalfWidth || math.Abs(room.ExitPortal.Pos.Z) > room.HalfWidth {
				t.Fatalf("seed=%d floor=%d: ExitPortal XZ out of shaft bounds: %+v", seed, floor, room.ExitPortal.Pos)
			}

			// Verify 3D BFS reachability validator passes!
			if !ValidateReachability(room) {
				t.Fatalf("seed=%d floor=%d: FAILED 3D BFS reachability validation", seed, floor)
			}

			// Verify all platform bounds (including full sweep of moving platforms) remain inside the 30m × 30m shaft.
			for _, p := range room.Platforms {
				if p.Bounds.Min.X < -room.HalfWidth-1e-6 || p.Bounds.Max.X > room.HalfWidth+1e-6 ||
					p.Bounds.Min.Z < -room.HalfWidth-1e-6 || p.Bounds.Max.Z > room.HalfWidth+1e-6 {
					t.Fatalf("seed=%d floor=%d platID=%d: XZ bounds %+v exceed shaft halfWidth=%v",
						seed, floor, p.ID, p.Bounds, room.HalfWidth)
				}
				if p.Bounds.Max.Y > room.Height+1e-6 {
					t.Fatalf("seed=%d floor=%d platID=%d: Max.Y=%v exceeds RoomHeight=%v",
						seed, floor, p.ID, p.Bounds.Max.Y, room.Height)
				}
				if p.Type == model.PlatformMoving {
					half := p.Bounds.HalfSize()
					extPos := p.OriginCenter.Add(p.MoveAxis.Scale(p.MoveAmp))
					extNeg := p.OriginCenter.Sub(p.MoveAxis.Scale(p.MoveAmp))
					for _, c := range []model.Vec3{extPos, extNeg} {
						if c.X-half.X < -room.HalfWidth-1e-4 || c.X+half.X > room.HalfWidth+1e-4 ||
							c.Z-half.Z < -room.HalfWidth-1e-4 || c.Z+half.Z > room.HalfWidth+1e-4 {
							t.Fatalf("seed=%d floor=%d platID=%d: moving platform sweep clips shaft walls", seed, floor, p.ID)
						}
					}
				}
			}
		}
	}
}

func TestDeterminismAndVariation(t *testing.T) {
	gen := NewGenerator()
	roller := stubRoller{}

	for _, floor := range []int{1, 15, 20, 47, 60, 88, 100} {
		a := gen.GenerateFloor(floor, 987654, roller)
		b := gen.GenerateFloor(floor, 987654, roller)
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("floor=%d: same seed produced non-identical FloorRoom3D", floor)
		}

		c := gen.GenerateFloor(floor, 111222, roller)
		if reflect.DeepEqual(a.Platforms, c.Platforms) {
			t.Fatalf("floor=%d: different seeds produced identical platform layouts", floor)
		}
	}
}

func TestBossFloorsSpawnCorrectBossAndLockedPortal(t *testing.T) {
	gen := NewGenerator()
	roller := stubRoller{}
	expectedBosses := map[int]model.BossType{
		20:  model.BossStoneColossus,
		40:  model.BossWindSeraph,
		60:  model.BossClockworkForger,
		80:  model.BossObsidianLeviathan,
		100: model.BossBabelArchitect,
	}

	var prevHP float64
	var prevCoins int
	for _, floor := range model.BossFloors {
		room := gen.GenerateFloor(floor, 55555, roller)
		if !room.IsBossFloor {
			t.Fatalf("floor=%d: expected IsBossFloor=true", floor)
		}
		if !room.ExitPortal.Locked {
			t.Fatalf("floor=%d: expected ExitPortal.Locked=true on boss floor", floor)
		}
		if room.Boss == nil {
			t.Fatalf("floor=%d: expected non-nil Boss3D", floor)
		}
		if room.Boss.BossType != expectedBosses[floor] {
			t.Fatalf("floor=%d: got BossType=%v want=%v", floor, room.Boss.BossType, expectedBosses[floor])
		}
		if !room.Boss.Active || room.Boss.Defeated {
			t.Fatalf("floor=%d: boss must start Active=true, Defeated=false", floor)
		}
		if room.Boss.Level != floor || room.Boss.Phase != 1 {
			t.Fatalf("floor=%d: unexpected boss Level=%d Phase=%d", floor, room.Boss.Level, room.Boss.Phase)
		}
		if room.Boss.Name == "" || room.Boss.Title == "" {
			t.Fatalf("floor=%d: boss missing Italian Name/Title", floor)
		}
		if room.Boss.HP != room.Boss.MaxHP || room.Boss.MaxHP <= prevHP {
			t.Fatalf("floor=%d: boss HP=%v MaxHP=%v must scale strictly above prevHP=%v", floor, room.Boss.HP, room.Boss.MaxHP, prevHP)
		}
		if room.Boss.CoinReward <= prevCoins {
			t.Fatalf("floor=%d: boss CoinReward=%d must scale above prev=%d", floor, room.Boss.CoinReward, prevCoins)
		}
		prevHP = room.Boss.MaxHP
		prevCoins = room.Boss.CoinReward

		// Boss arena must include cover pillars (PlatformSolid), bounce pads (PlatformBounce), and wall-run panels (PlatformWallRun).
		var hasPillar, hasBounce, hasWallRun bool
		for _, p := range room.Platforms {
			if p.ID != 1 && p.Type == model.PlatformSolid && p.Bounds.Size().Y >= 3.0 {
				hasPillar = true
			}
			if p.Type == model.PlatformBounce {
				hasBounce = true
			}
			if p.Type == model.PlatformWallRun {
				hasWallRun = true
			}
		}
		if !hasPillar || !hasBounce || !hasWallRun {
			t.Fatalf("floor=%d: boss arena missing required parkour cover/mobility geometry (pillar=%v bounce=%v wallrun=%v)",
				floor, hasPillar, hasBounce, hasWallRun)
		}

		// Boss floor must contain a Rare+ (SuperRare/UltraRare) chest.
		hasHighChest := false
		for _, ch := range room.Chests {
			if ch.GuaranteedMinRarity >= model.RarityRare {
				hasHighChest = true
				break
			}
		}
		if !hasHighChest {
			t.Fatalf("floor=%d: boss floor missing guaranteed Rare+ LootChest", floor)
		}
	}

	// Non-boss floors must have Boss==nil and ExitPortal.Locked==false.
	for _, floor := range []int{1, 10, 19, 21, 50, 79, 99} {
		room := gen.GenerateFloor(floor, 55555, roller)
		if room.IsBossFloor || room.Boss != nil || room.ExitPortal.Locked {
			t.Fatalf("floor=%d: regular floor should have IsBossFloor=false, Boss=nil, ExitPortal.Locked=false", floor)
		}
	}
}

func TestInteractablesAndEconomyInvariants(t *testing.T) {
	gen := NewGenerator()
	roller := stubRoller{}

	var floor1CoinSum, floor100CoinSum int

	for floor := 1; floor <= model.TotalFloors; floor++ {
		// Also verify nil roller never panics on odd floors.
		var r model.ItemRoller3D = roller
		if floor%7 == 0 {
			r = nil
		}
		room := gen.GenerateFloor(floor, 2026, r)
		reachable := ReachablePlatformIDs(room)

		// 1. Slot Machines: at least 1 per floor on a reachable, stationary, non-start, non-moving platform.
		if len(room.SlotMachines) < 1 {
			t.Fatalf("floor=%d: expected at least 1 SlotMachine, got 0", floor)
		}
		for _, sm := range room.SlotMachines {
			if math.Abs(sm.Pos.X) > room.HalfWidth || math.Abs(sm.Pos.Z) > room.HalfWidth || sm.Pos.Y <= 0 || sm.Pos.Y >= room.Height {
				t.Fatalf("floor=%d: SlotMachine pos %+v out of bounds", floor, sm.Pos)
			}
			if sm.CurrentBet() != model.SlotBetTiers[0] {
				t.Fatalf("floor=%d: unexpected initial SlotMachine bet %d", floor, sm.CurrentBet())
			}
			host, ok := findSupportingPlatform(room, sm.Pos)
			if !ok {
				t.Fatalf("floor=%d: SlotMachine at %+v not resting on any platform", floor, sm.Pos)
			}
			if host.ID == 1 || host.Type == model.PlatformMoving || host.Type == model.PlatformCrumble || host.Type == model.PlatformBounce {
				t.Fatalf("floor=%d: SlotMachine placed on invalid host platform ID=%d Type=%v", floor, host.ID, host.Type)
			}
			if !reachable[host.ID] {
				t.Fatalf("floor=%d: SlotMachine host platform ID=%d is not reachable in 3D BFS", floor, host.ID)
			}
		}

		// 2. Parkour Idols: 1-2 per floor on valid stationary non-start platforms.
		if len(room.Idols) < 1 || len(room.Idols) > 2 {
			t.Fatalf("floor=%d: expected 1..2 ParkourIdols, got %d", floor, len(room.Idols))
		}
		for _, idol := range room.Idols {
			host, ok := findSupportingPlatform(room, idol.Pos)
			if !ok {
				t.Fatalf("floor=%d: ParkourIdol at %+v not resting on any platform", floor, idol.Pos)
			}
			if host.ID == 1 || host.Type == model.PlatformMoving || host.Type == model.PlatformCrumble || host.Type == model.PlatformBounce {
				t.Fatalf("floor=%d: ParkourIdol placed on invalid host platform ID=%d Type=%v", floor, host.ID, host.Type)
			}
			if !reachable[host.ID] {
				t.Fatalf("floor=%d: ParkourIdol host platform ID=%d is not reachable", floor, host.ID)
			}
		}

		// 3. Loot Chests: >=1 per floor, never on moving/start, Rare+ on milestone/boss floors.
		if len(room.Chests) < 1 {
			t.Fatalf("floor=%d: expected at least 1 LootChest, got 0", floor)
		}
		hasRarePlus := false
		for _, ch := range room.Chests {
			host, ok := findSupportingPlatform(room, ch.Pos)
			if !ok {
				t.Fatalf("floor=%d: LootChest at %+v not resting on any platform", floor, ch.Pos)
			}
			if host.ID == 1 || host.Type == model.PlatformMoving || host.Type == model.PlatformCrumble || host.Type == model.PlatformBounce {
				t.Fatalf("floor=%d: LootChest placed on invalid host platform ID=%d Type=%v", floor, host.ID, host.Type)
			}
			if !reachable[host.ID] {
				t.Fatalf("floor=%d: LootChest host platform ID=%d is not reachable", floor, host.ID)
			}
			if ch.GuaranteedMinRarity >= model.RarityRare {
				hasRarePlus = true
			}
			if r != nil {
				if !ch.HasSpawnedItem || ch.SpawnedItem == "" {
					t.Fatalf("floor=%d: LootChest with roller should pre-roll SpawnedItem", floor)
				}
				if ch.SpawnedRarity < ch.GuaranteedMinRarity {
					t.Fatalf("floor=%d: LootChest SpawnedRarity=%v < GuaranteedMinRarity=%v", floor, ch.SpawnedRarity, ch.GuaranteedMinRarity)
				}
			}
		}
		if (floor%10 == 0 || room.IsBossFloor) && !hasRarePlus {
			t.Fatalf("floor=%d: milestone/boss floor must have a Rare+ LootChest", floor)
		}

		// 4. Coins: valid bounds, positive values, scaling with floor.
		if len(room.Coins) < 8 {
			t.Fatalf("floor=%d: expected >= 8 coins, got %d", floor, len(room.Coins))
		}
		for _, c := range room.Coins {
			if math.Abs(c.Pos.X) > room.HalfWidth || math.Abs(c.Pos.Z) > room.HalfWidth || c.Pos.Y <= 0 || c.Pos.Y >= room.Height {
				t.Fatalf("floor=%d: Coin pos %+v out of shaft bounds", floor, c.Pos)
			}
			if c.Value <= 0 {
				t.Fatalf("floor=%d: Coin value=%d must be > 0", floor, c.Value)
			}
			if floor == 1 {
				floor1CoinSum += c.Value
			}
			if floor == 100 {
				floor100CoinSum += c.Value
			}
		}
	}

	if floor100CoinSum <= floor1CoinSum {
		t.Fatalf("coin values should scale up with floor: F1 total=%d F100 total=%d", floor1CoinSum, floor100CoinSum)
	}
}

func TestGroundedAndFlyingEnemiesInvariants(t *testing.T) {
	gen := NewGenerator()
	roller := stubRoller{}
	seenTypes := make(map[model.EnemyType]int)

	var avgHPFloor1, avgHPFloor100 float64

	for floor := 1; floor <= model.TotalFloors; floor++ {
		room := gen.GenerateFloor(floor, 88888, roller)
		if len(room.Enemies) == 0 {
			t.Fatalf("floor=%d: expected enemies to spawn", floor)
		}

		var flyingPositions []model.Vec3
		var hpSum float64
		for _, e := range room.Enemies {
			seenTypes[e.Type]++
			hpSum += e.MaxHP

			if !e.Alive || e.HP <= 0 || e.HP != e.MaxHP || e.CoinReward <= 0 {
				t.Fatalf("floor=%d enemyID=%d: invalid vitals/reward %+v", floor, e.ID, e)
			}
			if e.Pos.Y < 12.0 || e.Pos.Y >= room.Height {
				t.Fatalf("floor=%d enemyID=%d: Y=%v outside safe enemy range [12, 100)", floor, e.ID, e.Pos.Y)
			}
			if math.Abs(e.Pos.X) > room.HalfWidth || math.Abs(e.Pos.Z) > room.HalfWidth {
				t.Fatalf("floor=%d enemyID=%d: XZ out of shaft bounds: %+v", floor, e.ID, e.Pos)
			}

			// Verify floor progression unlocks.
			switch e.Type {
			case model.EnemyWindImp:
				if floor < 11 {
					t.Fatalf("floor=%d: EnemyWindImp spawned before unlock floor 11", floor)
				}
			case model.EnemyCrusher:
				if floor < 21 {
					t.Fatalf("floor=%d: EnemyCrusher spawned before unlock floor 21", floor)
				}
			case model.EnemyDrone:
				if floor < 26 {
					t.Fatalf("floor=%d: EnemyDrone spawned before unlock floor 26", floor)
				}
			case model.EnemyBulwark:
				if floor < 31 {
					t.Fatalf("floor=%d: EnemyBulwark spawned before unlock floor 31", floor)
				}
			case model.EnemyWraith:
				if floor < 51 {
					t.Fatalf("floor=%d: EnemyWraith spawned before unlock floor 51", floor)
				}
			}

			if !e.Flying {
				if e.Type.IsFlying() {
					t.Fatalf("floor=%d enemyID=%d: Flying=false for flying archetype %v", floor, e.ID, e.Type)
				}
				if e.PlatformID <= 1 {
					t.Fatalf("floor=%d enemyID=%d: grounded enemy has invalid/start PlatformID=%d", floor, e.ID, e.PlatformID)
				}
				host, ok := platformByID(room, e.PlatformID)
				if !ok {
					t.Fatalf("floor=%d enemyID=%d: grounded enemy PlatformID=%d not found", floor, e.ID, e.PlatformID)
				}
				if host.Type != model.PlatformNormal && host.Type != model.PlatformSolid && host.Type != model.PlatformIce {
					t.Fatalf("floor=%d enemyID=%d: grounded enemy spawned on disallowed platform type %v", floor, e.ID, host.Type)
				}
				if math.Abs(e.Pos.Y-host.Bounds.Max.Y) > 0.05 {
					t.Fatalf("floor=%d enemyID=%d: grounded enemy Y=%v != host top=%v", floor, e.ID, e.Pos.Y, host.Bounds.Max.Y)
				}
				if PointToAABBEdgeGapXZ(e.Pos, host.Bounds) > 0.01 {
					t.Fatalf("floor=%d enemyID=%d: grounded enemy XZ %+v outside host %+v", floor, e.ID, e.Pos, host.Bounds)
				}
			} else {
				if !e.Type.IsFlying() {
					t.Fatalf("floor=%d enemyID=%d: Flying=true for grounded archetype %v", floor, e.ID, e.Type)
				}
				if e.PlatformID != -1 {
					t.Fatalf("floor=%d enemyID=%d: flying enemy should have PlatformID=-1, got %d", floor, e.ID, e.PlatformID)
				}
				// Verify flying enemy is hovering in clear 3D air (not stuck inside any platform).
				eBox := e.Bounds()
				for _, p := range room.Platforms {
					if eBox.Intersects(p.Bounds) {
						t.Fatalf("floor=%d enemyID=%d: flying enemy intersects platform ID=%d", floor, e.ID, p.ID)
					}
				}
				for _, prev := range flyingPositions {
					if e.Pos.Dist(prev) < 4.0 {
						t.Fatalf("floor=%d enemyID=%d: flying enemies too close (dist=%v)", floor, e.ID, e.Pos.Dist(prev))
					}
				}
				flyingPositions = append(flyingPositions, e.Pos)
			}
		}

		if floor == 1 {
			avgHPFloor1 = hpSum / float64(len(room.Enemies))
		}
		if floor == 100 {
			avgHPFloor100 = hpSum / float64(len(room.Enemies))
		}
	}

	// All 6 enemy archetypes (3 grounded + 3 flying) must spawn across the 100 floors.
	allEnemyTypes := []model.EnemyType{
		model.EnemyCharger, model.EnemyCrusher, model.EnemyBulwark,
		model.EnemyWindImp, model.EnemyDrone, model.EnemyWraith,
	}
	for _, et := range allEnemyTypes {
		if seenTypes[et] == 0 {
			t.Errorf("enemy archetype %v (%s) never spawned across floors 1..100", et, et.NameIT())
		}
	}
	if avgHPFloor100 <= avgHPFloor1*3.0 {
		t.Fatalf("enemy HP did not scale substantially from floor 1 (%v) to floor 100 (%v)", avgHPFloor1, avgHPFloor100)
	}
}

func TestAllPlatformTypesRepresentedAcrossTower(t *testing.T) {
	gen := NewGenerator()
	seen := make(map[model.PlatformType]int)

	for floor := 1; floor <= model.TotalFloors; floor++ {
		room := gen.GenerateFloor(floor, 314159, nil)
		for _, p := range room.Platforms {
			seen[p.Type]++
			if p.Type == model.PlatformBounce && p.BounceFactor <= 1.0 {
				t.Fatalf("floor=%d platID=%d: bounce platform has invalid BounceFactor=%v", floor, p.ID, p.BounceFactor)
			}
			if p.Type == model.PlatformMoving {
				if p.MoveAmp <= 0 || p.MoveSpeed <= 0 || math.Abs(p.MoveAxis.Len()-1.0) > 1e-4 {
					t.Fatalf("floor=%d platID=%d: invalid moving platform params amp=%v speed=%v axis=%+v",
						floor, p.ID, p.MoveAmp, p.MoveSpeed, p.MoveAxis)
				}
			}
			if p.Type == model.PlatformRamp && math.Abs(p.RampDir.Len()-1.0) > 1e-4 {
				t.Fatalf("floor=%d platID=%d: ramp has non-unit RampDir=%+v", floor, p.ID, p.RampDir)
			}
		}
	}

	allTypes := []model.PlatformType{
		model.PlatformNormal,
		model.PlatformSolid,
		model.PlatformWallRun,
		model.PlatformCrumble,
		model.PlatformBounce,
		model.PlatformMoving,
		model.PlatformIce,
		model.PlatformRamp,
	}
	for _, pt := range allTypes {
		if seen[pt] == 0 {
			t.Errorf("PlatformType %d never spawned across floors 1..100", pt)
		}
	}
}

func TestValidatorDetectsUnreachableAndRepairFixesIt(t *testing.T) {
	// 1. Disconnected high exit platform (10m vertical jump impossible with base stats).
	broken := &model.FloorRoom3D{
		Floor:     1,
		HalfWidth: model.RoomHalfWidth,
		Height:    model.RoomHeight,
		SpawnPos:  model.Vec3{X: 0, Y: 0, Z: 0},
		Platforms: []model.Platform3D{
			makeBoxPlatform(1, 0, 0, 0, 6, 0.55, 6, model.PlatformSolid, true),
			makeBoxPlatform(2, 0, 12.0, 0, 6, 0.55, 6, model.PlatformNormal, true),
		},
		ExitPortal: model.ExitPortal3D{
			Pos:    model.Vec3{X: 0, Y: 13.4, Z: 0},
			Radius: 1.8,
		},
	}
	if ValidateReachability(broken) {
		t.Fatal("expected ValidateReachability=false for 12m vertical gap")
	}

	// Repair must bridge the gap and make the room pass BFS validation.
	repairReachability(broken)
	if !ValidateReachability(broken) {
		t.Fatal("expected ValidateReachability=true after repairReachability")
	}

	// 2. Crumble-only intermediate block must NOT satisfy required BFS reachability.
	crumbleOnly := &model.FloorRoom3D{
		Floor:     18,
		HalfWidth: model.RoomHalfWidth,
		Height:    model.RoomHeight,
		SpawnPos:  model.Vec3{X: 0, Y: 0, Z: 0},
		Platforms: []model.Platform3D{
			makeBoxPlatform(1, 0, 0, 0, 4, 0.55, 4, model.PlatformSolid, true),
			makeBoxPlatform(2, 0, 2.0, 3.0, 3.5, 0.55, 3.5, model.PlatformCrumble, false),
			makeBoxPlatform(3, 0, 4.0, 6.0, 4, 0.55, 4, model.PlatformNormal, true),
		},
		ExitPortal: model.ExitPortal3D{
			Pos:    model.Vec3{X: 0, Y: 5.4, Z: 6.0},
			Radius: 1.8,
		},
	}
	if ValidateReachability(crumbleOnly) {
		t.Fatal("crumble-only path should not be considered reliably reachable")
	}

	// 3. Bounce pad bridging a +4.8m vertical jump SHOULD be reachable.
	bounceRoom := &model.FloorRoom3D{
		Floor:     15,
		HalfWidth: model.RoomHalfWidth,
		Height:    model.RoomHeight,
		SpawnPos:  model.Vec3{X: 0, Y: 0, Z: 0},
		Platforms: []model.Platform3D{
			makeBoxPlatform(1, 0, 0, 0, 6, 0.55, 6, model.PlatformBounce, true),
			makeBoxPlatform(2, 0, 4.8, 3.2, 5, 0.55, 5, model.PlatformNormal, true),
		},
		ExitPortal: model.ExitPortal3D{
			Pos:    model.Vec3{X: 0, Y: 6.2, Z: 3.2},
			Radius: 1.8,
		},
	}
	if !ValidateReachability(bounceRoom) {
		t.Fatal("bounce pad should bridge +4.8m vertical step")
	}
}

func TestFloorClamping(t *testing.T) {
	gen := NewGenerator()
	low := gen.GenerateFloor(0, 123, nil)
	if low.Floor != 1 {
		t.Fatalf("expected floor 0 to clamp to 1, got %d", low.Floor)
	}
	high := gen.GenerateFloor(250, 123, nil)
	if high.Floor != model.TotalFloors {
		t.Fatalf("expected floor 250 to clamp to %d, got %d", model.TotalFloors, high.Floor)
	}
}

func TestUniqueIDsAndFirstAttemptReachability(t *testing.T) {
	gen := NewGenerator()
	roller := stubRoller{}

	firstAttemptPasses := 0
	for floor := 1; floor <= model.TotalFloors; floor++ {
		rng := rand.New(rand.NewSource(deriveSeed(424242, floor, 0)))
		room := gen.generateAttempt(floor, 424242, rng, roller)
		if ValidateReachability(room) {
			firstAttemptPasses++
		}

		// Verify unique positive platform IDs.
		platIDs := make(map[int]bool, len(room.Platforms))
		for _, p := range room.Platforms {
			if p.ID <= 0 || platIDs[p.ID] {
				t.Fatalf("floor=%d: invalid or duplicate Platform3D.ID=%d", floor, p.ID)
			}
			platIDs[p.ID] = true
		}

		// Verify unique positive enemy IDs.
		enemyIDs := make(map[int]bool, len(room.Enemies))
		for _, e := range room.Enemies {
			if e.ID <= 0 || enemyIDs[e.ID] {
				t.Fatalf("floor=%d: invalid or duplicate Enemy3D.ID=%d", floor, e.ID)
			}
			enemyIDs[e.ID] = true
		}

		// Verify unique positive coin IDs.
		coinIDs := make(map[int]bool, len(room.Coins))
		for _, c := range room.Coins {
			if c.ID <= 0 || coinIDs[c.ID] {
				t.Fatalf("floor=%d: invalid or duplicate CoinDrop.ID=%d", floor, c.ID)
			}
			coinIDs[c.ID] = true
		}
	}

	if firstAttemptPasses < 98 {
		t.Fatalf("expected >=98/100 floors to pass BFS validation on attempt 0, got %d/100", firstAttemptPasses)
	}
}

