package physics

import (
	"image/color"
	"math"

	"the-babel-tower/internal/model"
)

const (
	crumbleShakeDuration = 0.85
	crumbleRespawnTime   = 3.20
	rampStepTolerance    = 0.78
)

// updatePlatforms advances moving platforms, crumbling platforms, and platform jiggle springs.
// Returns the translation delta and velocity imparted to a standing player this tick.
func (e *Engine) updatePlatforms(state *model.GameState3D, dt float64) (carriedDelta, carriedVel model.Vec3) {
	room := state.Room
	p := &state.Player

	for i := range room.Platforms {
		plat := &room.Platforms[i]

		// Step every platform's landing/bounce jiggle spring every tick.
		plat.Jiggle.Step(dt, 0)

		switch plat.Type {
		case model.PlatformMoving:
			if plat.MoveAmp > 0 && !plat.MoveAxis.ApproxZero() {
				plat.PrevCenter = plat.Bounds.Center()
				axis := plat.MoveAxis.Normalize()
				offset := math.Sin(room.ElapsedTime*plat.MoveSpeed+plat.MovePhase) * plat.MoveAmp
				newCenter := plat.OriginCenter.Add(axis.Scale(offset))
				delta := newCenter.Sub(plat.PrevCenter)
				plat.Bounds = plat.Bounds.Translate(delta)

				if p.Grounded && p.StandingPlatID == plat.ID {
					carriedDelta = delta
					if dt > 0 {
						carriedVel = delta.Scale(1.0 / dt)
					}
				}
				if p.LedgeGrabbing && p.LedgePlatID == plat.ID {
					p.LedgePoint = p.LedgePoint.Add(delta)
					p.LedgeTargetPos = p.LedgeTargetPos.Add(delta)
					p.Pos = p.Pos.Add(delta)
				}
				if p.Mantling && p.LedgePlatID == plat.ID {
					p.LedgePoint = p.LedgePoint.Add(delta)
					p.LedgeTargetPos = p.LedgeTargetPos.Add(delta)
					p.MantleStartPos = p.MantleStartPos.Add(delta)
				}
			}

		case model.PlatformCrumble:
			if plat.CrumbleState == 1 {
				plat.CrumbleTimer += dt
				// Subtle jitter while shaking.
				if math.Mod(plat.CrumbleTimer, 0.08) < dt {
					plat.Jiggle.AddImpulse(-1.6)
				}
				if plat.CrumbleTimer >= crumbleShakeDuration {
					plat.CrumbleState = 2
					plat.Broken = true
					plat.CrumbleTimer = 0
					plat.RespawnTimer = crumbleRespawnTime
					center := plat.Bounds.Center()
					state.QueueSoundAt(model.SoundCrumble, center, 0.9, 1.0)
					spawnBurstParticles(state, center, color.RGBA{R: 210, G: 165, B: 105, A: 255}, 10, 4.5)

					if p.Grounded && p.StandingPlatID == plat.ID {
						p.Grounded = false
						p.StandingPlatID = -1
					}
					if p.LedgeGrabbing && p.LedgePlatID == plat.ID {
						p.LedgeGrabbing = false
						p.LedgePlatID = -1
						p.LedgeCooldown = model.LedgeDropCooldown
					}
				}
			} else if plat.CrumbleState == 2 || plat.Broken {
				plat.RespawnTimer -= dt
				if plat.RespawnTimer <= 0 {
					plat.CrumbleState = 0
					plat.Broken = false
					plat.RespawnTimer = 0
					plat.CrumbleTimer = 0
					plat.Jiggle.AddImpulse(3.5)
				}
			}
		}
	}

	return carriedDelta, carriedVel
}

