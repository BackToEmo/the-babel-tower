package worldgen

import (
	"math"
	"math/rand"

	"the-babel-tower/internal/model"
)

// Compile-time check that *Generator satisfies model.WorldGenerator3D.
var _ model.WorldGenerator3D = (*Generator)(nil)

// floorPattern selects the macro 3D architectural flow for a tower floor.
type floorPattern int

const (
	patternHelix floorPattern = iota
	patternCrisscross
	patternCentralSpire
	patternTwinTowers
)

// Generator procedurally constructs deterministic, base-stat-solvable 100m 3D shaft floors
// for The Babel Tower (Floors 1..100), including multi-tier boss arenas on floors 20/40/60/80/100.
type Generator struct{}

// NewGenerator creates a new 3D procedural floor generator.
func NewGenerator() *Generator {
	return &Generator{}
}

// GenerateFloor generates a deterministic, BFS-validated FloorRoom3D for floor (1..100).
func (g *Generator) GenerateFloor(floor int, seed int64, roller model.ItemRoller3D) *model.FloorRoom3D {
	if floor < 1 {
		floor = 1
	}
	if floor > model.TotalFloors {
		floor = model.TotalFloors
	}

	const maxAttempts = 16
	var room *model.FloorRoom3D
	for nonce := int64(0); nonce < maxAttempts; nonce++ {
		rng := rand.New(rand.NewSource(deriveSeed(seed, floor, nonce)))
		room = g.generateAttempt(floor, seed, rng, roller)
		if ValidateReachability(room) {
			return room
		}
	}

	// Defensive repair fallback: build a guaranteed bridge from the highest reachable
	// platform directly to the exit platform so 100% of seeds are solvable.
	if room != nil && !ValidateReachability(room) {
		repairReachability(room)
	}
	return room
}

// deriveSeed mixes (seed, floor, nonce) via SplitMix64 for independent deterministic streams.
func deriveSeed(seed int64, floor int, nonce int64) int64 {
	x := uint64(seed) ^ (uint64(floor) * 0x9E3779B97F4A7C15) ^ (uint64(nonce+1) * 0xBF58476D1CE4E5B9)
	x = (x ^ (x >> 30)) * 0xBF58476D1CE4E5B9
	x = (x ^ (x >> 27)) * 0x94D049BB133111EB
	x = x ^ (x >> 31)
	return int64(x)
}

func gracePeriodForFloor(floor int) float64 {
	return model.LavaGraceForFloor(floor)
}

func lavaSpeedForFloor(floor int, isBoss bool) float64 {
	speed := model.LavaSpeedForFloor(floor)
	if isBoss {
		speed *= model.BossLavaSpeedMult
	}
	return speed
}

func (g *Generator) generateAttempt(floor int, seed int64, rng *rand.Rand, roller model.ItemRoller3D) *model.FloorRoom3D {
	isBoss := model.IsBossFloor(floor)
	room := &model.FloorRoom3D{
		Floor:          floor,
		Biome:          model.BiomeForFloor(floor),
		IsBossFloor:    isBoss,
		Seed:           seed,
		HalfWidth:      model.RoomHalfWidth,
		Height:         model.RoomHeight,
		SpawnPos:       model.Vec3{X: 0.0, Y: 0.0, Z: 0.0},
		LavaY:          model.BaseLavaStartY,
		LavaSpeed:      lavaSpeedForFloor(floor, isBoss),
		LavaGraceTimer: gracePeriodForFloor(floor),
	}

	if isBoss {
		g.buildBossArenaFloor(room, rng, roller)
		return room
	}

	g.buildRegularFloor(room, rng, roller)
	return room
}

// buildRegularFloor constructs a 3D vertical parkour floor in the spacious 48m × 48m shaft
// with varied platform sizes, a guaranteed climbable spine, express wall-run / wall-climb /
// ramp / bounce / crumble lanes, side alcoves, exact per-floor economy interactables,
// diverse 3D obstacles, and floor-scaled grounded + flying enemies.
func (g *Generator) buildRegularFloor(room *model.FloorRoom3D, rng *rand.Rand, roller model.ItemRoller3D) {
	floor := room.Floor
	halfW := room.HalfWidth
	nextPlatID := 1

	// 1. Safe welcoming starting terrace at Y = 0 (9.0m × 9.0m centered).
	startPlat := makeBoxPlatform(
		nextPlatID,
		0.0, 0.0, 0.0,
		9.0, model.PlatformThickness, 9.0,
		model.PlatformSolid,
		true,
	)
	nextPlatID++
	room.Platforms = append(room.Platforms, startPlat)
	room.SpawnPos = model.Vec3{X: 0.0, Y: 0.0, Z: 0.0}

	// 2. Plan top exit terrace (Y ∈ [96.5, 98.0], 6.8m × 6.8m) across the 48m × 48m shaft.
	exitTopY := 96.5 + rng.Float64()*1.5
	exitSize := 6.8
	exitMargin := exitSize*0.5 + 1.5
	exitTargetX := (rng.Float64()*2.0 - 1.0) * (halfW - exitMargin - 3.0)
	exitTargetZ := (rng.Float64()*2.0 - 1.0) * (halfW - exitMargin - 3.0)

	// 3. Pick architectural pattern and build the 3D climbable parkour spine.
	pattern := floorPattern(rng.Intn(4))
	spine := g.buildClimbChain(
		startPlat,
		exitTopY,
		exitTargetX, exitTargetZ,
		floor,
		pattern,
		rng,
		&nextPlatID,
		room.Platforms,
		halfW,
		false,
	)
	room.Platforms = append(room.Platforms, spine...)

	// 4. Place exit platform directly reachable from the last spine platform.
	lastSpine := room.Platforms[len(room.Platforms)-1]
	exitPlat := placeConnectedExitPlatform(lastSpine, exitTargetX, exitTargetZ, exitTopY, exitSize, halfW, &nextPlatID)
	room.Platforms = append(room.Platforms, exitPlat)

	exitCenter := exitPlat.Bounds.Center()
	room.ExitPortal = model.ExitPortal3D{
		Pos:    model.Vec3{X: exitCenter.X, Y: exitPlat.Bounds.Max.Y + 1.4, Z: exitCenter.Z},
		Radius: 1.8,
		Locked: false,
	}

	// 5. Add 3D parkour express architecture (wall-run panels, climbable pillars, ramps, bounce pads, crumble bridges).
	g.addParkourArchitecture(room, rng, &nextPlatID)

	// 6. Add safe reachable side-route alcoves for Slot Machine, Chests, Parkour Idol, and bonus coins.
	alcoves := g.addSideAlcoves(room, rng, &nextPlatID, 5)

	// 7. Populate exact per-floor economy interactables (1 Slot Machine, 2 Chests, 1 Idol, Coins).
	g.populateInteractables(room, alcoves, exitPlat.ID, rng, roller)

	// 8. Populate diverse 3D kinetic obstacles scaled with floor depth (never on start/exit/interactables).
	g.populateObstacles(room, exitPlat.ID, rng, false)

	// 9. Populate Grounded and Flying 3D enemies respecting floor progression and safe bounds.
	g.populateEnemies(room, exitPlat.ID, rng, false)
}

// platformSizeClass categorizes the 4 distinct platform silhouettes mixed on every floor.
type platformSizeClass int

const (
	sizeTerrace       platformSizeClass = iota // Large welcoming terrace / deck (6.5m–9.5m)
	sizeMedium                                 // Medium parkour pad (3.8m–5.8m)
	sizeBridge                                 // Narrow balance bridge / catwalk (1.8m–2.4m × 7.0m–10.0m)
	sizeSteppingStone                          // Small precision stepping stone (2.2m–3.0m)
)

