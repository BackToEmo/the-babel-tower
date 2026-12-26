package items

import (
	"math"
	"math/rand"
	"testing"

	"the-babel-tower/internal/model"
)

func TestCatalogCompletenessAndAllFiveRarities(t *testing.T) {
	sys := NewSystem()
	catalog := sys.Catalog()

	if len(catalog) != 28 {
		t.Fatalf("Catalog() len = %d, want 28", len(catalog))
	}

	rarityCounts := make(map[model.Rarity]int)
	seen := make(map[model.ItemID]bool)
	for _, def := range catalog {
		if def.ID == "" {
			t.Fatal("found item with empty ID")
		}
		if seen[def.ID] {
			t.Fatalf("duplicate item ID in catalog: %q", def.ID)
		}
		seen[def.ID] = true

		if def.NameIT == "" || def.Description == "" {
			t.Errorf("item %q missing Italian NameIT or Description", def.ID)
		}
		if def.MinFloor < 1 || def.MinFloor > model.TotalFloors {
			t.Errorf("item %q has invalid MinFloor=%d", def.ID, def.MinFloor)
		}
		got, ok := sys.GetItem(def.ID)
		if !ok || got.ID != def.ID {
			t.Errorf("GetItem(%q) failed", def.ID)
		}
		rarityCounts[def.Rarity]++
	}

	wantCounts := map[model.Rarity]int{
		model.RarityCommon:    6,
		model.RarityUncommon:  7,
		model.RarityRare:      5,
		model.RaritySuperRare: 5,
		model.RarityUltraRare: 5,
	}
	for r, want := range wantCounts {
		if got := rarityCounts[r]; got != want {
			t.Errorf("rarity %v (%s) count = %d, want %d", r, r.String(), got, want)
		}
	}

	canonical := []model.ItemID{
		// Comune (6)
		model.ItemFeatherDust, model.ItemSwiftSandals, model.ItemChalkGrip,
		model.ItemIronSole, model.ItemSpringCoil, model.ItemWhetstone,
		// Non Comune (7)
		model.ItemWindBoots, model.ItemGeckoGloves, model.ItemWallClaws,
		model.ItemHeavyCloak, model.ItemKineticSpring, model.ItemCooldownRune,
		model.ItemLuckyDice,
		// Raro (5)
		model.ItemDoubleJump, model.ItemAirDash, model.ItemAnchorBelt,
		model.ItemLavaWard, model.ItemMagnetCharm,
		// Super Raro (5)
		model.ItemAegisShield, model.ItemShockwaveStomp, model.ItemTimeDilator,
		model.ItemPhoenixEmber, model.ItemSkyStrider,
		// Ultra Raro (5)
		model.ItemGrapplingHook, model.ItemParachute, model.ItemJetpack,
		model.ItemBlinkOrb, model.ItemChronoCrown,
	}
	for _, id := range canonical {
		if _, ok := sys.GetItem(id); !ok {
			t.Errorf("canonical item %q missing from catalog", id)
		}
	}

	// Verify defensive copy.
	catalog[0].NameIT = "mutated"
	if sys.Catalog()[0].NameIT == "mutated" {
		t.Error("Catalog() did not return a defensive copy")
	}
}

func TestWeaponCatalogThreeMeleeAndThreeRanged(t *testing.T) {
	sys := NewSystem()
	weapons := sys.Weapons()
	if len(weapons) != 6 {
		t.Fatalf("Weapons() len = %d, want 6", len(weapons))
	}

	var meleeCount, rangedCount int
	seen := make(map[model.WeaponID]bool)
	for _, w := range weapons {
		if seen[w.ID] {
			t.Fatalf("duplicate weapon ID: %q", w.ID)
		}
		seen[w.ID] = true

		if w.NameIT == "" || w.Description == "" {
			t.Errorf("weapon %q missing Italian NameIT or Description", w.ID)
		}
		if w.Damage <= 0 || w.FireRate <= 0 || w.Range <= 0 || w.Knockback <= 0 || w.Pellets < 1 {
			t.Errorf("weapon %q has invalid combat stats: %+v", w.ID, w)
		}
		if w.RecoilKick.ApproxZero() {
			t.Errorf("weapon %q missing RecoilKick impulse", w.ID)
		}
		if w.Color.A != 255 {
			t.Errorf("weapon %q has invalid color alpha: %+v", w.ID, w.Color)
		}

		switch w.Category {
		case model.WeaponMelee:
			meleeCount++
			if w.ProjSpeed != 0 {
				t.Errorf("melee weapon %q should have ProjSpeed=0, got %.2f", w.ID, w.ProjSpeed)
			}
		case model.WeaponRanged:
			rangedCount++
			if w.ProjSpeed <= 0 {
				t.Errorf("ranged weapon %q should have ProjSpeed>0, got %.2f", w.ID, w.ProjSpeed)
			}
		default:
			t.Errorf("weapon %q has unknown category %v", w.ID, w.Category)
		}

		got, ok := sys.GetWeapon(w.ID)
		if !ok || got.ID != w.ID {
			t.Errorf("GetWeapon(%q) failed", w.ID)
		}
	}

	if meleeCount != 3 || rangedCount != 3 {
		t.Fatalf("expected 3 melee and 3 ranged weapons, got %d melee / %d ranged", meleeCount, rangedCount)
	}

	canonicalWeapons := []model.WeaponID{
		model.WeaponKineticBlade, model.WeaponGravityHammer, model.WeaponPulseGauntlets,
		model.WeaponShardPistol, model.WeaponScatterCannon, model.WeaponRailCarbine,
	}
	for _, id := range canonicalWeapons {
		if _, ok := sys.GetWeapon(id); !ok {
			t.Errorf("canonical weapon %q missing", id)
		}
	}

	scatter, _ := sys.GetWeapon(model.WeaponScatterCannon)
	if scatter.Pellets < 4 || scatter.SpreadRad <= 0 {
		t.Errorf("ScatterCannon should fire multiple spread pellets, got pellets=%d spread=%.3f", scatter.Pellets, scatter.SpreadRad)
	}

	// Verify defensive copy.
	weapons[0].NameIT = "mutated"
	if sys.Weapons()[0].NameIT == "mutated" {
		t.Error("Weapons() did not return a defensive copy")
	}
}

