package physics

import (
	"image/color"
	"math"

	"the-babel-tower/internal/model"
)

const (
	maxPitch82Rad  = 82.0 * math.Pi / 180.0
	wallProbeDist  = 0.26
	ledgeProbeDist = 0.58
)

type wallHitInfo struct {
	hit            bool
	normal         model.Vec3
	platID         int
	isWallRunPanel bool
	wallTopY       float64
	dist           float64
}

// updatePlayerMovement handles 3D look, walk/sprint/crouch/slide, air-strafe,
// jump/double-jump/bounce, wall-run & wall-jump, short-duration smooth wall-climb,
// automatic ledge-grab & mantle/vault, and 3D collision resolution.
func (e *Engine) updatePlayerMovement(state *model.GameState3D, input model.InputState3D, carriedDelta, carriedVel model.Vec3, dt float64) {
	p := &state.Player
	room := state.Room

	// --- 1. Mouse Look & Camera Mode Toggle ---
	p.Yaw = model.WrapAngle(p.Yaw + input.LookDeltaX)
	p.Pitch = model.Clamp(p.Pitch+input.LookDeltaY, -maxPitch82Rad, maxPitch82Rad)
	if input.ToggleCameraPressed {
		p.ThirdPerson = !p.ThirdPerson
	}

	// Ensure player defaults if caller left Radius/Height unset.
	if p.Radius <= 0 {
		p.Radius = model.PlayerRadius
	}
	if p.Height <= 0 {
		p.Height = model.PlayerHeight
	}

	// --- 2. Timers, Coyote, Jump Buffer & Stamina/Fuel Regen ---
	if input.JumpPressed {
		p.JumpBufferTimer = model.JumpBufferTime
	} else if p.JumpBufferTimer > 0 {
		p.JumpBufferTimer = math.Max(0, p.JumpBufferTimer-dt)
	}

	if p.Grounded {
		p.CoyoteTimer = model.CoyoteTime
		p.JumpsRemaining = p.Stats.ExtraJumps
		p.WallRunTimer = 0
		p.WallRunning = false
		p.WallClimbing = false
		p.WallClimbTimer = 0
		p.ParachuteOpen = false
		maxStam := p.MaxWallClimbStamina()
		p.WallClimbStamina = math.Min(maxStam, p.WallClimbStamina+model.WallClimbStaminaRegen*dt)
		if p.Stats.HasJetpack {
			maxFuel := p.Stats.JetpackFuelMax
			if maxFuel <= 0 {
				maxFuel = model.BaseJetpackFuel
			}
			p.JetpackFuel = math.Min(maxFuel, p.JetpackFuel+maxFuel*1.5*dt)
		}
		if p.Stats.SynLightningPull && p.Grapple.Cooldown > 0 {
			p.Grapple.Cooldown = 0
		}
	} else if p.CoyoteTimer > 0 {
		p.CoyoteTimer = math.Max(0, p.CoyoteTimer-dt)
	}

	// --- 3. Active Mantle / Vault Arc ---
	if p.Mantling {
		e.stepMantle(state, dt)
		e.prevJumpHeld = input.JumpHeld
		return
	}

	// --- 4. Ledge-Grab Hang State ---
	if p.LedgeGrabbing {
		if e.stepLedgeHang(state, input, dt) {
			e.prevJumpHeld = input.JumpHeld
			return
		}
	}

	// --- 5. Active Movement Abilities (Grapple, Air-Dash, Blink) ---
	overrideMove := e.updateActiveAbilities(state, input, dt)

	fwdHoriz := model.ForwardFromYaw(p.Yaw)
	rightHoriz := model.RightFromYaw(p.Yaw)
	wish := fwdHoriz.Scale(input.MoveForward).Add(rightHoriz.Scale(input.MoveRight))
	if wish.LenSq() > 1.0 {
		wish = wish.Normalize()
	}

	// --- 6. Wall-Climb & Wall-Run (Airborne Parkour on Vertical Walls) ---
	if !overrideMove && !p.Grounded {
		e.updateWallParkour(state, input, fwdHoriz, rightHoriz, dt)
		if p.Mantling || p.LedgeGrabbing {
			e.prevJumpHeld = input.JumpHeld
			return
		}
	} else if overrideMove {
		p.WallRunning = false
		p.WallClimbing = false
	}

	// --- 7. Standard Ground / Crouch-Slide / Air Movement ---
	if !overrideMove && !p.WallClimbing && !p.WallRunning {
		e.updateGroundAndAir(state, input, wish, fwdHoriz, rightHoriz, dt)
	}

	// --- 8. Variable Jump Cut & Jump Execution ---
	if e.prevJumpHeld && !input.JumpHeld && p.Vel.Y > 2.0 && !p.WallClimbing && !p.Grapple.Attached && p.DashTimer <= 0 {
		p.Vel.Y *= 0.55
	}

	if p.JumpBufferTimer > 0 && !p.LedgeGrabbing && !p.Mantling {
		e.tryConsumeJump(state, input, wish, carriedVel)
	}

	// --- 9. 3D Axis-Separated Collision Resolution ---
	wasGrounded := p.Grounded
	preLandVelY := p.Vel.Y
	standingPlat := e.moveAndCollidePlayer(state, dt, carriedDelta)

	// --- 10. Landing Feedback, Bounce Pads, Crumble & Shockwave ---
	if !wasGrounded && p.Grounded && standingPlat != nil {
		e.handleLanding(state, standingPlat, preLandVelY)
	} else if p.Grounded && standingPlat != nil {
		// Trigger crumble if player walked onto an intact crumble block.
		if standingPlat.Type == model.PlatformCrumble && standingPlat.CrumbleState == 0 {
			standingPlat.CrumbleState = 1
		}
		// Bounce immediately if walking onto a bounce pad.
		if standingPlat.Type == model.PlatformBounce {
			e.triggerBouncePad(state, standingPlat)
		}
	}

	// --- 11. Automatic Ledge-Grab Detection (Airborne near Platform Top Edge) ---
	if !p.Grounded && !p.LedgeGrabbing && !p.Mantling && !p.Grapple.Attached && p.DashTimer <= 0 && p.LedgeCooldown <= 0 {
		e.tryLedgeGrab(state, input, fwdHoriz)
	}

	// Clear wall states if room nil or landed.
	if room != nil && p.Grounded {
		p.WallRunning = false
		p.WallClimbing = false
		p.WallClimbTimer = 0
		p.ParachuteOpen = false
	}

	e.prevJumpHeld = input.JumpHeld
}