// pickSpinePlatformFootprint chooses a varied platform footprint scaled by floor difficulty.
func pickSpinePlatformFootprint(floor, step int, dirX, dirZ float64, rng *rand.Rand) (wX, dZ float64, cls platformSizeClass) {
	// Guarantee genuine variety along the climb spine with periodic signature pieces.
	if step > 0 && step%13 == 4 {
		cls = sizeTerrace
	} else if step > 0 && step%11 == 7 {
		cls = sizeBridge
	} else if step > 0 && step%15 == 10 {
		cls = sizeSteppingStone
	} else {
		r := rng.Float64()
		if floor <= 15 {
			// Early floors (1-15): generous terraces & medium pads, occasional bridges, few small stones.
			switch {
			case r < 0.34:
				cls = sizeTerrace
			case r < 0.78:
				cls = sizeMedium
			case r < 0.93:
				cls = sizeBridge
			default:
				cls = sizeSteppingStone
			}
		} else {
			// Floors 16-100: progressively tighter platforms with more stepping stones & narrow catwalks.
			late := float64(floor-15) / float64(model.TotalFloors-15) // 0.0 .. 1.0
			terraceP := 0.22 - 0.11*late                              // 22% -> 11%
			mediumP := 0.42 - 0.14*late                               // 42% -> 28%
			bridgeP := 0.18 + 0.05*late                               // 18% -> 23%
			// Remaining probability goes to small precision stepping stones (18% -> 38%).
			switch {
			case r < terraceP:
				cls = sizeTerrace
			case r < terraceP+mediumP:
				cls = sizeMedium
			case r < terraceP+mediumP+bridgeP:
				cls = sizeBridge
			default:
				cls = sizeSteppingStone
			}
		}
	}

	switch cls {
	case sizeTerrace:
		wX = 6.5 + rng.Float64()*3.0 // 6.5m .. 9.5m
		dZ = 6.5 + rng.Float64()*3.0
	case sizeMedium:
		wX = 3.8 + rng.Float64()*2.0 // 3.8m .. 5.8m
		dZ = 3.8 + rng.Float64()*2.0
	case sizeBridge:
		narrow := 1.8 + rng.Float64()*0.6 // 1.8m .. 2.4m
		long := 7.0 + rng.Float64()*3.0   // 7.0m .. 10.0m
		if math.Abs(dirX) >= math.Abs(dirZ) {
			wX, dZ = long, narrow
		} else {
			wX, dZ = narrow, long
		}
	case sizeSteppingStone:
		wX = 2.2 + rng.Float64()*0.8 // 2.2m .. 3.0m
		dZ = 2.2 + rng.Float64()*0.8
	}
	return wX, dZ, cls
}

// buildClimbChain constructively generates a 3D climbable sequence of platforms ascending
// from startPlat up to targetTopY, steering smoothly toward (targetX, targetZ) near the top.
func (g *Generator) buildClimbChain(
	startPlat model.Platform3D,
	targetTopY float64,
	targetX, targetZ float64,
	floor int,
	pattern floorPattern,
	rng *rand.Rand,
	nextID *int,
	existing []model.Platform3D,
	halfW float64,
	stationaryOnly bool,
) []model.Platform3D {
	var chain []model.Platform3D
	allSoFar := make([]model.Platform3D, len(existing), len(existing)+64)
	copy(allSoFar, existing)

	prev := startPlat
	curTopY := prev.Bounds.Max.Y

	// Progressive vertical pacing: Floors 1-15 feel relaxed; Floors 16-100 tighten smoothly.
	progress := float64(floor-1) / float64(model.TotalFloors-1) // 0.0 .. 1.0
	var minStepY, maxStepY float64
	if floor <= 15 {
		early := float64(floor-1) / 14.0
		minStepY = 1.45 + 0.18*early // 1.45m -> 1.63m
		maxStepY = 1.92 + 0.14*early // 1.92m -> 2.06m
	} else {
		late := float64(floor-15) / float64(model.TotalFloors-15)
		minStepY = 1.63 + 0.20*late // 1.63m -> 1.83m
		maxStepY = 2.06 + 0.12*late // 2.06m -> 2.18m (strictly < SafeVerticalStep 2.30m)
	}

	// Macro pattern state.
	angle := rng.Float64() * 2.0 * math.Pi
	spinDir := 1.0
	if rng.Intn(2) == 0 {
		spinDir = -1.0
	}
	twinAxisX := rng.Intn(2) == 0

	const maxSteps = 180
	for step := 0; step < maxSteps && (targetTopY-curTopY) > 2.05; step++ {
		remY := targetTopY - curTopY
		dy := minStepY + rng.Float64()*(maxStepY-minStepY)
		if remY-dy < 1.30 && remY > 2.05 {
			// Split the final gap evenly so the last step into targetTopY is comfortable.
			dy = clampFloat(remY*0.5, 1.30, 2.12)
		}
		if dy > 2.18 {
			dy = 2.18
		}
		nextTopY := curTopY + dy

		// Compute desired movement direction in XZ first so narrow bridges align with travel.
		prevC := prev.Bounds.Center()
		var dirX, dirZ float64
		if remY <= 13.0 {
			// Steer cleanly toward (targetX, targetZ) during the final approach.
			vx := targetX - prevC.X
			vz := targetZ - prevC.Z
			dist := math.Hypot(vx, vz)
			if dist > 0.5 {
				dirX, dirZ = vx/dist, vz/dist
			} else {
				angle += spinDir * 0.65
				dirX, dirZ = math.Cos(angle), math.Sin(angle)
			}
		} else {
			dirX, dirZ, angle = patternDirection(pattern, prevC, angle, spinDir, twinAxisX, step, halfW, rng)
		}

		// Pick varied platform footprint (terrace, medium pad, narrow bridge, or precision stone).
		wX, dZ, sizeCls := pickSpinePlatformFootprint(floor, step, dirX, dirZ, rng)

		// Choose platform type for this spine node.
		platType := pickSpinePlatformType(floor, step, remY, prev.Type, stationaryOnly, sizeCls, rng)
		thick := model.PlatformThickness
		if platType == model.PlatformRamp {
			// Ensure ramp top is reachable cleanly; ramp slope rises over its depth.
			thick = clampFloat(dy*0.85, 1.1, 1.85)
		}

		maxGap := SafeHorizontalGap3D(dy)
		gapMin := 0.95 + 0.35*progress
		gapMax := math.Min(2.40, math.Max(gapMin+0.35, maxGap*(0.62+0.14*progress)))
		desiredGap := gapMin + rng.Float64()*(gapMax-gapMin)

		cand, ok := placeValidSpineStep(
			prev, nextTopY, wX, thick, dZ, platType,
			dirX, dirZ, desiredGap, maxGap,
			halfW, rng, *nextID, allSoFar,
		)
		if !ok && (sizeCls == sizeTerrace || sizeCls == sizeBridge) {
			// If a huge terrace or long catwalk couldn't fit without overlapping, retry with a medium pad.
			medW := 4.2 + rng.Float64()*1.0
			medD := 4.2 + rng.Float64()*1.0
			cand, ok = placeValidSpineStep(
				prev, nextTopY, medW, model.PlatformThickness, medD, model.PlatformNormal,
				dirX, dirZ, desiredGap*0.85, maxGap,
				halfW, rng, *nextID, allSoFar,
			)
		}
		if !ok {
			// Guaranteed fallback: compact PlatformNormal stepping directly toward shaft center or target.
			fbType := model.PlatformNormal
			fbThick := model.PlatformThickness
			fbSize := 3.6 - 0.8*progress
			tx, tz := 0.0, 0.0
			if remY <= 15.0 {
				tx, tz = targetX, targetZ
			}
			vx, vz := tx-prevC.X, tz-prevC.Z
			d := math.Hypot(vx, vz)
			if d > 0.2 {
				vx, vz = vx/d, vz/d
			} else {
				vx, vz = math.Cos(angle), math.Sin(angle)
			}
			cand, ok = placeValidSpineStep(
				prev, nextTopY, fbSize, fbThick, fbSize, fbType,
				vx, vz, 0.9, maxGap,
				halfW, rng, *nextID, allSoFar,
			)
		}
		if !ok {
			// Last-resort vertical step directly beside prev (always reachable and non-overlapping).
			fbSize := 3.2
			cx, cz := clampCenterXZ(prevC.X+2.4*math.Cos(angle), prevC.Z+2.4*math.Sin(angle), fbSize*0.5, fbSize*0.5, halfW, 0.6)
			cand = makeBoxPlatform(*nextID, cx, nextTopY, cz, fbSize, model.PlatformThickness, fbSize, model.PlatformNormal, true)
		}

		// Configure moving or ramp parameters cleanly.
		if cand.Type == model.PlatformMoving {
			configureMovingPlatform(&cand, halfW, rng)
		} else if cand.Type == model.PlatformRamp {
			// Ramp uphill points along travel direction.
			cand.RampDir = normalizeHoriz(cand.Bounds.Center().X-prevC.X, cand.Bounds.Center().Z-prevC.Z)
		}

		*nextID++
		chain = append(chain, cand)
		allSoFar = append(allSoFar, cand)
		prev = cand
		curTopY = cand.Bounds.Max.Y
	}

	return chain
}

