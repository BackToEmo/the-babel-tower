package worldgen

import (
	"math"
	"math/rand"

	"the-babel-tower/internal/model"
)

// buildBossArenaFloor constructs a dramatic multi-tier 3D parkour boss arena in the
// spacious 48m × 48m shaft for Floors 20, 40, 60, 80, and 100 with a lower climb approach,
// grand upper battle tiers, cover pillars, bounce pads, wall-run panels, 3D obstacles,
// exact per-floor interactables, locked ExitPortal3D, and Boss3D.
func (g *Generator) buildBossArenaFloor(room *model.FloorRoom3D, rng *rand.Rand, roller model.ItemRoller3D) {
	floor := room.Floor
	halfW := room.HalfWidth
	bossType := model.BossTypeForFloor(floor)
	nextPlatID := 1

	// 1. Grand starting terrace at Y = 0 (10.0m × 10.0m centered).
	startPlat := makeBoxPlatform(
		nextPlatID,
		0.0, 0.0, 0.0,
		10.0, model.PlatformThickness, 10.0,
		model.PlatformSolid,
		true,
	)
	nextPlatID++
	room.Platforms = append(room.Platforms, startPlat)
	room.SpawnPos = model.Vec3{X: 0.0, Y: 0.0, Z: 0.0}

	// Arena vertical layout depends on boss identity.
	arenaBaseY := 14.0
	if bossType == model.BossWindSeraph || bossType == model.BossClockworkForger || bossType == model.BossBabelArchitect {
		arenaBaseY = 16.0
	}

	// 2. Lower climb approach: spiral from Y = 0 up to the southern edge of the arena deck.
	approachTargetX := 0.0
	approachTargetZ := 10.5
	approach := g.buildClimbChain(
		startPlat,
		arenaBaseY,
		approachTargetX, approachTargetZ,
		floor,
		patternHelix,
		rng,
		&nextPlatID,
		room.Platforms,
		halfW,
		true, // clean stationary approach for fair boss entry
	)
	room.Platforms = append(room.Platforms, approach...)

	// Ensure a direct bridge deck into the main battle platform if the approach stopped slightly short.
	lastApproach := room.Platforms[len(room.Platforms)-1]
	entryBridge := makeBoxPlatform(
		nextPlatID,
		0.0, arenaBaseY, 8.6,
		5.8, model.PlatformThickness, 4.8,
		model.PlatformNormal,
		true,
	)
	if !CanReachPlatform3D(lastApproach, entryBridge, halfW, room.Platforms) {
		// Connect lastApproach to entryBridge cleanly with an intermediate step.
		midX := (lastApproach.Bounds.Center().X + entryBridge.Bounds.Center().X) * 0.5
		midZ := (lastApproach.Bounds.Center().Z + entryBridge.Bounds.Center().Z) * 0.5
		midY := math.Min(arenaBaseY-0.8, lastApproach.Bounds.Max.Y+1.9)
		if midY < lastApproach.Bounds.Max.Y {
			midY = lastApproach.Bounds.Max.Y
		}
		step := makeBoxPlatform(nextPlatID, midX, midY, midZ, 4.8, model.PlatformThickness, 4.8, model.PlatformNormal, true)
		nextPlatID++
		room.Platforms = append(room.Platforms, step)
		entryBridge.ID = nextPlatID
	}
	nextPlatID++
	room.Platforms = append(room.Platforms, entryBridge)

	// 3. Central main battle deck (grand 12.0m × 12.0m core terrace).
	centralDeck := makeBoxPlatform(
		nextPlatID,
		0.0, arenaBaseY, 0.0,
		12.0, 0.90, 12.0,
		model.PlatformSolid,
		true,
	)
	nextPlatID++
	room.Platforms = append(room.Platforms, centralDeck)

	// 4. Four spacious outer cardinal battle terraces around the central deck (safe jump gap ~2.6m).
	type deckSpec struct {
		x, z, yOff float64
		w, d       float64
		typ        model.PlatformType
	}
	cardinals := []deckSpec{
		{x: -12.4, z: 0.0, yOff: 1.4, w: 6.8, d: 7.4, typ: model.PlatformNormal},
		{x: 12.4, z: 0.0, yOff: 1.4, w: 6.8, d: 7.4, typ: model.PlatformNormal},
		{x: 0.0, z: -12.4, yOff: 1.8, w: 7.4, d: 6.8, typ: model.PlatformNormal},
		{x: 0.0, z: 13.8, yOff: 0.8, w: 6.6, d: 5.4, typ: model.PlatformNormal},
	}
	if bossType == model.BossObsidianLeviathan {
		cardinals[0].typ = model.PlatformIce
		cardinals[1].typ = model.PlatformIce
	}
	var terracePlats []model.Platform3D
	for _, c := range cardinals {
		cx, cz := clampCenterXZ(c.x, c.z, c.w*0.5, c.d*0.5, halfW, 0.8)
		p := makeBoxPlatform(nextPlatID, cx, arenaBaseY+c.yOff, cz, c.w, model.PlatformThickness, c.d, c.typ, true)
		if !overlapsAny(p.Bounds, room.Platforms, 0.15) {
			nextPlatID++
			room.Platforms = append(room.Platforms, p)
			terracePlats = append(terracePlats, p)
		}
	}

	// 5. Four diagonal bounce pads (PlatformBounce) for rapid vertical evasion & upper-tier access.
	diagCoords := [][2]float64{
		{-11.2, -11.2},
		{11.2, -11.2},
		{-11.2, 11.2},
		{11.2, 11.2},
	}
	for _, dc := range diagCoords {
		bp := makeBoxPlatform(nextPlatID, dc[0], arenaBaseY+0.6, dc[1], 3.8, model.PlatformThickness, 3.8, model.PlatformBounce, false)
		bp.BounceFactor = 1.75
		if !overlapsAny(bp.Bounds, room.Platforms, 0.2) {
			nextPlatID++
			room.Platforms = append(room.Platforms, bp)
		}
	}

	// 6. Cover pillars (PlatformSolid) standing flush on the arena corners for line-of-sight
	// cover, wall-jumping, and smooth short-duration wall-climbing + ledge-grabbing.
	pillarCoords := [][2]float64{
		{-4.8, -4.8},
		{4.8, -4.8},
		{-4.8, 4.8},
		{4.8, 4.8},
	}
	if bossType == model.BossStoneColossus || bossType == model.BossBabelArchitect {
		pillarCoords = append(pillarCoords, [2]float64{-16.5, -7.2}, [2]float64{16.5, 7.2})
	}
	for i, pc := range pillarCoords {
		pillarH := 5.8 + float64(i%2)*1.8
		w := 1.75
		px, pz := clampCenterXZ(pc[0], pc[1], w*0.5, w*0.5, halfW, 0.8)
		pil := makeBoxPlatform(nextPlatID, px, arenaBaseY+pillarH, pz, w, pillarH, w, model.PlatformSolid, false)
		// Allow flush contact on top of centralDeck (pad=0 uses strict AABB overlap).
		if !overlapsAny(pil.Bounds, room.Platforms, 0.0) {
			nextPlatID++
			room.Platforms = append(room.Platforms, pil)
		}
	}

	// 7. Four grand Wall-Run panels (PlatformWallRun) framing the 48m × 48m shaft perimeter around the arena.
	wallPanelY := arenaBaseY + 7.6
	wallPanels := []struct {
		cx, cy, cz, wx, hy, dz float64
	}{
		{cx: -halfW + 0.55, cy: wallPanelY, cz: 0.0, wx: 0.65, hy: 4.8, dz: 14.0},
		{cx: halfW - 0.55, cy: wallPanelY, cz: 0.0, wx: 0.65, hy: 4.8, dz: 14.0},
		{cx: 0.0, cy: wallPanelY, cz: -halfW + 0.55, wx: 14.0, hy: 4.8, dz: 0.65},
		{cx: 0.0, cy: wallPanelY, cz: halfW - 0.55, wx: 14.0, hy: 4.8, dz: 0.65},
	}
	for _, wp := range wallPanels {
		p := makeBoxPlatform(nextPlatID, wp.cx, wp.cy, wp.cz, wp.wx, wp.hy, wp.dz, model.PlatformWallRun, false)
		if !overlapsAny(p.Bounds, room.Platforms, 0.05) {
			nextPlatID++
			room.Platforms = append(room.Platforms, p)
		}
	}

	// 8. Upper Arena Ring (Tier 2 at arenaBaseY + 12.0..16.0m) with boss-specific flavor
	// and guaranteed base-stat step stairs connecting Tier 1 -> Tier 2.
	tier2Start := centralDeck
	if len(terracePlats) > 0 {
		tier2Start = terracePlats[0]
	}
	upperArenaY := arenaBaseY + 12.0
	if bossType == model.BossWindSeraph || bossType == model.BossObsidianLeviathan || bossType == model.BossBabelArchitect {
		upperArenaY = arenaBaseY + 16.0
	}
	ringClimb := g.buildClimbChain(
		tier2Start,
		upperArenaY,
		13.0, -13.0,
		floor,
		patternHelix,
		rng,
		&nextPlatID,
		room.Platforms,
		halfW,
		true,
	)
	room.Platforms = append(room.Platforms, ringClimb...)
	upperAnchor := room.Platforms[len(room.Platforms)-1]

	// Add boss-signature extra arena geometry (non-blocking).
	g.addBossSignatureFeatures(room, bossType, arenaBaseY, upperArenaY, rng, &nextPlatID)

	// 9. Upper Ascent from Upper Arena Tier up to the Summit Exit Terrace (Y ∈ [96.8, 97.8]).
	exitTopY := 96.8 + rng.Float64()*1.0 // [96.8, 97.8]
	exitSize := 7.2
	exitCenterX := clampFloat((rng.Float64()*2.0-1.0)*7.5, -halfW+exitSize*0.5+1.5, halfW-exitSize*0.5-1.5)
	exitCenterZ := clampFloat((rng.Float64()*2.0-1.0)*7.5, -halfW+exitSize*0.5+1.5, halfW-exitSize*0.5-1.5)

	upperSpine := g.buildClimbChain(
		upperAnchor,
		exitTopY,
		exitCenterX, exitCenterZ,
		floor,
		patternHelix,
		rng,
		&nextPlatID,
		room.Platforms,
		halfW,
		false,
	)
	room.Platforms = append(room.Platforms, upperSpine...)

	// Place Summit Exit Platform directly reachable from last upper spine platform.
	lastSpine := room.Platforms[len(room.Platforms)-1]
	exitPlat := placeConnectedExitPlatform(lastSpine, exitCenterX, exitCenterZ, exitTopY, exitSize, halfW, &nextPlatID)
	room.Platforms = append(room.Platforms, exitPlat)

	exitCenter := exitPlat.Bounds.Center()
	room.ExitPortal = model.ExitPortal3D{
		Pos:    model.Vec3{X: exitCenter.X, Y: exitPlat.Bounds.Max.Y + 1.4, Z: exitCenter.Z},
		Radius: 1.8,
		Locked: true, // Always locked on Boss Floors until Boss3D is defeated!
	}

	// 10. Add safe side alcoves off the arena/upper ascent for Slot Machine, 2 Chests, and 1 Idol.
	alcoves := g.addSideAlcoves(room, rng, &nextPlatID, 5)

	// 11. Spawn the Floor's Boss3D!
	bossHome := model.Vec3{X: 0.0, Y: arenaBaseY, Z: 0.0}
	switch bossType {
	case model.BossWindSeraph:
		bossHome = model.Vec3{X: 0.0, Y: arenaBaseY + 10.0, Z: 0.0}
	case model.BossClockworkForger:
		bossHome = model.Vec3{X: 0.0, Y: arenaBaseY, Z: -2.0}
	case model.BossObsidianLeviathan:
		bossHome = model.Vec3{X: 0.0, Y: arenaBaseY + 1.0, Z: 0.0}
	case model.BossBabelArchitect:
		bossHome = model.Vec3{X: 0.0, Y: arenaBaseY + 11.5, Z: 0.0}
	}
	room.Boss = createBoss3D(floor, bossType, bossHome)

	// 12. Populate Boss Floor interactables (1 Slot Machine, 2 Chests with Super/Ultra Rare+, 1 Idol, Coins).
	g.populateInteractables(room, alcoves, exitPlat.ID, rng, roller)

	// 13. Populate diverse 3D kinetic obstacles scaled for the Boss Floor.
	g.populateObstacles(room, exitPlat.ID, rng, true)

	// 14. Spawn supporting enemies along the upper climb / arena air (never below Y=12m, never start/moving).
	g.populateEnemies(room, exitPlat.ID, rng, true)
}