// stepMantle smoothly vaults the player from MantleStartPos onto LedgeTargetPos over MantleDuration.
func (e *Engine) stepMantle(state *model.GameState3D, dt float64) {
	p := &state.Player
	p.MantleTimer += dt

	speedMult := model.Clamp(p.Stats.WallClimbMult, 1.0, 1.65)
	dur := model.MantleDuration / speedMult
	if dur < 0.14 {
		dur = 0.14
	}
	t := model.Clamp(p.MantleTimer/dur, 0, 1)

	// Two-beat vault curve: rise first, then glide smoothly onto top surface.
	ty := smoothstep(model.Clamp(t*1.25, 0, 1))
	txz := smoothstep(model.Clamp((t-0.12)/0.88, 0, 1))
	arc := 0.14 * math.Sin(t*math.Pi)

	p.Pos.X = model.LerpFloat(p.MantleStartPos.X, p.LedgeTargetPos.X, txz)
	p.Pos.Z = model.LerpFloat(p.MantleStartPos.Z, p.LedgeTargetPos.Z, txz)
	p.Pos.Y = model.LerpFloat(p.MantleStartPos.Y, p.LedgeTargetPos.Y, ty) + arc
	p.Vel = model.Vec3Zero()

	if t >= 1.0 {
		p.Mantling = false
		p.MantleTimer = 0
		p.Pos = p.LedgeTargetPos
		p.Grounded = true
		p.StandingPlatID = p.LedgePlatID
		p.LedgePlatID = -1
		p.WallClimbStamina = p.MaxWallClimbStamina()
		p.JumpsRemaining = p.Stats.ExtraJumps

		// Carry slight forward vault momentum onto the platform.
		inward := p.LedgeNormal.Neg().Horizontal()
		if inward.LenSq() < 1e-6 {
			inward = model.ForwardFromYaw(p.Yaw)
		} else {
			inward = inward.Normalize()
		}
		p.Vel = inward.Scale(4.6 * p.Stats.MoveSpeedMult)
		p.ViewJiggle.AddImpulse(model.Vec3{Y: 2.2})
		p.BodyJiggle.AddImpulse(model.Vec3{Y: 1.8})
	}
}

// stepLedgeHang handles hanging on a ledge (mantle on Jump/Forward, drop on Crouch, wall-kick if facing away).
// Returns true if player remains in ledge/mantle state for this tick.
func (e *Engine) stepLedgeHang(state *model.GameState3D, input model.InputState3D, dt float64) bool {
	p := &state.Player
	p.Vel = model.Vec3Zero()
	p.Grounded = false

	// Drop off cleanly on Crouch.
	if input.CrouchHeld {
		p.LedgeGrabbing = false
		p.LedgePlatID = -1
		p.LedgeCooldown = model.LedgeDropCooldown
		p.Vel = p.LedgeNormal.Scale(1.8).Add(model.Vec3{Y: -1.0})
		return false
	}

	fwd := model.ForwardFromYaw(p.Yaw)
	// Kick off away from the wall if looking away and pressing Jump.
	if input.JumpPressed && fwd.Dot(p.LedgeNormal) > 0.35 {
		n := p.LedgeNormal
		p.LedgeGrabbing = false
		p.LedgePlatID = -1
		p.LedgeCooldown = model.LedgeDropCooldown
		p.JumpBufferTimer = 0
		e.performWallJump(state, n)
		return false
	}

	// Mantle / Vault onto platform on Jump or Forward.
	if input.JumpPressed || input.MoveForward > 0.35 {
		e.startMantle(state)
		return true
	}

	return true
}

func (e *Engine) startMantle(state *model.GameState3D) {
	p := &state.Player
	p.LedgeGrabbing = false
	p.WallClimbing = false
	p.WallRunning = false
	p.Mantling = true
	p.MantleTimer = 0
	p.MantleStartPos = p.Pos
	p.JumpBufferTimer = 0
	p.ViewJiggle.AddImpulse(model.Vec3{Y: -1.9})
	p.WeaponJiggle.AddImpulse(model.Vec3{Y: -1.4, Z: 0.8})
	state.QueueSound(model.SoundMantle)
}

