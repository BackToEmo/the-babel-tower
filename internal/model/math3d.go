package model

import "math"

// Vec3 represents a 3D vector in world meters using a right-handed Y-up coordinate system:
//   - X ∈ [-RoomHalfWidth, +RoomHalfWidth] (horizontal right when Yaw = 0)
//   - Y ∈ [0, RoomHeight] (vertical altitude in meters, gravity acts in -Y)
//   - Z ∈ [-RoomHalfWidth, +RoomHalfWidth] (horizontal forward is -Z when Yaw = 0)
type Vec3 struct {
	X, Y, Z float64
}

// Vec3Zero returns the zero vector.
func Vec3Zero() Vec3 { return Vec3{} }

// Vec3Up returns the unit upward vector (+Y).
func Vec3Up() Vec3 { return Vec3{Y: 1} }

func (v Vec3) Add(o Vec3) Vec3      { return Vec3{X: v.X + o.X, Y: v.Y + o.Y, Z: v.Z + o.Z} }
func (v Vec3) Sub(o Vec3) Vec3      { return Vec3{X: v.X - o.X, Y: v.Y - o.Y, Z: v.Z - o.Z} }
func (v Vec3) Scale(s float64) Vec3 { return Vec3{X: v.X * s, Y: v.Y * s, Z: v.Z * s} }
func (v Vec3) Neg() Vec3            { return Vec3{X: -v.X, Y: -v.Y, Z: -v.Z} }

func (v Vec3) Dot(o Vec3) float64 {
	return v.X*o.X + v.Y*o.Y + v.Z*o.Z
}

func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{
		X: v.Y*o.Z - v.Z*o.Y,
		Y: v.Z*o.X - v.X*o.Z,
		Z: v.X*o.Y - v.Y*o.X,
	}
}

func (v Vec3) LenSq() float64 {
	return v.X*v.X + v.Y*v.Y + v.Z*v.Z
}

func (v Vec3) Len() float64 {
	return math.Sqrt(v.LenSq())
}

func (v Vec3) Normalize() Vec3 {
	l := v.Len()
	if l < 1e-9 {
		return Vec3{}
	}
	inv := 1.0 / l
	return Vec3{X: v.X * inv, Y: v.Y * inv, Z: v.Z * inv}
}

func (v Vec3) DistSq(o Vec3) float64 {
	return v.Sub(o).LenSq()
}

func (v Vec3) Dist(o Vec3) float64 {
	return v.Sub(o).Len()
}

func (v Vec3) Lerp(o Vec3, t float64) Vec3 {
	return Vec3{
		X: v.X + (o.X-v.X)*t,
		Y: v.Y + (o.Y-v.Y)*t,
		Z: v.Z + (o.Z-v.Z)*t,
	}
}

// Horizontal returns the XZ projection of v (Y = 0).
func (v Vec3) Horizontal() Vec3 {
	return Vec3{X: v.X, Y: 0, Z: v.Z}
}

// HorizontalLen returns the length in the XZ plane.
func (v Vec3) HorizontalLen() float64 {
	return math.Hypot(v.X, v.Z)
}

// ClampLen returns v scaled down if its length exceeds maxLen.
func (v Vec3) ClampLen(maxLen float64) Vec3 {
	if maxLen <= 0 {
		return Vec3{}
	}
	lsq := v.LenSq()
	if lsq <= maxLen*maxLen {
		return v
	}
	return v.Scale(maxLen / math.Sqrt(lsq))
}

// ApproxZero reports whether the vector has negligible magnitude.
func (v Vec3) ApproxZero() bool {
	return v.LenSq() < 1e-12
}

// ForwardFromYaw returns the horizontal unit forward vector for a given yaw (radians).
// Convention (right-handed Y-up):
//   - Yaw = 0 faces -Z: Forward = (0, 0, -1), Right = (+1, 0, 0)
//   - Increasing Yaw rotates right (clockwise viewed from +Y)
func ForwardFromYaw(yaw float64) Vec3 {
	return Vec3{
		X: math.Sin(yaw),
		Y: 0,
		Z: -math.Cos(yaw),
	}
}

// RightFromYaw returns the horizontal unit right vector for a given yaw (radians).
// Satisfies ForwardFromYaw(yaw).Cross(Vec3Up()) == RightFromYaw(yaw).
func RightFromYaw(yaw float64) Vec3 {
	return Vec3{
		X: math.Cos(yaw),
		Y: 0,
		Z: math.Sin(yaw),
	}
}

