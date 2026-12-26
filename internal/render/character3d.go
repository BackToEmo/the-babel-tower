package render

import (
	"image/color"
	"math"

	"the-babel-tower/internal/model"
)

// HumanoidPose stores procedural joint angles and body offsets for the 12-part 3D Parkour Runner.
// All angles are in radians; positions are in character-local meters (Y-up, forward = +fwd).
type HumanoidPose struct {
	HipOffsetY   float64 // vertical hip height offset from feet (base ~0.92m)
	TorsoPitch   float64 // + pitches torso forward, - leans back (e.g. slide)
	TorsoRoll    float64 // + banks torso right, - banks left (wall-runs)
	TorsoYaw     float64 // upper-body twist (melee slash, wall-jump)
	FlipPitch    float64 // full 360° flip rotation around lateral axis
	HeadPitch    float64
	LArmPitch    float64 // shoulder pitch (+ swings forward/up)
	LArmRoll     float64 // shoulder abduction (+ outward)
	LElbowBend   float64 // elbow bend forward
	RArmPitch    float64
	RArmRoll     float64
	RElbowBend   float64
	LThighPitch  float64 // hip pitch (+ lifts knee forward)
	LKneeBend    float64 // knee bend backward
	RThighPitch  float64
	RKneeBend    float64
	ScarfLift    float64 // extra upward scarf flare (falling / flip)
	ParachuteVis bool
}

