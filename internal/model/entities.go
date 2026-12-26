package model

import "image/color"

// PlatformType distinguishes 3D platform behaviors inside a tower shaft.
type PlatformType int

const (
	PlatformNormal  PlatformType = iota // Standard flat platform
	PlatformSolid                       // Full solid pillar / column / block
	PlatformWallRun                     // Tall vertical panel marked for wall-running
	PlatformCrumble                     // Shakes and collapses shortly after player lands, then respawns
	PlatformBounce                      // High-elasticity bounce pad
	PlatformMoving                      // Oscillates smoothly along MoveAxis
	PlatformIce                         // Low-friction glacial slab
	PlatformRamp                        // Sloped parkour ramp ascending along RampDir
)

// Platform3D represents a 3D climbable block, wall-run panel, or ramp inside FloorRoom3D.
type Platform3D struct {
	ID            int
	Bounds        AABB3
	Type          PlatformType
	MoveAxis      Vec3    // unit axis for PlatformMoving
	MoveAmp       float64 // meters amplitude from OriginCenter
	MoveSpeed     float64 // angular frequency (rad/s)
	MovePhase     float64 // initial phase (rad)
	OriginCenter  Vec3    // rest center of the platform
	PrevCenter    Vec3    // previous tick center (used to carry standing players)
	BounceFactor  float64 // jump multiplier on PlatformBounce (default ~1.65)
	RampDir       Vec3    // horizontal unit direction pointing uphill for PlatformRamp
	CrumbleState  int     // 0=intact, 1=shaking, 2=broken
	CrumbleTimer  float64
	Broken        bool
	RespawnTimer  float64
	OnMainPath    bool
	Jiggle        JiggleSpring1D // vertical wobble triggered on landing/bounce
	ColorOverride color.RGBA     // if A > 0, renderer uses this instead of biome default
}

// ExitPortal3D sits at the top of each floor (~95–98m) and advances the player to the next floor.
type ExitPortal3D struct {
	Pos    Vec3
	Radius float64
	Locked bool // locked on boss floors until Boss3D is defeated
	Pulse  float64
}

// ObstacleType identifies the 5 distinct 3D kinetic/environmental parkour hazards and aids.
type ObstacleType int

const (
	ObstaclePendulum  ObstacleType = iota // Swinging wrecking pendulum on overhead pivot — knocks player back on contact
	ObstacleSweeper                       // Rotating horizontal sweeper blade/bar mounted on a hub — jump over or slide under
	ObstacleLaserGate                     // Pulsing/cycling energy laser barrier between two pylons — clear telegraph before active
	ObstacleUpdraft                       // Thermal air vent / geyser column that lifts player smoothly upward
	ObstacleBumper                        // Floating repulsor orb that bounces player outward + slightly up
)

// NameIT returns the Italian display name for the obstacle archetype.
func (o ObstacleType) NameIT() string {
	switch o {
	case ObstaclePendulum:
		return "Pendolo"
	case ObstacleSweeper:
		return "Barra Rotante"
	case ObstacleLaserGate:
		return "Barriera Laser"
	case ObstacleUpdraft:
		return "Corrente Ascendente"
	case ObstacleBumper:
		return "Repulsore"
	default:
		return "Ostacolo"
	}
}

// Obstacle3D represents a dynamic 3D parkour obstacle or environmental aid inside FloorRoom3D.
type Obstacle3D struct {
	ID           int
	Type         ObstacleType
	Anchor       Vec3 // pivot, hub, or base center position in meters
	Pos          Vec3 // current dynamic world-space center
	Size         Vec3 // half-extents or radius/length/height depending on Type
	Axis         Vec3 // swing/rotation/beam/lift axis
	Phase        float64
	Speed        float64
	Amplitude    float64
	Active       bool
	CycleTimer   float64
	Telegraphing bool
	Jiggle       JiggleSpring1D
}