func pickSpinePlatformType(floor, step int, remY float64, prevType model.PlatformType, stationaryOnly bool, sizeCls platformSizeClass, rng *rand.Rand) model.PlatformType {
	if stationaryOnly || step < 2 || remY < 6.5 {
		return model.PlatformNormal
	}
	r := rng.Float64()

	// Narrow balance bridges stay stationary (Normal or Ice on deeper floors).
	if sizeCls == sizeBridge {
		if floor >= 36 && r < 0.16 {
			return model.PlatformIce
		}
		return model.PlatformNormal
	}

	// Moving platforms unlock at Floor 16+ (progressive increase toward late floors), never two in a row.
	if floor >= 16 && prevType != model.PlatformMoving && sizeCls != sizeTerrace {
		moveProb := 0.06
		if floor >= 30 {
			moveProb = 0.12
		}
		if floor >= 65 {
			moveProb = 0.16
		}
		if r < moveProb {
			return model.PlatformMoving
		}
		r -= moveProb
	}

	// Ice slabs unlock at Floor 36+ (higher rate at Floor 55+).
	if floor >= 36 {
		iceProb := 0.08
		if floor >= 55 {
			iceProb = 0.16
		}
		if r < iceProb {
			return model.PlatformIce
		}
		r -= iceProb
	}

	// Bounce pads unlock at Floor 5+ (higher rate at Floor 16+), never two in a row, never huge terraces.
	if floor >= 5 && prevType != model.PlatformBounce && sizeCls != sizeTerrace {
		bounceProb := 0.05
		if floor >= 16 {
			bounceProb = 0.10
		}
		if r < bounceProb {
			return model.PlatformBounce
		}
		r -= bounceProb
	}

	// Ramps unlock at Floor 3+ (higher rate at Floor 10+), never two in a row.
	if floor >= 3 && prevType != model.PlatformRamp && sizeCls != sizeTerrace {
		rampProb := 0.05
		if floor >= 10 {
			rampProb = 0.10
		}
		if r < rampProb {
			return model.PlatformRamp
		}
	}

	return model.PlatformNormal
}

func patternDirection(
	pattern floorPattern,
	prevC model.Vec3,
	angle, spinDir float64,
	twinAxisX bool,
	step int,
	halfW float64,
	rng *rand.Rand,
) (dirX, dirZ, nextAngle float64) {
	switch pattern {
	case patternHelix:
		// Grand sweeping orbital spiral across the spacious 48m × 48m shaft (~11.5m–18.2m radius).
		nextAngle = angle + spinDir*(0.34+rng.Float64()*0.20)
		orbitR := halfW*0.62 + halfW*0.14*math.Sin(float64(step)*0.30)
		goalX := orbitR * math.Cos(nextAngle)
		goalZ := orbitR * math.Sin(nextAngle)
		vx, vz := goalX-prevC.X, goalZ-prevC.Z
		d := math.Hypot(vx, vz)
		if d > 0.3 {
			return vx / d, vz / d, nextAngle
		}
		return math.Cos(nextAngle), math.Sin(nextAngle), nextAngle

	case patternCrisscross:
		// Bold sweeping diagonals back and forth across the open 48m × 48m chasm.
		if step%5 == 0 {
			nextAngle = angle + math.Pi*(0.62+rng.Float64()*0.56)
		} else {
			nextAngle = angle + (rng.Float64()-0.5)*0.40
		}
		// Gently pull back inward if approaching the outer perimeter.
		if math.Abs(prevC.X) > halfW-5.5 || math.Abs(prevC.Z) > halfW-5.5 {
			nextAngle = math.Atan2(-prevC.Z, -prevC.X) + (rng.Float64()-0.5)*0.75
		}
		return math.Cos(nextAngle), math.Sin(nextAngle), nextAngle

	case patternCentralSpire:
		// Sculpted spiral around a central core (~8.2m) with dramatic outward flares (~15.8m).
		nextAngle = angle + spinDir*(0.50+rng.Float64()*0.24)
		orbitR := halfW * 0.34
		if step%5 == 0 {
			orbitR = halfW * 0.66
		}
		goalX := orbitR * math.Cos(nextAngle)
		goalZ := orbitR * math.Sin(nextAngle)
		vx, vz := goalX-prevC.X, goalZ-prevC.Z
		d := math.Hypot(vx, vz)
		if d > 0.3 {
			return vx / d, vz / d, nextAngle
		}
		return math.Cos(nextAngle), math.Sin(nextAngle), nextAngle

	case patternTwinTowers:
		// Climb one side of the 48m shaft, then bridge across the chasm to the opposite tower!
		side := 1.0
		if (step/5)%2 == 1 {
			side = -1.0
		}
		lateral := math.Sin(float64(step)*0.75) * (halfW * 0.52)
		var goalX, goalZ float64
		if twinAxisX {
			goalX = side * (halfW * 0.58)
			goalZ = lateral
		} else {
			goalX = lateral
			goalZ = side * (halfW * 0.58)
		}
		vx, vz := goalX-prevC.X, goalZ-prevC.Z
		d := math.Hypot(vx, vz)
		nextAngle = math.Atan2(vz, vx)
		if d > 0.3 {
			return vx / d, vz / d, nextAngle
		}
		return math.Cos(angle), math.Sin(angle), angle
	}

	nextAngle = angle + 0.5
	return math.Cos(nextAngle), math.Sin(nextAngle), nextAngle
}

func placeValidSpineStep(
	prev model.Platform3D,
	nextTopY, wX, thick, dZ float64,
	platType model.PlatformType,
	dirX, dirZ, desiredGap, maxGap float64,
	halfW float64,
	rng *rand.Rand,
	id int,
	allSoFar []model.Platform3D,
) (model.Platform3D, bool) {
	baseAngle := math.Atan2(dirZ, dirX)
	prevHalf := prev.Bounds.HalfSize()
	prevC := prev.Bounds.Center()
	candHalfX := wX * 0.5
	candHalfZ := dZ * 0.5

	angleOffsets := []float64{
		0, 0.32, -0.32, 0.65, -0.65, 1.05, -1.05, 1.50, -1.50, 2.10, -2.10, math.Pi,
	}
	gapScales := []float64{1.0, 0.65}

	for _, gs := range gapScales {
		gap := desiredGap * gs
		if gap > maxGap*0.78 {
			gap = maxGap * 0.78
		}
		for _, aOff := range angleOffsets {
			a := baseAngle + aOff
			ux, uz := math.Cos(a), math.Sin(a)

			// Distance from prev center to candidate center along (ux, uz) that produces ~gap edge-to-edge.
			reachX := math.Abs(ux) * (prevHalf.X + candHalfX)
			reachZ := math.Abs(uz) * (prevHalf.Z + candHalfZ)
			centerDist := math.Max(reachX, reachZ) + gap
			if centerDist < 1.8 {
				centerDist = 1.8
			}

			cx, cz := clampCenterXZ(prevC.X+ux*centerDist, prevC.Z+uz*centerDist, candHalfX, candHalfZ, halfW, 0.65)
			cand := makeBoxPlatform(id, cx, nextTopY, cz, wX, thick, dZ, platType, true)

			// Verify non-overlap, headroom clearance, and base-stat reachability from prev.
			if overlapsAny(cand.Bounds, allSoFar, 0.12) {
				continue
			}
			if violatesSpineHeadroom(cand.Bounds, allSoFar) {
				continue
			}
			// Also ensure prev still has clear headroom under cand.
			if !CanReachPlatform3D(prev, cand, halfW, allSoFar) {
				continue
			}
			// Keep horizontal gap readable (avoid nearly identical stacked footprints unless forced).
			if HorizontalEdgeGapXZ(prev.Bounds, cand.Bounds) > maxGap*0.86 {
				continue
			}
			return cand, true
		}
	}

	_ = rng
	return model.Platform3D{}, false
}

