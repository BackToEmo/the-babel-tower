package worldgen

import (
	"math"

	"the-babel-tower/internal/model"
)

const (
	// MinHeadroomMeters is the minimum clear vertical space required above a
	// climbable platform surface so the player (1.85m tall) can stand and jump cleanly.
	MinHeadroomMeters = 2.55

	// WallAssistMaxVertStep is the maximum vertical gain achievable via base-stat
	// wall-jump + short smooth wall-climb + ledge-mantle against an adjacent wall or panel.
	WallAssistMaxVertStep = 3.60

	// WallAssistMaxDist is the maximum horizontal distance from a platform edge to a
	// shaft wall or vertical wall-run/pillar surface to perform a base-stat wall transition.
	WallAssistMaxDist = 2.40

	// MaxSafeDropGapXZ caps horizontal jump reach when descending so downward transitions
	// remain readable and reliable without air-strafe exploits.
	MaxSafeDropGapXZ = 6.00
)

// MaxJumpHeight returns the theoretical apex height (meters) of a base-stat 3D jump.
func MaxJumpHeight() float64 {
	return (model.JumpVel * model.JumpVel) / (2.0 * model.Gravity)
}

// SafeHorizontalGap3D computes the maximum safe horizontal edge-to-edge XZ gap (meters)
// achievable with unmodified base WalkSpeed (no sprint or items required) for a target
// platform that is dy meters higher (dy > 0) or lower (dy < 0) than the source platform.
//
// Formula (GDD §3.5):
//
//	Δxz_safe(Δy) = 0.72 * WalkSpeed * (t_apex + sqrt(2 * (H_jump - Δy) / Gravity))
func SafeHorizontalGap3D(dy float64) float64 {
	maxH := MaxJumpHeight()
	if dy >= maxH {
		return 0
	}
	tApex := model.JumpVel / model.Gravity
	tDesc := math.Sqrt(2.0 * (maxH - dy) / model.Gravity)
	gap := 0.72 * model.WalkSpeed * (tApex + tDesc)

	if dy >= 0 {
		if gap > model.SafeHorizontalGap {
			gap = model.SafeHorizontalGap
		}
	} else if gap > MaxSafeDropGapXZ {
		gap = MaxSafeDropGapXZ
	}
	if gap < 0 {
		return 0
	}
	return gap
}

// SafeBounceVerticalStep returns the safe vertical jump gain (meters) achievable from a
// PlatformBounce pad with the given bounceFactor (defaults to 1.65 if <= 1.0).
func SafeBounceVerticalStep(bounceFactor float64) float64 {
	if bounceFactor <= 1.0 {
		bounceFactor = 1.65
	}
	v := model.JumpVel * bounceFactor
	apex := (v * v) / (2.0 * model.Gravity)
	return 0.72 * apex
}

// SafeBounceHorizontalGap3D returns the safe XZ gap achievable when launching off a
// PlatformBounce pad to a platform dy meters higher.
func SafeBounceHorizontalGap3D(dy, bounceFactor float64) float64 {
	if bounceFactor <= 1.0 {
		bounceFactor = 1.65
	}
	v := model.JumpVel * bounceFactor
	maxH := (v * v) / (2.0 * model.Gravity)
	if dy >= maxH {
		return 0
	}
	tApex := v / model.Gravity
	tDesc := math.Sqrt(2.0 * (maxH - dy) / model.Gravity)
	gap := 0.65 * model.WalkSpeed * (tApex + tDesc)
	const maxBounceGap = 7.50
	if gap > maxBounceGap {
		gap = maxBounceGap
	}
	if gap < 0 {
		return 0
	}
	return gap
}

// HorizontalEdgeGapXZ returns the Euclidean edge-to-edge distance in the XZ plane
// between two 3D AABBs. Returns 0 if their XZ footprints touch or overlap.
func HorizontalEdgeGapXZ(a, b model.AABB3) float64 {
	dx := 0.0
	if a.Max.X < b.Min.X {
		dx = b.Min.X - a.Max.X
	} else if b.Max.X < a.Min.X {
		dx = a.Min.X - b.Max.X
	}
	dz := 0.0
	if a.Max.Z < b.Min.Z {
		dz = b.Min.Z - a.Max.Z
	} else if b.Max.Z < a.Min.Z {
		dz = a.Min.Z - b.Max.Z
	}
	return math.Hypot(dx, dz)
}

// PointToAABBEdgeGapXZ returns the horizontal XZ distance from point p to the nearest
// point on box b (0 if p's XZ lies inside b).
func PointToAABBEdgeGapXZ(p model.Vec3, b model.AABB3) float64 {
	dx := 0.0
	if p.X < b.Min.X {
		dx = b.Min.X - p.X
	} else if p.X > b.Max.X {
		dx = p.X - b.Max.X
	}
	dz := 0.0
	if p.Z < b.Min.Z {
		dz = b.Min.Z - p.Z
	} else if p.Z > b.Max.Z {
		dz = p.Z - b.Max.Z
	}
	return math.Hypot(dx, dz)
}