// updateWallParkour handles Short-Duration Smooth Wall-Climb and 3D Wall-Run.
func (e *Engine) updateWallParkour(state *model.GameState3D, input model.InputState3D, fwdHoriz, rightHoriz model.Vec3, dt float64) {
	p := &state.Player
	room := state.Room

	// --- A. Short-Duration Smooth Wall-Climb (Arrampicata su superfici lisce) ---
	frontWall := detectWallInFront(p, room, wallProbeDist+0.12)
	sameLocked := e.wallJumpLockTimer > 0 && frontWall.hit && frontWall.normal.Dot(e.wallJumpLockNormal) > 0.85
	wantsClimb := input.MoveForward > 0.35 && (input.JumpHeld || input.SprintHeld)

	if frontWall.hit && !sameLocked && wantsClimb && p.WallClimbStamina > 0.001 && !p.ParachuteOpen {
		p.WallClimbing = true
		p.WallRunning = false
		p.WallNormal = frontWall.normal
		p.WallClimbTimer += dt
		p.WallClimbStamina = math.Max(0, p.WallClimbStamina-dt)
		e.wallCoyoteTimer = 0.14
		e.wallCoyoteNormal = frontWall.normal

		// Smooth upward scramble speed tapering gently over the final 0.15s of stamina.
		taper := model.Clamp(p.WallClimbStamina/0.15, 0.40, 1.0)
		p.Vel.Y = model.WallClimbSpeed * taper

		// Hug wall and permit subtle lateral adjustment.
		lat := rightHoriz.Scale(input.MoveRight * 2.2)
		p.Vel.X = lat.X - frontWall.normal.X*0.6
		p.Vel.Z = lat.Z - frontWall.normal.Z*0.6

		e.stepSoundAccum += dt
		if e.stepSoundAccum >= 0.18 {
			e.stepSoundAccum = 0
			state.QueueSound(model.SoundWallClimbStep)
			p.WeaponJiggle.AddImpulse(model.Vec3{Y: 0.9})
		}

		// Seamless transition to Ledge-Grab / Mantle at top of climbable block/pillar.
		if frontWall.platID >= 0 && frontWall.wallTopY-p.Pos.Y <= model.MantleMaxHeight+0.15 && p.LedgeCooldown <= 0 {
			if e.tryLedgeGrab(state, input, fwdHoriz) {
				e.startMantle(state)
				return
			}
		}

		if p.WallClimbStamina <= 0 {
			p.WallClimbing = false
			p.WallClimbTimer = 0
		}
		return
	}

	if p.WallClimbing {
		p.WallClimbing = false
		p.WallClimbTimer = 0
	}

	// --- B. 3D Wall-Run ---
	sideWall := detectAdjacentWall(p, room, wallProbeDist)
	if !sideWall.hit {
		p.WallRunning = false
		p.WallRunSide = 0
		return
	}

	if e.wallJumpLockTimer > 0 && sideWall.normal.Dot(e.wallJumpLockNormal) > 0.85 {
		p.WallRunning = false
		p.WallRunSide = 0
		return
	}

	// Refresh wall coyote whenever hugging any vertical surface while airborne.
	e.wallCoyoteTimer = 0.14
	e.wallCoyoteNormal = sideWall.normal

	maxRunTime := model.WallRunMaxTime * p.Stats.WallRunMult
	if p.Stats.SynSpiderMaster {
		maxRunTime *= 1.45
	}
	facingStraightIntoWall := math.Abs(fwdHoriz.Dot(sideWall.normal)) > 0.78
	horizSpeed := p.Vel.HorizontalLen()
	canWallRun := !p.ParachuteOpen && !facingStraightIntoWall &&
		p.WallRunTimer < maxRunTime &&
		p.Vel.Y > -16.0 &&
		(horizSpeed >= 4.0 || input.MoveForward > 0.35)

	if !canWallRun {
		p.WallRunning = false
		p.WallRunSide = 0
		return
	}

	// Determine wall side relative to player right vector:
	// WallNormal points AWAY from wall toward player.
	// If Right.Dot(WallNormal) < 0, wall is on the RIGHT (+1); if > 0, wall is on the LEFT (-1).
	sideDot := rightHoriz.Dot(sideWall.normal)
	if sideDot < 0 {
		p.WallRunSide = 1
	} else {
		p.WallRunSide = -1
	}

	p.WallRunning = true
	p.WallNormal = sideWall.normal
	p.WallRunTimer += dt

	// Tangent along the wall aligned with player look direction.
	tangent := fwdHoriz.Sub(sideWall.normal.Scale(fwdHoriz.Dot(sideWall.normal)))
	if tangent.LenSq() < 1e-6 {
		tangent = model.Vec3Up().Cross(sideWall.normal)
	}
	tangent = tangent.Normalize()

	runSpeed := model.WallRunSpeed * p.Stats.MoveSpeedMult
	if sideWall.isWallRunPanel {
		runSpeed *= 1.10
		p.JumpsRemaining = p.Stats.ExtraJumps
	}

	curTangentSpd := p.Vel.Dot(tangent)
	if curTangentSpd < runSpeed {
		curTangentSpd = model.LerpFloat(curTangentSpd, runSpeed, model.Clamp(dt*14.0, 0, 1))
	}
	// Slight hug force into wall so player tracks cleanly along the panel.
	p.Vel.X = tangent.X*curTangentSpd - sideWall.normal.X*0.8
	p.Vel.Z = tangent.Z*curTangentSpd - sideWall.normal.Z*0.8

	// Reduced gravity during wall-run.
	g := model.Gravity * p.Stats.GravityMult * model.WallRunGravityMult
	p.Vel.Y -= g * dt
	minVY := -1.8
	if p.Stats.SynSpiderMaster {
		minVY = 0.0
	}
	if p.Vel.Y < minVY {
		p.Vel.Y = minVY
	}

	e.stepSoundAccum += dt
	if e.stepSoundAccum >= 0.22 {
		e.stepSoundAccum = 0
		state.QueueSound(model.SoundWallRunStep)
	}
}

