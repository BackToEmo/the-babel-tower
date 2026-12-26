package worldgen

import (
	"math"
	"math/rand"

	"the-babel-tower/internal/model"
)

// populateObstacles spawns diverse 3D kinetic parkour obstacles and environmental aids
// (Pendulums, Sweepers, Laser Gates, Thermal Updrafts, and Repulsor Bumpers) scaled
// smoothly with floor depth. Never places damaging/blocking obstacles on the Start
// Platform (Y < 10m), on interactable host platforms, or overlapping ExitPortal.
func (g *Generator) populateObstacles(room *model.FloorRoom3D, exitPlatID int, rng *rand.Rand, isBossFloor bool) {
	floor := room.Floor
	halfW := room.HalfWidth
	progress := float64(floor-1) / float64(model.TotalFloors-1) // 0.0 .. 1.0

	// Scale target obstacle count smoothly from 2-3 (Floors 1-10) up to 10-14 (Floors 80-100).
	var targetCount int
	if isBossFloor {
		// Boss floors: 4 on F20, 5 on F40, 6 on F60, 7 on F80, 8 on F100.
		targetCount = 3 + floor/20
	} else if floor <= 10 {
		// Floors 1-5: 2 obstacles; Floors 6-10: 3 obstacles.
		targetCount = 2 + (floor-1)/5
	} else {
		// Floors 11-100: smooth ramp from 3-4 up to 10-14 on Floors 80-100.
		base := 3.0 + float64(floor-10)*(10.2/90.0)
		targetCount = int(math.Round(base))
		if floor >= 80 && targetCount < 10 {
			targetCount = 10
		}
		if targetCount > 14 {
			targetCount = 14
		}
	}

	// Categorize eligible host platforms (strictly Y >= 12m, never start, never exit,
	// never hosting Slot Machine / Loot Chest / Parkour Idol).
	var wideHosts []model.Platform3D   // ideal for Sweepers (min dim >= 5.0m)
	var bridgeHosts []model.Platform3D // ideal for Laser Gates & Pendulums (elongated or medium)
	var mediumHosts []model.Platform3D // general spine/side hosts for Pendulums, Laser Gates, Bumpers

	for _, p := range room.Platforms {
		if p.ID == 1 || p.ID == exitPlatID {
			continue
		}
		if p.Type != model.PlatformNormal && p.Type != model.PlatformSolid && p.Type != model.PlatformIce {
			continue
		}
		if p.Bounds.Max.Y < 12.0 || p.Bounds.Max.Y > 88.0 {
			continue
		}
		// Keep a generous safety margin away from the ExitPortal.
		if p.Bounds.Center().Dist(room.ExitPortal.Pos) < room.ExitPortal.Radius+5.0 {
			continue
		}
		if hasAnyInteractableOnPlatform(room, p) {
			continue
		}
		sz := p.Bounds.Size()
		if sz.X < 1.7 || sz.Z < 1.7 {
			continue
		}
		// Skip tall narrow cover pillars (height >= 3.0m) as sweeper/gate hosts.
		if p.Type == model.PlatformSolid && sz.Y >= 3.0 {
			continue
		}

		minDim := math.Min(sz.X, sz.Z)
		maxDim := math.Max(sz.X, sz.Z)
		if minDim >= 5.0 {
			wideHosts = append(wideHosts, p)
		}
		if maxDim/math.Max(0.1, minDim) >= 1.8 && minDim <= 3.0 {
			bridgeHosts = append(bridgeHosts, p)
		}
		mediumHosts = append(mediumHosts, p)
	}

	shufflePlats := func(list []model.Platform3D) {
		rng.Shuffle(len(list), func(i, j int) {
			list[i], list[j] = list[j], list[i]
		})
	}
	shufflePlats(wideHosts)
	shufflePlats(bridgeHosts)
	shufflePlats(mediumHosts)

	usedHostIDs := make(map[int]bool)
	nextObsID := 1

	isClearOfExitAndStart := func(pos model.Vec3, extraMargin float64) bool {
		if pos.Y < 10.5 || pos.Y > room.Height-1.5 {
			return false
		}
		if math.Abs(pos.X) > halfW-0.8 || math.Abs(pos.Z) > halfW-0.8 {
			return false
		}
		if pos.Dist(room.ExitPortal.Pos) < room.ExitPortal.Radius+4.2+extraMargin {
			return false
		}
		for _, existing := range room.Obstacles {
			if existing.Anchor.Dist(pos) < 4.2 {
				return false
			}
		}
		return true
	}

	pickUnusedHost := func(lists ...[]model.Platform3D) (model.Platform3D, bool) {
		for _, list := range lists {
			for _, p := range list {
				if !usedHostIDs[p.ID] {
					return p, true
				}
			}
		}
		return model.Platform3D{}, false
	}

	tryPlaceType := func(obsType model.ObstacleType) bool {
		switch obsType {
		case model.ObstacleSweeper:
			host, ok := pickUnusedHost(wideHosts, mediumHosts)
			if !ok {
				return false
			}
			sz := host.Bounds.Size()
			minDim := math.Min(sz.X, sz.Z)
			if minDim < 3.6 {
				return false
			}
			hc := host.Bounds.Center()
			barHalfLen := clampFloat(minDim*0.44, 1.8, 3.8)
			// Alternate between low jump-over sweepers (0.88m) and mid jump-or-slide sweepers (1.32m).
			barHeight := 0.88
			if rng.Intn(2) == 0 {
				barHeight = 1.32
			}
			anchor := model.Vec3{X: hc.X, Y: host.Bounds.Max.Y + barHeight, Z: hc.Z}
			if !isClearOfExitAndStart(anchor, barHalfLen*0.35) {
				return false
			}
			dirSign := 1.0
			if rng.Intn(2) == 0 {
				dirSign = -1.0
			}
			obs := model.Obstacle3D{
				ID:     nextObsID,
				Type:   model.ObstacleSweeper,
				Anchor: anchor,
				Pos:    anchor,
				Size:   model.Vec3{X: barHalfLen, Y: 0.14, Z: 0.18},
				Axis:   model.Vec3{Y: 1},
				Phase:  rng.Float64() * 2.0 * math.Pi,
				Speed:  (1.15 + 0.85*progress) * dirSign,
				Active: true,
				Jiggle: model.NewJiggleSpring1D(180.0, 9.0, 0.30),
			}
			room.Obstacles = append(room.Obstacles, obs)
			usedHostIDs[host.ID] = true
			nextObsID++
			return true

		case model.ObstaclePendulum:
			host, ok := pickUnusedHost(bridgeHosts, mediumHosts, wideHosts)
			if !ok {
				return false
			}
			hc := host.Bounds.Center()
			sz := host.Bounds.Size()
			rodLen := 3.6 + rng.Float64()*0.8
			anchorY := host.Bounds.Max.Y + rodLen + 0.95
			if anchorY > room.Height-2.0 {
				return false
			}
			anchor := model.Vec3{X: hc.X, Y: anchorY, Z: hc.Z}
			bobRest := model.Vec3{X: hc.X, Y: host.Bounds.Max.Y + 0.95, Z: hc.Z}
			if !isClearOfExitAndStart(bobRest, 1.2) {
				return false
			}
			// Swing perpendicular to the platform's longer axis so the player times the crossing.
			swingAxis := model.Vec3{X: 1}
			if sz.X >= sz.Z {
				swingAxis = model.Vec3{Z: 1}
			}
			amp := 0.72 + 0.25*progress
			phase := rng.Float64() * 2.0 * math.Pi
			ang := amp * math.Sin(phase)
			bobPos := model.Vec3{
				X: clampFloat(anchor.X+swingAxis.X*math.Sin(ang)*rodLen, -halfW+1.0, halfW-1.0),
				Y: anchor.Y - math.Cos(ang)*rodLen,
				Z: clampFloat(anchor.Z+swingAxis.Z*math.Sin(ang)*rodLen, -halfW+1.0, halfW-1.0),
			}
			obs := model.Obstacle3D{
				ID:        nextObsID,
				Type:      model.ObstaclePendulum,
				Anchor:    anchor,
				Pos:       bobPos,
				Size:      model.Vec3{X: 0.78, Y: rodLen, Z: 0.78},
				Axis:      swingAxis,
				Phase:     phase,
				Speed:     1.45 + 0.75*progress,
				Amplitude: amp,
				Active:    true,
				Jiggle:    model.NewJiggleSpring1D(160.0, 8.0, 0.35),
			}
			room.Obstacles = append(room.Obstacles, obs)
			usedHostIDs[host.ID] = true
			nextObsID++
			return true

		case model.ObstacleLaserGate:
			host, ok := pickUnusedHost(bridgeHosts, mediumHosts, wideHosts)
			if !ok {
				return false
			}
			hc := host.Bounds.Center()
			sz := host.Bounds.Size()
			// Span beam across the narrower width of the platform (perpendicular to bridge travel).
			var beamAxis model.Vec3
			var halfSpan float64
			if sz.X >= sz.Z {
				beamAxis = model.Vec3{Z: 1}
				halfSpan = clampFloat(sz.Z*0.48, 1.0, 2.6)
			} else {
				beamAxis = model.Vec3{X: 1}
				halfSpan = clampFloat(sz.X*0.48, 1.0, 2.6)
			}
			anchor := model.Vec3{X: hc.X, Y: host.Bounds.Max.Y + 1.15, Z: hc.Z}
			if !isClearOfExitAndStart(anchor, halfSpan*0.4) {
				return false
			}
			obs := model.Obstacle3D{
				ID:           nextObsID,
				Type:         model.ObstacleLaserGate,
				Anchor:       anchor,
				Pos:          anchor,
				Size:         model.Vec3{X: halfSpan, Y: 0.95, Z: 0.18},
				Axis:         beamAxis,
				Speed:        1.0 + 0.25*progress,
				CycleTimer:   rng.Float64() * 4.8,
				Active:       false,
				Telegraphing: false,
				Jiggle:       model.NewJiggleSpring1D(170.0, 8.5, 0.25),
			}
			room.Obstacles = append(room.Obstacles, obs)
			usedHostIDs[host.ID] = true
			nextObsID++
			return true

		case model.ObstacleUpdraft:
			// Thermal air geyser column lifting the player upward to higher ledges/shortcuts!
			for try := 0; try < 18; try++ {
				radius := 1.85 + rng.Float64()*0.55
				height := 9.5 + rng.Float64()*4.5
				var ax, ay, az float64
				if len(mediumHosts) > 0 && try < 12 {
					ref := mediumHosts[rng.Intn(len(mediumHosts))]
					rc := ref.Bounds.Center()
					ang := rng.Float64() * 2.0 * math.Pi
					dist := math.Max(ref.Bounds.HalfSize().X, ref.Bounds.HalfSize().Z) + radius + 1.4
					ax, az = clampCenterXZ(rc.X+math.Cos(ang)*dist, rc.Z+math.Sin(ang)*dist, radius, radius, halfW, 1.0)
					ay = clampFloat(ref.Bounds.Max.Y-0.5, 11.5, room.Height-height-2.5)
				} else {
					ax = (rng.Float64()*2.0 - 1.0) * (halfW - radius - 2.0)
					az = (rng.Float64()*2.0 - 1.0) * (halfW - radius - 2.0)
					ay = 14.0 + rng.Float64()*math.Max(1.0, room.Height-height-20.0)
				}
				anchor := model.Vec3{X: ax, Y: ay, Z: az}
				if !isClearOfExitAndStart(anchor, radius) {
					continue
				}
				// Ensure the base of the updraft isn't embedded inside a solid platform.
				baseBox := model.AABB3FromFootPos(anchor, radius*0.65, 2.0)
				if overlapsAny(baseBox, room.Platforms, 0.0) {
					continue
				}
				obs := model.Obstacle3D{
					ID:     nextObsID,
					Type:   model.ObstacleUpdraft,
					Anchor: anchor,
					Pos:    anchor,
					Size:   model.Vec3{X: radius, Y: height, Z: radius},
					Axis:   model.Vec3{Y: 1},
					Phase:  rng.Float64() * 2.0 * math.Pi,
					Speed:  28.0 + rng.Float64()*6.0,
					Active: true,
					Jiggle: model.NewJiggleSpring1D(120.0, 6.0, 0.30),
				}
				room.Obstacles = append(room.Obstacles, obs)
				nextObsID++
				return true
			}
			return false

		case model.ObstacleBumper:
			// Floating energy repulsor orb positioned near jumps or platform flanks.
			for try := 0; try < 18; try++ {
				radius := 0.72 + rng.Float64()*0.18
				var bx, by, bz float64
				if len(mediumHosts) > 0 && try < 14 {
					ref := mediumHosts[rng.Intn(len(mediumHosts))]
					rc := ref.Bounds.Center()
					ang := rng.Float64() * 2.0 * math.Pi
					dist := math.Max(ref.Bounds.HalfSize().X, ref.Bounds.HalfSize().Z) + radius + 1.2 + rng.Float64()*1.5
					bx, bz = clampCenterXZ(rc.X+math.Cos(ang)*dist, rc.Z+math.Sin(ang)*dist, radius, radius, halfW, 1.2)
					by = clampFloat(ref.Bounds.Max.Y+1.4+rng.Float64()*1.2, 12.0, room.Height-5.0)
				} else {
					bx = (rng.Float64()*2.0 - 1.0) * (halfW - 3.0)
					bz = (rng.Float64()*2.0 - 1.0) * (halfW - 3.0)
					by = 15.0 + rng.Float64()*70.0
				}
				anchor := model.Vec3{X: bx, Y: by, Z: bz}
				if !isClearOfExitAndStart(anchor, radius) {
					continue
				}
				orbBox := model.AABB3{
					Min: model.Vec3{X: bx - radius - 0.3, Y: by - radius - 0.3, Z: bz - radius - 0.3},
					Max: model.Vec3{X: bx + radius + 0.3, Y: by + radius + 0.3, Z: bz + radius + 0.3},
				}
				if overlapsAny(orbBox, room.Platforms, 0.0) {
					continue
				}
				obs := model.Obstacle3D{
					ID:        nextObsID,
					Type:      model.ObstacleBumper,
					Anchor:    anchor,
					Pos:       anchor,
					Size:      model.Vec3{X: radius, Y: radius, Z: radius},
					Axis:      model.Vec3{Y: 1},
					Phase:     rng.Float64() * 2.0 * math.Pi,
					Speed:     2.0 + rng.Float64()*0.8,
					Amplitude: 0.28,
					Active:    true,
					Jiggle:    model.NewJiggleSpring1D(210.0, 7.5, 0.45),
				}
				room.Obstacles = append(room.Obstacles, obs)
				nextObsID++
				return true
			}
			return false
		}
		return false
	}

	// Build a balanced obstacle type rotation so every floor feels varied and fair:
	// Early floors favor Updrafts, Bumpers, and Sweepers; deeper floors mix all 5 types richly.
	allTypes := []model.ObstacleType{
		model.ObstacleUpdraft,
		model.ObstacleSweeper,
		model.ObstaclePendulum,
		model.ObstacleBumper,
		model.ObstacleLaserGate,
	}
	if floor <= 10 {
		// Gentle early-floor mix (still rotates across seeds/floors so all types can appear early,
		// with Updrafts & Bumpers leading).
		rng.Shuffle(len(allTypes), func(i, j int) {
			allTypes[i], allTypes[j] = allTypes[j], allTypes[i]
		})
	} else {
		rng.Shuffle(len(allTypes), func(i, j int) {
			allTypes[i], allTypes[j] = allTypes[j], allTypes[i]
		})
	}

	// First pass: cycle through distinct types to maximize diversity.
	for i := 0; len(room.Obstacles) < targetCount && i < targetCount*4; i++ {
		t := allTypes[i%len(allTypes)]
		if !tryPlaceType(t) {
			// Fallback to Updraft or Bumper which don't require a dedicated platform host.
			if i%2 == 0 {
				tryPlaceType(model.ObstacleUpdraft)
			} else {
				tryPlaceType(model.ObstacleBumper)
			}
		}
	}
}

func hasAnyInteractableOnPlatform(room *model.FloorRoom3D, p model.Platform3D) bool {
	if hasSlotOrChestOnPlatform(room, p) {
		return true
	}
	for _, id := range room.Idols {
		if PointToAABBEdgeGapXZ(id.Pos, p.Bounds) <= 0.4 && math.Abs(id.Pos.Y-p.Bounds.Max.Y) <= 0.6 {
			return true
		}
	}
	return false
}
