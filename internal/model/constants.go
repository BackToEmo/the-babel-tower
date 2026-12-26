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
//   - X ∈ [-RoomHalfWidth, +RoomHalfWidth] (-15m .. +15m, 30m wide)
//   - Z ∈ [-RoomHalfWidth, +RoomHalfWidth] (-15m .. +15m, 30m deep)
//   - Y ∈ [0, RoomHeight] (0m .. 100m vertical climb per floor)
const (
	TotalFloors       = 100
	RoomHeight        = 100.0 // 100m per floor (10,000m total tower)
	RoomHalfWidth     = 15.0  // 30m × 30m shaft
	RoomWidth         = RoomHalfWidth * 2.0
	WallThickness     = 1.0
	BossFloorInterval = 20
)

// BossFloors enumerates the 5 fixed boss floors across the 100-floor tower.
var BossFloors = [5]int{20, 40, 60, 80, 100}

// SlotBetTiers defines the exact 5 selectable Slot Machine wager tiers in coins.
var SlotBetTiers = [5]int{10, 50, 100, 200, 1000}

// Player capsule/box dimensions and realistic 3D parkour physics constants (meters & seconds).
// Base vertical jump height = JumpVel^2 / (2 * Gravity) = 12.2^2 / 52 ≈ 2.862m.
const (
	PlayerRadius          = 0.42
	PlayerHeight          = 1.85
	PlayerCrouchHeight    = 1.15
	PlayerEyeHeight       = 1.60
	PlayerCrouchEyeHeight = 0.95
	BaseMaxHP             = 100.0

	Gravity        = 26.0 // m/s^2 downward (-Y)
	MaxFallSpeed   = 36.0 // m/s terminal velocity
	WalkSpeed      = 8.5  // m/s
	SprintSpeed    = 12.0 // m/s
	CrouchSpeed    = 4.8  // m/s
	GroundAccel    = 68.0 // m/s^2
	AirAccel       = 26.0 // m/s^2
	GroundFriction = 10.5 // damping factor
	IceFriction    = 1.35 // slippery ice damping
	AirDrag        = 0.35

	JumpVel        = 12.2 // m/s (~2.86m base jump height)
	CoyoteTime     = 0.13 // seconds after leaving ledge
	JumpBufferTime = 0.13 // seconds before landing

	WallRunSpeed       = 11.2 // m/s minimum forward speed along wall
	WallRunGravityMult = 0.24 // reduced gravity during wall-run
	WallRunMaxTime     = 1.35 // seconds per continuous wall-run
	WallJumpUpVel      = 11.8 // m/s vertical impulse
	WallJumpOutVel     = 10.2 // m/s away from wall normal

	WallClimbSpeed        = 6.80 // m/s upward scramble speed on smooth vertical walls
	WallClimbMaxTime      = 0.85 // seconds base smooth wall-climb stamina
	WallClimbStaminaRegen = 1.80 // stamina seconds recovered per second while grounded

	SlideInitialSpeed = 15.2 // m/s burst when sliding from sprint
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
)

// Guaranteed climbability limits for 3D procedural worldgen (with zero items).
const (
	SafeVerticalStep  = 2.35 // m (comfortably below 2.86m base jump)
	SafeHorizontalGap = 5.20 // m (comfortably reachable with sprint-jump)
	MinPlatformSize   = 2.60 // m minimum XZ footprint
	MaxPlatformSize   = 6.40 // m maximum XZ footprint
	PlatformThickness = 0.55 // m vertical thickness
	InteractRange     = 3.40 // m interaction radius for slots, idols, chests
)

// Lava defaults and per-floor scaling (meters & m/s).
const (
	BaseLavaStartY    = -4.0  // starts 4m below floor base
	BaseLavaSpeed     = 1.15  // m/s on Floor 1
	LavaFloorScale    = 0.025 // extra m/s per floor (~3.625 m/s on Floor 100)
	BossLavaSpeedMult = 0.45  // slower lava rise on boss floors
	LavaGraceSeconds  = 4.0   // grace period before lava rises
	FloorTransitionDt = 1.50  // seconds for floor-clear banner transition
)

// Economy & RNG interactables.
const (
	StartingCoins    = 25
	SlotSpinDuration = 1.20 // seconds of reel spin animation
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