// addBossSignatureFeatures adds distinctive architectural geometry tailored to each Boss archetype
// across the spacious 48m × 48m shaft.
func (g *Generator) addBossSignatureFeatures(room *model.FloorRoom3D, bossType model.BossType, arenaBaseY, upperArenaY float64, rng *rand.Rand, nextID *int) {
	halfW := room.HalfWidth
	switch bossType {
	case model.BossStoneColossus:
		// Crumbling outer sandstone walkways + ramp flanks.
		crumbleSpots := [][3]float64{
			{-16.0, arenaBaseY + 4.2, -9.5},
			{16.0, arenaBaseY + 4.2, 9.5},
		}
		for _, cs := range crumbleSpots {
			p := makeBoxPlatform(*nextID, cs[0], cs[1], cs[2], 3.8, model.PlatformThickness, 3.8, model.PlatformCrumble, false)
			if !overlapsAny(p.Bounds, room.Platforms, 0.25) && !violatesSpineHeadroom(p.Bounds, room.Platforms) {
				*nextID++
				room.Platforms = append(room.Platforms, p)
			}
		}

	case model.BossWindSeraph:
		// Extra high airy floating decks for aerial tempest combat across the 48m arena.
		airSpots := [][3]float64{
			{-15.0, arenaBaseY + 8.5, 13.5},
			{15.0, arenaBaseY + 9.5, -13.5},
			{-15.0, arenaBaseY + 13.5, -13.5},
		}
		for _, as := range airSpots {
			p := makeBoxPlatform(*nextID, as[0], as[1], as[2], 4.8, model.PlatformThickness, 4.8, model.PlatformNormal, false)
			if !overlapsAny(p.Bounds, room.Platforms, 0.3) && !violatesSpineHeadroom(p.Bounds, room.Platforms) {
				*nextID++
				room.Platforms = append(room.Platforms, p)
			}
		}

	case model.BossClockworkForger:
		// Oscillating iron moving catwalks + inclined forge ramps.
		movingSpecs := []struct {
			cx, cy, cz float64
			axis       model.Vec3
			amp        float64
		}{
			{cx: 0.0, cy: arenaBaseY + 6.5, cz: -16.5, axis: model.Vec3{X: 1}, amp: 4.5},
			{cx: 16.5, cy: arenaBaseY + 8.5, cz: 0.0, axis: model.Vec3{Z: 1}, amp: 4.5},
		}
		for i, ms := range movingSpecs {
			p := makeBoxPlatform(*nextID, ms.cx, ms.cy, ms.cz, 4.2, model.PlatformThickness, 4.2, model.PlatformMoving, false)
			p.MoveAxis = ms.axis
			p.MoveAmp = clampMoveAmp(p.OriginCenter, p.Bounds.HalfSize(), ms.axis, ms.amp, halfW)
			p.MoveSpeed = 1.8 + float64(i)*0.32
			p.MovePhase = rng.Float64() * 2.0 * math.Pi
			if p.MoveAmp >= 1.2 && !overlapsAny(p.Bounds, room.Platforms, 0.4) && !violatesSpineHeadroom(p.Bounds, room.Platforms) {
				*nextID++
				room.Platforms = append(room.Platforms, p)
			}
		}
		// Add an industrial ramp flanking the forge.
		ramp := makeBoxPlatform(*nextID, -15.5, arenaBaseY+4.2, -8.5, 3.4, 1.8, 5.2, model.PlatformRamp, false)
		ramp.RampDir = model.Vec3{Z: -1}
		if !overlapsAny(ramp.Bounds, room.Platforms, 0.3) && !violatesSpineHeadroom(ramp.Bounds, room.Platforms) {
			*nextID++
			room.Platforms = append(room.Platforms, ramp)
		}

	case model.BossObsidianLeviathan:
		// High-ground refuge balconies to survive Lava Surges across the 48m chasm!
		refuges := [][3]float64{
			{-16.5, upperArenaY + 4.0, 0.0},
			{16.5, upperArenaY + 4.0, 0.0},
			{0.0, upperArenaY + 6.0, -16.5},
		}
		for _, rf := range refuges {
			p := makeBoxPlatform(*nextID, rf[0], rf[1], rf[2], 5.2, model.PlatformThickness, 5.2, model.PlatformNormal, false)
			if !overlapsAny(p.Bounds, room.Platforms, 0.3) && !violatesSpineHeadroom(p.Bounds, room.Platforms) {
				*nextID++
				room.Platforms = append(room.Platforms, p)
			}
		}

	case model.BossBabelArchitect:
		// Grand elevated marble-and-gold wall-run panels at high altitude.
		midY := (upperArenaY + 90.0) * 0.5
		highPanels := []struct {
			cx, cy, cz, wx, hy, dz float64
		}{
			{cx: -halfW + 0.55, cy: midY, cz: 0.0, wx: 0.65, hy: 5.0, dz: 14.0},
			{cx: halfW - 0.55, cy: midY + 8.0, cz: 0.0, wx: 0.65, hy: 5.0, dz: 14.0},
		}
		for _, hp := range highPanels {
			p := makeBoxPlatform(*nextID, hp.cx, hp.cy, hp.cz, hp.wx, hp.hy, hp.dz, model.PlatformWallRun, false)
			if !overlapsAny(p.Bounds, room.Platforms, 0.1) && !violatesSpineHeadroom(p.Bounds, room.Platforms) {
				*nextID++
				room.Platforms = append(room.Platforms, p)
			}
		}
	}
}