// updateGroundAndAir applies grounded walking/sprinting/crouch-sliding, ice friction,
// air-strafe acceleration, gravity, parachute glide, and jetpack thrust.
func (e *Engine) updateGroundAndAir(state *model.GameState3D, input model.InputState3D, wish, fwdHoriz, rightHoriz model.Vec3, dt float64) {
	p := &state.Player
	horizVel := p.Vel.Horizontal()
	horizSpeed := horizVel.Len()

	if p.Grounded {
		// Trigger crouch-slide when sprinting/moving fast and holding Crouch.
		if input.CrouchHeld && !p.Sliding && horizSpeed >= 7.0 {
			p.Sliding = true
			p.Crouching = true
			p.SlideTimer = model.SlideDuration
			slideDir := horizVel.Normalize()
			burst := math.Max(horizSpeed+2.8, model.SlideInitialSpeed*p.Stats.MoveSpeedMult)
			maxSlide := 18.5 * p.Stats.MoveSpeedMult
			if burst > maxSlide {
				burst = maxSlide
			}
			p.Vel.X = slideDir.X * burst
			p.Vel.Z = slideDir.Z * burst
			p.ViewJiggle.AddImpulse(model.Vec3{Y: -2.4})
			state.QueueSound(model.SoundSlide)
		}

		if p.Sliding {
			p.Crouching = true
			p.SlideTimer -= dt

			// Downhill ramp slide boost.
			if plat := findPlatformByID(state.Room, p.StandingPlatID); plat != nil && plat.Type == model.PlatformRamp {
				downhill := plat.RampDir.Horizontal().Neg()
				if downhill.LenSq() > 1e-6 {
					downhill = downhill.Normalize()
					if horizVel.Normalize().Dot(downhill) > 0.2 {
						p.Vel.X += downhill.X * 14.0 * dt
						p.Vel.Z += downhill.Z * 14.0 * dt
					}
				}
			}

			// Slight lateral steering during slide.
			if math.Abs(input.MoveRight) > 0.05 {
				p.Vel.X += rightHoriz.X * input.MoveRight * 10.0 * dt
				p.Vel.Z += rightHoriz.Z * input.MoveRight * 10.0 * dt
			}

			fric := model.SlideFriction
			if p.OnIce {
				fric = model.IceFriction * 0.65
			}
			damp := math.Exp(-fric * dt)
			p.Vel.X *= damp
			p.Vel.Z *= damp

			if !input.CrouchHeld || p.SlideTimer <= 0 || p.Vel.HorizontalLen() < model.SlideMinSpeed {
				p.Sliding = false
			}
			return
		}

		// Standard grounded walk / sprint / crouch.
		p.Crouching = input.CrouchHeld
		targetSpd := model.WalkSpeed
		if p.Crouching {
			targetSpd = model.CrouchSpeed
		} else if input.SprintHeld && input.MoveForward > 0.1 {
			targetSpd = model.SprintSpeed
		}
		targetSpd *= p.Stats.MoveSpeedMult

		// Ground friction (significantly lower on Ice slabs).
		fric := model.GroundFriction
		accel := model.GroundAccel
		if p.OnIce {
			fric = model.IceFriction
			accel = model.GroundAccel * 0.24
		}

		if wish.ApproxZero() {
			damp := math.Exp(-fric * dt)
			p.Vel.X *= damp
			p.Vel.Z *= damp
			if p.Vel.HorizontalLen() < 0.05 {
				p.Vel.X = 0
				p.Vel.Z = 0
			}
		} else {
			desired := wish.Scale(targetSpd)
			if p.OnIce {
				// On ice, blend slowly toward desired velocity so momentum carries.
				delta := desired.Sub(horizVel)
				maxStep := accel * dt
				delta = delta.ClampLen(maxStep)
				p.Vel.X += delta.X
				p.Vel.Z += delta.Z
			} else {
				// Crisp non-ice ground acceleration + friction.
				damp := math.Exp(-fric * 0.55 * dt)
				cur := horizVel.Scale(damp)
				delta := desired.Sub(cur)
				maxStep := accel * dt
				delta = delta.ClampLen(maxStep)
				p.Vel.X = cur.X + delta.X
				p.Vel.Z = cur.Z + delta.Z
			}
		}
		return
	}

	// --- Airborne Movement (Air-Strafe + Gravity + Parachute/Jetpack) ---
	p.Sliding = false
	p.Crouching = input.CrouchHeld

	airAccel := model.AirAccel
	if p.ParachuteOpen {
		airAccel *= model.BaseParachuteHorizBoost * 1.45
	}
	if p.Stats.SynWindWalker {
		airAccel *= 1.30
	}

	maxAirSpeed := model.WalkSpeed * p.Stats.MoveSpeedMult
	if input.SprintHeld {
		maxAirSpeed = model.SprintSpeed * p.Stats.MoveSpeedMult
	}
	if p.ParachuteOpen {
		maxAirSpeed *= model.BaseParachuteHorizBoost
	}

	if !wish.ApproxZero() {
		// Source-style air acceleration preserving excess momentum (e.g. from slide-jump/grapple).
		wishDir := wish.Normalize()
		currentProj := horizVel.Dot(wishDir)
		addSpeed := maxAirSpeed - currentProj
		if addSpeed > 0 {
			accelStep := airAccel * dt
			if accelStep > addSpeed {
				accelStep = addSpeed
			}
			p.Vel.X += wishDir.X * accelStep
			p.Vel.Z += wishDir.Z * accelStep
		}
	} else {
		drag := math.Exp(-model.AirDrag * dt)
		p.Vel.X *= drag
		p.Vel.Z *= drag
	}

	// Gravity (reduced briefly during SkyHook turbo-glide).
	g := model.Gravity * p.Stats.GravityMult
	if e.skyHookBoostTimer > 0 {
		g *= 0.20
	}
	p.Vel.Y -= g * dt

	// Jetpack & Parachute vertical modifiers.
	e.updateAirborneGadgets(state, input, fwdHoriz, dt)

	if p.Vel.Y < -model.MaxFallSpeed {
		p.Vel.Y = -model.MaxFallSpeed
	}
}

