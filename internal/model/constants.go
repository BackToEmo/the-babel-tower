package model

// Screen and simulation timing constants.
const (
	ScreenWidth  = 1280
	ScreenHeight = 720
	TPS          = 60
	FixedDT      = 1.0 / float64(TPS)
)

// Tower and 3D shaft geometry constants (all distances in meters, Y-up).
// Coordinate system:
//   - X ∈ [-RoomHalfWidth, +RoomHalfWidth] (-24m .. +24m, 48m wide)
//   - Z ∈ [-RoomHalfWidth, +RoomHalfWidth] (-24m .. +24m, 48m deep)
//   - Y ∈ [0, RoomHeight] (0m .. 100m vertical climb per floor)
const (
	TotalFloors       = 100
	RoomHeight        = 100.0 // 100m per floor (10,000m total tower)
	RoomHalfWidth     = 24.0  // 48m × 48m shaft
	RoomWidth         = RoomHalfWidth * 2.0
	WallThickness     = 1.0
	BossFloorInterval = 20
)

// BossFloors enumerates the 5 fixed boss floors across the 100-floor tower.
var BossFloors = [5]int{20, 40, 60, 80, 100}

// SlotBetTiers defines the exact 5 selectable Slot Machine wager tiers in coins.
var SlotBetTiers = [5]int{10, 50, 100, 200, 1000}

// Player capsule/box dimensions and deliberate 3D parkour physics constants (meters & seconds).
// Base vertical jump height = JumpVel^2 / (2 * Gravity) = 10.6^2 / 40 ≈ 2.809m.
const (
	PlayerRadius          = 0.42
	PlayerHeight          = 1.85
	PlayerCrouchHeight    = 1.15
	PlayerEyeHeight       = 1.60
	PlayerCrouchEyeHeight = 0.95
	BaseMaxHP             = 100.0

	Gravity        = 20.0 // m/s^2 downward (-Y)
	MaxFallSpeed   = 36.0 // m/s terminal velocity
	WalkSpeed      = 6.4  // m/s
	SprintSpeed    = 9.2  // m/s
	CrouchSpeed    = 4.8  // m/s
	GroundAccel    = 68.0 // m/s^2
	AirAccel       = 26.0 // m/s^2
	GroundFriction = 10.5 // damping factor
	IceFriction    = 1.35 // slippery ice damping
	AirDrag        = 0.35

	JumpVel        = 10.6 // m/s (~2.81m base jump height)
	CoyoteTime     = 0.13 // seconds after leaving ledge
	JumpBufferTime = 0.13 // seconds before landing

	WallRunSpeed       = 9.0  // m/s minimum forward speed along wall
	WallRunGravityMult = 0.24 // reduced gravity during wall-run
	WallRunMaxTime     = 1.35 // seconds per continuous wall-run
	WallJumpUpVel      = 10.4 // m/s vertical impulse
	WallJumpOutVel     = 8.4  // m/s away from wall normal

	WallClimbSpeed        = 5.60 // m/s upward scramble speed on smooth vertical walls
	WallClimbMaxTime      = 1.00 // seconds base smooth wall-climb stamina
	WallClimbStaminaRegen = 1.80 // stamina seconds recovered per second while grounded

	SlideInitialSpeed = 12.2 // m/s burst when sliding from sprint
	SlideMinSpeed     = 4.6  // m/s threshold to exit slide
	SlideDuration     = 0.65 // seconds max boost window
	SlideFriction     = 2.1

	MantleMaxHeight   = 1.45 // m above feet that can grab/mantle onto a ledge
	LedgeGrabVertTol  = 0.65 // m vertical tolerance around top edge to snap into ledge hang
	MantleDuration    = 0.28 // seconds for smooth ledge vault/mantle arc
	MantleBoostVel    = 8.5  // m/s upward pop on quick vault
	LedgeDropCooldown = 0.25 // seconds before re-grabbing after dropping off a ledge

	BaseAirDashSpeed    = 24.0 // m/s
	BaseAirDashDuration = 0.16 // s
	BaseAirDashCooldown = 1.35 // s

	BaseGrappleRange    = 24.0 // m
	BaseGrappleSpeed    = 32.0 // m/s pull speed
	BaseGrappleCooldown = 2.00 // s

	BaseParachuteFallSpeed  = 3.2  // m/s max descent when open
	BaseParachuteHorizBoost = 1.20 // slight horizontal glide control boost

	BaseJetpackThrust = 38.0 // m/s^2 upward acceleration
	BaseJetpackFuel   = 1.60 // seconds of continuous thrust

	BaseBlinkDist     = 9.5  // m instant teleport distance
	BaseBlinkCooldown = 2.80 // s

	MouseSensitivity = 0.0020 // radians per mouse pixel (smooth, deliberate look)
)