// placeConnectedExitPlatform places the summit Exit Platform directly reachable from lastSpine.
func placeConnectedExitPlatform(
	lastSpine model.Platform3D,
	targetX, targetZ, exitTopY, exitSize, halfW float64,
	nextID *int,
) model.Platform3D {
	halfS := exitSize * 0.5
	prevC := lastSpine.Bounds.Center()
	prevHalf := lastSpine.Bounds.HalfSize()

	dy := exitTopY - lastSpine.Bounds.Max.Y
	if dy > 2.20 {
		exitTopY = lastSpine.Bounds.Max.Y + 2.15
		dy = 2.15
	}
	if dy < 0.4 {
		exitTopY = lastSpine.Bounds.Max.Y + 1.4
		dy = 1.4
	}

	maxGap := SafeHorizontalGap3D(dy) * 0.72
	cx, cz := clampCenterXZ(targetX, targetZ, halfS, halfS, halfW, 0.8)

	// Pull exit center closer to lastSpine if edge gap exceeds safe reach.
	cand := makeBoxPlatform(*nextID, cx, exitTopY, cz, exitSize, model.PlatformThickness, exitSize, model.PlatformNormal, true)
	if HorizontalEdgeGapXZ(lastSpine.Bounds, cand.Bounds) > maxGap {
		vx, vz := cx-prevC.X, cz-prevC.Z
		d := math.Hypot(vx, vz)
		if d < 0.01 {
			vx, vz, d = 1, 0, 1
		}
		ux, uz := vx/d, vz/d
		reach := math.Max(math.Abs(ux)*(prevHalf.X+halfS), math.Abs(uz)*(prevHalf.Z+halfS)) + math.Min(2.2, maxGap*0.85)
		cx, cz = clampCenterXZ(prevC.X+ux*reach, prevC.Z+uz*reach, halfS, halfS, halfW, 0.8)
		cand = makeBoxPlatform(*nextID, cx, exitTopY, cz, exitSize, model.PlatformThickness, exitSize, model.PlatformNormal, true)
	}
	*nextID++
	return cand
}

// addParkourArchitecture populates the spacious 48m × 48m shaft with express parkour elements:
// wall-run billboards, smooth climbable pillars, bounce pads, inclined ramps, and crumble shortcuts.
func (g *Generator) addParkourArchitecture(room *model.FloorRoom3D, rng *rand.Rand, nextID *int) {
	floor := room.Floor
	halfW := room.HalfWidth

	// 1. Tall vertical Wall-Run Panels (PlatformWallRun) along shaft walls (Floor 1+).
	wallRunCount := 5
	if floor >= 10 {
		wallRunCount = 7
	}
	if floor >= 40 {
		wallRunCount = 8
	}
	for i := 0; i < wallRunCount; i++ {
		bandY := 14.0 + float64(i)*(74.0/float64(wallRunCount)) + rng.Float64()*5.0
		panelH := 4.2 + rng.Float64()*0.9
		panelLen := 8.5 + rng.Float64()*4.0
		panelThick := 0.55

		side := (i + rng.Intn(4)) % 4
		offset := (rng.Float64()*2.0 - 1.0) * (halfW - panelLen*0.5 - 2.0)
		var cx, cz, wx, dz float64
		switch side {
		case 0: // -X wall
			cx, cz, wx, dz = -halfW+0.55, offset, panelThick, panelLen
		case 1: // +X wall
			cx, cz, wx, dz = halfW-0.55, offset, panelThick, panelLen
		case 2: // -Z wall
			cx, cz, wx, dz = offset, -halfW+0.55, panelLen, panelThick
		default: // +Z wall
			cx, cz, wx, dz = offset, halfW-0.55, panelLen, panelThick
		}

		p := makeBoxPlatform(*nextID, cx, bandY+panelH*0.5, cz, wx, panelH, dz, model.PlatformWallRun, false)
		if !overlapsAny(p.Bounds, room.Platforms, 0.25) && !violatesSpineHeadroom(p.Bounds, room.Platforms) {
			*nextID++
			room.Platforms = append(room.Platforms, p)
		}
	}

	// 2. Smooth Climbable Pillars / Columns (PlatformSolid) for wall-jump, short wall-climb & ledge-grab (Floor 1+).
	pillarCount := 6 + rng.Intn(4)
	for i := 0; i < pillarCount; i++ {
		baseY := 12.0 + float64(i)*(74.0/float64(pillarCount)) + rng.Float64()*5.0
		pillarH := 6.0 + rng.Float64()*5.0
		size := 1.8 + rng.Float64()*0.7

		for try := 0; try < 10; try++ {
			px := (rng.Float64()*2.0 - 1.0) * (halfW - 4.0)
			pz := (rng.Float64()*2.0 - 1.0) * (halfW - 4.0)
			p := makeBoxPlatform(*nextID, px, baseY+pillarH, pz, size, pillarH, size, model.PlatformSolid, false)
			if !overlapsAny(p.Bounds, room.Platforms, 0.65) && !violatesSpineHeadroom(p.Bounds, room.Platforms) {
				*nextID++
				room.Platforms = append(room.Platforms, p)
				break
			}
		}
	}

	// 3. Express Bounce Pads (PlatformBounce) beside mid-tower spine platforms (Floor 5+).
	if floor >= 5 {
		bounceCount := 2
		if floor >= 16 {
			bounceCount = 3
		}
		if floor >= 50 {
			bounceCount = 4
		}
		g.addExpressSidePads(room, rng, nextID, bounceCount, model.PlatformBounce, 20.0, 82.0)
	}

	// 4. Express Crumbling Shortcut Blocks (PlatformCrumble) (Floor 10+, scaling up on Floors 16-100).
	if floor >= 10 {
		crumbleCount := 2
		if floor >= 16 {
			crumbleCount = 3
		}
		if floor >= 35 {
			crumbleCount = 5
		}
		if floor >= 70 {
			crumbleCount = 6
		}
		g.addExpressSidePads(room, rng, nextID, crumbleCount, model.PlatformCrumble, 18.0, 86.0)
	}

	// 5. Express Inclined Ramps (PlatformRamp) (Floor 3+).
	if floor >= 3 {
		rampCount := 2
		if floor >= 20 {
			rampCount = 3
		}
		g.addExpressRamps(room, rng, nextID, rampCount)
	}
}

func (g *Generator) addExpressSidePads(
	room *model.FloorRoom3D,
	rng *rand.Rand,
	nextID *int,
	count int,
	typ model.PlatformType,
	minY, maxY float64,
) {
	halfW := room.HalfWidth
	var candidates []model.Platform3D
	for _, p := range room.Platforms {
		if p.OnMainPath && p.ID != 1 && p.Bounds.Max.Y >= minY && p.Bounds.Max.Y <= maxY {
			candidates = append(candidates, p)
		}
	}
	if len(candidates) == 0 {
		return
	}

	placed := 0
	for attempt := 0; attempt < count*6 && placed < count; attempt++ {
		anchor := candidates[rng.Intn(len(candidates))]
		ac := anchor.Bounds.Center()
		angle := rng.Float64() * 2.0 * math.Pi
		size := 3.0 + rng.Float64()*0.8
		dist := anchor.Bounds.HalfSize().X + size*0.5 + 1.4 + rng.Float64()*1.2
		cx, cz := clampCenterXZ(ac.X+math.Cos(angle)*dist, ac.Z+math.Sin(angle)*dist, size*0.5, size*0.5, halfW, 0.8)
		topY := anchor.Bounds.Max.Y + (rng.Float64()*1.2 - 0.3)

		pad := makeBoxPlatform(*nextID, cx, topY, cz, size, model.PlatformThickness, size, typ, false)
		if typ == model.PlatformBounce {
			pad.BounceFactor = 1.68
		}
		if overlapsAny(pad.Bounds, room.Platforms, 0.35) || violatesSpineHeadroom(pad.Bounds, room.Platforms) {
			continue
		}
		if HorizontalEdgeGapXZ(anchor.Bounds, pad.Bounds) > SafeHorizontalGap3D(math.Max(0, topY-anchor.Bounds.Max.Y))*0.85 {
			continue
		}
		*nextID++
		room.Platforms = append(room.Platforms, pad)
		placed++
	}
}