// tryConsumeJump executes Ground/Coyote Jump, Slide-Jump, Wall-Jump, or Extra Air-Jump.
func (e *Engine) tryConsumeJump(state *model.GameState3D, input model.InputState3D, wish, carriedVel model.Vec3) {
	p := &state.Player

	// 1. Ground or Coyote Jump
	if p.Grounded || p.CoyoteTimer > 0 {
		jumpV := model.JumpVel * p.Stats.JumpVelMult
		if p.Sliding {
			jumpV *= 1.05
			p.Vel.X *= 1.06
			p.Vel.Z *= 1.06
			p.Sliding = false
			p.SlideTimer = 0
		}
		if !carriedVel.ApproxZero() {
			p.Vel.X += carriedVel.X * 0.75
			p.Vel.Z += carriedVel.Z * 0.75
			if carriedVel.Y > 0 {
				jumpV += carriedVel.Y * 0.5
			}
		}
		p.Vel.Y = jumpV
		p.Grounded = false
		p.OnIce = false
		p.StandingPlatID = -1
		p.CoyoteTimer = 0
		p.JumpBufferTimer = 0
		p.BodyJiggle.AddImpulse(model.Vec3{Y: 2.8})
		p.WeaponJiggle.AddImpulse(model.Vec3{Y: -1.1})
		state.QueueSound(model.SoundJump)
		return
	}

	// 2. Wall-Jump (from Wall-Run, Wall-Climb, or brief Wall-Coyote)
	if p.WallRunning || (p.WallClimbing && p.WallClimbTimer > 0.05) || e.wallCoyoteTimer > 0 {
		n := p.WallNormal
		if n.ApproxZero() {
			n = e.wallCoyoteNormal
		}
		if !n.ApproxZero() {
			p.JumpBufferTimer = 0
			e.performWallJump(state, n)
			return
		}
	}

	// 3. Double-Jump / Extra Air-Jumps (triggers AnimDoubleJumpFlip!)
	if p.JumpsRemaining > 0 && !p.WallClimbing && !p.WallRunning && !p.Grapple.Attached {
		p.JumpsRemaining--
		p.JumpBufferTimer = 0
		p.ParachuteOpen = false
		p.Vel.Y = model.JumpVel * 0.94 * p.Stats.JumpVelMult

		if !wish.ApproxZero() {
			airSpd := math.Max(p.Vel.HorizontalLen(), model.WalkSpeed*p.Stats.MoveSpeedMult)
			wishDir := wish.Normalize()
			p.Vel.X = wishDir.X * airSpd
			p.Vel.Z = wishDir.Z * airSpd
		}

		p.AnimState = model.AnimDoubleJumpFlip
		p.AnimTime = 0
		p.FlipAngle = 0
		p.BodyJiggle.AddImpulse(model.Vec3{Y: 3.2})
		p.ViewJiggle.AddImpulse(model.Vec3{Y: 1.4})
		spawnBurstParticles(state, p.Pos, color.RGBA{R: 180, G: 235, B: 255, A: 255}, 8, 3.8)
		state.QueueSound(model.SoundDoubleJump)
	}
}

// performWallJump launches the player upward and away from wallNormal with preserved tangential speed.
func (e *Engine) performWallJump(state *model.GameState3D, wallNormal model.Vec3) {
	p := &state.Player
	n := wallNormal.Horizontal()
	if n.LenSq() < 1e-6 {
		n = model.ForwardFromYaw(p.Yaw)
	} else {
		n = n.Normalize()
	}

	mult := p.Stats.WallJumpMult
	if mult <= 0 {
		mult = 1.0
	}

	// Preserve tangential horizontal momentum along the wall while adding outward kick.
	horiz := p.Vel.Horizontal()
	tangentVel := horiz.Sub(n.Scale(horiz.Dot(n))).Scale(1.05)
	outVel := n.Scale(model.WallJumpOutVel * mult)

	p.Vel.X = tangentVel.X + outVel.X
	p.Vel.Z = tangentVel.Z + outVel.Z
	p.Vel.Y = model.WallJumpUpVel * p.Stats.JumpVelMult * mult

	p.WallRunning = false
	p.WallRunSide = 0
	p.WallRunTimer = 0
	p.WallClimbing = false
	p.WallClimbTimer = 0
	p.ParachuteOpen = false

	// Brief re-attach lockout on the same wall normal; allows instant chimney jumps to opposite walls.
	e.wallJumpLockNormal = n
	e.wallJumpLockTimer = 0.14
	e.wallCoyoteTimer = 0

	// Partial stamina recovery on crisp wall-jump + SpiderMaster grapple reset.
	maxStam := p.MaxWallClimbStamina()
	p.WallClimbStamina = math.Min(maxStam, p.WallClimbStamina+maxStam*0.35)
	if p.Stats.SynSpiderMaster || p.Stats.SynLightningPull {
		p.Grapple.Cooldown = 0
	}

	p.AnimState = model.AnimWallJump
	p.AnimTime = 0
	p.BodyJiggle.AddImpulse(model.Vec3{Y: 2.6}.Add(n.Scale(1.5)))
	p.ViewJiggle.AddImpulse(model.Vec3{Y: 1.5})
	spawnBurstParticles(state, p.Pos.Add(model.Vec3{Y: 0.9}), color.RGBA{R: 235, G: 240, B: 250, A: 255}, 6, 3.2)
	state.QueueSound(model.SoundWallJump)
}