// RampSurfaceY computes the sloped top surface height of a PlatformRamp at world (x, z).
func RampSurfaceY(plat model.Platform3D, x, z float64) float64 {
	dir := plat.RampDir.Horizontal()
	if dir.LenSq() < 1e-8 {
		return plat.Bounds.Max.Y
	}
	dir = dir.Normalize()

	corners := [4]model.Vec3{
		{X: plat.Bounds.Min.X, Z: plat.Bounds.Min.Z},
		{X: plat.Bounds.Max.X, Z: plat.Bounds.Min.Z},
		{X: plat.Bounds.Min.X, Z: plat.Bounds.Max.Z},
		{X: plat.Bounds.Max.X, Z: plat.Bounds.Max.Z},
	}
	pMin := corners[0].Dot(dir)
	pMax := pMin
	for i := 1; i < 4; i++ {
		d := corners[i].Dot(dir)
		if d < pMin {
			pMin = d
		}
		if d > pMax {
			pMax = d
		}
	}
	span := pMax - pMin
	if span < 1e-6 {
		return plat.Bounds.Max.Y
	}
	proj := x*dir.X + z*dir.Z
	t := model.Clamp((proj-pMin)/span, 0, 1)
	return model.LerpFloat(plat.Bounds.Min.Y, plat.Bounds.Max.Y, t)
}

func roomHalfWidth(room *model.FloorRoom3D) float64 {
	if room != nil && room.HalfWidth > 0 {
		return room.HalfWidth
	}
	return model.RoomHalfWidth
}

func roomHeight(room *model.FloorRoom3D) float64 {
	if room != nil && room.Height > 0 {
		return room.Height
	}
	return model.RoomHeight
}

func playerActiveHeight(p *model.Player3D) float64 {
	if p.Crouching || p.Sliding {
		return model.PlayerCrouchHeight
	}
	if p.Height > 0 {
		return p.Height
	}
	return model.PlayerHeight
}

func playerRadius(p *model.Player3D) float64 {
	if p.Radius > 0 {
		return p.Radius
	}
	return model.PlayerRadius
}

