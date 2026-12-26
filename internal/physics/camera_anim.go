package physics

import (
	"math"

	"the-babel-tower/internal/model"
)

// updateJiggleAndAnimation steps all 4 player jiggle springs and drives the 17-state
// procedural parkour animation state machine (AnimState, AnimTime, FlipAngle, LeanAngle, CameraRoll, HeadBobPhase).
func (e *Engine) updateJiggleAndAnimation(state *model.GameState3D, input model.InputState3D, dt float64) {
	p := &state.Player
	horizSpeed := p.Vel.HorizontalLen()

	// --- 1. Step Player Jiggle Springs ---
	// Subtle mouse-look sway into WeaponJiggle.
	weaponImpulse := model.Vec3{
		X: model.Clamp(-input.LookDeltaX*1.15, -0.5, 0.5),
		Y: model.Clamp(-input.LookDeltaY*0.95, -0.42, 0.42),
		Z: 0,
	}
	// Stride bob impulse while running/sprinting on ground.
	if p.Grounded && !p.Sliding && horizSpeed > 1.2 {
		bobFreq := 8.0
		if horizSpeed > model.WalkSpeed*1.05 {
			bobFreq = 11.5
		}
		p.HeadBobPhase += dt * bobFreq
		if p.HeadBobPhase > 2*math.Pi {
			p.HeadBobPhase -= 2 * math.Pi
		}
		bobAmp := model.Clamp(horizSpeed/model.SprintSpeed, 0.2, 1.0)
		weaponImpulse.X += math.Cos(p.HeadBobPhase) * 0.12 * bobAmp
		weaponImpulse.Y += math.Abs(math.Sin(p.HeadBobPhase)) * 0.14 * bobAmp
	} else if p.WallRunning {
		p.HeadBobPhase += dt * 15.0
		if p.HeadBobPhase > 2*math.Pi {
			p.HeadBobPhase -= 2 * math.Pi
		}
	} else if p.WallClimbing {
		p.HeadBobPhase += dt * 18.0
		if p.HeadBobPhase > 2*math.Pi {
			p.HeadBobPhase -= 2 * math.Pi
		}
	} else {
		// Gentle settle when idle or airborne.
		p.HeadBobPhase = model.LerpFloat(p.HeadBobPhase, 0, model.Clamp(dt*5.0, 0, 1))
	}

	// Trailing scarf impulse opposes world velocity so the scarf streams behind the runner in 3rd-person.
	scarfImpulse := p.Vel.Scale(-0.18 * dt)
	if !p.Grounded {
		scarfImpulse.Y += 0.25 * dt
	}

	p.ViewJiggle.Step(dt, model.Vec3{})
	p.WeaponJiggle.Step(dt, weaponImpulse)
	p.BodyJiggle.Step(dt, model.Vec3{})
	p.ScarfJiggle.Step(dt, scarfImpulse)

	// --- 2. Determine Active ParkourAnimState (all 17 states) ---
	nextState := p.AnimState

	switch {
	case p.Mantling:
		nextState = model.AnimLedgeMantle
	case p.LedgeGrabbing:
		nextState = model.AnimLedgeHang
	case p.Grapple.Active && p.Grapple.Attached:
		nextState = model.AnimGrappleSwing
	case p.WallClimbing:
		nextState = model.AnimWallClimb
	case p.WallRunning:
		if p.WallRunSide < 0 {
			nextState = model.AnimWallRunLeft
		} else {
			nextState = model.AnimWallRunRight
		}
	case p.ParachuteOpen:
		nextState = model.AnimParachute
	case p.MeleeSwingTimer > 0 && p.Grounded && !p.Sliding:
		nextState = model.AnimMeleeSlash
	case p.Sliding:
		nextState = model.AnimSlide
	case p.Grounded:
		if horizSpeed < 0.6 {
			nextState = model.AnimIdle
		} else if input.SprintHeld || horizSpeed > model.WalkSpeed*1.06 {
			nextState = model.AnimSprint
		} else {
			nextState = model.AnimRun
		}
	default:
		// Airborne states: preserve acrobatic flip / wall-jump / melee-slash states until their arc completes.
		if p.MeleeSwingTimer > 0 && p.AnimState != model.AnimDoubleJumpFlip && p.AnimState != model.AnimBounceFlip {
			nextState = model.AnimMeleeSlash
		} else if p.AnimState == model.AnimDoubleJumpFlip && p.AnimTime < 0.44 {
			nextState = model.AnimDoubleJumpFlip
		} else if p.AnimState == model.AnimBounceFlip && p.AnimTime < 0.56 {
			nextState = model.AnimBounceFlip
		} else if p.AnimState == model.AnimWallJump && p.AnimTime < 0.28 {
			nextState = model.AnimWallJump
		} else if p.Vel.Y > 1.2 {
			nextState = model.AnimJump
		} else {
			nextState = model.AnimFall
		}
	}

	if nextState != p.AnimState {
		p.AnimState = nextState
		p.AnimTime = 0
		if nextState != model.AnimDoubleJumpFlip && nextState != model.AnimBounceFlip {
			p.FlipAngle = 0
		}
	} else {
		p.AnimTime += dt
	}

	// --- 3. Advance FlipAngle, LeanAngle, and CameraRoll ---
	switch p.AnimState {
	case model.AnimDoubleJumpFlip:
		// Stylish 360° forward parkour flip (0 -> 2π over 0.42s).
		progress := model.Clamp(p.AnimTime/0.42, 0, 1)
		p.FlipAngle = progress * 2.0 * math.Pi
	case model.AnimBounceFlip:
		// Joyful aerial backflip (0 -> -2π over 0.55s).
		progress := model.Clamp(p.AnimTime/0.55, 0, 1)
		p.FlipAngle = -progress * 2.0 * math.Pi
	default:
		p.FlipAngle = model.LerpFloat(p.FlipAngle, 0, model.Clamp(dt*14.0, 0, 1))
	}

	targetLean := 0.0
	targetRoll := 0.0
	const deg2rad = math.Pi / 180.0

	switch p.AnimState {
	case model.AnimIdle:
		targetLean = 0
		targetRoll = 0
	case model.AnimRun:
		targetLean = 8.0 * deg2rad
		targetRoll = -input.MoveRight * 1.5 * deg2rad
	case model.AnimSprint:
		targetLean = 18.0 * deg2rad
		targetRoll = -input.MoveRight * 2.5 * deg2rad
	case model.AnimJump, model.AnimWallJump:
		targetLean = 6.0 * deg2rad
		targetRoll = -input.MoveRight * 2.0 * deg2rad
	case model.AnimFall:
		targetLean = -6.0 * deg2rad
		targetRoll = -input.MoveRight * 2.0 * deg2rad
	case model.AnimSlide:
		targetLean = -38.0 * deg2rad
		targetRoll = -input.MoveRight * 4.5 * deg2rad
	case model.AnimWallRunLeft:
		// Wall is on left -> bank camera right (+11°).
		targetLean = 22.0 * deg2rad
		targetRoll = 11.0 * deg2rad
	case model.AnimWallRunRight:
		// Wall is on right -> bank camera left (-11°).
		targetLean = -22.0 * deg2rad
		targetRoll = -11.0 * deg2rad
	case model.AnimWallClimb:
		targetLean = -8.0 * deg2rad
		targetRoll = math.Sin(p.HeadBobPhase) * 2.2 * deg2rad
	case model.AnimLedgeHang:
		targetLean = 0
		targetRoll = 0
	case model.AnimLedgeMantle:
		t := model.Clamp(p.MantleTimer/model.MantleDuration, 0, 1)
		targetLean = (1.0 - t) * 26.0 * deg2rad
		targetRoll = 0
	case model.AnimGrappleSwing:
		targetLean = 16.0 * deg2rad
		targetRoll = -input.MoveRight * 8.0 * deg2rad
	case model.AnimParachute:
		targetLean = input.MoveForward * 12.0 * deg2rad
		targetRoll = -input.MoveRight * 9.0 * deg2rad
	case model.AnimMeleeSlash:
		targetLean = 14.0 * deg2rad
		targetRoll = -5.0 * deg2rad
	}

	lerpRate := model.Clamp(dt*9.0, 0, 1)
	p.LeanAngle = model.LerpFloat(p.LeanAngle, targetLean, lerpRate)
	p.CameraRoll = model.LerpFloat(p.CameraRoll, targetRoll, lerpRate)
}