func (e *Engine) handleLanding(state *model.GameState3D, plat *model.Platform3D, preLandVelY float64) {
	p := &state.Player
	impact := math.Abs(preLandVelY)

	// Compress platform jiggle downward on every landing.
	plat.Jiggle.AddImpulse(-model.Clamp(impact*0.55, 1.8, 9.5))

	if plat.Type == model.PlatformCrumble && plat.CrumbleState == 0 {
		plat.CrumbleState = 1
	}

	if plat.Type == model.PlatformBounce {
		e.triggerBouncePad(state, plat)
		return
	}

	// Tactile landing spring dip for camera, body, and held weapon.
	p.ViewJiggle.AddImpulse(model.Vec3{Y: -model.Clamp(impact*0.28, 0.9, 5.2)})
	p.BodyJiggle.AddImpulse(model.Vec3{Y: -model.Clamp(impact*0.35, 1.1, 6.0)})
	p.WeaponJiggle.AddImpulse(model.Vec3{Y: -model.Clamp(impact*0.24, 0.6, 3.8)})

	if impact >= 3.5 {
		state.QueueSound(model.SoundLand)
	}

	// Shockwave Stomp / Meteor Slam on heavy landings.
	if (p.Stats.HasShockwave || p.Stats.SynMeteorSlam) && impact >= 10.0 {
		e.triggerLandingShockwave(state, impact)
	}
}

func (e *Engine) triggerBouncePad(state *model.GameState3D, plat *model.Platform3D) {
	p := &state.Player
	bf := plat.BounceFactor
	if bf <= 0 {
		bf = 1.65
	}
	if p.Stats.SynMeteorSlam {
		bf *= 1.12
	}
	p.Vel.Y = model.JumpVel * bf * p.Stats.JumpVelMult
	p.Grounded = false
	p.StandingPlatID = -1
	p.Sliding = false
	p.ParachuteOpen = false
	p.JumpsRemaining = p.Stats.ExtraJumps
	p.WallClimbStamina = p.MaxWallClimbStamina()

	plat.Jiggle.AddImpulse(-12.0)
	p.ViewJiggle.AddImpulse(model.Vec3{Y: 3.6})
	p.BodyJiggle.AddImpulse(model.Vec3{Y: 4.5})
	p.AnimState = model.AnimBounceFlip
	p.AnimTime = 0
	p.FlipAngle = 0
	spawnBurstParticles(state, p.Pos, color.RGBA{R: 72, G: 245, B: 210, A: 255}, 10, 5.5)
	state.QueueSound(model.SoundBounce)
}