func TestSlotMachineDistributionsAllFiveTiersAndDuplicateProtection(t *testing.T) {
	sys := NewSystem()
	const samples = 20000

	var prevMean float64 = -1.0
	for tierIdx, bet := range model.SlotBetTiers {
		rng := rand.New(rand.NewSource(int64(1000 + tierIdx*137)))
		var counts [5]float64
		for i := 0; i < samples; i++ {
			id, rarity := sys.RollSlotMachine(bet, 0.0, nil, rng)
			def, ok := sys.GetItem(id)
			if !ok {
				t.Fatalf("bet %d rolled unknown item %q", bet, id)
			}
			if def.Rarity != rarity {
				t.Fatalf("bet %d item %q rarity mismatch: got %v, def %v", bet, id, rarity, def.Rarity)
			}
			counts[rarity]++
		}

		want := sys.SlotRarityWeights(bet, 0.0)
		var mean float64
		for r := 0; r < 5; r++ {
			emp := counts[r] / float64(samples)
			mean += float64(r) * emp
			if want[r] == 0 && counts[r] != 0 {
				t.Errorf("bet %d should never roll rarity %s, got %.0f", bet, model.Rarity(r).String(), counts[r])
			}
			if math.Abs(emp-want[r]) > 0.02 {
				t.Errorf("bet %d rarity %s: empirical=%.4f want=%.4f (diff > 0.02)",
					bet, model.Rarity(r).String(), emp, want[r])
			}
		}

		if mean <= prevMean+0.35 {
			t.Errorf("expected sharply higher mean rarity for bet %d: got %.3f, prev %.3f", bet, mean, prevMean)
		}
		prevMean = mean
	}

	// Verify 1000-coin jackpot tier with high Luck boosts Ultra Rare share above 80%.
	wBase := sys.SlotRarityWeights(1000, 0.0)
	wLuck := sys.SlotRarityWeights(1000, 1.50)
	if math.Abs(wBase[model.RarityUltraRare]-0.70) > 1e-6 {
		t.Errorf("bet 1000 base UltraRare = %.4f, want 0.70", wBase[model.RarityUltraRare])
	}
	if wLuck[model.RarityUltraRare] < 0.80 {
		t.Errorf("bet 1000 max-luck UltraRare = %.4f, want >= 0.80", wLuck[model.RarityUltraRare])
	}

	// Duplicate protection on Slot Machine: owning all unique (MaxStacks==1) Ultra Rares
	// must never re-roll them, while still granting stackable Ultra Rares on 1000 spins.
	owned := map[model.ItemID]int{
		model.ItemGrapplingHook:  1,
		model.ItemParachute:      1,
		model.ItemBlinkOrb:       1,
		model.ItemShockwaveStomp: 1,
		model.ItemPhoenixEmber:   1,
	}
	rng := rand.New(rand.NewSource(9999))
	for i := 0; i < 1000; i++ {
		id, rarity := sys.RollSlotMachine(1000, 0.5, owned, rng)
		def, ok := sys.GetItem(id)
		if !ok {
			t.Fatalf("unknown item %q", id)
		}
		if def.MaxStacks > 0 && owned[id] >= def.MaxStacks {
			t.Fatalf("RollSlotMachine returned maxed unique item %q", id)
		}
		if rarity < model.RaritySuperRare {
			t.Fatalf("bet 1000 returned below SuperRare: %v", rarity)
		}
	}
}