func (g *Generator) addExpressRamps(room *model.FloorRoom3D, rng *rand.Rand, nextID *int, count int) {
	halfW := room.HalfWidth
	var candidates []model.Platform3D
	for _, p := range room.Platforms {
		if p.OnMainPath && p.ID != 1 && p.Bounds.Max.Y >= 16.0 && p.Bounds.Max.Y <= 80.0 {
			candidates = append(candidates, p)
		}
	}
	if len(candidates) == 0 {
		return
	}

	placed := 0
	for attempt := 0; attempt < count*8 && placed < count; attempt++ {
		anchor := candidates[rng.Intn(len(candidates))]
		ac := anchor.Bounds.Center()
		axis := rng.Intn(4)
		var dir model.Vec3
		var wx, dz float64
		switch axis {
		case 0:
			dir, wx, dz = model.Vec3{X: 1}, 4.8, 3.2
		case 1:
			dir, wx, dz = model.Vec3{X: -1}, 4.8, 3.2
		case 2:
			dir, wx, dz = model.Vec3{Z: 1}, 3.2, 4.8
		default:
			dir, wx, dz = model.Vec3{Z: -1}, 3.2, 4.8
		}
		dist := math.Max(anchor.Bounds.HalfSize().X+wx*0.5, anchor.Bounds.HalfSize().Z+dz*0.5) + 1.3
		cx, cz := clampCenterXZ(ac.X+dir.X*dist, ac.Z+dir.Z*dist, wx*0.5, dz*0.5, halfW, 0.8)
		rampH := 1.65
		topY := anchor.Bounds.Max.Y + rampH

		ramp := makeBoxPlatform(*nextID, cx, topY, cz, wx, rampH, dz, model.PlatformRamp, false)
		ramp.RampDir = dir
		if overlapsAny(ramp.Bounds, room.Platforms, 0.35) || violatesSpineHeadroom(ramp.Bounds, room.Platforms) {
			continue
		}
		if !CanReachPlatform3D(anchor, ramp, halfW, room.Platforms) {
			continue
		}
		*nextID++
		room.Platforms = append(room.Platforms, ramp)
		placed++
	}
}

// addSideAlcoves spawns dedicated stationary safe side decks branching off the climb spine
// at well-spaced heights so the Slot Machine, 2 Loot Chests, and Parkour Idol have
// comfortable, readable homes.
func (g *Generator) addSideAlcoves(room *model.FloorRoom3D, rng *rand.Rand, nextID *int, targetCount int) []model.Platform3D {
	halfW := room.HalfWidth
	var spinePlats []model.Platform3D
	for _, p := range room.Platforms {
		if p.OnMainPath && p.ID != 1 && p.Type != model.PlatformMoving && p.Type != model.PlatformBounce &&
			p.Bounds.Max.Y >= 16.0 && p.Bounds.Max.Y <= 86.0 {
			spinePlats = append(spinePlats, p)
		}
	}
	if len(spinePlats) == 0 {
		return nil
	}

	var alcoves []model.Platform3D
	bandHeight := 70.0 / float64(targetCount)

	for i := 0; i < targetCount; i++ {
		bandLo := 16.0 + float64(i)*bandHeight
		bandHi := bandLo + bandHeight

		// Gather spine anchors within this vertical band.
		var bandAnchors []model.Platform3D
		for _, sp := range spinePlats {
			if sp.Bounds.Max.Y >= bandLo && sp.Bounds.Max.Y <= bandHi {
				bandAnchors = append(bandAnchors, sp)
			}
		}
		if len(bandAnchors) == 0 {
			bandAnchors = spinePlats
		}

		placed := false
		for try := 0; try < 18 && !placed; try++ {
			anchor := bandAnchors[rng.Intn(len(bandAnchors))]
			ac := anchor.Bounds.Center()
			// Make the first alcove a generous welcoming rest deck (6.6m–7.6m) ideal for the Slot Machine.
			size := 4.6 + rng.Float64()*1.6
			if i == 0 && try < 10 {
				size = 6.6 + rng.Float64()*1.0
			}
			angle := rng.Float64() * 2.0 * math.Pi
			gap := 1.1 + rng.Float64()*1.4
			dist := math.Max(anchor.Bounds.HalfSize().X, anchor.Bounds.HalfSize().Z) + size*0.5 + gap
			cx, cz := clampCenterXZ(ac.X+math.Cos(angle)*dist, ac.Z+math.Sin(angle)*dist, size*0.5, size*0.5, halfW, 0.8)
			topY := anchor.Bounds.Max.Y + (rng.Float64()*0.9 - 0.3)

			alc := makeBoxPlatform(*nextID, cx, topY, cz, size, model.PlatformThickness, size, model.PlatformNormal, false)
			if overlapsAny(alc.Bounds, room.Platforms, 0.4) || violatesSpineHeadroom(alc.Bounds, room.Platforms) {
				continue
			}
			// Verify round-trip reachability (spine -> alcove AND alcove -> spine).
			if !CanReachPlatform3D(anchor, alc, halfW, room.Platforms) ||
				!CanReachPlatform3D(alc, anchor, halfW, room.Platforms) {
				continue
			}
			*nextID++
			room.Platforms = append(room.Platforms, alc)
			alcoves = append(alcoves, alc)
			placed = true
		}
	}

	return alcoves
}