// moveAndCollidePlayer resolves 3D axis-separated AABB collisions against platforms and shaft walls.
// Returns a pointer to the platform the player is standing on (nil if airborne).
func (e *Engine) moveAndCollidePlayer(state *model.GameState3D, dt float64, carriedDelta model.Vec3) (standingPlat *model.Platform3D) {
	room := state.Room
	p := &state.Player
	r := playerRadius(p)
	h := playerActiveHeight(p)
	halfW := roomHalfWidth(room)
	maxH := roomHeight(room)

	prevY := p.Pos.Y
	wasGrounded := p.Grounded

	// Carry player with moving platform before applying self-motion.
	if !carriedDelta.ApproxZero() {
		p.Pos = p.Pos.Add(carriedDelta)
	}

	const eps = 1e-4

	// --- X AXIS ---
	p.Pos.X += p.Vel.X * dt
	if p.Pos.X < -halfW+r {
		p.Pos.X = -halfW + r
		if p.Vel.X < 0 {
			p.Vel.X = 0
		}
	} else if p.Pos.X > halfW-r {
		p.Pos.X = halfW - r
		if p.Vel.X > 0 {
			p.Vel.X = 0
		}
	}

	pBox := model.AABB3FromFootPos(p.Pos, r, h)
	for i := range room.Platforms {
		plat := &room.Platforms[i]
		if plat.Broken {
			continue
		}
		if !pBox.Intersects(plat.Bounds) {
			continue
		}
		// Allow stepping smoothly onto ramps without horizontal snagging.
		if plat.Type == model.PlatformRamp {
			surfY := RampSurfaceY(*plat, p.Pos.X, p.Pos.Z)
			if surfY <= p.Pos.Y+rampStepTolerance {
				continue
			}
		}
		// Allow tiny step-up onto platform top if feet are essentially at the top surface.
		if plat.Bounds.Max.Y <= p.Pos.Y+0.12 {
			continue
		}

		if p.Vel.X > 0 {
			p.Pos.X = plat.Bounds.Min.X - r - eps
			p.Vel.X = 0
		} else if p.Vel.X < 0 {
			p.Pos.X = plat.Bounds.Max.X + r + eps
			p.Vel.X = 0
		} else {
			// Push out along minimal overlap side.
			overlapLeft := (p.Pos.X + r) - plat.Bounds.Min.X
			overlapRight := plat.Bounds.Max.X - (p.Pos.X - r)
			if overlapLeft < overlapRight {
				p.Pos.X = plat.Bounds.Min.X - r - eps
			} else {
				p.Pos.X = plat.Bounds.Max.X + r + eps
			}
		}
		pBox = model.AABB3FromFootPos(p.Pos, r, h)
	}

	// --- Z AXIS ---
	p.Pos.Z += p.Vel.Z * dt
	if p.Pos.Z < -halfW+r {
		p.Pos.Z = -halfW + r
		if p.Vel.Z < 0 {
			p.Vel.Z = 0
		}
	} else if p.Pos.Z > halfW-r {
		p.Pos.Z = halfW - r
		if p.Vel.Z > 0 {
			p.Vel.Z = 0
		}
	}

	pBox = model.AABB3FromFootPos(p.Pos, r, h)
	for i := range room.Platforms {
		plat := &room.Platforms[i]
		if plat.Broken {
			continue
		}
		if !pBox.Intersects(plat.Bounds) {
			continue
		}
		if plat.Type == model.PlatformRamp {
			surfY := RampSurfaceY(*plat, p.Pos.X, p.Pos.Z)
			if surfY <= p.Pos.Y+rampStepTolerance {
				continue
			}
		}
		if plat.Bounds.Max.Y <= p.Pos.Y+0.12 {
			continue
		}

		if p.Vel.Z > 0 {
			p.Pos.Z = plat.Bounds.Min.Z - r - eps
			p.Vel.Z = 0
		} else if p.Vel.Z < 0 {
			p.Pos.Z = plat.Bounds.Max.Z + r + eps
			p.Vel.Z = 0
		} else {
			overlapNear := (p.Pos.Z + r) - plat.Bounds.Min.Z
			overlapFar := plat.Bounds.Max.Z - (p.Pos.Z - r)
			if overlapNear < overlapFar {
				p.Pos.Z = plat.Bounds.Min.Z - r - eps
			} else {
				p.Pos.Z = plat.Bounds.Max.Z + r + eps
			}
		}
		pBox = model.AABB3FromFootPos(p.Pos, r, h)
	}

	// --- Y AXIS ---
	p.Pos.Y += p.Vel.Y * dt
	p.Grounded = false
	p.OnIce = false
	p.StandingPlatID = -1

	// Ceiling clamp.
	if p.Pos.Y+h > maxH {
		p.Pos.Y = maxH - h
		if p.Vel.Y > 0 {
			p.Vel.Y = 0
		}
	}

	// Shrink XZ footprint slightly when testing vertical landing so grazing walls never false-lands.
	footR := r - 0.015
	if footR < 0.05 {
		footR = r
	}

	bestTopY := -1e9
	bestPlatIdx := -1

	for i := range room.Platforms {
		plat := &room.Platforms[i]
		if plat.Broken {
			continue
		}
		// Horizontal overlap check.
		if p.Pos.X+footR <= plat.Bounds.Min.X || p.Pos.X-footR >= plat.Bounds.Max.X ||
			p.Pos.Z+footR <= plat.Bounds.Min.Z || p.Pos.Z-footR >= plat.Bounds.Max.Z {
			continue
		}

		if plat.Type == model.PlatformRamp {
			surfY := RampSurfaceY(*plat, p.Pos.X, p.Pos.Z)
			if p.Vel.Y <= 0.1 && prevY >= surfY-rampStepTolerance && p.Pos.Y <= surfY+0.25 {
				if surfY > bestTopY {
					bestTopY = surfY
					bestPlatIdx = i
				}
			} else if p.Vel.Y > 0 && p.Pos.Y+h > plat.Bounds.Min.Y && prevY+h <= plat.Bounds.Min.Y+0.25 {
				p.Pos.Y = plat.Bounds.Min.Y - h
				p.Vel.Y = 0
			}
			continue
		}

		topY := plat.Bounds.Max.Y
		botY := plat.Bounds.Min.Y

		// Landing on top of platform.
		if p.Vel.Y <= 0 {
			snapTol := 0.04
			if wasGrounded {
				snapTol = 0.22 // smooth ground stick when walking onto slight step or descending moving plat
			}
			if p.Pos.Y <= topY+snapTol && prevY >= topY-0.45 && p.Pos.Y+h > botY {
				if topY > bestTopY {
					bestTopY = topY
					bestPlatIdx = i
				}
			}
		} else {
			// Head hitting underside of platform.
			if p.Pos.Y+h > botY && prevY+h <= botY+0.35 && p.Pos.Y < topY {
				p.Pos.Y = botY - h
				p.Vel.Y = 0
			}
		}
	}

	if bestPlatIdx >= 0 {
		plat := &room.Platforms[bestPlatIdx]
		p.Pos.Y = bestTopY
		if p.Vel.Y < 0 {
			p.Vel.Y = 0
		}
		p.Grounded = true
		p.StandingPlatID = plat.ID
		p.OnIce = plat.Type == model.PlatformIce
		standingPlat = plat
	}

	// Re-clamp XZ to shaft walls after any carry/resolve.
	p.Pos.X = model.Clamp(p.Pos.X, -halfW+r, halfW-r)
	p.Pos.Z = model.Clamp(p.Pos.Z, -halfW+r, halfW-r)

	return standingPlat
}