func TestSpinSlotMachineStateTransitionsAndCoinDeduction(t *testing.T) {
	sys := NewSystem()
	rng := rand.New(rand.NewSource(4242))

	gs := &model.GameState3D{
		FloorNumber: 12,
		Player:      model.NewPlayer3D(0, model.Vec3{}),
		Camera:      model.DefaultCamera3D(),
	}
	gs.Player.Coins = 120
	slot := &model.SlotMachine{
		ID:           1,
		Pos:          model.Vec3{X: 3, Y: 10, Z: -2},
		SelectedTier: 3, // 200 coins (too expensive!)
		LeverJiggle:  model.NewJiggleSpring1D(190, 6.8, 0.45),
	}

	// Insufficient coins: must not spin or deduct.
	sys.SpinSlotMachine(gs, slot, rng)
	if gs.Player.Coins != 120 || slot.Uses != 0 || slot.Spinning {
		t.Fatalf("insufficient coins mutated slot/player: coins=%d uses=%d spinning=%v",
			gs.Player.Coins, slot.Uses, slot.Spinning)
	}
	if len(gs.Notifications) == 0 || len(gs.SoundQueue) == 0 {
		t.Fatal("expected feedback notification and sound on insufficient coins")
	}

	// Switch to tier 2 (100 coins): must deduct 100 coins, spin lever, grant item >= Non Comune.
	slot.SelectedTier = 2
	sys.SpinSlotMachine(gs, slot, rng)
	if gs.Player.Coins != 20 {
		t.Fatalf("Coins after 100-bet spin = %d, want 20", gs.Player.Coins)
	}
	if gs.Stats.CoinsSpent != 100 || gs.Stats.SlotsSpun != 1 || gs.Stats.TotalItemsCollected != 1 {
		t.Fatalf("unexpected RunStats3D after spin: %+v", gs.Stats)
	}
	if !slot.Spinning || slot.SpinTimer <= 0 || slot.Uses != 1 {
		t.Fatalf("slot spin animation not triggered: spinning=%v timer=%.2f uses=%d",
			slot.Spinning, slot.SpinTimer, slot.Uses)
	}
	if slot.LeverJiggle.Vel == 0 {
		t.Error("expected LeverJiggle velocity impulse on slot pull")
	}
	if slot.LastResult != model.SlotResultItem && slot.LastResult != model.SlotResultJackpot {
		t.Errorf("unexpected LastResult = %v", slot.LastResult)
	}
	if len(gs.Player.ItemOrder) != 1 {
		t.Errorf("expected 1 item granted to player, got %d", len(gs.Player.ItemOrder))
	}

	// Attempting to spin while already spinning must be ignored.
	gs.Player.Coins = 1000
	sys.SpinSlotMachine(gs, slot, rng)
	if gs.Player.Coins != 1000 || slot.Uses != 1 {
		t.Fatalf("double-spin mid-animation was not blocked: coins=%d uses=%d", gs.Player.Coins, slot.Uses)
	}
}