// populateInteractables spawns the exact balanced Isaac-style per-floor economy:
//   - EXACTLY 1 Slot Machine (model.SlotsPerFloor) with MaxUses = model.SlotMaxUses (3)
//   - EXACTLY 2 Loot Chests (model.ChestsPerFloor), Rare+ on milestone floors, Super/Ultra Rare on boss floors
//   - EXACTLY 1 Parkour Idol (model.IdolsPerFloor)
//   - Coins (trails & alcove clusters), and NO extra free ItemDrop3D pedestals.
func (g *Generator) populateInteractables(
	room *model.FloorRoom3D,
	alcoves []model.Platform3D,
	exitPlatID int,
	rng *rand.Rand,
	roller model.ItemRoller3D,
) {
	floor := room.Floor
	reachable := ReachablePlatformIDs(room)
	usedPlatIDs := map[int]bool{
		1:          true, // Never spawn interactables on Start platform
		exitPlatID: true, // Keep Exit platform clear for portal entry
	}

	// Build prioritized list of BFS-reachable stationary host platforms (alcoves first, then spine decks).
	var safeHosts []model.Platform3D
	for _, a := range alcoves {
		if reachable[a.ID] && isSafeInteractableHost(a, usedPlatIDs) {
			safeHosts = append(safeHosts, a)
		}
	}
	var spineHosts []model.Platform3D
	for _, p := range room.Platforms {
		if !reachable[p.ID] {
			continue
		}
		if isSafeInteractableHost(p, usedPlatIDs) && p.Bounds.Max.Y >= 12.0 && p.Bounds.Max.Y <= 90.0 {
			already := false
			for _, sh := range safeHosts {
				if sh.ID == p.ID {
					already = true
					break
				}
			}
			if !already {
				spineHosts = append(spineHosts, p)
			}
		}
	}
	rng.Shuffle(len(spineHosts), func(i, j int) {
		spineHosts[i], spineHosts[j] = spineHosts[j], spineHosts[i]
	})
	safeHosts = append(safeHosts, spineHosts...)

	// Fallback pool (any reachable stationary non-start/non-exit platform) so exact counts never fall short.
	for _, p := range room.Platforms {
		if !reachable[p.ID] || !isSafeInteractableHost(p, usedPlatIDs) {
			continue
		}
		already := false
		for _, sh := range safeHosts {
			if sh.ID == p.ID {
				already = true
				break
			}
		}
		if !already {
			safeHosts = append(safeHosts, p)
		}
	}

	pickHost := func(minY, maxY, minWidth float64) (model.Platform3D, bool) {
		for _, h := range safeHosts {
			if usedPlatIDs[h.ID] {
				continue
			}
			sz := h.Bounds.Size()
			if h.Bounds.Max.Y >= minY && h.Bounds.Max.Y <= maxY && sz.X >= minWidth && sz.Z >= minWidth {
				usedPlatIDs[h.ID] = true
				return h, true
			}
		}
		for _, h := range safeHosts {
			if usedPlatIDs[h.ID] {
				continue
			}
			if h.Bounds.Max.Y >= minY && h.Bounds.Max.Y <= maxY {
				usedPlatIDs[h.ID] = true
				return h, true
			}
		}
		for _, h := range safeHosts {
			if !usedPlatIDs[h.ID] {
				usedPlatIDs[h.ID] = true
				return h, true
			}
		}
		return model.Platform3D{}, false
	}

	nextObjID := 1

	// 1. EXACTLY 1 Slot Machine (model.SlotsPerFloor) with MaxUses = model.SlotMaxUses (3)
	// on a comfortable reachable alcove/terrace platform.
	for i := 0; i < model.SlotsPerFloor; i++ {
		host, ok := pickHost(18.0, 74.0, 4.0)
		if !ok {
			break
		}
		hc := host.Bounds.Center()
		room.SlotMachines = append(room.SlotMachines, model.SlotMachine{
			ID:           nextObjID,
			Pos:          model.Vec3{X: hc.X, Y: host.Bounds.Max.Y, Z: hc.Z},
			Yaw:          yawTowardOrigin(hc.X, hc.Z),
			SelectedTier: 0, // starts at 10-coin bet tier (cycles 10/50/100/200/1000)
			MaxUses:      model.SlotMaxUses,
			LeverJiggle:  model.NewJiggleSpring1D(190.0, 6.8, 0.45),
		})
		nextObjID++
	}

	// 2. EXACTLY 2 Loot Chests (model.ChestsPerFloor):
	//    Guaranteed Rare+ on milestone floors (every 10 floors), Super/Ultra Rare on boss floors.
	primaryMinRarity := model.RarityCommon
	if room.IsBossFloor {
		if floor <= 40 {
			primaryMinRarity = model.RaritySuperRare
		} else {
			primaryMinRarity = model.RarityUltraRare
		}
	} else if floor%10 == 0 {
		primaryMinRarity = model.RarityRare
	}

	for i := 0; i < model.ChestsPerFloor; i++ {
		minY, maxY := 20.0, 56.0
		if i == 1 {
			minY, maxY = 52.0, 88.0
		}
		host, ok := pickHost(minY, maxY, 3.0)
		if !ok {
			break
		}
		hc := host.Bounds.Center()
		minR := model.RarityCommon
		if i == 0 {
			minR = primaryMinRarity
		}
		chest := model.LootChest{
			ID:                  nextObjID,
			Pos:                 model.Vec3{X: hc.X, Y: host.Bounds.Max.Y, Z: hc.Z},
			Yaw:                 yawTowardOrigin(hc.X, hc.Z),
			GuaranteedMinRarity: minR,
			LidJiggle:           model.NewJiggleSpring1D(150.0, 6.2, 0.40),
		}
		if roller != nil {
			itemID, rarity := roller.RollDrop(floor, 0.0, minR, rng)
			if itemID != "" {
				chest.SpawnedItem = itemID
				chest.SpawnedRarity = rarity
				chest.HasSpawnedItem = true
			}
		}
		room.Chests = append(room.Chests, chest)
		nextObjID++
	}

	// 3. EXACTLY 1 Parkour Idol / Totem (model.IdolsPerFloor) on a reachable platform.
	for i := 0; i < model.IdolsPerFloor; i++ {
		host, ok := pickHost(22.0, 80.0, 2.6)
		if !ok {
			break
		}
		hc := host.Bounds.Center()
		room.Idols = append(room.Idols, model.ParkourIdol{
			ID:        nextObjID,
			Pos:       model.Vec3{X: hc.X, Y: host.Bounds.Max.Y, Z: hc.Z},
			Yaw:       yawTowardOrigin(hc.X, hc.Z),
			BobJiggle: model.NewJiggleSpring(75.0, 4.2, 0.35),
			BobPhase:  rng.Float64() * 2.0 * math.Pi,
		})
		nextObjID++
	}

	// 4. Coin trails along parkour spine jumps & coin clusters on alcoves.
	g.populateCoins(room, alcoves, rng, &nextObjID)
}

func (g *Generator) populateCoins(room *model.FloorRoom3D, alcoves []model.Platform3D, rng *rand.Rand, nextID *int) {
	floor := room.Floor
	halfW := room.HalfWidth
	baseVal := 5 + (floor-1)/5 // 5 on F1 -> 24 on F100

	// Collect ordered spine platforms above start.
	var spine []model.Platform3D
	for _, p := range room.Platforms {
		if p.OnMainPath && p.ID != 1 && p.Bounds.Max.Y >= 3.0 && p.Bounds.Max.Y <= 95.0 {
			spine = append(spine, p)
		}
	}

	coinLimit := 18 + rng.Intn(8) // 18..25 coins per floor
	phaseIdx := 0

	// Spawn 3-coin jump arcs between every few spine platforms.
	if len(spine) >= 3 {
		stride := len(spine) / 5
		if stride < 2 {
			stride = 2
		}
		for i := 1; i+1 < len(spine) && len(room.Coins) < coinLimit-6; i += stride {
			a := spine[i].Bounds.Center()
			b := spine[i+1].Bounds.Center()
			aY := spine[i].Bounds.Max.Y + 0.9
			bY := spine[i+1].Bounds.Max.Y + 0.9

			for k := 0; k < 3; k++ {
				t := 0.20 + float64(k)*0.30
				cx := clampFloat(a.X+(b.X-a.X)*t, -halfW+0.9, halfW-0.9)
				cz := clampFloat(a.Z+(b.Z-a.Z)*t, -halfW+0.9, halfW-0.9)
				// Parabolic arc height peaking mid-jump.
				arc := 4.0 * t * (1.0 - t) * 1.15
				cy := clampFloat(aY+(bY-aY)*t+arc, 1.0, room.Height-1.2)

				room.Coins = append(room.Coins, model.CoinDrop{
					ID:        *nextID,
					Pos:       model.Vec3{X: cx, Y: cy, Z: cz},
					Value:     baseVal,
					SpinPhase: float64(phaseIdx) * 0.45,
				})
				*nextID++
				phaseIdx++
			}
		}
	}

	// Rewarding coin clusters around side-route alcoves (+50% value bonus).
	alcoveVal := int(math.Round(float64(baseVal) * 1.5))
	for _, alc := range alcoves {
		if len(room.Coins) >= coinLimit {
			break
		}
		ac := alc.Bounds.Center()
		r := math.Min(alc.Bounds.HalfSize().X, alc.Bounds.HalfSize().Z) * 0.55
		for k := 0; k < 3 && len(room.Coins) < coinLimit; k++ {
			ang := float64(k) * (2.0 * math.Pi / 3.0)
			cx := clampFloat(ac.X+math.Cos(ang)*r, -halfW+0.9, halfW-0.9)
			cz := clampFloat(ac.Z+math.Sin(ang)*r, -halfW+0.9, halfW-0.9)
			cy := clampFloat(alc.Bounds.Max.Y+0.95, 1.0, room.Height-1.2)
			room.Coins = append(room.Coins, model.CoinDrop{
				ID:        *nextID,
				Pos:       model.Vec3{X: cx, Y: cy, Z: cz},
				Value:     alcoveVal,
				SpinPhase: float64(phaseIdx) * 0.45,
			})
			*nextID++
			phaseIdx++
		}
	}
}