// rayHit stores the closest intersection of a 3D ray with world geometry.
type rayHit struct {
	hit    bool
	dist   float64
	point  model.Vec3
	normal model.Vec3
	platID int // -1 for shaft walls / ceiling
}

// raycastAABB performs a slab-method ray-box intersection returning hit distance and outward face normal.
func raycastAABB(origin, dir model.Vec3, box model.AABB3, maxDist float64) (bool, float64, model.Vec3) {
	tMin := 0.0
	tMax := maxDist
	var hitNormal model.Vec3

	// X slab
	if math.Abs(dir.X) < 1e-9 {
		if origin.X < box.Min.X || origin.X > box.Max.X {
			return false, 0, model.Vec3{}
		}
	} else {
		inv := 1.0 / dir.X
		t1 := (box.Min.X - origin.X) * inv
		t2 := (box.Max.X - origin.X) * inv
		n := model.Vec3{X: -1}
		if t1 > t2 {
			t1, t2 = t2, t1
			n = model.Vec3{X: 1}
		}
		if t1 > tMin {
			tMin = t1
			hitNormal = n
		}
		if t2 < tMax {
			tMax = t2
		}
		if tMin > tMax {
			return false, 0, model.Vec3{}
		}
	}

	// Y slab
	if math.Abs(dir.Y) < 1e-9 {
		if origin.Y < box.Min.Y || origin.Y > box.Max.Y {
			return false, 0, model.Vec3{}
		}
	} else {
		inv := 1.0 / dir.Y
		t1 := (box.Min.Y - origin.Y) * inv
		t2 := (box.Max.Y - origin.Y) * inv
		n := model.Vec3{Y: -1}
		if t1 > t2 {
			t1, t2 = t2, t1
			n = model.Vec3{Y: 1}
		}
		if t1 > tMin {
			tMin = t1
			hitNormal = n
		}
		if t2 < tMax {
			tMax = t2
		}
		if tMin > tMax {
			return false, 0, model.Vec3{}
		}
	}

	// Z slab
	if math.Abs(dir.Z) < 1e-9 {
		if origin.Z < box.Min.Z || origin.Z > box.Max.Z {
			return false, 0, model.Vec3{}
		}
	} else {
		inv := 1.0 / dir.Z
		t1 := (box.Min.Z - origin.Z) * inv
		t2 := (box.Max.Z - origin.Z) * inv
		n := model.Vec3{Z: -1}
		if t1 > t2 {
			t1, t2 = t2, t1
			n = model.Vec3{Z: 1}
		}
		if t1 > tMin {
			tMin = t1
			hitNormal = n
		}
		if t2 < tMax {
			tMax = t2
		}
		if tMin > tMax {
			return false, 0, model.Vec3{}
		}
	}

	if tMin < 0 || tMin > maxDist {
		return false, 0, model.Vec3{}
	}
	return true, tMin, hitNormal
}