// ComputeParkourPose computes an expressive, NaN-free procedural animation pose
// for all 17 model.ParkourAnimState values.
func ComputeParkourPose(p model.Player3D, tick uint64) HumanoidPose {
	t := p.AnimTime
	if math.IsNaN(t) || math.IsInf(t, 0) {
		t = 0
	}
	bob := p.HeadBobPhase
	if math.IsNaN(bob) || math.IsInf(bob, 0) {
		bob = t * 8.0
	}

	pose := HumanoidPose{
		HipOffsetY: 0.92,
		LArmRoll:   0.14,
		RArmRoll:   0.14,
		LElbowBend: 0.25,
		RElbowBend: 0.35,
	}

	switch p.AnimState {
	case model.AnimIdle:
		breath := math.Sin(t * 2.2)
		pose.HipOffsetY = 0.92 + 0.025*breath
		pose.TorsoPitch = 0.04 + 0.02*breath
		pose.LArmPitch = -0.10 + 0.05*breath
		pose.RArmPitch = 0.28 + 0.04*breath // weapon ready
		pose.RElbowBend = 0.65
		pose.LElbowBend = 0.32

	case model.AnimRun:
		c := math.Sin(t * 9.5)
		pose.HipOffsetY = 0.90 + 0.06*math.Abs(math.Cos(t*9.5))
		pose.TorsoPitch = 0.16 + p.LeanAngle*0.3
		pose.TorsoYaw = -0.10 * c
		pose.LThighPitch = 0.72 * c
		pose.RThighPitch = -0.72 * c
		pose.LKneeBend = math.Max(0.15, -0.85*c+0.35)
		pose.RKneeBend = math.Max(0.15, 0.85*c+0.35)
		pose.LArmPitch = -0.68 * c
		pose.RArmPitch = 0.55*c + 0.22
		pose.LElbowBend = 0.85
		pose.RElbowBend = 0.90

	case model.AnimSprint:
		c := math.Sin(t * 14.0)
		pose.HipOffsetY = 0.86 + 0.08*math.Abs(math.Cos(t*14.0))
		pose.TorsoPitch = 0.34 + p.LeanAngle*0.25
		pose.TorsoYaw = -0.16 * c
		pose.LThighPitch = 1.05 * c
		pose.RThighPitch = -1.05 * c
		pose.LKneeBend = math.Max(0.20, -1.15*c+0.45)
		pose.RKneeBend = math.Max(0.20, 1.15*c+0.45)
		pose.LArmPitch = -1.05 * c
		pose.RArmPitch = 0.95*c + 0.15
		pose.LElbowBend = 1.25
		pose.RElbowBend = 1.15

	case model.AnimJump:
		// Athletic knee-tuck launch silhouette.
		pose.HipOffsetY = 0.96
		pose.TorsoPitch = 0.14
		pose.LThighPitch = 1.15
		pose.LKneeBend = 1.35
		pose.RThighPitch = -0.35
		pose.RKneeBend = 0.45
		pose.LArmPitch = 1.10
		pose.RArmPitch = 0.85
		pose.LArmRoll = 0.35
		pose.RArmRoll = 0.30
		pose.LElbowBend = 0.65
		pose.RElbowBend = 0.70

	case model.AnimDoubleJumpFlip:
		// Full 360° tucked parkour frontflip driven by FlipAngle!
		pose.HipOffsetY = 0.95
		flip := p.FlipAngle
		if math.Abs(flip) < 1e-4 {
			flip = t * 14.5
		}
		pose.FlipPitch = flip
		pose.TorsoPitch = 0.45
		pose.LThighPitch = 1.65
		pose.RThighPitch = 1.65
		pose.LKneeBend = 1.85
		pose.RKneeBend = 1.85
		pose.LArmPitch = 1.25
		pose.RArmPitch = 1.25
		pose.LElbowBend = 1.40
		pose.RElbowBend = 1.40
		pose.ScarfLift = 0.45

	case model.AnimBounceFlip:
		// High-flying acrobatic backflip / frontflip driven by FlipAngle.
		pose.HipOffsetY = 0.98
		flip := p.FlipAngle
		if math.Abs(flip) < 1e-4 {
			flip = -t * 11.5
		}
		pose.FlipPitch = flip
		pose.TorsoPitch = -0.20
		pose.LThighPitch = 1.35
		pose.RThighPitch = 1.15
		pose.LKneeBend = 1.50
		pose.RKneeBend = 1.35
		pose.LArmPitch = 1.65
		pose.RArmPitch = 1.65
		pose.LArmRoll = 0.55
		pose.RArmRoll = 0.55
		pose.ScarfLift = 0.55

	case model.AnimFall:
		flutter := math.Sin(t * 7.5)
		pose.HipOffsetY = 0.94
		pose.TorsoPitch = -0.12
		pose.LArmPitch = 1.35 + 0.15*flutter
		pose.RArmPitch = 1.20 - 0.15*flutter
		pose.LArmRoll = 0.68
		pose.RArmRoll = 0.62
		pose.LThighPitch = 0.42 + 0.18*flutter
		pose.RThighPitch = 0.18 - 0.18*flutter
		pose.LKneeBend = 0.55
		pose.RKneeBend = 0.72
		pose.ScarfLift = 0.65

	case model.AnimSlide:
		// Low leaned-back baseball / parkour power slide!
		pose.HipOffsetY = 0.42
		pose.TorsoPitch = -0.78 // ~-45° leaned back
		pose.TorsoRoll = 0.16
		pose.HeadPitch = 0.45
		pose.LThighPitch = 1.42 // lead leg extended straight forward
		pose.LKneeBend = 0.12
		pose.RThighPitch = 0.75 // trailing leg tucked underneath
		pose.RKneeBend = 1.75
		pose.LArmPitch = -0.55 // off-hand skimming ground for balance
		pose.LArmRoll = 0.48
		pose.RArmPitch = 0.85
		pose.RElbowBend = 0.65

	case model.AnimWallRunLeft:
		// Body banked ~35° away from left wall with rapid wall-stride!
		c := math.Sin(t * 16.0)
		pose.HipOffsetY = 0.92
		pose.TorsoRoll = 0.61 // +35° right (away from left wall)
		pose.TorsoPitch = 0.24
		pose.LThighPitch = 0.95 * c
		pose.RThighPitch = -0.95 * c
		pose.LKneeBend = math.Max(0.25, -0.95*c+0.55)
		pose.RKneeBend = math.Max(0.25, 0.95*c+0.55)
		pose.LArmPitch = 0.85 // inner hand stabilizing near wall
		pose.LArmRoll = 0.45
		pose.RArmPitch = -0.65 * c
		pose.RArmRoll = 0.55

	case model.AnimWallRunRight:
		// Mirror of left wall-run: banked ~35° left (away from right wall).
		c := math.Sin(t * 16.0)
		pose.HipOffsetY = 0.92
		pose.TorsoRoll = -0.61 // -35° left
		pose.TorsoPitch = 0.24
		pose.LThighPitch = 0.95 * c
		pose.RThighPitch = -0.95 * c
		pose.LKneeBend = math.Max(0.25, -0.95*c+0.55)
		pose.RKneeBend = math.Max(0.25, 0.95*c+0.55)
		pose.RArmPitch = 0.85
		pose.RArmRoll = 0.45
		pose.LArmPitch = -0.65 * c
		pose.LArmRoll = 0.55

	case model.AnimWallClimb:
		// Rapid alternating reaching hands & high-stepping scrambling legs up the smooth wall!
		c := math.Sin(t * 18.0)
		pose.HipOffsetY = 0.94 + 0.05*math.Abs(c)
		pose.TorsoPitch = -0.14
		pose.HeadPitch = 0.42 // looking up the wall
		pose.LArmPitch = 2.05 + 0.65*c
		pose.RArmPitch = 2.05 - 0.65*c
		pose.LElbowBend = 0.80 - 0.35*c
		pose.RElbowBend = 0.80 + 0.35*c
		pose.LThighPitch = 0.95 - 0.65*c
		pose.RThighPitch = 0.95 + 0.65*c
		pose.LKneeBend = 1.10 - 0.45*c
		pose.RKneeBend = 1.10 + 0.45*c

	case model.AnimWallJump:
		// Explosive diagonal twist-kick off the wall.
		pose.HipOffsetY = 0.98
		pose.TorsoYaw = 0.48
		pose.TorsoPitch = 0.16
		pose.TorsoRoll = -0.22
		pose.LThighPitch = 1.25
		pose.LKneeBend = 1.40
		pose.RThighPitch = -0.62 // kick-off leg extended
		pose.RKneeBend = 0.15
		pose.LArmPitch = 1.20
		pose.RArmPitch = 0.70

	case model.AnimLedgeHang:
		// Arms raised gripping ledge overhead, legs dangling with gentle pendulum sway.
		sway := math.Sin(t * 3.8)
		pose.HipOffsetY = 0.78
		pose.TorsoPitch = 0.05 + 0.06*sway
		pose.HeadPitch = 0.35
		pose.LArmPitch = 2.75 // straight overhead gripping ledge
		pose.RArmPitch = 2.75
		pose.LArmRoll = 0.22
		pose.RArmRoll = 0.22
		pose.LElbowBend = 0.28
		pose.RElbowBend = 0.28
		pose.LThighPitch = -0.12 + 0.14*sway
		pose.RThighPitch = -0.05 - 0.14*sway
		pose.LKneeBend = 0.38
		pose.RKneeBend = 0.48

	case model.AnimLedgeMantle:
		// Two-beat parkour vault pulling torso up and swinging knee over the ledge!
		prog := clamp01(t / model.MantleDuration)
		pose.HipOffsetY = 0.76 + 0.28*prog
		pose.TorsoPitch = 0.62 * (1.0 - prog*0.65)
		pose.LArmPitch = 2.2 - 2.4*prog // elbows driving downward
		pose.RArmPitch = 2.2 - 2.4*prog
		pose.LElbowBend = 1.35 * math.Sin(prog*math.Pi)
		pose.RElbowBend = 1.35 * math.Sin(prog*math.Pi)
		pose.LThighPitch = 1.45 * math.Sin(prog*math.Pi*0.85) // vaulting knee up
		pose.LKneeBend = 1.55 * (1.0 - prog*0.5)
		pose.RThighPitch = -0.25 + 0.45*prog
		pose.RKneeBend = 0.55

	case model.AnimGrappleSwing:
		// Left arm locked outstretched holding taut grapple line, body trailing dynamically!
		pose.HipOffsetY = 0.90
		pose.TorsoPitch = 0.32
		pose.TorsoRoll = model.Clamp(p.CameraRoll*1.8, -0.45, 0.45)
		pose.LArmPitch = 2.45
		pose.LElbowBend = 0.12
		pose.RArmPitch = -0.45
		pose.RArmRoll = 0.42
		pose.LThighPitch = -0.42
		pose.RThighPitch = -0.18
		pose.LKneeBend = 0.85
		pose.RKneeBend = 0.65
		pose.ScarfLift = 0.40

	case model.AnimParachute:
		// Both hands raised gripping parachute canopy risers overhead, legs dangling!
		sway := math.Sin(t * 2.8)
		pose.HipOffsetY = 0.90
		pose.TorsoPitch = -0.08
		pose.TorsoRoll = model.Clamp(p.CameraRoll*1.5, -0.35, 0.35)
		pose.LArmPitch = 2.55
		pose.RArmPitch = 2.55
		pose.LArmRoll = 0.38
		pose.RArmRoll = 0.38
		pose.LElbowBend = 0.35
		pose.RElbowBend = 0.35
		pose.LThighPitch = 0.15 + 0.12*sway
		pose.RThighPitch = -0.05 - 0.12*sway
		pose.LKneeBend = 0.42
		pose.RKneeBend = 0.52
		pose.ParachuteVis = true

	case model.AnimMeleeSlash:
		// Sweeping upper-body cleave overlaid on athletic stance!
		prog := clamp01(t / 0.26)
		swing := math.Sin(prog * math.Pi)
		pose.HipOffsetY = 0.88
		pose.TorsoPitch = 0.22
		pose.TorsoYaw = -0.85 + 1.95*prog
		pose.RArmPitch = 1.35 + 0.45*swing
		pose.RArmRoll = 0.85 - 1.15*prog
		pose.RElbowBend = 0.35
		pose.LArmPitch = -0.45
		pose.LArmRoll = 0.45
		pose.LThighPitch = 0.35
		pose.RThighPitch = -0.35
		pose.LKneeBend = 0.45
		pose.RKneeBend = 0.45
	}

	// Overlay melee slash arc smoothly even if triggered from another anim state.
	if p.MeleeSwingTimer > 0 && p.AnimState != model.AnimMeleeSlash {
		prog := clamp01(1.0 - p.MeleeSwingTimer/0.26)
		pose.TorsoYaw += -0.65 + 1.55*prog
		pose.RArmPitch = 1.40
		pose.RArmRoll = 0.75 - 1.25*prog
		pose.RElbowBend = 0.25
	}

	if p.ParachuteOpen {
		pose.ParachuteVis = true
	}

	_ = bob
	_ = tick
	return pose
}