func TestParkourIdolBuffDebuffDistributionAndSafeClamping(t *testing.T) {
	sys := NewSystem()

	// 1. Empirical Buff vs Debuff split (~60/40 at 0 luck, higher buff rate at max luck).
	runTrials := func(luck float64, seed int64) (buffRate float64, uniqueDescs int) {
		rng := rand.New(rand.NewSource(seed))
		descs := make(map[string]bool)
		buffs := 0
		const N = 4000
		for i := 0; i < N; i++ {
			p := model.NewPlayer3D(0, model.Vec3{})
			if luck > 0 {
				p.IdolMod.LuckDelta = luck
			}
			desc, wasBuff := sys.ApplyParkourIdol(&p, rng)
			if desc == "" {
				t.Fatal("ApplyParkourIdol returned empty description")
			}
			descs[desc] = true
			if wasBuff {
				buffs++
			}
		}
		return float64(buffs) / float64(N), len(descs)
	}

	baseBuffRate, uniqueCount := runTrials(0.0, 505)
	if uniqueCount != 12 {
		t.Errorf("expected all 12 distinct Parkour Idol outcomes to occur, got %d", uniqueCount)
	}
	if math.Abs(baseBuffRate-0.60) > 0.03 {
		t.Errorf("base idol buff rate = %.3f, want ~0.60", baseBuffRate)
	}
	luckyBuffRate, _ := runTrials(1.0, 606)
	if luckyBuffRate <= baseBuffRate+0.03 {
		t.Errorf("expected high luck to raise buff rate: base=%.3f lucky=%.3f", baseBuffRate, luckyBuffRate)
	}

	// 2. Extreme cumulative debuffs must NEVER break playable physics bounds.
	pDebuffed := model.NewPlayer3D(0, model.Vec3{})
	pDebuffed.IdolMod = model.IdolModifier{
		JumpMultDelta:     -5.0,
		SpeedMultDelta:    -5.0,
		GravityMultDelta:  +5.0,
		DamageMultDelta:   -5.0,
		KnockbackResDelta: -5.0,
		LavaSpeedDelta:    +5.0,
		LuckDelta:         -5.0,
	}
	sys.RecalculateStats(&pDebuffed)

	if pDebuffed.Stats.JumpVelMult < 0.85-1e-9 || pDebuffed.Stats.JumpVelMult < model.MinJumpVelMult {
		t.Errorf("JumpVelMult broke safe floor: %.3f", pDebuffed.Stats.JumpVelMult)
	}
	if pDebuffed.Stats.MoveSpeedMult < 0.82-1e-9 || pDebuffed.Stats.MoveSpeedMult < model.MinMoveSpeedMult {
		t.Errorf("MoveSpeedMult broke safe floor: %.3f", pDebuffed.Stats.MoveSpeedMult)
	}
	if pDebuffed.Stats.GravityMult > 1.25+1e-9 || pDebuffed.Stats.GravityMult > model.MaxGravityMult {
		t.Errorf("GravityMult broke safe ceiling: %.3f", pDebuffed.Stats.GravityMult)
	}
	if pDebuffed.Stats.DamageMult < 0.65-1e-9 || pDebuffed.Stats.DamageMult < model.MinDamageMult {
		t.Errorf("DamageMult broke safe floor: %.3f", pDebuffed.Stats.DamageMult)
	}
	if pDebuffed.Stats.KnockbackResist < 0 {
		t.Errorf("KnockbackResist became negative: %.3f", pDebuffed.Stats.KnockbackResist)
	}
	if pDebuffed.Stats.LavaSlowMult > model.MaxLavaSlowMult {
		t.Errorf("LavaSlowMult exceeded cap: %.3f", pDebuffed.Stats.LavaSlowMult)
	}
	if pDebuffed.Stats.LuckBonus < 0 {
		t.Errorf("LuckBonus became negative: %.3f", pDebuffed.Stats.LuckBonus)
	}

	// 3. Extreme cumulative buffs must stay strictly within hard caps.
	pBuffed := model.NewPlayer3D(0, model.Vec3{})
	pBuffed.IdolMod = model.IdolModifier{
		JumpMultDelta:     +10.0,
		SpeedMultDelta:    +10.0,
		GravityMultDelta:  -10.0,
		DamageMultDelta:   +10.0,
		KnockbackResDelta: +10.0,
		LavaSpeedDelta:    -10.0,
		LuckDelta:         +10.0,
	}
	sys.RecalculateStats(&pBuffed)
	if pBuffed.Stats.JumpVelMult > model.MaxJumpVelMult ||
		pBuffed.Stats.MoveSpeedMult > model.MaxMoveSpeedMult ||
		pBuffed.Stats.GravityMult < 1.0-model.MaxGravityReduction-1e-9 ||
		pBuffed.Stats.DamageMult > model.MaxDamageMult ||
		pBuffed.Stats.KnockbackResist > model.MaxKnockbackResist ||
		pBuffed.Stats.LavaSlowMult < model.MinLavaSlowMult ||
		pBuffed.Stats.LuckBonus > capLuckBonus {
		t.Errorf("extreme idol buffs exceeded hard caps: %+v", pBuffed.Stats)
	}

	// 4. ActivateIdol integration: single use, jiggle impulse, stats, toast, sound.
	gs := &model.GameState3D{
		FloorNumber: 5,
		Player:      model.NewPlayer3D(0, model.Vec3{}),
		Camera:      model.DefaultCamera3D(),
	}
	idol := &model.ParkourIdol{
		ID:        7,
		Pos:       model.Vec3{X: -4, Y: 22, Z: 6},
		BobJiggle: model.NewJiggleSpring(75, 4.2, 0.35),
	}
	rng := rand.New(rand.NewSource(1234))
	sys.ActivateIdol(gs, idol, rng)
	if !idol.Used || idol.LastEffectText == "" || gs.Stats.IdolsActivated != 1 {
		t.Fatalf("ActivateIdol did not update state cleanly: idol=%+v stats=%+v", idol, gs.Stats)
	}
	if idol.BobJiggle.Vel.ApproxZero() {
		t.Error("expected BobJiggle impulse on idol activation")
	}
	if len(gs.Notifications) == 0 || len(gs.SoundQueue) == 0 {
		t.Error("expected toast and sound event on idol activation")
	}

	// Second activation must be a no-op.
	prevMod := gs.Player.IdolMod
	sys.ActivateIdol(gs, idol, rng)
	if gs.Stats.IdolsActivated != 1 || gs.Player.IdolMod != prevMod {
		t.Error("already-used idol should not activate a second time")
	}
}