// EnemyType identifies the 6 distinct 3D enemy archetypes (3 grounded + 3 flying).
type EnemyType int

const (
	// 3 Grounded enemies
	EnemyCharger EnemyType = iota // Ariete: telegraphs and charges across platforms
	EnemyCrusher                  // Frantumatore: heavy leap/slam with downward knockback shockwave
	EnemyBulwark                  // Bastione: armored frontal shield pusher

	// 3 Flying enemies
	EnemyWindImp // Folletto del Vento: agile flier firing knockback gusts
	EnemyDrone   // Drone della Torre: hovering turret firing aimed energy orbs
	EnemyWraith  // Spettro d'Ossidiana: swooping ambush stalker
)

// IsFlying reports whether the enemy archetype hovers/flies in 3D space.
func (e EnemyType) IsFlying() bool {
	return e == EnemyWindImp || e == EnemyDrone || e == EnemyWraith
}

func (e EnemyType) NameIT() string {
	switch e {
	case EnemyCharger:
		return "Ariete"
	case EnemyCrusher:
		return "Frantumatore"
	case EnemyBulwark:
		return "Bastione"
	case EnemyWindImp:
		return "Folletto del Vento"
	case EnemyDrone:
		return "Drone"
	case EnemyWraith:
		return "Spettro"
	default:
		return "Nemico"
	}
}

// EnemyState tracks the AI finite state machine for enemies and bosses.
type EnemyState int

const (
	EnemyIdle EnemyState = iota
	EnemyPatrol
	EnemyChase
	EnemyTelegraph
	EnemyAttack
	EnemyRecover
	EnemyStunned
)

// Enemy3D represents an active 3D enemy inside FloorRoom3D.
type Enemy3D struct {
	ID            int
	Type          EnemyType
	Flying        bool
	Pos           Vec3 // feet center (grounded) or base center (flying)
	Vel           Vec3
	HomePos       Vec3
	TargetPos     Vec3
	Radius        float64
	Height        float64
	HP            float64
	MaxHP         float64
	Yaw           float64
	State         EnemyState
	StateTimer    float64
	TelegraphTime float64
	CooldownTimer float64
	StunTimer     float64
	HitFlash      float64 // seconds remaining of white hit flash
	KnockbackPow  float64 // impulse applied to player on hit (m/s)
	Damage        float64
	Alive         bool
	PlatformID    int // -1 for flying enemies
	Jiggle        JiggleSpring
	CoinReward    int
}

// Bounds returns the world-space AABB3 of the enemy.
func (e Enemy3D) Bounds() AABB3 {
	return AABB3FromFootPos(e.Pos, e.Radius, e.Height)
}

// Boss3D represents one of the 5 apex bosses fought on floors 20, 40, 60, 80, and 100.
type Boss3D struct {
	Active          bool
	Defeated        bool
	BossType        BossType
	Name            string
	Title           string
	Level           int // floor number (20, 40, 60, 80, 100)
	Phase           int // 1, 2, or 3 based on remaining HP
	Pos             Vec3
	Vel             Vec3
	HomePos         Vec3
	Radius          float64
	Height          float64
	HP              float64
	MaxHP           float64
	Yaw             float64
	State           EnemyState
	StateTimer      float64
	AttackKind      int
	AttackCooldown  float64
	ShieldActive    bool
	HitFlash        float64
	Jiggle          JiggleSpring
	LavaPulseOffset float64 // temporary lava surge/recede offset induced by boss attacks
	CoinReward      int
}

// Bounds returns the world-space AABB3 of the boss.
func (b Boss3D) Bounds() AABB3 {
	return AABB3FromFootPos(b.Pos, b.Radius, b.Height)
}

// HPFraction returns remaining HP in [0, 1].
func (b Boss3D) HPFraction() float64 {
	if b.MaxHP <= 0 {
		return 0
	}
	return Clamp(b.HP/b.MaxHP, 0, 1)
}