// drawThirdPersonPlayer renders the 12-part stylized minimalist 3D Parkour Runner,
// equipped weapon, multi-segment jiggle scarf/cape, and optional 3D Parachute canopy.
func (r *Renderer) drawThirdPersonPlayer(pl model.Player3D, tick uint64, isRemote bool) {
	if !pl.Alive {
		return
	}
	p := r.pipe
	pose := ComputeParkourPose(pl, tick)

	// Base character horizontal orientation from Yaw.
	fwd0 := model.ForwardFromYaw(pl.Yaw)
	right0 := model.RightFromYaw(pl.Yaw)
	up0 := model.Vec3Up()

	// Rotate full body by FlipPitch (360° frontflip / backflip) and TorsoRoll (wall-run bank).
	pivot := pl.Pos.Add(model.Vec3{Y: pose.HipOffsetY}).Add(pl.BodyJiggle.Pos.Scale(0.35))

	// Apply Roll around fwd0, then FlipPitch + TorsoPitch around right axis.
	cr, sr := math.Cos(pose.TorsoRoll), math.Sin(pose.TorsoRoll)
	bRight := right0.Scale(cr).Sub(up0.Scale(sr)).Normalize()
	bUp := up0.Scale(cr).Add(right0.Scale(sr)).Normalize()
	bFwd := fwd0

	totalPitch := pose.FlipPitch + pose.TorsoPitch
	cp, sp := math.Cos(totalPitch), math.Sin(totalPitch)
	// Pitch forward tilts +bUp toward +bFwd.
	tUp := bUp.Scale(cp).Add(bFwd.Scale(sp)).Normalize()
	tFwd := bFwd.Scale(cp).Sub(bUp.Scale(sp)).Normalize()
	tRight := bRight

	// Upper-body twist (TorsoYaw) around tUp.
	cy, sy := math.Cos(pose.TorsoYaw), math.Sin(pose.TorsoYaw)
	uFwd := tFwd.Scale(cy).Add(tRight.Scale(sy)).Normalize()
	uRight := tRight.Scale(cy).Sub(tFwd.Scale(sy)).Normalize()
	uUp := tUp

	// Palette (crisp white-charcoal runner with cyan/gold visor & vivid scarf; remote peer tinted emerald-teal).
	suitCol := rgba(236, 240, 246, 255)
	limbDark := rgba(56, 64, 78, 255)
	visorCol := rgba(56, 224, 255, 255)
	scarfCol := rgba(242, 68, 48, 255)
	if isRemote {
		suitCol = rgba(210, 242, 232, 255)
		visorCol = rgba(120, 255, 168, 255)
		scarfCol = rgba(52, 196, 255, 255)
	}
	if pl.InvulnTimer > 0 && (tick/4)%2 == 0 {
		suitCol = rgba(255, 255, 255, 255)
		visorCol = rgba(255, 228, 92, 255)
	}

	// Squash/stretch torso slightly using BodyJiggle.
	jY := model.Clamp(1.0+pl.BodyJiggle.Pos.Y*0.45, 0.78, 1.25)
	jXZ := model.Clamp(1.0-pl.BodyJiggle.Pos.Y*0.22, 0.85, 1.18)

	// 1. Torso (pelvis + upper chest).
	pelvisPos := pivot
	chestPos := pivot.Add(uUp.Scale(0.32 * jY))
	p.AddOrientedBox(pelvisPos, model.Vec3{X: 0.19 * jXZ, Y: 0.14 * jY, Z: 0.13 * jXZ}, tRight, tUp, tFwd, limbDark, triDefault)
	p.AddOrientedBox(chestPos, model.Vec3{X: 0.24 * jXZ, Y: 0.26 * jY, Z: 0.15 * jXZ}, uRight, uUp, uFwd, suitCol, triDefault)

	// 2. Head + Glowing Visor.
	headPos := chestPos.Add(uUp.Scale(0.41 * jY))
	p.AddOrientedBox(headPos, model.Vec3{X: 0.16, Y: 0.17, Z: 0.16}, uRight, uUp, uFwd, suitCol, triDefault)
	visorPos := headPos.Add(uFwd.Scale(0.155)).Add(uUp.Scale(0.02))
	p.AddOrientedBox(visorPos, model.Vec3{X: 0.145, Y: 0.055, Z: 0.025}, uRight, uUp, uFwd, visorCol, triUnlit)

	// Helper to compute articulated 2-segment limb endpoints (shoulder/hip -> elbow/knee -> hand/foot).
	drawLimb := func(origin model.Vec3, sideSign, pitch, roll, bend, upperLen, lowerLen, rUpper, rLower float64, bendForward bool, colU, colL color.RGBA) (joint, end model.Vec3) {
		// Base downward direction is -uUp (for arms) or -tUp (for legs).
		// Positive pitch swings limb forward (+fwd), roll swings outward (sideSign * right).
		down := uUp.Neg()
		dirU := down.Scale(math.Cos(pitch)).Add(uFwd.Scale(math.Sin(pitch)))
		dirU = dirU.Scale(math.Cos(roll)).Add(uRight.Scale(sideSign * math.Sin(roll))).Normalize()
		joint = origin.Add(dirU.Scale(upperLen))

		bendSign := 1.0
		if !bendForward {
			bendSign = -1.0
		}
		lowerPitch := pitch + bendSign*bend
		dirL := down.Scale(math.Cos(lowerPitch)).Add(uFwd.Scale(math.Sin(lowerPitch)))
		dirL = dirL.Scale(math.Cos(roll * 0.6)).Add(uRight.Scale(sideSign * math.Sin(roll * 0.6))).Normalize()
		end = joint.Add(dirL.Scale(lowerLen))

		p.AddCylinder(origin, joint, rUpper, rUpper*0.88, 5, colU, triDefault)
		p.AddCylinder(joint, end, rLower, rLower*0.82, 5, colL, triDefault)
		return joint, end
	}

	// 3-6. Left & Right Upper Arms + Forearms.
	lShoulder := chestPos.Sub(uRight.Scale(0.28)).Add(uUp.Scale(0.16))
	rShoulder := chestPos.Add(uRight.Scale(0.28)).Add(uUp.Scale(0.16))
	_, lHand := drawLimb(lShoulder, -1, pose.LArmPitch, pose.LArmRoll, pose.LElbowBend, 0.30, 0.28, 0.068, 0.056, true, suitCol, limbDark)
	_, rHand := drawLimb(rShoulder, +1, pose.RArmPitch, pose.RArmRoll, pose.RElbowBend, 0.30, 0.28, 0.068, 0.056, true, suitCol, limbDark)

	// 7-10. Left & Right Thighs + Shins (anchored to pelvis).
	lHip := pelvisPos.Sub(tRight.Scale(0.13)).Sub(tUp.Scale(0.08))
	rHip := pelvisPos.Add(tRight.Scale(0.13)).Sub(tUp.Scale(0.08))
	_, lFoot := drawLimb(lHip, -1, pose.LThighPitch, 0.05, pose.LKneeBend, 0.42, 0.42, 0.085, 0.068, false, limbDark, suitCol)
	_, rFoot := drawLimb(rHip, +1, pose.RThighPitch, 0.05, pose.RKneeBend, 0.42, 0.42, 0.085, 0.068, false, limbDark, suitCol)
	// Crisp dark boots.
	p.AddOrientedBox(lFoot.Add(tFwd.Scale(0.05)), model.Vec3{X: 0.075, Y: 0.06, Z: 0.13}, tRight, tUp, tFwd, limbDark, triDefault)
	p.AddOrientedBox(rFoot.Add(tFwd.Scale(0.05)), model.Vec3{X: 0.075, Y: 0.06, Z: 0.13}, tRight, tUp, tFwd, limbDark, triDefault)

	// 11. Equipped Weapon in right hand (and left gauntlet if PulseGauntlets).
	r.drawWeaponModel3D(pl.ActiveWeapon(), rHand, uRight, uUp, uFwd, 0.85, triDefault)
	if pl.ActiveWeapon() == model.WeaponPulseGauntlets {
		r.drawWeaponModel3D(model.WeaponPulseGauntlets, lHand, uRight, uUp, uFwd, 0.85, triDefault)
	}

	// 12. Multi-segment Jiggle Scarf / Cape trailing behind neck driven by ScarfJiggle + velocity!
	scarfBase := chestPos.Add(uUp.Scale(0.22)).Sub(uFwd.Scale(0.14))
	velTrail := pl.Vel.Scale(-0.045).ClampLen(0.65)
	flutter := math.Sin(float64(tick)*0.22) * 0.08
	segStart := scarfBase
	for seg := 0; seg < 3; seg++ {
		frac := float64(seg+1) / 3.0
		dir := uFwd.Neg().Scale(0.32).
			Add(uUp.Scale(-0.14 + pose.ScarfLift*0.42)).
			Add(velTrail.Scale(frac)).
			Add(pl.ScarfJiggle.Pos.Scale(0.55 * frac)).
			Add(uRight.Scale(flutter * frac))
		segEnd := segStart.Add(dir)
		w := 0.16 * (1.0 - 0.18*float64(seg))
		segCol := brighten(scarfCol, 1.0-0.08*float64(seg))
		p.AddQuad(
			segStart.Sub(uRight.Scale(w)),
			segStart.Add(uRight.Scale(w)),
			segEnd.Add(uRight.Scale(w*0.85)),
			segEnd.Sub(uRight.Scale(w*0.85)),
			segCol, triDoubleSided,
		)
		segStart = segEnd
	}

	// 3D Parachute Canopy overhead when gliding!
	if pose.ParachuteVis {
		canopyPos := headPos.Add(up0.Scale(1.85))
		canopyCol := rgba(76, 218, 255, 240)
		canopyTrim := rgba(255, 212, 72, 255)
		// 3-panel curved dome canopy.
		p.AddOrientedBox(canopyPos, model.Vec3{X: 0.72, Y: 0.08, Z: 0.78}, right0, up0, fwd0, canopyCol, triDefault)
		// Left & right angled wing panels.
		wingLPos := canopyPos.Sub(right0.Scale(1.18)).Sub(up0.Scale(0.26))
		wingRPos := canopyPos.Add(right0.Scale(1.18)).Sub(up0.Scale(0.26))
		wUpL := up0.Scale(0.88).Sub(right0.Scale(0.47)).Normalize()
		wRightL := right0.Scale(0.88).Add(up0.Scale(0.47)).Normalize()
		wUpR := up0.Scale(0.88).Add(right0.Scale(0.47)).Normalize()
		wRightR := right0.Scale(0.88).Sub(up0.Scale(0.47)).Normalize()
		p.AddOrientedBox(wingLPos, model.Vec3{X: 0.58, Y: 0.07, Z: 0.72}, wRightL, wUpL, fwd0, canopyTrim, triDefault)
		p.AddOrientedBox(wingRPos, model.Vec3{X: 0.58, Y: 0.07, Z: 0.72}, wRightR, wUpR, fwd0, canopyTrim, triDefault)
		// 4 taut riser cables connecting canopy to raised hands.
		p.AddBeam3D(lHand, wingLPos.Add(fwd0.Scale(0.45)), 0.02, rgba(225, 232, 240, 220), triUnlit)
		p.AddBeam3D(lHand, wingLPos.Sub(fwd0.Scale(0.45)), 0.02, rgba(225, 232, 240, 220), triUnlit)
		p.AddBeam3D(rHand, wingRPos.Add(fwd0.Scale(0.45)), 0.02, rgba(225, 232, 240, 220), triUnlit)
		p.AddBeam3D(rHand, wingRPos.Sub(fwd0.Scale(0.45)), 0.02, rgba(225, 232, 240, 220), triUnlit)
	}

	// Subtle defensive aura ring when player has active ShieldCharges.
	if pl.ShieldCharges > 0 {
		p.AddRing3D(chestPos, up0, 0.56, 0.62, 10, rgba(84, 232, 255, 165), triUnlit)
	}
}