func TestDropTablesZoneScalingMinRarityAndOpenChest(t *testing.T) {
	sys := NewSystem()

	sample := func(floor int, luck float64, n int, seed int64) [5]float64 {
		rng := rand.New(rand.NewSource(seed))
		var counts [5]float64
		for i := 0; i < n; i++ {
			id, rarity := sys.RollDrop(floor, luck, model.RarityCommon, rng)
			def, ok := sys.GetItem(id)
			if !ok || def.Rarity != rarity {
				t.Fatalf("RollDrop returned invalid item %q / rarity %v", id, rarity)
			}
			counts[rarity]++
		}
		for i := range counts {
			counts[i] /= float64(n)
		}
		return counts
	}

	const N = 18000
	f1 := sample(1, 0.0, N, 101)
	f50 := sample(50, 0.0, N, 202)
	f95 := sample(95, 0.0, N, 303)
	f1Lucky := sample(1, 1.0, N, 404)

	checkClose := func(label string, got, want [5]float64) {
		t.Helper()
		for i := 0; i < 5; i++ {
			if math.Abs(got[i]-want[i]) > 0.02 {
				t.Errorf("%s rarity %s: got %.4f want %.4f", label, model.Rarity(i).String(), got[i], want[i])
			}
		}
	}
	checkClose("Floor 1", f1, sys.RarityWeights(1, 0.0))
	checkClose("Floor 50", f50, sys.RarityWeights(50, 0.0))
	checkClose("Floor 95", f95, sys.RarityWeights(95, 0.0))
	checkClose("Floor 1 Lucky", f1Lucky, sys.RarityWeights(1, 1.0))

	if !(f1[model.RarityCommon] > f50[model.RarityCommon] && f50[model.RarityCommon] > f95[model.RarityCommon]) {
		t.Errorf("Common rate should drop with floor: F1=%.3f F50=%.3f F95=%.3f",
			f1[model.RarityCommon], f50[model.RarityCommon], f95[model.RarityCommon])
	}
	if !(f1[model.RarityUltraRare] < f50[model.RarityUltraRare] && f50[model.RarityUltraRare] < f95[model.RarityUltraRare]) {
		t.Errorf("UltraRare rate should rise with floor: F1=%.3f F50=%.3f F95=%.3f",
			f1[model.RarityUltraRare], f50[model.RarityUltraRare], f95[model.RarityUltraRare])
	}

	// Minimum rarity enforcement (milestone Rare+ and boss SuperRare+ / UltraRare).
	rng := rand.New(rand.NewSource(888))
	for i := 0; i < 400; i++ {
		_, rRare := sys.RollDrop(10, 0.0, model.RarityRare, rng)
		if rRare < model.RarityRare {
			t.Fatalf("minRarity=Rare returned %v", rRare)
		}
		_, rSuper := sys.RollDrop(20, 0.0, model.RaritySuperRare, rng)
		if rSuper < model.RaritySuperRare {
			t.Fatalf("minRarity=SuperRare returned %v", rSuper)
		}
		_, rUltra := sys.RollDrop(80, 0.0, model.RarityUltraRare, rng)
		if rUltra != model.RarityUltraRare {
			t.Fatalf("minRarity=UltraRare returned %v", rUltra)
		}
	}

	// OpenChest integration test.
	gs := &model.GameState3D{
		FloorNumber: 20,
		Player:      model.NewPlayer3D(0, model.Vec3{}),
		Camera:      model.DefaultCamera3D(),
	}
	chest := &model.LootChest{
		ID:                  3,
		Pos:                 model.Vec3{X: 2, Y: 40, Z: 1},
		GuaranteedMinRarity: model.RaritySuperRare,
		LidJiggle:           model.NewJiggleSpring1D(150, 6.2, 0.40),
	}
	sys.OpenChest(gs, chest, rng)
	if !chest.Opened || !chest.HasSpawnedItem {
		t.Fatalf("OpenChest did not mark chest opened/spawned: %+v", chest)
	}
	if chest.SpawnedRarity < model.RaritySuperRare {
		t.Errorf("boss chest spawned %v, want >= SuperRare", chest.SpawnedRarity)
	}
	if chest.LidJiggle.Vel == 0 {
		t.Error("expected LidJiggle velocity impulse on chest open")
	}
	if gs.Stats.ChestsOpened != 1 || gs.Stats.TotalItemsCollected != 1 {
		t.Errorf("unexpected RunStats3D after chest open: %+v", gs.Stats)
	}
	// Double open must be a no-op.
	sys.OpenChest(gs, chest, rng)
	if gs.Stats.ChestsOpened != 1 || gs.Stats.TotalItemsCollected != 1 {
		t.Error("already-opened chest should not open twice")
	}
}