// populateEnemies spawns Grounded enemies on stationary non-start platforms and Flying enemies
// hovering in open 3D air with safe spacing and progressive floor scaling:
//   - Floors 1-15: 2-3 enemies max for relaxed, Isaac-like exploration pacing
//   - Floors 16-100: progressive ramp up to 12-14 enemies with denser combos.
func (g *Generator) populateEnemies(room *model.FloorRoom3D, exitPlatID int, rng *rand.Rand, isBossFloor bool) {
	floor := room.Floor
	halfW := room.HalfWidth

	// Total enemy count scales cleanly with floor depth.
	var total int
	if isBossFloor {
		// Boss floors focus on the Boss3D, with 2-4 supporting guards/fliers.
		total = 2 + floor/40
		if total > 4 {
			total = 4
		}
	} else if floor <= 15 {
		// Early floors (1-15): 2 enemies on Floors 1-7, 3 enemies on Floors 8-15.
		total = 2
		if floor >= 8 {
			total = 3
		}
	} else {
		// Floors 16-100: smooth ramp from 4 up to 14.
		total = 4 + int(math.Round(float64(floor-16)*(10.0/84.0)))
		if total > 14 {
			total = 14
		}
	}

	// Determine unlocked archetypes by floor progression.
	groundedPool := []model.EnemyType{model.EnemyCharger}
	if floor >= 21 {
		groundedPool = append(groundedPool, model.EnemyCrusher)
	}
	if floor >= 31 {
		groundedPool = append(groundedPool, model.EnemyBulwark)
	}

	var flyingPool []model.EnemyType
	if floor >= 11 {
		flyingPool = append(flyingPool, model.EnemyWindImp)
	}
	if floor >= 26 {
		flyingPool = append(flyingPool, model.EnemyDrone)
	}
	if floor >= 51 {
		flyingPool = append(flyingPool, model.EnemyWraith)
	}

	// Split grounded vs flying (~55% / ~45% once flying enemies unlock).
	flyingCount := 0
	if len(flyingPool) > 0 {
		flyingCount = int(math.Round(float64(total) * 0.45))
		if flyingCount < 1 {
			flyingCount = 1
		}
		if flyingCount >= total && total > 1 {
			flyingCount = total - 1
		}
	}
	groundedCount := total - flyingCount

	// Gather eligible stationary platforms for grounded enemies:
	// NEVER start platform, NEVER exit platform, NEVER moving/crumble/bounce/wallrun/ramp, NEVER below Y=12m.
	var groundedHosts []model.Platform3D
	for _, p := range room.Platforms {
		if p.ID == 1 || p.ID == exitPlatID {
			continue
		}
		if p.Type != model.PlatformNormal && p.Type != model.PlatformSolid && p.Type != model.PlatformIce {
			continue
		}
		if p.Bounds.Max.Y < 12.0 || p.Bounds.Max.Y > 92.0 {
			continue
		}
		sz := p.Bounds.Size()
		if sz.X < 2.6 || sz.Z < 2.6 {
			continue
		}
		// Keep Slot Machines, Chests, and Idols peaceful.
		if hasAnyInteractableOnPlatform(room, p) {
			continue
		}
		groundedHosts = append(groundedHosts, p)
	}
	rng.Shuffle(len(groundedHosts), func(i, j int) {
		groundedHosts[i], groundedHosts[j] = groundedHosts[j], groundedHosts[i]
	})

	nextEnemyID := 1

	// 1. Spawn Grounded Enemies.
	for i := 0; i < groundedCount && i < len(groundedHosts); i++ {
		host := groundedHosts[i]
		eType := groundedPool[rng.Intn(len(groundedPool))]
		enemy := makeEnemy3D(nextEnemyID, eType, floor, host.ID, model.Vec3{})

		// Position safely inside the platform's XZ footprint with edge margin.
		hc := host.Bounds.Center()
		maxOffX := math.Max(0, host.Bounds.HalfSize().X-enemy.Radius-0.35)
		maxOffZ := math.Max(0, host.Bounds.HalfSize().Z-enemy.Radius-0.35)
		px := hc.X + (rng.Float64()*2.0-1.0)*maxOffX*0.5
		pz := hc.Z + (rng.Float64()*2.0-1.0)*maxOffZ*0.5
		pos := model.Vec3{X: px, Y: host.Bounds.Max.Y, Z: pz}

		enemy.Pos = pos
		enemy.HomePos = pos
		enemy.TargetPos = pos
		enemy.Yaw = yawTowardOrigin(px, pz)

		room.Enemies = append(room.Enemies, enemy)
		nextEnemyID++
	}

	// 2. Spawn Flying Enemies hovering in open 3D air with safe clearance & spacing.
	var flyingPositions []model.Vec3
	for i := 0; i < flyingCount; i++ {
		eType := flyingPool[rng.Intn(len(flyingPool))]
		enemy := makeEnemy3D(nextEnemyID, eType, floor, -1, model.Vec3{})

		// Spread vertical bands across [16m, 88m].
		bandLo := 16.0 + float64(i)*(72.0/float64(flyingCount))
		bandHi := bandLo + (72.0 / float64(flyingCount))
		if bandHi > 89.0 {
			bandHi = 89.0
		}

		placed := false
		for try := 0; try < 28; try++ {
			fx := (rng.Float64()*2.0 - 1.0) * (halfW - 2.4)
			fz := (rng.Float64()*2.0 - 1.0) * (halfW - 2.4)
			fy := bandLo + rng.Float64()*math.Max(1.0, bandHi-bandLo)
			candPos := model.Vec3{X: fx, Y: fy, Z: fz}

			// Keep clear of all platforms (expanded by enemy radius + 0.75m).
			candBox := model.AABB3FromFootPos(candPos, enemy.Radius+0.75, enemy.Height+0.6)
			if overlapsAny(candBox, room.Platforms, 0.0) {
				continue
			}
			// Maintain safe 3D spacing (>= 4.5m) from other flying enemies.
			tooClose := false
			for _, fp := range flyingPositions {
				if candPos.Dist(fp) < 4.5 {
					tooClose = true
					break
				}
			}
			if tooClose {
				continue
			}

			enemy.Pos = candPos
			enemy.HomePos = candPos
			enemy.TargetPos = candPos
			enemy.Yaw = yawTowardOrigin(fx, fz)

			room.Enemies = append(room.Enemies, enemy)
			flyingPositions = append(flyingPositions, candPos)
			nextEnemyID++
			placed = true
			break
		}
		_ = placed
	}
}

func makeEnemy3D(id int, typ model.EnemyType, floor int, platID int, pos model.Vec3) model.Enemy3D {
	var baseHP, radius, height, damage, kb float64
	var baseCoins int

	switch typ {
	case model.EnemyCharger:
		baseHP, radius, height, damage, kb, baseCoins = 55, 0.55, 1.65, 14, 15.0, 10
	case model.EnemyCrusher:
		baseHP, radius, height, damage, kb, baseCoins = 110, 0.72, 2.10, 22, 16.0, 18
	case model.EnemyBulwark:
		baseHP, radius, height, damage, kb, baseCoins = 135, 0.68, 1.95, 18, 18.5, 22
	case model.EnemyWindImp:
		baseHP, radius, height, damage, kb, baseCoins = 45, 0.52, 1.20, 8, 16.0, 12
	case model.EnemyDrone:
		baseHP, radius, height, damage, kb, baseCoins = 65, 0.58, 1.30, 16, 14.0, 15
	case model.EnemyWraith:
		baseHP, radius, height, damage, kb, baseCoins = 95, 0.62, 1.70, 12, 15.0, 24
	default:
		baseHP, radius, height, damage, kb, baseCoins = 55, 0.55, 1.65, 14, 15.0, 10
	}

	hpScale := 1.0 + 0.045*float64(floor-1)
	coinScale := 1.0 + 0.04*float64(floor-1)
	maxHP := math.Round(baseHP * hpScale)
	coins := int(math.Round(float64(baseCoins) * coinScale))

	return model.Enemy3D{
		ID:           id,
		Type:         typ,
		Flying:       typ.IsFlying(),
		Pos:          pos,
		HomePos:      pos,
		TargetPos:    pos,
		Radius:       radius,
		Height:       height,
		HP:           maxHP,
		MaxHP:        maxHP,
		State:        model.EnemyPatrol,
		KnockbackPow: kb,
		Damage:       damage,
		Alive:        true,
		PlatformID:   platID,
		Jiggle:       model.NewJiggleSpring(160.0, 8.0, 0.38),
		CoinReward:   coins,
	}
}