// ForwardFromYawPitch returns the 3D unit look vector for yaw and pitch (radians).
// Positive pitch tilts upward toward +Y.
func ForwardFromYawPitch(yaw, pitch float64) Vec3 {
	cp := math.Cos(pitch)
	return Vec3{
		X: math.Sin(yaw) * cp,
		Y: math.Sin(pitch),
		Z: -math.Cos(yaw) * cp,
	}
}

// AABB3 is a 3D axis-aligned bounding box in world meters.
type AABB3 struct {
	Min Vec3
	Max Vec3
}

// AABB3FromCenterSize creates an AABB3 centered at center with full dimensions size.
func AABB3FromCenterSize(center, size Vec3) AABB3 {
	half := size.Scale(0.5)
	return AABB3{
		Min: center.Sub(half),
		Max: center.Add(half),
	}
}

// AABB3FromFootPos creates a bounding box for an upright character whose feet center is at footPos.
func AABB3FromFootPos(footPos Vec3, radius, height float64) AABB3 {
	return AABB3{
		Min: Vec3{X: footPos.X - radius, Y: footPos.Y, Z: footPos.Z - radius},
		Max: Vec3{X: footPos.X + radius, Y: footPos.Y + height, Z: footPos.Z + radius},
	}
}

func (b AABB3) Center() Vec3 {
	return b.Min.Add(b.Max).Scale(0.5)
}

func (b AABB3) Size() Vec3 {
	return b.Max.Sub(b.Min)
}

func (b AABB3) HalfSize() Vec3 {
	return b.Size().Scale(0.5)
}

func (b AABB3) Contains(p Vec3) bool {
	return p.X >= b.Min.X && p.X <= b.Max.X &&
		p.Y >= b.Min.Y && p.Y <= b.Max.Y &&
		p.Z >= b.Min.Z && p.Z <= b.Max.Z
}

// Intersects reports strict overlap (touching faces do not count as intersecting).
func (b AABB3) Intersects(o AABB3) bool {
	return b.Min.X < o.Max.X && b.Max.X > o.Min.X &&
		b.Min.Y < o.Max.Y && b.Max.Y > o.Min.Y &&
		b.Min.Z < o.Max.Z && b.Max.Z > o.Min.Z
}

// Expand grows the AABB3 outward by margin on every axis (negative shrinks).
func (b AABB3) Expand(margin float64) AABB3 {
	m := Vec3{X: margin, Y: margin, Z: margin}
	return AABB3{
		Min: b.Min.Sub(m),
		Max: b.Max.Add(m),
	}
}

// Translate shifts the AABB3 by delta.
func (b AABB3) Translate(delta Vec3) AABB3 {
	return AABB3{
		Min: b.Min.Add(delta),
		Max: b.Max.Add(delta),
	}
}

// ClosestPoint clamps p onto the surface/interior of b.
func (b AABB3) ClosestPoint(p Vec3) Vec3 {
	return Vec3{
		X: Clamp(p.X, b.Min.X, b.Max.X),
		Y: Clamp(p.Y, b.Min.Y, b.Max.Y),
		Z: Clamp(p.Z, b.Min.Z, b.Max.Z),
	}
}

// IntersectsSphere reports whether a sphere overlaps the AABB3.
func (b AABB3) IntersectsSphere(center Vec3, radius float64) bool {
	closest := b.ClosestPoint(center)
	return closest.DistSq(center) <= radius*radius
}

// JiggleSpring is a 3D damped harmonic oscillator for tactile secondary motion
// (weapon sway/recoil, camera landing bounce, enemy/boss hit wobble, idol bobbing).
type JiggleSpring struct {
	Pos       Vec3
	Vel       Vec3
	Stiffness float64
	Damping   float64
	MaxDisp   float64
}

// NewJiggleSpring creates a configured 3D jiggle spring with safe defaults.
func NewJiggleSpring(stiffness, damping, maxDisp float64) JiggleSpring {
	if stiffness <= 0 {
		stiffness = 180.0
	}
	if damping <= 0 {
		damping = 14.0
	}
	if maxDisp <= 0 {
		maxDisp = 0.5
	}
	return JiggleSpring{
		Stiffness: stiffness,
		Damping:   damping,
		MaxDisp:   maxDisp,
	}
}

// AddImpulse immediately adds a velocity kick to the spring.
func (s *JiggleSpring) AddImpulse(impulse Vec3) {
	s.Vel = s.Vel.Add(impulse)
}