// raycastWorld casts a normalized ray against all intact platforms and the 4 shaft walls + ceiling.
func raycastWorld(room *model.FloorRoom3D, origin, dir model.Vec3, maxDist float64) rayHit {
	best := rayHit{dist: maxDist + 1, platID: -1}
	if room == nil || maxDist <= 0 || dir.LenSq() < 1e-9 {
		return rayHit{platID: -1}
	}
	dir = dir.Normalize()

	// Check intact platforms.
	for i := range room.Platforms {
		plat := &room.Platforms[i]
		if plat.Broken {
			continue
		}
		ok, d, n := raycastAABB(origin, dir, plat.Bounds, maxDist)
		if ok && d > 1e-4 && d < best.dist {
			best = rayHit{
				hit:    true,
				dist:   d,
				point:  origin.Add(dir.Scale(d)),
				normal: n,
				platID: plat.ID,
			}
		}
	}

	// Check the 4 vertical shaft walls at X = ±halfW, Z = ±halfW, and ceiling Y = maxH.
	halfW := roomHalfWidth(room)
	maxH := roomHeight(room)

	checkPlane := func(t float64, n model.Vec3) {
		if t <= 1e-4 || t >= best.dist || t > maxDist {
			return
		}
		pt := origin.Add(dir.Scale(t))
		if pt.X < -halfW-0.05 || pt.X > halfW+0.05 || pt.Z < -halfW-0.05 || pt.Z > halfW+0.05 || pt.Y < -10.0 || pt.Y > maxH+0.05 {
			return
		}
		best = rayHit{
			hit:    true,
			dist:   t,
			point:  pt,
			normal: n,
			platID: -1,
		}
	}

	if math.Abs(dir.X) > 1e-9 {
		checkPlane((-halfW-origin.X)/dir.X, model.Vec3{X: 1})
		checkPlane((halfW-origin.X)/dir.X, model.Vec3{X: -1})
	}
	if math.Abs(dir.Z) > 1e-9 {
		checkPlane((-halfW-origin.Z)/dir.Z, model.Vec3{Z: 1})
		checkPlane((halfW-origin.Z)/dir.Z, model.Vec3{Z: -1})
	}
	if dir.Y > 1e-9 {
		checkPlane((maxH-origin.Y)/dir.Y, model.Vec3{Y: -1})
	}

	if !best.hit {
		return rayHit{platID: -1}
	}
	return best
}

// isHeadroomClear verifies a standing player AABB at footPos does not collide with any intact platform or shaft walls.
func isHeadroomClear(room *model.FloorRoom3D, footPos model.Vec3, radius, height float64, ignorePlatID int) bool {
	halfW := roomHalfWidth(room)
	maxH := roomHeight(room)
	if footPos.X-radius < -halfW-0.01 || footPos.X+radius > halfW+0.01 ||
		footPos.Z-radius < -halfW-0.01 || footPos.Z+radius > halfW+0.01 ||
		footPos.Y+height > maxH+0.01 {
		return false
	}
	// Shrink slightly to avoid touching the platform we're standing on.
	box := model.AABB3{
		Min: model.Vec3{X: footPos.X - radius + 0.04, Y: footPos.Y + 0.08, Z: footPos.Z - radius + 0.04},
		Max: model.Vec3{X: footPos.X + radius - 0.04, Y: footPos.Y + height - 0.04, Z: footPos.Z + radius - 0.04},
	}
	for i := range room.Platforms {
		plat := &room.Platforms[i]
		if plat.Broken || plat.ID == ignorePlatID {
			continue
		}
		if box.Intersects(plat.Bounds) {
			return false
		}
	}
	return true
}