// Projectile3D represents a player or enemy 3D projectile.
type Projectile3D struct {
	ID         int
	Pos        Vec3
	Vel        Vec3
	Radius     float64
	FromPlayer bool
	OwnerID    int // player ID (multiplayer-ready) or enemy ID
	Damage     float64
	Knockback  float64
	DownBias   float64 // extra downward impulse bias (m/s) on player hit
	Life       float64
	MaxLife    float64
	Color      color.RGBA
	Active     bool
}

// GrappleState3D holds the active state of the Ultra Rare Grappling Hook (Rampino).
type GrappleState3D struct {
	Active          bool
	Attached        bool
	Anchor          Vec3
	Cooldown        float64
	Timer           float64
	AttachedEnemyID int // -1 if attached to geometry
}

// ParkourAnimState identifies the active procedural humanoid animation pose for 3D rendering.
type ParkourAnimState int

const (
	AnimIdle ParkourAnimState = iota
	AnimRun
	AnimSprint
	AnimJump
	AnimDoubleJumpFlip
	AnimFall
	AnimSlide
	AnimWallRunLeft
	AnimWallRunRight
	AnimWallClimb
	AnimWallJump
	AnimLedgeHang
	AnimLedgeMantle
	AnimGrappleSwing
	AnimParachute
	AnimMeleeSlash
	AnimBounceFlip
)

// Player3D holds a player's 3D physical state, parkour abilities, weapons, jiggle springs,
// procedural animation state, and roguelike inventory.
type Player3D struct {
	ID     int // multiplayer-ready player identifier (0 = local player)
	Pos    Vec3
	Vel    Vec3
	Yaw    float64 // radians (0 = facing -Z, +clockwise from above)
	Pitch  float64 // radians (-MaxPitchRad..+MaxPitchRad)
	Radius float64
	Height float64

	Grounded       bool
	OnIce          bool
	StandingPlatID int // -1 if airborne

	// Wall-run & wall-jump state
	WallRunning  bool
	WallNormal   Vec3
	WallRunTimer float64
	WallRunSide  int // -1 wall on left, 0 none, +1 wall on right

	// Short-duration smooth wall-climb (Arrampicata su superfici lisce)
	WallClimbing     bool
	WallClimbTimer   float64
	WallClimbStamina float64 // remaining climb seconds (max = WallClimbMaxTime * Stats.WallClimbMult)

	// Ledge grab & mantle/vault (Aggrapparsi ai bordi)
	LedgeGrabbing  bool
	LedgePoint     Vec3 // world point of hands on the ledge edge
	LedgeNormal    Vec3 // outward normal of the ledge wall face
	LedgeTargetPos Vec3 // destination feet position on top of platform after vault
	LedgePlatID    int  // -1 if shaft wall / none
	LedgeCooldown  float64
	Mantling       bool
	MantleTimer    float64
	MantleStartPos Vec3

	// Slide & crouch
	Sliding    bool
	SlideTimer float64
	Crouching  bool

	CoyoteTimer     float64
	JumpBufferTimer float64
	JumpsRemaining  int

	DashTimer    float64
	DashCooldown float64
	DashDir      Vec3

	ParachuteOpen bool
	JetpackFuel   float64
	BlinkCooldown float64
	Grapple       GrappleState3D

	HP             float64
	MaxHP          float64
	InvulnTimer    float64
	KnockbackTimer float64
	ShieldCharges  int
	PhoenixUsed    bool
	Alive          bool

	Coins int

	MeleeWeapon     WeaponID
	RangedWeapon    WeaponID
	ActiveSlot      int // 0 = Ranged, 1 = Melee
	AttackCooldown  float64
	MeleeSwingTimer float64
	RecoilPitch     float64

	// Tactile jiggle springs & procedural parkour humanoid animation state
	ViewJiggle   JiggleSpring
	WeaponJiggle JiggleSpring
	BodyJiggle   JiggleSpring
	ScarfJiggle  JiggleSpring
	AnimState    ParkourAnimState
	AnimTime     float64 // seconds elapsed in current animation state
	FlipAngle    float64 // radians (0..2*Pi) for acrobatic double-jump / bounce / wall-jump flips
	LeanAngle    float64 // radians forward/lateral torso lean
	CameraRoll   float64 // radians camera banking during wall-runs, slides, strafes
	HeadBobPhase float64 // radians stride cycle for 1st-person head-bob & 3rd-person limbs
	ThirdPerson  bool

	Inventory       map[ItemID]int
	ItemOrder       []ItemID // order of first pickup for HUD display
	ActiveSynergies []SynergyID
	IdolMod         IdolModifier
	Stats           PlayerStats
}