// tryLedgeGrab checks if the airborne player is within grab/mantle tolerance of any platform top edge.
// Returns true if the player latched onto a ledge.
func (e *Engine) tryLedgeGrab(state *model.GameState3D, input model.InputState3D, fwdHoriz model.Vec3) bool {
	p := &state.Player
	room := state.Room
	if room == nil {
		return false
	}
	// Don't interrupt strong upward leaps unless wall-climbing right up to the top edge.
	if p.Vel.Y > 7.8 && !p.WallClimbing {
		return false
	}

	r := playerRadius(p)
	minDiffY := model.MantleMaxHeight - model.LedgeGrabVertTol // 0.80m
	maxDiffY := model.MantleMaxHeight + model.LedgeGrabVertTol // 2.10m

	bestDist := ledgeProbeDist + r + 1.0
	var bestPoint, bestNormal, bestTarget model.Vec3
	bestPlatID := -1

	for i := range room.Platforms {
		plat := &room.Platforms[i]
		if plat.Broken || plat.Type == model.PlatformRamp {
			continue
		}
		topY := plat.Bounds.Max.Y
		diffY := topY - p.Pos.Y
		if diffY < minDiffY || diffY > maxDiffY {
			continue
		}

		// Candidate 4 side edges of this platform's top face.
		type edgeCand struct {
			dist   float64
			edgePt model.Vec3
			normal model.Vec3
		}
		cands := [4]edgeCand{
			{
				dist:   plat.Bounds.Min.X - p.Pos.X,
				edgePt: model.Vec3{X: plat.Bounds.Min.X, Y: topY, Z: model.Clamp(p.Pos.Z, plat.Bounds.Min.Z+0.1, plat.Bounds.Max.Z-0.1)},
				normal: model.Vec3{X: -1},
			},
			{
				dist:   p.Pos.X - plat.Bounds.Max.X,
				edgePt: model.Vec3{X: plat.Bounds.Max.X, Y: topY, Z: model.Clamp(p.Pos.Z, plat.Bounds.Min.Z+0.1, plat.Bounds.Max.Z-0.1)},
				normal: model.Vec3{X: 1},
			},
			{
				dist:   plat.Bounds.Min.Z - p.Pos.Z,
				edgePt: model.Vec3{X: model.Clamp(p.Pos.X, plat.Bounds.Min.X+0.1, plat.Bounds.Max.X-0.1), Y: topY, Z: plat.Bounds.Min.Z},
				normal: model.Vec3{Z: -1},
			},
			{
				dist:   p.Pos.Z - plat.Bounds.Max.Z,
				edgePt: model.Vec3{X: model.Clamp(p.Pos.X, plat.Bounds.Min.X+0.1, plat.Bounds.Max.X-0.1), Y: topY, Z: plat.Bounds.Max.Z},
				normal: model.Vec3{Z: 1},
			},
		}

		for _, c := range cands {
			// Must be outside or right at the face, within horizontal grab range.
			if c.dist < -0.15 || c.dist > r+ledgeProbeDist {
				continue
			}
			// Check span along the edge so player isn't way past the corner.
			if c.normal.X != 0 {
				if p.Pos.Z < plat.Bounds.Min.Z-r*0.5 || p.Pos.Z > plat.Bounds.Max.Z+r*0.5 {
					continue
				}
			} else {
				if p.Pos.X < plat.Bounds.Min.X-r*0.5 || p.Pos.X > plat.Bounds.Max.X+r*0.5 {
					continue
				}
			}

			// Player must be roughly facing the ledge or moving toward it.
			facingDot := fwdHoriz.Dot(c.normal.Neg())
			velDot := p.Vel.Horizontal().Dot(c.normal.Neg())
			if facingDot < -0.15 && velDot < 0.5 {
				continue
			}

			// Compute clean standing destination on top of the platform.
			inward := c.normal.Neg()
			target := model.Vec3{
				X: model.Clamp(c.edgePt.X+inward.X*(r+0.25), plat.Bounds.Min.X+r*0.4, plat.Bounds.Max.X-r*0.4),
				Y: topY,
				Z: model.Clamp(c.edgePt.Z+inward.Z*(r+0.25), plat.Bounds.Min.Z+r*0.4, plat.Bounds.Max.Z-r*0.4),
			}
			if !isHeadroomClear(room, target, r, model.PlayerHeight, plat.ID) {
				continue
			}

			d := math.Abs(c.dist)
			if d < bestDist {
				bestDist = d
				bestPoint = c.edgePt
				bestNormal = c.normal
				bestTarget = target
				bestPlatID = plat.ID
			}
		}
	}

	if bestPlatID < 0 {
		return false
	}

	p.LedgeGrabbing = true
	p.WallClimbing = false
	p.WallRunning = false
	p.ParachuteOpen = false
	p.LedgePoint = bestPoint
	p.LedgeNormal = bestNormal
	p.LedgeTargetPos = bestTarget
	p.LedgePlatID = bestPlatID
	p.Pos = model.Vec3{
		X: bestPoint.X + bestNormal.X*(r+0.06),
		Y: bestPoint.Y - 1.32,
		Z: bestPoint.Z + bestNormal.Z*(r+0.06),
	}
	p.Vel = model.Vec3Zero()
	p.JumpsRemaining = p.Stats.ExtraJumps
	p.ViewJiggle.AddImpulse(model.Vec3{Y: -1.6})
	p.WeaponJiggle.AddImpulse(model.Vec3{Y: -1.2})
	state.QueueSound(model.SoundLedgeGrab)

	// If player is actively pressing Forward/Jump while grabbing, flow directly into Mantle.
	if input.JumpPressed {
		e.startMantle(state)
	}
	return true
}