// repairReachability connects the highest reachable platform in room directly to the
// exit platform using clean base-stat stepping blocks. Used only as a defensive fallback.
func repairReachability(room *model.FloorRoom3D) {
	if room == nil || len(room.Platforms) == 0 {
		return
	}
	reachable := ReachablePlatformIDs(room)
	var best model.Platform3D
	found := false
	maxID := 0
	for _, p := range room.Platforms {
		if p.ID > maxID {
			maxID = p.ID
		}
		if reachable[p.ID] {
			if !found || p.Bounds.Max.Y > best.Bounds.Max.Y {
				best = p
				found = true
			}
		}
	}
	if !found {
		return
	}

	nextID := maxID + 1
	targetX := room.ExitPortal.Pos.X
	targetZ := room.ExitPortal.Pos.Z
	targetY := room.ExitPortal.Pos.Y - 1.4
	halfW := room.HalfWidth
	if halfW <= 0 {
		halfW = model.RoomHalfWidth
	}

	cur := best
	for guard := 0; guard < 120 && !CanReachExitPortal(cur, room.ExitPortal); guard++ {
		curC := cur.Bounds.Center()
		dy := math.Min(1.95, targetY-cur.Bounds.Max.Y)
		if dy < 0 {
			dy = math.Max(-1.95, targetY-cur.Bounds.Max.Y)
		}
		vx, vz := targetX-curC.X, targetZ-curC.Z
		dist := math.Hypot(vx, vz)
		stepXZ := math.Min(dist, 3.0)
		var nx, nz float64
		if dist > 0.01 {
			nx = curC.X + (vx/dist)*stepXZ
			nz = curC.Z + (vz/dist)*stepXZ
		} else {
			nx, nz = curC.X, curC.Z
		}
		nx, nz = clampCenterXZ(nx, nz, 2.0, 2.0, halfW, 0.6)
		nextPlat := makeBoxPlatform(nextID, nx, cur.Bounds.Max.Y+dy, nz, 4.0, model.PlatformThickness, 4.0, model.PlatformNormal, true)
		nextID++
		room.Platforms = append(room.Platforms, nextPlat)
		cur = nextPlat
	}
}

// --- Shared Geometry & Placement Helpers ---

func makeBoxPlatform(
	id int,
	centerX, topY, centerZ float64,
	widthX, thicknessY, depthZ float64,
	typ model.PlatformType,
	onMain bool,
) model.Platform3D {
	halfX := widthX * 0.5
	halfZ := depthZ * 0.5
	bounds := model.AABB3{
		Min: model.Vec3{X: centerX - halfX, Y: topY - thicknessY, Z: centerZ - halfZ},
		Max: model.Vec3{X: centerX + halfX, Y: topY, Z: centerZ + halfZ},
	}
	center := bounds.Center()
	jiggle := model.NewJiggleSpring1D(280.0, 18.0, 0.10)
	bounceFactor := 0.0
	if typ == model.PlatformBounce {
		jiggle = model.NewJiggleSpring1D(220.0, 7.5, 0.42)
		bounceFactor = 1.65
	}
	return model.Platform3D{
		ID:           id,
		Bounds:       bounds,
		Type:         typ,
		OriginCenter: center,
		PrevCenter:   center,
		BounceFactor: bounceFactor,
		OnMainPath:   onMain,
		Jiggle:       jiggle,
	}
}

func configureMovingPlatform(p *model.Platform3D, halfW float64, rng *rand.Rand) {
	axis := model.Vec3{X: 1}
	if rng.Intn(2) == 0 {
		axis = model.Vec3{Z: 1}
	}
	amp := 1.8 + rng.Float64()*1.8
	amp = clampMoveAmp(p.OriginCenter, p.Bounds.HalfSize(), axis, amp, halfW)
	if amp < 0.8 {
		// Try the perpendicular horizontal axis if near a wall.
		if axis.X != 0 {
			axis = model.Vec3{Z: 1}
		} else {
			axis = model.Vec3{X: 1}
		}
		amp = clampMoveAmp(p.OriginCenter, p.Bounds.HalfSize(), axis, 2.2, halfW)
	}
	if amp < 0.6 {
		// Too cramped to oscillate safely — convert back to PlatformNormal.
		p.Type = model.PlatformNormal
		p.MoveAxis = model.Vec3Zero()
		p.MoveAmp = 0
		p.MoveSpeed = 0
		return
	}
	p.MoveAxis = axis
	p.MoveAmp = amp
	p.MoveSpeed = 1.6 + rng.Float64()*1.1
	p.MovePhase = rng.Float64() * 2.0 * math.Pi
}

func clampMoveAmp(origin, halfSize, axis model.Vec3, desiredAmp, halfW float64) float64 {
	const wallMargin = 0.5
	limit := desiredAmp
	if axis.X != 0 {
		maxPos := (halfW - wallMargin - halfSize.X) - origin.X
		maxNeg := origin.X - (-halfW + wallMargin + halfSize.X)
		avail := math.Min(maxPos, maxNeg)
		if avail < limit {
			limit = avail
		}
	}
	if axis.Z != 0 {
		maxPos := (halfW - wallMargin - halfSize.Z) - origin.Z
		maxNeg := origin.Z - (-halfW + wallMargin + halfSize.Z)
		avail := math.Min(maxPos, maxNeg)
		if avail < limit {
			limit = avail
		}
	}
	if limit < 0 {
		return 0
	}
	return limit
}

func clampCenterXZ(x, z, halfX, halfZ, halfW, margin float64) (float64, float64) {
	limX := halfW - margin - halfX
	limZ := halfW - margin - halfZ
	if limX < 0 {
		limX = 0
	}
	if limZ < 0 {
		limZ = 0
	}
	return clampFloat(x, -limX, limX), clampFloat(z, -limZ, limZ)
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func normalizeHoriz(x, z float64) model.Vec3 {
	l := math.Hypot(x, z)
	if l < 1e-6 {
		return model.Vec3{Z: -1}
	}
	return model.Vec3{X: x / l, Z: z / l}
}

func yawTowardOrigin(x, z float64) float64 {
	// ForwardFromYaw(yaw) = (sin(yaw), 0, -cos(yaw)); point toward (-x, -z).
	return math.Atan2(-x, z)
}

func overlapsAny(box model.AABB3, platforms []model.Platform3D, pad float64) bool {
	expanded := box.Expand(pad)
	for _, p := range platforms {
		if expanded.Intersects(p.Bounds) {
			return true
		}
	}
	return false
}

func violatesSpineHeadroom(box model.AABB3, platforms []model.Platform3D) bool {
	for _, p := range platforms {
		if !p.OnMainPath || !isStandablePlatform(p) {
			continue
		}
		inset := 0.25
		sz := p.Bounds.Size()
		if sz.X <= 0.9 || sz.Z <= 0.9 {
			inset = 0.05
		}
		head := model.AABB3{
			Min: model.Vec3{X: p.Bounds.Min.X + inset, Y: p.Bounds.Max.Y + 0.05, Z: p.Bounds.Min.Z + inset},
			Max: model.Vec3{X: p.Bounds.Max.X - inset, Y: p.Bounds.Max.Y + MinHeadroomMeters, Z: p.Bounds.Max.Z - inset},
		}
		if box.Intersects(head) {
			return true
		}
	}
	return false
}

func isSafeInteractableHost(p model.Platform3D, used map[int]bool) bool {
	if used[p.ID] {
		return false
	}
	if p.Type != model.PlatformNormal && p.Type != model.PlatformSolid && p.Type != model.PlatformIce {
		return false
	}
	sz := p.Bounds.Size()
	return sz.X >= 2.6 && sz.Z >= 2.6
}

func hasSlotOrChestOnPlatform(room *model.FloorRoom3D, p model.Platform3D) bool {
	check := func(pos model.Vec3) bool {
		return PointToAABBEdgeGapXZ(pos, p.Bounds) <= 0.4 && math.Abs(pos.Y-p.Bounds.Max.Y) <= 0.6
	}
	for _, s := range room.SlotMachines {
		if check(s.Pos) {
			return true
		}
	}
	for _, c := range room.Chests {
		if check(c.Pos) {
			return true
		}
	}
	return false
}