// EyePos returns the world-space eye position of the player (accounting for crouch/slide and view jiggle).
func (p Player3D) EyePos() Vec3 {
	eyeH := PlayerEyeHeight
	if p.Crouching || p.Sliding {
		eyeH = PlayerCrouchEyeHeight
	}
	return Vec3{
		X: p.Pos.X + p.ViewJiggle.Pos.X,
		Y: p.Pos.Y + eyeH + p.ViewJiggle.Pos.Y,
		Z: p.Pos.Z + p.ViewJiggle.Pos.Z,
	}
}

// Bounds returns the world-space AABB3 of the player capsule.
func (p Player3D) Bounds() AABB3 {
	h := p.Height
	if p.Crouching || p.Sliding {
		h = PlayerCrouchHeight
	}
	return AABB3FromFootPos(p.Pos, p.Radius, h)
}

// Forward returns the 3D unit look direction from Yaw and Pitch.
func (p Player3D) Forward() Vec3 {
	return ForwardFromYawPitch(p.Yaw, p.Pitch)
}

// Right returns the horizontal unit right vector from Yaw.
func (p Player3D) Right() Vec3 {
	return RightFromYaw(p.Yaw)
}

// ActiveWeapon returns the currently equipped WeaponID based on ActiveSlot.
func (p Player3D) ActiveWeapon() WeaponID {
	if p.ActiveSlot == 1 {
		return p.MeleeWeapon
	}
	return p.RangedWeapon
}

// MaxWallClimbStamina returns the player's current maximum wall-climb stamina in seconds.
func (p Player3D) MaxWallClimbStamina() float64 {
	mult := p.Stats.WallClimbMult
	if mult <= 0 {
		mult = 1.0
	}
	return WallClimbMaxTime * mult
}

// NewPlayer3D creates a freshly initialized 3D player at spawnPos with starter weapons and springs.
func NewPlayer3D(id int, spawnPos Vec3) Player3D {
	return Player3D{
		ID:               id,
		Pos:              spawnPos,
		Radius:           PlayerRadius,
		Height:           PlayerHeight,
		StandingPlatID:   -1,
		LedgePlatID:      -1,
		WallClimbStamina: WallClimbMaxTime,
		HP:               BaseMaxHP,
		MaxHP:            BaseMaxHP,
		Alive:            true,
		Coins:            StartingCoins,
		MeleeWeapon:      WeaponKineticBlade,
		RangedWeapon:     WeaponShardPistol,
		ActiveSlot:       0,
		ViewJiggle:       NewJiggleSpring(220.0, 16.0, 0.35),
		WeaponJiggle:     NewJiggleSpring(260.0, 15.0, 0.45),
		BodyJiggle:       NewJiggleSpring(180.0, 13.0, 0.40),
		ScarfJiggle:      NewJiggleSpring(110.0, 9.0, 0.65),
		AnimState:        AnimIdle,
		Grapple:          GrappleState3D{AttachedEnemyID: -1},
		Inventory:        make(map[ItemID]int),
		Stats:            DefaultPlayerStats(),
	}
}