// drawFirstPersonViewmodel renders the stylized 3D right hand + active weapon (distinct geometry
// for all 6 weapons) and left parkour hand during wall-climb / ledge-mantle / grapple / slide.
func (r *Renderer) drawFirstPersonViewmodel(state *model.GameState3D) {
	pl := state.Player
	if !pl.Alive || state.Camera.Blend > 0.15 {
		return
	}
	p := r.pipe
	fgFlags := triNoFog | triForeground

	// Smooth stride head-bob + WeaponJiggle + recoil.
	speedXZ := pl.Vel.HorizontalLen()
	bobAmp := 0.0
	if pl.Grounded && speedXZ > 0.8 {
		bobAmp = clamp01(speedXZ/model.SprintSpeed) * 0.028
	}
	bobX := math.Cos(pl.HeadBobPhase) * bobAmp
	bobY := math.Abs(math.Sin(pl.HeadBobPhase)) * bobAmp * 1.1

	wj := pl.WeaponJiggle.Pos
	recoilZ := -pl.RecoilPitch * 0.35
	recoilY := pl.RecoilPitch * 0.18

	// Drop weapon smoothly downward as camera blends toward 3rd-person.
	blendDrop := (state.Camera.Blend / 0.15) * 0.45

	// Melee slash arc transforms right hand dynamically across the viewport!
	slashX, slashY, slashZ, slashYaw, slashRoll := 0.0, 0.0, 0.0, 0.0, 0.0
	if pl.MeleeSwingTimer > 0 {
		prog := clamp01(1.0 - pl.MeleeSwingTimer/0.26)
		arc := math.Sin(prog * math.Pi)
		slashX = -0.36 * prog
		slashY = 0.08*arc - 0.12*prog
		slashZ = 0.24 * arc
		slashYaw = -1.25 * prog
		slashRoll = -0.85 * arc
	}

	// Build weapon local frame in world space from camera basis.
	wPosView := model.Vec3{
		X: 0.30 + bobX + wj.X*0.25 + slashX,
		Y: -0.26 - bobY + wj.Y*0.25 + recoilY - blendDrop + slashY,
		Z: 0.56 + wj.Z*0.25 + recoilZ + slashZ,
	}
	wPos := p.ViewToWorld(wPosView)

	cy, sy := math.Cos(slashYaw), math.Sin(slashYaw)
	wFwd := p.CamFwd.Scale(cy).Add(p.CamRight.Scale(sy)).Normalize()
	wRight := p.CamRight.Scale(cy).Sub(p.CamFwd.Scale(sy)).Normalize()
	cr, sr := math.Cos(slashRoll), math.Sin(slashRoll)
	wUp := p.CamUp.Scale(cr).Sub(wRight.Scale(sr)).Normalize()
	wRight = wRight.Scale(cr).Add(p.CamUp.Scale(sr)).Normalize()

	// Right stylized parkour forearm + gauntlet holding weapon.
	forearmStart := wPos.Sub(wFwd.Scale(0.28)).Sub(wUp.Scale(0.14)).Add(wRight.Scale(0.08))
	p.AddCylinder(forearmStart, wPos.Sub(wFwd.Scale(0.04)), 0.055, 0.045, 5, rgba(64, 72, 86, 255), fgFlags)
	p.AddOrientedBox(wPos.Sub(wFwd.Scale(0.03)), model.Vec3{X: 0.055, Y: 0.055, Z: 0.065}, wRight, wUp, wFwd, rgba(232, 238, 245, 255), fgFlags)

	// Draw distinct 3D weapon geometry.
	activeWeapon := pl.ActiveWeapon()
	r.drawWeaponModel3D(activeWeapon, wPos, wRight, wUp, wFwd, 1.0, fgFlags)

	// Glowing melee slash trail ribbon mid-swing!
	if pl.MeleeSwingTimer > 0.05 {
		trailStart := p.ViewToWorld(model.Vec3{X: 0.38, Y: 0.06, Z: 0.72})
		trailMid := p.ViewToWorld(model.Vec3{X: 0.02, Y: -0.02, Z: 0.84})
		trailEnd := p.ViewToWorld(model.Vec3{X: -0.34, Y: -0.14, Z: 0.70})
		trailCol := rgba(82, 236, 255, 220)
		if pl.MeleeWeapon == model.WeaponGravityHammer {
			trailCol = rgba(212, 108, 255, 230)
		}
		p.AddBeam3D(trailStart, trailMid, 0.028, trailCol, fgFlags|triUnlit)
		p.AddBeam3D(trailMid, trailEnd, 0.022, trailCol, fgFlags|triUnlit)
	}

	// Dynamic Left Parkour Hand (visible during Wall-Climb, Ledge-Hang, Ledge-Mantle, Grapple, Slide, or PulseGauntlets!).
	showLeftHand := activeWeapon == model.WeaponPulseGauntlets ||
		pl.WallClimbing || pl.LedgeGrabbing || pl.Mantling || pl.Grapple.Active || pl.Sliding ||
		pl.AnimState == model.AnimWallRunLeft
	if showLeftHand {
		lx := -0.30 - bobX*0.8
		ly := -0.24 - bobY*0.8 - blendDrop
		lz := 0.54
		if pl.WallClimbing {
			// Alternating rapid climbing scramble!
			sc := math.Sin(pl.AnimTime * 18.0)
			ly = -0.05 + 0.16*sc
			lz = 0.48 + 0.10*math.Cos(pl.AnimTime*18.0)
		} else if pl.LedgeGrabbing || pl.Mantling {
			// Both hands gripping/pushing the ledge!
			ly = -0.02
			if pl.Mantling {
				ly -= clamp01(pl.MantleTimer/model.MantleDuration) * 0.22
			}
			lz = 0.50
		} else if pl.Grapple.Active {
			lx = -0.26
			ly = -0.14
			lz = 0.58
		} else if pl.Sliding {
			lx = -0.36
			ly = -0.32
			lz = 0.48
		}
		lPos := p.ViewToWorld(model.Vec3{X: lx, Y: ly, Z: lz})
		lArmStart := lPos.Sub(p.CamFwd.Scale(0.28)).Sub(p.CamUp.Scale(0.16)).Sub(p.CamRight.Scale(0.08))
		p.AddCylinder(lArmStart, lPos, 0.055, 0.045, 5, rgba(64, 72, 86, 255), fgFlags)
		p.AddOrientedBox(lPos, model.Vec3{X: 0.058, Y: 0.055, Z: 0.068}, p.CamRight, p.CamUp, p.CamFwd, rgba(232, 238, 245, 255), fgFlags)
		if activeWeapon == model.WeaponPulseGauntlets {
			r.drawWeaponModel3D(model.WeaponPulseGauntlets, lPos, p.CamRight, p.CamUp, p.CamFwd, 0.95, fgFlags)
		}
	}

	// Overhead parachute riser straps when gliding in 1st-person!
	if pl.ParachuteOpen {
		strapCol := rgba(240, 212, 86, 235)
		p.AddBeam3D(p.ViewToWorld(model.Vec3{X: -0.45, Y: 0.15, Z: 0.55}), p.ViewToWorld(model.Vec3{X: -0.26, Y: 0.48, Z: 0.65}), 0.014, strapCol, fgFlags|triUnlit)
		p.AddBeam3D(p.ViewToWorld(model.Vec3{X: 0.45, Y: 0.15, Z: 0.55}), p.ViewToWorld(model.Vec3{X: 0.26, Y: 0.48, Z: 0.65}), 0.014, strapCol, fgFlags|triUnlit)
	}
}