// createBoss3D constructs a properly tuned, floor-scaled Boss3D struct matching GDD §8.
func createBoss3D(floor int, bossType model.BossType, homePos model.Vec3) *model.Boss3D {
	var (
		maxHP      float64
		radius     float64
		height     float64
		coinReward int
	)
	switch bossType {
	case model.BossStoneColossus:
		maxHP = 900.0
		radius = 1.65
		height = 3.80
		coinReward = 250
	case model.BossWindSeraph:
		maxHP = 1650.0
		radius = 1.45
		height = 3.20
		coinReward = 450
	case model.BossClockworkForger:
		maxHP = 2600.0
		radius = 1.80
		height = 4.00
		coinReward = 700
	case model.BossObsidianLeviathan:
		maxHP = 3800.0
		radius = 1.90
		height = 4.20
		coinReward = 950
	case model.BossBabelArchitect:
		maxHP = 5500.0
		radius = 1.75
		height = 4.40
		coinReward = 1200
	default:
		maxHP = 900.0
		radius = 1.60
		height = 3.60
		coinReward = 250
	}

	return &model.Boss3D{
		Active:         true,
		Defeated:       false,
		BossType:       bossType,
		Name:           bossType.NameIT(),
		Title:          bossType.TitleIT(),
		Level:          floor,
		Phase:          1,
		Pos:            homePos,
		HomePos:        homePos,
		Radius:         radius,
		Height:         height,
		HP:             maxHP,
		MaxHP:          maxHP,
		State:          model.EnemyIdle,
		AttackCooldown: 2.0,
		Jiggle:         model.NewJiggleSpring(110.0, 7.0, 0.55),
		CoinReward:     coinReward,
	}
}