func TestStatStackingDiminishingReturnsWallClawsAndHardCaps(t *testing.T) {
	sys := NewSystem()

	// Base stats check.
	base := model.NewPlayer3D(0, model.Vec3{})
	sys.RecalculateStats(&base)
	if base.Stats != model.DefaultPlayerStats() {
		t.Fatalf("base stats = %+v, want %+v", base.Stats, model.DefaultPlayerStats())
	}

	// 1. WallClaws smooth wall-climb extension + diminishing returns + hard cap.
	pClimb := model.NewPlayer3D(0, model.Vec3{})
	baseStamina := pClimb.MaxWallClimbStamina()
	sys.ApplyPickup(&pClimb, model.ItemWallClaws)
	c1 := pClimb.Stats.WallClimbMult - 1.0
	if pClimb.MaxWallClimbStamina() <= baseStamina {
		t.Fatalf("ItemWallClaws did not extend MaxWallClimbStamina: base=%.2f now=%.2f",
			baseStamina, pClimb.MaxWallClimbStamina())
	}
	if pClimb.WallClimbStamina != pClimb.MaxWallClimbStamina() {
		t.Errorf("ItemWallClaws should top up current WallClimbStamina: got %.2f want %.2f",
			pClimb.WallClimbStamina, pClimb.MaxWallClimbStamina())
	}
	sys.ApplyPickup(&pClimb, model.ItemWallClaws)
	c2 := pClimb.Stats.WallClimbMult - (1.0 + c1)
	if !(c1 > 0 && c2 > 0 && c2 < c1) {
		t.Errorf("expected diminishing returns on WallClimbMult: c1=%.4f c2=%.4f", c1, c2)
	}
	for i := 0; i < 100; i++ {
		sys.ApplyPickup(&pClimb, model.ItemWallClaws)
	}
	if math.Abs(pClimb.Stats.WallClimbMult-(1.0+capWallClimbBonus)) > 1e-6 {
		t.Errorf("WallClimbMult = %.4f, want cap %.4f", pClimb.Stats.WallClimbMult, 1.0+capWallClimbBonus)
	}

	// 2. Move speed diminishing returns + hard cap model.MaxMoveSpeedMult.
	pSpeed := model.NewPlayer3D(0, model.Vec3{})
	sys.ApplyPickup(&pSpeed, model.ItemWindBoots)
	s1 := pSpeed.Stats.MoveSpeedMult - 1.0
	sys.ApplyPickup(&pSpeed, model.ItemWindBoots)
	s2 := pSpeed.Stats.MoveSpeedMult - (1.0 + s1)
	if !(s1 > 0 && s2 > 0 && s2 < s1) {
		t.Errorf("expected diminishing returns on MoveSpeedMult: s1=%.5f s2=%.5f", s1, s2)
	}
	for i := 0; i < 200; i++ {
		sys.ApplyPickup(&pSpeed, model.ItemWindBoots)
	}
	if math.Abs(pSpeed.Stats.MoveSpeedMult-model.MaxMoveSpeedMult) > 1e-6 {
		t.Errorf("MoveSpeedMult = %.4f, want cap %.4f", pSpeed.Stats.MoveSpeedMult, model.MaxMoveSpeedMult)
	}

	// 3. Jump velocity diminishing returns + hard cap model.MaxJumpVelMult.
	pJump := model.NewPlayer3D(0, model.Vec3{})
	sys.ApplyPickup(&pJump, model.ItemKineticSpring)
	j1 := pJump.Stats.JumpVelMult - 1.0
	sys.ApplyPickup(&pJump, model.ItemKineticSpring)
	j2 := pJump.Stats.JumpVelMult - (1.0 + j1)
	if !(j1 > 0 && j2 > 0 && j2 < j1) {
		t.Errorf("expected diminishing returns on JumpVelMult: j1=%.5f j2=%.5f", j1, j2)
	}
	for i := 0; i < 200; i++ {
		sys.ApplyPickup(&pJump, model.ItemKineticSpring)
	}
	if math.Abs(pJump.Stats.JumpVelMult-model.MaxJumpVelMult) > 1e-6 {
		t.Errorf("JumpVelMult = %.4f, want cap %.4f", pJump.Stats.JumpVelMult, model.MaxJumpVelMult)
	}

	// 4. Weapon damage diminishing returns + hard cap model.MaxDamageMult.
	pDmg := model.NewPlayer3D(0, model.Vec3{})
	sys.ApplyPickup(&pDmg, model.ItemWhetstone)
	d1 := pDmg.Stats.DamageMult - 1.0
	sys.ApplyPickup(&pDmg, model.ItemWhetstone)
	d2 := pDmg.Stats.DamageMult - (1.0 + d1)
	if !(d1 > 0 && d2 > 0 && d2 < d1) {
		t.Errorf("expected diminishing returns on DamageMult: d1=%.5f d2=%.5f", d1, d2)
	}
	for i := 0; i < 200; i++ {
		sys.ApplyPickup(&pDmg, model.ItemWhetstone)
	}
	if math.Abs(pDmg.Stats.DamageMult-model.MaxDamageMult) > 1e-6 {
		t.Errorf("DamageMult = %.4f, want cap %.4f", pDmg.Stats.DamageMult, model.MaxDamageMult)
	}

	// 5. Knockback resist, Gravity reduction, Cooldown, Lava slow, ExtraJumps, and unique stacks.
	pCaps := model.NewPlayer3D(0, model.Vec3{})
	for i := 0; i < 100; i++ {
		sys.ApplyPickup(&pCaps, model.ItemAnchorBelt)
		sys.ApplyPickup(&pCaps, model.ItemFeatherDust)
		sys.ApplyPickup(&pCaps, model.ItemTimeDilator)
		sys.ApplyPickup(&pCaps, model.ItemDoubleJump)
		sys.ApplyPickup(&pCaps, model.ItemSkyStrider)
		sys.ApplyPickup(&pCaps, model.ItemLuckyDice)
		sys.ApplyPickup(&pCaps, model.ItemMagnetCharm)
	}
	if math.Abs(pCaps.Stats.KnockbackResist-model.MaxKnockbackResist) > 1e-6 {
		t.Errorf("KnockbackResist = %.4f, want cap %.4f", pCaps.Stats.KnockbackResist, model.MaxKnockbackResist)
	}
	if math.Abs(pCaps.Stats.GravityMult-(1.0-model.MaxGravityReduction)) > 1e-6 {
		t.Errorf("GravityMult = %.4f, want min %.4f", pCaps.Stats.GravityMult, 1.0-model.MaxGravityReduction)
	}
	if math.Abs(pCaps.Stats.CooldownMult-model.MinCooldownMult) > 1e-6 {
		t.Errorf("CooldownMult = %.4f, want min %.4f", pCaps.Stats.CooldownMult, model.MinCooldownMult)
	}
	if math.Abs(pCaps.Stats.LavaSlowMult-model.MinLavaSlowMult) > 1e-6 {
		t.Errorf("LavaSlowMult = %.4f, want min %.4f", pCaps.Stats.LavaSlowMult, model.MinLavaSlowMult)
	}
	if pCaps.Stats.ExtraJumps != model.MaxExtraJumps {
		t.Errorf("ExtraJumps = %d, want cap %d", pCaps.Stats.ExtraJumps, model.MaxExtraJumps)
	}
	if math.Abs(pCaps.Stats.LuckBonus-capLuckBonus) > 1e-6 {
		t.Errorf("LuckBonus = %.4f, want cap %.4f", pCaps.Stats.LuckBonus, capLuckBonus)
	}
	if math.Abs(pCaps.Stats.CoinMult-capCoinMult) > 1e-6 {
		t.Errorf("CoinMult = %.4f, want cap %.4f", pCaps.Stats.CoinMult, capCoinMult)
	}
	if math.Abs(pCaps.Stats.PickupRadius-capPickupRadius) > 1e-6 {
		t.Errorf("PickupRadius = %.4f, want cap %.4f", pCaps.Stats.PickupRadius, capPickupRadius)
	}

	// Unique MaxStacks==1 and immediate usability grants (Aegis Shield & Jetpack).
	pUtil := model.NewPlayer3D(0, model.Vec3{})
	sys.ApplyPickup(&pUtil, model.ItemGrapplingHook)
	sys.ApplyPickup(&pUtil, model.ItemGrapplingHook)
	if pUtil.Inventory[model.ItemGrapplingHook] != 1 || len(pUtil.ItemOrder) != 1 {
		t.Errorf("GrapplingHook MaxStacks=1 violated: stacks=%d order=%d",
			pUtil.Inventory[model.ItemGrapplingHook], len(pUtil.ItemOrder))
	}
	sys.ApplyPickup(&pUtil, model.ItemAegisShield)
	if pUtil.ShieldCharges != 1 || pUtil.Stats.ShieldPerFloor != 1 {
		t.Errorf("AegisShield charges=%d perFloor=%d, want 1/1", pUtil.ShieldCharges, pUtil.Stats.ShieldPerFloor)
	}
	sys.ApplyPickup(&pUtil, model.ItemJetpack)
	if !pUtil.Stats.HasJetpack || pUtil.JetpackFuel != pUtil.Stats.JetpackFuelMax || pUtil.JetpackFuel < model.BaseJetpackFuel {
		t.Errorf("Jetpack fuel=%.2f max=%.2f, want equal >= %.2f",
			pUtil.JetpackFuel, pUtil.Stats.JetpackFuelMax, model.BaseJetpackFuel)
	}
}