// Guaranteed climbability limits for 3D procedural worldgen (with zero items).
const (
	SafeVerticalStep  = 2.30 // m (comfortably below 2.81m base jump)
	SafeHorizontalGap = 5.20 // m (comfortably reachable with sprint-jump)
	MinPlatformSize   = 2.60 // m minimum XZ footprint
	MaxPlatformSize   = 6.40 // m maximum XZ footprint
	PlatformThickness = 0.55 // m vertical thickness
	InteractRange     = 3.40 // m interaction radius for slots, idols, chests
)

// Lava defaults and per-floor scaling (meters & m/s).
const (
	BaseLavaStartY     = -4.0 // starts 4m below floor base
	LavaBaseSpeed      = 0.55 // m/s on Floor 1
	LavaMaxSpeed       = 2.25 // m/s on Floor 100
	LavaGraceEarly     = 12.0 // grace seconds on Floors 1-20
	LavaGraceMid       = 8.5  // grace seconds on Floors 21-60
	LavaGraceLate      = 5.5  // grace seconds on Floors 61-100
	LavaRubberBandDist = 34.0 // meters below player before gentle catch-up kicks in
	LavaRubberBandMult = 1.25 // gentle catch-up multiplier when beyond LavaRubberBandDist
	BossLavaSpeedMult  = 0.45 // slower lava rise on boss floors
	FloorTransitionDt  = 1.50 // seconds for floor-clear banner transition

	// Backward-compatible aliases aligned with v2 lava pacing.
	BaseLavaSpeed    = LavaBaseSpeed
	LavaFloorScale   = (LavaMaxSpeed - LavaBaseSpeed) / float64(TotalFloors-1)
	LavaGraceSeconds = LavaGraceEarly
)

// LavaGraceForFloor returns the floor-tier grace period in seconds before lava begins rising.
func LavaGraceForFloor(floor int) float64 {
	switch {
	case floor <= 20:
		return LavaGraceEarly
	case floor <= 60:
		return LavaGraceMid
	default:
		return LavaGraceLate
	}
}

// LavaSpeedForFloor returns the base rising lava speed (m/s) smoothly scaled from Floor 1 to Floor 100.
func LavaSpeedForFloor(floor int) float64 {
	if floor <= 1 {
		return LavaBaseSpeed
	}
	if floor >= TotalFloors {
		return LavaMaxSpeed
	}
	t := float64(floor-1) / float64(TotalFloors-1)
	return LavaBaseSpeed + t*(LavaMaxSpeed-LavaBaseSpeed)
}

// Economy & RNG interactables.
const (
	StartingCoins    = 25
	SlotSpinDuration = 1.20 // seconds of reel spin animation
	ChestsPerFloor   = 2    // exactly 2 chest items per floor
	SlotsPerFloor    = 1    // exactly 1 slot machine per floor
	IdolsPerFloor    = 1    // exactly 1 parkour idol/totem per floor
	SlotMaxUses      = 3    // maximum 3 tries per Slot Machine
)

// 3D Camera defaults.
const (
	DefaultFOVDeg       = 78.0
	SprintFOVDeg        = 86.0
	NearPlane           = 0.12
	FarPlane            = 135.0
	ThirdPersonDist     = 5.2
	ThirdPersonHeight   = 2.1
	ThirdPersonShoulder = 0.55 // slight right shoulder offset in 3rd person
	CameraBlendSpeed    = 7.5  // 1st <-> 3rd person interpolation speed (1/s)
	MaxPitchRad         = 1.48 // ~84.8 degrees
)

// Stat caps to prevent infinite-stacking or idol-debuff physics breakage.
const (
	MaxMoveSpeedMult    = 2.15
	MinMoveSpeedMult    = 0.60
	MaxJumpVelMult      = 1.70
	MinJumpVelMult      = 0.70
	MaxGravityReduction = 0.45 // min gravity multiplier = 0.55
	MaxGravityMult      = 1.45
	MaxKnockbackResist  = 0.85
	MaxDamageMult       = 3.50
	MinDamageMult       = 0.50
	MaxExtraJumps       = 3
	MinCooldownMult     = 0.35
	MinLavaSlowMult     = 0.40
	MaxLavaSlowMult     = 1.50
)