// detectAdjacentWall finds the closest vertical wall (shaft wall or platform face) within probeDist of player.
func detectAdjacentWall(p *model.Player3D, room *model.FloorRoom3D, probeDist float64) wallHitInfo {
	best := wallHitInfo{platID: -1, dist: probeDist + 1.0}
	if room == nil {
		return best
	}
	r := playerRadius(p)
	h := playerActiveHeight(p)
	halfW := roomHalfWidth(room)
	maxH := roomHeight(room)

	// 1. Shaft walls at X = ±halfW and Z = ±halfW.
	checkShaft := func(d float64, n model.Vec3) {
		if d <= probeDist && d < best.dist {
			best = wallHitInfo{
				hit:      true,
				normal:   n,
				platID:   -1,
				wallTopY: maxH,
				dist:     d,
			}
		}
	}
	checkShaft(p.Pos.X-(-halfW+r), model.Vec3{X: 1})
	checkShaft((halfW-r)-p.Pos.X, model.Vec3{X: -1})
	checkShaft(p.Pos.Z-(-halfW+r), model.Vec3{Z: 1})
	checkShaft((halfW-r)-p.Pos.Z, model.Vec3{Z: -1})

	// 2. Vertical faces of intact platforms (pillars, wall-run panels, solid blocks).
	for i := range room.Platforms {
		plat := &room.Platforms[i]
		if plat.Broken || plat.Type == model.PlatformRamp {
			continue
		}
		if plat.Bounds.Size().Y < 0.45 {
			continue
		}
		// Vertical torso overlap.
		if plat.Bounds.Max.Y <= p.Pos.Y+0.30 || plat.Bounds.Min.Y >= p.Pos.Y+h-0.15 {
			continue
		}

		isPanel := plat.Type == model.PlatformWallRun

		// X- faces (player must overlap Z)
		if p.Pos.Z+r > plat.Bounds.Min.Z && p.Pos.Z-r < plat.Bounds.Max.Z {
			dLeft := plat.Bounds.Min.X - (p.Pos.X + r)
			if dLeft >= -0.15 && dLeft <= probeDist && dLeft < best.dist {
				best = wallHitInfo{hit: true, normal: model.Vec3{X: -1}, platID: plat.ID, isWallRunPanel: isPanel, wallTopY: plat.Bounds.Max.Y, dist: math.Max(0, dLeft)}
			}
			dRight := (p.Pos.X - r) - plat.Bounds.Max.X
			if dRight >= -0.15 && dRight <= probeDist && dRight < best.dist {
				best = wallHitInfo{hit: true, normal: model.Vec3{X: 1}, platID: plat.ID, isWallRunPanel: isPanel, wallTopY: plat.Bounds.Max.Y, dist: math.Max(0, dRight)}
			}
		}

		// Z- faces (player must overlap X)
		if p.Pos.X+r > plat.Bounds.Min.X && p.Pos.X-r < plat.Bounds.Max.X {
			dNear := plat.Bounds.Min.Z - (p.Pos.Z + r)
			if dNear >= -0.15 && dNear <= probeDist && dNear < best.dist {
				best = wallHitInfo{hit: true, normal: model.Vec3{Z: -1}, platID: plat.ID, isWallRunPanel: isPanel, wallTopY: plat.Bounds.Max.Y, dist: math.Max(0, dNear)}
			}
			dFar := (p.Pos.Z - r) - plat.Bounds.Max.Z
			if dFar >= -0.15 && dFar <= probeDist && dFar < best.dist {
				best = wallHitInfo{hit: true, normal: model.Vec3{Z: 1}, platID: plat.ID, isWallRunPanel: isPanel, wallTopY: plat.Bounds.Max.Y, dist: math.Max(0, dFar)}
			}
		}
	}

	return best
}

// detectWallInFront finds a vertical wall face directly in front of the player's horizontal look direction.
func detectWallInFront(p *model.Player3D, room *model.FloorRoom3D, probeDist float64) wallHitInfo {
	best := wallHitInfo{platID: -1, dist: probeDist + 1.0}
	if room == nil {
		return best
	}
	fwd := model.ForwardFromYaw(p.Yaw)
	r := playerRadius(p)
	h := playerActiveHeight(p)
	halfW := roomHalfWidth(room)
	maxH := roomHeight(room)

	consider := func(d float64, n model.Vec3, platID int, isPanel bool, topY float64) {
		if d < -0.15 || d > probeDist {
			return
		}
		if fwd.Dot(n.Neg()) < 0.50 {
			return
		}
		ad := math.Max(0, d)
		if ad < best.dist {
			best = wallHitInfo{
				hit:            true,
				normal:         n,
				platID:         platID,
				isWallRunPanel: isPanel,
				wallTopY:       topY,
				dist:           ad,
			}
		}
	}

	consider(p.Pos.X-(-halfW+r), model.Vec3{X: 1}, -1, false, maxH)
	consider((halfW-r)-p.Pos.X, model.Vec3{X: -1}, -1, false, maxH)
	consider(p.Pos.Z-(-halfW+r), model.Vec3{Z: 1}, -1, false, maxH)
	consider((halfW-r)-p.Pos.Z, model.Vec3{Z: -1}, -1, false, maxH)

	for i := range room.Platforms {
		plat := &room.Platforms[i]
		if plat.Broken || plat.Type == model.PlatformRamp || plat.Bounds.Size().Y < 0.45 {
			continue
		}
		if plat.Bounds.Max.Y <= p.Pos.Y+0.25 || plat.Bounds.Min.Y >= p.Pos.Y+h-0.10 {
			continue
		}
		isPanel := plat.Type == model.PlatformWallRun
		if p.Pos.Z+r > plat.Bounds.Min.Z && p.Pos.Z-r < plat.Bounds.Max.Z {
			consider(plat.Bounds.Min.X-(p.Pos.X+r), model.Vec3{X: -1}, plat.ID, isPanel, plat.Bounds.Max.Y)
			consider((p.Pos.X-r)-plat.Bounds.Max.X, model.Vec3{X: 1}, plat.ID, isPanel, plat.Bounds.Max.Y)
		}
		if p.Pos.X+r > plat.Bounds.Min.X && p.Pos.X-r < plat.Bounds.Max.X {
			consider(plat.Bounds.Min.Z-(p.Pos.Z+r), model.Vec3{Z: -1}, plat.ID, isPanel, plat.Bounds.Max.Y)
			consider((p.Pos.Z-r)-plat.Bounds.Max.Z, model.Vec3{Z: 1}, plat.ID, isPanel, plat.Bounds.Max.Y)
		}
	}

	return best
}

func findPlatformByID(room *model.FloorRoom3D, id int) *model.Platform3D {
	if room == nil || id < 0 {
		return nil
	}
	for i := range room.Platforms {
		if room.Platforms[i].ID == id {
			return &room.Platforms[i]
		}
	}
	return nil
}

func smoothstep(t float64) float64 {
	t = model.Clamp(t, 0, 1)
	return t * t * (3.0 - 2.0*t)
}