func TestAllNineSynergiesTriggerAccurately(t *testing.T) {
	sys := NewSystem()
	syns := sys.Synergies()
	if len(syns) != 9 {
		t.Fatalf("Synergies() len = %d, want 9", len(syns))
	}

	// Verify defensive copy.
	syns[0].NameIT = "mutated"
	if sys.Synergies()[0].NameIT == "mutated" {
		t.Error("Synergies() did not return a defensive copy")
	}

	cases := []struct {
		id    model.SynergyID
		items []model.ItemID
		check func(s model.PlayerStats) bool
	}{
		{
			id:    model.SynergySkyHook,
			items: []model.ItemID{model.ItemGrapplingHook, model.ItemParachute},
			check: func(s model.PlayerStats) bool { return s.SynSkyHook && s.GrappleRangeMult > 1.0 },
		},
		{
			id:    model.SynergyLightningPull,
			items: []model.ItemID{model.ItemGrapplingHook, model.ItemAirDash},
			check: func(s model.PlayerStats) bool { return s.SynLightningPull && s.CooldownMult < 1.0 },
		},
		{
			id:    model.SynergyThermalGlide,
			items: []model.ItemID{model.ItemParachute, model.ItemLavaWard},
			check: func(s model.PlayerStats) bool { return s.ParachuteUpdraft },
		},
		{
			id:    model.SynergyMeteorSlam,
			items: []model.ItemID{model.ItemAnchorBelt, model.ItemShockwaveStomp},
			check: func(s model.PlayerStats) bool { return s.SynMeteorSlam && s.DamageMult > 1.2 },
		},
		{
			id:    model.SynergySpiderMaster,
			items: []model.ItemID{model.ItemGeckoGloves, model.ItemGrapplingHook},
			check: func(s model.PlayerStats) bool { return s.SynSpiderMaster && s.WallRunMult > 1.3 && s.WallClimbMult > 1.4 },
		},
		{
			id:    model.SynergyWindWalker,
			items: []model.ItemID{model.ItemDoubleJump, model.ItemAirDash, model.ItemWindBoots},
			check: func(s model.PlayerStats) bool { return s.SynWindWalker && s.MoveSpeedMult > 1.15 },
		},
		{
			id:    model.SynergyAegisCounter,
			items: []model.ItemID{model.ItemAegisShield, model.ItemShockwaveStomp},
			check: func(s model.PlayerStats) bool { return s.SynAegisCounter },
		},
		{
			id:    model.SynergyRocketGlider,
			items: []model.ItemID{model.ItemJetpack, model.ItemParachute},
			check: func(s model.PlayerStats) bool { return s.SynRocketGlider && s.JetpackFuelMax > model.BaseJetpackFuel },
		},
		{
			id:    model.SynergyGoldenFever,
			items: []model.ItemID{model.ItemLuckyDice, model.ItemMagnetCharm},
			check: func(s model.PlayerStats) bool { return s.SynGoldenFever && s.CoinMult >= 1.60 && s.LuckBonus >= 0.40 },
		},
	}

	for _, tc := range cases {
		t.Run(string(tc.id), func(t *testing.T) {
			if _, ok := sys.GetSynergy(tc.id); !ok {
				t.Fatalf("GetSynergy(%q) returned false", tc.id)
			}

			p := model.NewPlayer3D(0, model.Vec3{})
			for _, id := range tc.items[:len(tc.items)-1] {
				unlocked := sys.ApplyPickup(&p, id)
				for _, u := range unlocked {
					if u.ID == tc.id {
						t.Fatalf("synergy %q unlocked prematurely after %q", tc.id, id)
					}
				}
			}
			if tc.check(p.Stats) {
				t.Fatalf("synergy %q active before all items collected", tc.id)
			}

			last := tc.items[len(tc.items)-1]
			unlocked := sys.ApplyPickup(&p, last)
			found := false
			for _, u := range unlocked {
				if u.ID == tc.id {
					found = true
				}
			}
			if !found {
				t.Fatalf("synergy %q not returned in newlyUnlocked on final pickup %q (got %+v)", tc.id, last, unlocked)
			}
			if !tc.check(p.Stats) {
				t.Fatalf("synergy %q stat flag/effect not applied: %+v", tc.id, p.Stats)
			}

			// ActiveSynergies must contain tc.id.
			inActive := false
			for _, sid := range p.ActiveSynergies {
				if sid == tc.id {
					inActive = true
				}
			}
			if !inActive {
				t.Fatalf("synergy %q missing from Player3D.ActiveSynergies", tc.id)
			}

			// Picking up an unrelated item must NOT re-report the synergy as newly unlocked.
			again := sys.ApplyPickup(&p, model.ItemSwiftSandals)
			for _, u := range again {
				if u.ID == tc.id {
					t.Fatalf("synergy %q re-triggered as newlyUnlocked", tc.id)
				}
			}
		})
	}

	// Alternate Thermal Glide combo: Parachute + Phoenix Ember.
	pAlt := model.NewPlayer3D(0, model.Vec3{})
	sys.ApplyPickup(&pAlt, model.ItemParachute)
	unlocked := sys.ApplyPickup(&pAlt, model.ItemPhoenixEmber)
	if len(unlocked) != 1 || unlocked[0].ID != model.SynergyThermalGlide || !pAlt.Stats.ParachuteUpdraft {
		t.Fatalf("alternate Thermal Glide combo failed: unlocked=%+v updraft=%v", unlocked, pAlt.Stats.ParachuteUpdraft)
	}
}