// drawWeaponModel3D renders distinct low-poly 3D geometry for all 3 Melee and 3 Ranged weapons.
func (r *Renderer) drawWeaponModel3D(id model.WeaponID, handPos, right, up, fwd model.Vec3, scale float64, flags triFlags) {
	p := r.pipe
	s := scale
	dark := rgba(46, 52, 64, 255)
	steel := rgba(196, 206, 220, 255)

	switch id {
	// --- 3 MELEE WEAPONS ---
	case model.WeaponKineticBlade:
		// Sleek glowing cyan energy katana blade + angled guard.
		p.AddOrientedBox(handPos.Add(up.Scale(0.06*s)), model.Vec3{X: 0.025 * s, Y: 0.12 * s, Z: 0.025 * s}, right, up, fwd, dark, flags)
		p.AddOrientedBox(handPos.Add(up.Scale(0.14*s)).Add(fwd.Scale(0.06*s)), model.Vec3{X: 0.065 * s, Y: 0.02 * s, Z: 0.065 * s}, right, up, fwd, rgba(245, 200, 62, 255), flags)
		bladeDir := up.Scale(0.65).Add(fwd.Scale(0.76)).Normalize()
		bladeUp := right.Cross(bladeDir).Normalize()
		bladePos := handPos.Add(bladeDir.Scale(0.42 * s))
		p.AddOrientedBox(bladePos, model.Vec3{X: 0.015 * s, Y: 0.042 * s, Z: 0.34 * s}, right, bladeUp, bladeDir, rgba(84, 238, 255, 255), flags|triUnlit)

	case model.WeaponGravityHammer:
		// Heavy shaft + massive glowing amethyst gravity head.
		shaftTip := handPos.Add(up.Scale(0.32 * s)).Add(fwd.Scale(0.38 * s))
		p.AddCylinder(handPos.Sub(up.Scale(0.14*s)), shaftTip, 0.026*s, 0.032*s, 5, dark, flags)
		p.AddOrientedBox(shaftTip, model.Vec3{X: 0.16 * s, Y: 0.11 * s, Z: 0.11 * s}, right, up, fwd, steel, flags)
		p.AddOrientedBox(shaftTip.Add(right.Scale(0.17*s)), model.Vec3{X: 0.03 * s, Y: 0.095 * s, Z: 0.095 * s}, right, up, fwd, rgba(196, 88, 255, 255), flags|triUnlit)
		p.AddOrientedBox(shaftTip.Sub(right.Scale(0.17*s)), model.Vec3{X: 0.03 * s, Y: 0.095 * s, Z: 0.095 * s}, right, up, fwd, rgba(196, 88, 255, 255), flags|triUnlit)

	case model.WeaponPulseGauntlets:
		// Chunky armored knuckle gauntlet with glowing shockwave emitter ring.
		gPos := handPos.Add(fwd.Scale(0.08 * s))
		p.AddOrientedBox(gPos, model.Vec3{X: 0.082 * s, Y: 0.078 * s, Z: 0.11 * s}, right, up, fwd, rgba(238, 128, 42, 255), flags)
		p.AddOrientedBox(gPos.Add(fwd.Scale(0.10*s)), model.Vec3{X: 0.072 * s, Y: 0.068 * s, Z: 0.028 * s}, right, up, fwd, rgba(255, 224, 96, 255), flags|triUnlit)

	// --- 3 RANGED WEAPONS ---
	case model.WeaponScatterCannon:
		// Wide heavy double-barrel crystal scattergun.
		body := handPos.Add(fwd.Scale(0.16 * s)).Add(up.Scale(0.04 * s))
		p.AddOrientedBox(body, model.Vec3{X: 0.072 * s, Y: 0.068 * s, Z: 0.22 * s}, right, up, fwd, dark, flags)
		p.AddOrientedBox(body.Add(fwd.Scale(0.16*s)).Add(right.Scale(0.032*s)), model.Vec3{X: 0.026 * s, Y: 0.026 * s, Z: 0.14 * s}, right, up, fwd, steel, flags)
		p.AddOrientedBox(body.Add(fwd.Scale(0.16*s)).Sub(right.Scale(0.032*s)), model.Vec3{X: 0.026 * s, Y: 0.026 * s, Z: 0.14 * s}, right, up, fwd, steel, flags)
		p.AddOrientedBox(body.Add(up.Scale(0.07*s)), model.Vec3{X: 0.045 * s, Y: 0.018 * s, Z: 0.16 * s}, right, up, fwd, rgba(255, 136, 48, 255), flags|triUnlit)

	case model.WeaponRailCarbine:
		// Long sleek sniper-railgun with twin glowing magnetic rails.
		body := handPos.Add(fwd.Scale(0.24 * s)).Add(up.Scale(0.05 * s))
		p.AddOrientedBox(body, model.Vec3{X: 0.042 * s, Y: 0.058 * s, Z: 0.30 * s}, right, up, fwd, dark, flags)
		railBase := body.Add(fwd.Scale(0.26 * s))
		p.AddOrientedBox(railBase.Add(up.Scale(0.028*s)), model.Vec3{X: 0.018 * s, Y: 0.016 * s, Z: 0.22 * s}, right, up, fwd, steel, flags)
		p.AddOrientedBox(railBase.Sub(up.Scale(0.028*s)), model.Vec3{X: 0.018 * s, Y: 0.016 * s, Z: 0.22 * s}, right, up, fwd, steel, flags)
		p.AddBeam3D(body, railBase.Add(fwd.Scale(0.20*s)), 0.014*s, rgba(76, 232, 255, 255), flags|triUnlit)

	default:
		// WeaponShardPistol (default starter): crisp SUPERHOT-style angled crystal pistol.
		body := handPos.Add(fwd.Scale(0.12 * s)).Add(up.Scale(0.05 * s))
		p.AddOrientedBox(handPos, model.Vec3{X: 0.030 * s, Y: 0.075 * s, Z: 0.038 * s}, right, up, fwd, dark, flags)
		p.AddOrientedBox(body, model.Vec3{X: 0.034 * s, Y: 0.048 * s, Z: 0.16 * s}, right, up, fwd, steel, flags)
		p.AddOrientedBox(body.Add(up.Scale(0.052*s)), model.Vec3{X: 0.022 * s, Y: 0.014 * s, Z: 0.14 * s}, right, up, fwd, rgba(64, 224, 255, 255), flags|triUnlit)
	}
}