// Step advances the 3D spring-damper by dt seconds, optionally injecting an impulse.
// Uses sub-stepped semi-implicit Euler integration so high stiffness never explodes.
func (s *JiggleSpring) Step(dt float64, impulse Vec3) {
	if !impulse.ApproxZero() {
		s.Vel = s.Vel.Add(impulse)
	}
	if dt <= 0 {
		return
	}
	if s.Stiffness <= 0 {
		s.Stiffness = 180.0
	}
	if s.Damping <= 0 {
		s.Damping = 14.0
	}

	// Sub-step if dt is large to guarantee unconditional numerical stability.
	const maxStep = 1.0 / 120.0
	steps := 1
	if dt > maxStep {
		steps = int(math.Ceil(dt / maxStep))
		if steps > 8 {
			steps = 8
		}
	}
	h := dt / float64(steps)
	for i := 0; i < steps; i++ {
		acc := s.Pos.Scale(-s.Stiffness).Sub(s.Vel.Scale(s.Damping))
		s.Vel = s.Vel.Add(acc.Scale(h))
		s.Pos = s.Pos.Add(s.Vel.Scale(h))
	}
	if s.MaxDisp > 0 {
		s.Pos = s.Pos.ClampLen(s.MaxDisp)
	}
	// Snap negligible residual oscillation to rest.
	if s.Pos.LenSq() < 1e-10 && s.Vel.LenSq() < 1e-10 {
		s.Pos = Vec3{}
		s.Vel = Vec3{}
	}
}

// Reset zeroes displacement and velocity while keeping tuning parameters.
func (s *JiggleSpring) Reset() {
	s.Pos = Vec3{}
	s.Vel = Vec3{}
}

// JiggleSpring1D is a 1D damped harmonic oscillator for squash/stretch, platform bounce,
// slot machine lever snaps, and loot chest lid pop animations.
type JiggleSpring1D struct {
	Pos       float64
	Vel       float64
	Stiffness float64
	Damping   float64
	MaxDisp   float64
}

// NewJiggleSpring1D creates a configured 1D jiggle spring with safe defaults.
func NewJiggleSpring1D(stiffness, damping, maxDisp float64) JiggleSpring1D {
	if stiffness <= 0 {
		stiffness = 200.0
	}
	if damping <= 0 {
		damping = 14.0
	}
	if maxDisp <= 0 {
		maxDisp = 0.5
	}
	return JiggleSpring1D{
		Stiffness: stiffness,
		Damping:   damping,
		MaxDisp:   maxDisp,
	}
}

// AddImpulse immediately adds a velocity kick to the 1D spring.
func (s *JiggleSpring1D) AddImpulse(impulse float64) {
	s.Vel += impulse
}

// Step advances the 1D spring-damper by dt seconds, optionally injecting an impulse.
func (s *JiggleSpring1D) Step(dt, impulse float64) {
	s.Vel += impulse
	if dt <= 0 {
		return
	}
	if s.Stiffness <= 0 {
		s.Stiffness = 200.0
	}
	if s.Damping <= 0 {
		s.Damping = 14.0
	}

	const maxStep = 1.0 / 120.0
	steps := 1
	if dt > maxStep {
		steps = int(math.Ceil(dt / maxStep))
		if steps > 8 {
			steps = 8
		}
	}
	h := dt / float64(steps)
	for i := 0; i < steps; i++ {
		acc := -s.Stiffness*s.Pos - s.Damping*s.Vel
		s.Vel += acc * h
		s.Pos += s.Vel * h
	}
	if s.MaxDisp > 0 {
		s.Pos = Clamp(s.Pos, -s.MaxDisp, s.MaxDisp)
	}
	if math.Abs(s.Pos) < 1e-5 && math.Abs(s.Vel) < 1e-5 {
		s.Pos = 0
		s.Vel = 0
	}
}

// Reset zeroes displacement and velocity.
func (s *JiggleSpring1D) Reset() {
	s.Pos = 0
	s.Vel = 0
}

// Clamp restricts v to [lo, hi].
func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// LerpFloat linearly interpolates between a and b by t.
func LerpFloat(a, b, t float64) float64 {
	return a + (b-a)*t
}

// WrapAngle normalizes an angle in radians to [-pi, +pi].
func WrapAngle(rad float64) float64 {
	for rad > math.Pi {
		rad -= 2 * math.Pi
	}
	for rad < -math.Pi {
		rad += 2 * math.Pi
	}
	return rad
}