// isStandablePlatform reports whether a player can reliably stand on p as part of
// a guaranteed base-stat path. Thin vertical wall-run panels are assist surfaces,
// not flat standing decks; crumbling blocks are excluded from the required BFS path
// so every floor remains solvable even if all crumbling blocks are shattered.
func isStandablePlatform(p model.Platform3D) bool {
	if p.Type == model.PlatformWallRun || p.Type == model.PlatformCrumble {
		return false
	}
	size := p.Bounds.Size()
	return size.X >= 1.2 && size.Z >= 1.2
}

// platformTakeoffY returns the top standing surface Y of platform p.
func platformTakeoffY(p model.Platform3D) float64 {
	return p.Bounds.Max.Y
}

// platformLandingY returns the effective vertical target Y needed to board platform p.
// For inclined ramps, entering near the base slope is sufficient to walk to the top.
func platformLandingY(p model.Platform3D) float64 {
	if p.Type == model.PlatformRamp {
		// Player can step onto the lower third of a ramp and run smoothly up to Bounds.Max.Y.
		return p.Bounds.Min.Y + 0.35*p.Bounds.Size().Y
	}
	return p.Bounds.Max.Y
}

// HasClearHeadroom checks whether platform target has at least MinHeadroomMeters of
// unobstructed vertical space directly above its standing surface.
func HasClearHeadroom(target model.Platform3D, platforms []model.Platform3D) bool {
	// Check an inset footprint so edge-adjacent wall panels don't falsely block headroom.
	inset := 0.35
	size := target.Bounds.Size()
	if size.X <= inset*2+0.4 || size.Z <= inset*2+0.4 {
		inset = 0.1
	}
	headBox := model.AABB3{
		Min: model.Vec3{
			X: target.Bounds.Min.X + inset,
			Y: target.Bounds.Max.Y + 0.05,
			Z: target.Bounds.Min.Z + inset,
		},
		Max: model.Vec3{
			X: target.Bounds.Max.X - inset,
			Y: target.Bounds.Max.Y + MinHeadroomMeters,
			Z: target.Bounds.Max.Z - inset,
		},
	}
	for _, other := range platforms {
		if other.ID == target.ID {
			continue
		}
		if other.Type == model.PlatformCrumble {
			continue
		}
		if headBox.Intersects(other.Bounds) {
			return false
		}
	}
	return true
}

// CanReachPlatform3D reports whether a player with unmodified base stats (zero items)
// can transition from standing on platform a to standing on platform b inside a room
// with shaft half-width halfW and all room platforms (for wall-run / wall-climb assists).
func CanReachPlatform3D(a, b model.Platform3D, halfW float64, allPlatforms []model.Platform3D) bool {
	if a.ID == b.ID {
		return true
	}
	if !isStandablePlatform(a) || !isStandablePlatform(b) {
		return false
	}

	dy := platformLandingY(b) - platformTakeoffY(a)
	gapXZ := HorizontalEdgeGapXZ(a.Bounds, b.Bounds)

	// 1. Standard base-stat 3D jump (or stepping down).
	if dy <= model.SafeVerticalStep {
		if gapXZ <= SafeHorizontalGap3D(dy) {
			return true
		}
	}

	// 2. Bounce pad launch from PlatformBounce.
	if a.Type == model.PlatformBounce {
		safeBounceY := SafeBounceVerticalStep(a.BounceFactor)
		if dy <= safeBounceY && gapXZ <= SafeBounceHorizontalGap3D(math.Max(0, dy), a.BounceFactor) {
			return true
		}
	}

	// 3. Wall-jump / smooth wall-climb / wall-run transition along shaft walls or panels.
	if dy > -6.0 && dy <= WallAssistMaxVertStep && gapXZ <= model.SafeHorizontalGap+1.5 {
		if canWallAssist(a, b, halfW, allPlatforms) {
			return true
		}
	}

	return false
}