// updateCamera synchronizes Camera3D with Player3D, handling smooth 1st <-> 3rd person
// blending, raycast wall pull-in in 3rd-person, dynamic speed FOV, head-bob, and screen shake.
func (e *Engine) updateCamera(state *model.GameState3D, dt float64) {
	p := &state.Player
	cam := &state.Camera
	room := state.Room

	// Ensure sane defaults if caller zero-initialized Camera3D.
	if cam.FOVDeg <= 0 {
		cam.FOVDeg = model.DefaultFOVDeg
	}
	if cam.Near <= 0 {
		cam.Near = model.NearPlane
	}
	if cam.Far <= 0 {
		cam.Far = model.FarPlane
	}

	cam.ThirdPerson = p.ThirdPerson

	// Smooth 1st <-> 3rd person blend (0.0 = 1st-person, 1.0 = 3rd-person).
	targetBlend := 0.0
	if cam.ThirdPerson {
		targetBlend = 1.0
	}
	if cam.Blend < targetBlend {
		cam.Blend = math.Min(targetBlend, cam.Blend+model.CameraBlendSpeed*dt)
	} else if cam.Blend > targetBlend {
		cam.Blend = math.Max(targetBlend, cam.Blend-model.CameraBlendSpeed*dt)
	}

	// Smoothstep easing for tactile camera transition.
	blendT := cam.Blend * cam.Blend * (3.0 - 2.0*cam.Blend)

	cam.Yaw = p.Yaw
	cam.Pitch = model.Clamp(p.Pitch+p.RecoilPitch, -maxPitch82Rad, maxPitch82Rad)
	cam.Roll = p.CameraRoll
	cam.Jiggle.Step(dt, model.Vec3{})

	// 1st-person eye position + stride head-bob.
	eyePos := p.EyePos()
	if p.Grounded && !p.Sliding && p.Vel.HorizontalLen() > 1.2 {
		bobAmp := model.Clamp(p.Vel.HorizontalLen()/model.SprintSpeed, 0.2, 1.0)
		eyePos.Y += math.Abs(math.Sin(p.HeadBobPhase)) * 0.045 * bobAmp
	} else if p.WallClimbing {
		eyePos.Y += math.Sin(p.HeadBobPhase) * 0.04
	}

	// 3rd-person over-shoulder desired camera with raycast pull-in against platforms & shaft walls.
	pivot := model.Vec3{
		X: p.Pos.X,
		Y: p.Pos.Y + model.ThirdPersonHeight,
		Z: p.Pos.Z,
	}
	lookFwd := model.ForwardFromYawPitch(cam.Yaw, cam.Pitch)
	right := model.RightFromYaw(cam.Yaw)

	// Offset behind look direction + slight right shoulder offset.
	desiredOffset := lookFwd.Scale(-model.ThirdPersonDist).Add(right.Scale(model.ThirdPersonShoulder))
	desiredDist := desiredOffset.Len()
	effDist := desiredDist
	tpPos := pivot.Add(desiredOffset)

	if desiredDist > 1e-4 && room != nil {
		rayDir := desiredOffset.Scale(1.0 / desiredDist)
		hit := raycastWorld(room, pivot, rayDir, desiredDist)
		if hit.hit {
			const wallPad = 0.28
			effDist = math.Max(0.45, hit.dist-wallPad)
			tpPos = pivot.Add(rayDir.Scale(effDist))
		}
		// Final hard clamp inside shaft walls with padding so camera can never clip outside.
		halfW := roomHalfWidth(room) - 0.22
		maxH := roomHeight(room) - 0.22
		tpPos.X = model.Clamp(tpPos.X, -halfW, halfW)
		tpPos.Z = model.Clamp(tpPos.Z, -halfW, halfW)
		tpPos.Y = model.Clamp(tpPos.Y, room.EffectiveLavaY()+0.35, maxH)
		effDist = tpPos.Sub(pivot).Len()
	}
	cam.ThirdPersonDist = effDist

	cam.Pos = eyePos.Lerp(tpPos, blendT)

	// Decay screen shake timers here; render/pipeline3d.go applies visual cam.Jiggle.Pos and scaled shake once.
	if cam.ShakeTime > 0 {
		cam.ShakeTime -= dt
		if cam.ShakeTime <= 0 {
			cam.ShakeTime = 0
			cam.ShakeMag = 0
		}
	}

	// Dynamic speed FOV (widens smoothly on sprint, slide, wall-run, dash, grapple).
	targetFOV := model.DefaultFOVDeg
	horizSpd := p.Vel.HorizontalLen()
	if p.DashTimer > 0 || (p.Grapple.Active && p.Grapple.Attached) {
		targetFOV = model.SprintFOVDeg + 4.0
	} else if p.Sliding || p.WallRunning || horizSpd > model.WalkSpeed*1.12 {
		speedRatio := model.Clamp((horizSpd-model.WalkSpeed)/(model.SlideInitialSpeed-model.WalkSpeed), 0, 1)
		targetFOV = model.LerpFloat(model.DefaultFOVDeg, model.SprintFOVDeg+2.5, speedRatio)
	}
	cam.FOVDeg = model.LerpFloat(cam.FOVDeg, targetFOV, model.Clamp(dt*7.5, 0, 1))
}