func TestNilSafety(t *testing.T) {
	sys := NewSystem()

	if unlocked := sys.ApplyPickup(nil, model.ItemSwiftSandals); unlocked != nil {
		t.Errorf("ApplyPickup(nil) = %v, want nil", unlocked)
	}
	sys.RecalculateStats(nil)
	sys.SpinSlotMachine(nil, nil, nil)
	sys.ActivateIdol(nil, nil, nil)
	sys.OpenChest(nil, nil, nil)

	if desc, buff := sys.ApplyParkourIdol(nil, nil); desc != "" || buff {
		t.Errorf("ApplyParkourIdol(nil) = (%q, %v), want (\"\", false)", desc, buff)
	}
	if luck := sys.PlayerLuck(nil); luck != 0 {
		t.Errorf("PlayerLuck(nil) = %v, want 0", luck)
	}

	id, rarity := sys.RollDrop(1, 0, model.RarityCommon, nil)
	if _, ok := sys.GetItem(id); !ok || rarity < model.RarityCommon || rarity > model.RarityUltraRare {
		t.Errorf("RollDrop(1, 0, Common, nil) returned invalid (%q, %v)", id, rarity)
	}
	sid, srarity := sys.RollSlotMachine(10, 0, nil, nil)
	if _, ok := sys.GetItem(sid); !ok || srarity < model.RarityCommon || srarity > model.RarityUltraRare {
		t.Errorf("RollSlotMachine(10, 0, nil, nil) returned invalid (%q, %v)", sid, srarity)
	}
}