// canWallAssist reports whether a shaft perimeter wall, PlatformWallRun panel, or tall
// PlatformSolid pillar bridges the transition between a and b.
func canWallAssist(a, b model.Platform3D, halfW float64, allPlatforms []model.Platform3D) bool {
	// Check the 4 shaft perimeter walls: X = -halfW, X = +halfW, Z = -halfW, Z = +halfW.
	if (a.Bounds.Min.X+halfW <= WallAssistMaxDist && b.Bounds.Min.X+halfW <= WallAssistMaxDist) ||
		(halfW-a.Bounds.Max.X <= WallAssistMaxDist && halfW-b.Bounds.Max.X <= WallAssistMaxDist) ||
		(a.Bounds.Min.Z+halfW <= WallAssistMaxDist && b.Bounds.Min.Z+halfW <= WallAssistMaxDist) ||
		(halfW-a.Bounds.Max.Z <= WallAssistMaxDist && halfW-b.Bounds.Max.Z <= WallAssistMaxDist) {
		// Ensure horizontal distance along the wall is comfortably runnable/jumpable.
		if HorizontalEdgeGapXZ(a.Bounds, b.Bounds) <= 5.8 {
			return true
		}
	}

	// Check vertical wall-run panels and tall smooth pillars inside the shaft.
	minY := math.Min(a.Bounds.Max.Y, b.Bounds.Max.Y)
	maxY := math.Max(a.Bounds.Max.Y, b.Bounds.Max.Y)
	for _, w := range allPlatforms {
		if w.ID == a.ID || w.ID == b.ID {
			continue
		}
		if w.Type != model.PlatformWallRun && !(w.Type == model.PlatformSolid && w.Bounds.Size().Y >= 3.2) {
			continue
		}
		if w.Bounds.Min.Y <= minY+1.2 && w.Bounds.Max.Y >= maxY-0.5 {
			if HorizontalEdgeGapXZ(a.Bounds, w.Bounds) <= WallAssistMaxDist &&
				HorizontalEdgeGapXZ(b.Bounds, w.Bounds) <= WallAssistMaxDist {
				return true
			}
		}
	}
	return false
}

// ReachablePlatformIDs runs a directed 3D BFS from the floor's starting platform
// (ID == 1 or the platform supporting SpawnPos) using base-stat parkour physics
// and returns the set of all reachable standable platform IDs.
func ReachablePlatformIDs(room *model.FloorRoom3D) map[int]bool {
	reachable := make(map[int]bool)
	if room == nil || len(room.Platforms) == 0 {
		return reachable
	}

	halfW := room.HalfWidth
	if halfW <= 0 {
		halfW = model.RoomHalfWidth
	}

	startIdx := findStartPlatformIndex(room)
	if startIdx < 0 {
		return reachable
	}

	queue := []int{startIdx}
	reachable[room.Platforms[startIdx].ID] = true

	for len(queue) > 0 {
		curIdx := queue[0]
		queue = queue[1:]
		cur := room.Platforms[curIdx]

		for nextIdx, next := range room.Platforms {
			if reachable[next.ID] {
				continue
			}
			if !isStandablePlatform(next) {
				continue
			}
			if CanReachPlatform3D(cur, next, halfW, room.Platforms) {
				reachable[next.ID] = true
				queue = append(queue, nextIdx)
			}
		}
	}

	return reachable
}

// findStartPlatformIndex locates the safe starting platform supporting room.SpawnPos.
func findStartPlatformIndex(room *model.FloorRoom3D) int {
	for i, p := range room.Platforms {
		if p.ID == 1 && isStandablePlatform(p) {
			return i
		}
	}
	// Fallback: platform directly beneath SpawnPos or lowest standable platform.
	bestIdx := -1
	bestY := math.Inf(1)
	for i, p := range room.Platforms {
		if !isStandablePlatform(p) {
			continue
		}
		if PointToAABBEdgeGapXZ(room.SpawnPos, p.Bounds) <= 0.5 &&
			math.Abs(p.Bounds.Max.Y-room.SpawnPos.Y) <= 0.6 {
			return i
		}
		if p.Bounds.Max.Y < bestY {
			bestY = p.Bounds.Max.Y
			bestIdx = i
		}
	}
	return bestIdx
}

// CanReachExitPortal reports whether a player standing on platform p can reach the
// room's ExitPortal3D directly or with a single base-stat jump.
func CanReachExitPortal(p model.Platform3D, portal model.ExitPortal3D) bool {
	if !isStandablePlatform(p) {
		return false
	}
	r := portal.Radius
	if r <= 0 {
		r = 1.5
	}
	gapXZ := PointToAABBEdgeGapXZ(portal.Pos, p.Bounds)
	topY := platformTakeoffY(p)

	// Case 1: Portal sits directly on/above this platform.
	if gapXZ <= r+0.4 && portal.Pos.Y >= topY-0.5 && portal.Pos.Y <= topY+model.PlayerHeight+r+0.5 {
		return true
	}

	// Case 2: Base-stat jump from platform p into portal sphere.
	dy := (portal.Pos.Y - r) - topY
	if dy <= model.SafeVerticalStep && dy >= -model.PlayerHeight-2.0 {
		effGap := gapXZ - r
		if effGap <= SafeHorizontalGap3D(math.Max(0, dy)) {
			return true
		}
	}
	return false
}

// ValidateReachability runs the 3D directed BFS reachability validator from the floor's
// start platform and returns true iff the ExitPortal3D is reachable with base stats.
func ValidateReachability(room *model.FloorRoom3D) bool {
	if room == nil || len(room.Platforms) == 0 {
		return false
	}
	reachable := ReachablePlatformIDs(room)
	for _, p := range room.Platforms {
		if !reachable[p.ID] {
			continue
		}
		if CanReachExitPortal(p, room.ExitPortal) {
			return true
		}
	}
	return false
}
