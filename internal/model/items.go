package model

import "image/color"

// ItemID uniquely identifies a collectible roguelike item.
type ItemID string

// Canonical item IDs across the 5 rarity tiers (27 items total).
const (
	// Comune (Common) — 6 items
	ItemFeatherDust  ItemID = "feather_dust"  // +3% salto
	ItemSwiftSandals ItemID = "swift_sandals" // +4% velocità movimento
	ItemChalkGrip    ItemID = "chalk_grip"    // +12% durata corsa sui muri
	ItemIronSole     ItemID = "iron_sole"     // +6% resistenza spinta
	ItemSpringCoil   ItemID = "spring_coil"   // +6% salto su rimbalzo e wall-jump
	ItemWhetstone    ItemID = "whetstone"     // +10% danno armi

	// Non Comune (Uncommon) — 7 items
	ItemWindBoots     ItemID = "wind_boots"     // +7% velocità, +5% salto
	ItemGeckoGloves   ItemID = "gecko_gloves"   // wall-run prolungato + wall-jump potenziato
	ItemWallClaws     ItemID = "wall_claws"     // Artigli da Parete: +45% durata arrampicata su superfici lisce
	ItemHeavyCloak    ItemID = "heavy_cloak"    // +16% resistenza spinta
	ItemKineticSpring ItemID = "kinetic_spring" // +9% salto, atterraggio ammortizzato
	ItemCooldownRune  ItemID = "cooldown_rune"  // -12% ricarica abilità
	ItemLuckyDice     ItemID = "lucky_dice"     // +15% fortuna RNG & +20% monete

	// Raro (Rare) — 5 items
	ItemDoubleJump  ItemID = "double_jump"  // +1 salto a mezz'aria
	ItemAirDash     ItemID = "air_dash"     // sblocca scatto aereo 3D
	ItemAnchorBelt  ItemID = "anchor_belt"  // +30% resistenza spinta + danno caduta azzerato
	ItemLavaWard    ItemID = "lava_ward"    // rallenta salita lava del 12%
	ItemMagnetCharm ItemID = "magnet_charm" // attira monete/oggetti vicini + raggio raccolta

	// Super Raro (Super Rare) — 5 items
	ItemAegisShield    ItemID = "aegis_shield"    // assorbe 1 colpo/spinta nemico per piano
	ItemShockwaveStomp ItemID = "shockwave_stomp" // atterraggi/schianti stordiscono nemici vicini
	ItemTimeDilator    ItemID = "time_dilator"    // rallenta nemici e lava del 18%
	ItemPhoenixEmber   ItemID = "phoenix_ember"   // 1 salvataggio automatico dalla lava per run
	ItemSkyStrider     ItemID = "sky_strider"     // +1 salto aereo + gravità ridotta (-14%)

	// Ultra Raro (Ultra Rare) — 5 items
	ItemGrapplingHook ItemID = "grappling_hook" // Rampino: mira in 3D e aggancia muri/piattaforme/nemici
	ItemParachute     ItemID = "parachute"      // Paracadute: tieni Spazio in aria per planare
	ItemJetpack       ItemID = "jetpack"        // Propulsori: spinta verticale continua in aria
	ItemBlinkOrb      ItemID = "blink_orb"      // Lampo: teletrasporto istantaneo nella direzione di mira
	ItemChronoCrown   ItemID = "chrono_crown"   // Corona del Tempo: boost massiccio velocità, ricariche, danno e rallenta lava
)

// SynergyID identifies an active item synergy combo (9 synergies).
type SynergyID string

const (
	SynergySkyHook       SynergyID = "sky_hook"       // Rampino + Paracadute
	SynergyLightningPull SynergyID = "lightning_pull" // Rampino + Scatto Aereo
	SynergyThermalGlide  SynergyID = "thermal_glide"  // Paracadute + Amuleto Lavico / Brace Fenice
	SynergyMeteorSlam    SynergyID = "meteor_slam"    // Cintura Ancora + Onda d'Urto
	SynergySpiderMaster  SynergyID = "spider_master"  // Guanti del Geco + Rampino
	SynergyWindWalker    SynergyID = "wind_walker"    // Doppio Salto + Scatto Aereo + Stivali del Vento
	SynergyAegisCounter  SynergyID = "aegis_counter"  // Scudo Egida + Onda d'Urto
	SynergyRocketGlider  SynergyID = "rocket_glider"  // Propulsori + Paracadute
	SynergyGoldenFever   SynergyID = "golden_fever"   // Dado Fortunato + Talismano Magnetico
)

// ItemDef describes a collectible item's metadata and Italian UI display strings.
type ItemDef struct {
	ID          ItemID
	NameIT      string
	Description string
	Rarity      Rarity
	MaxStacks   int // 0 = unlimited (with diminishing returns), 1 = unique unlock
	MinFloor    int // earliest floor this item can drop (1..100)
	IconTag     string
}

// SynergyDef describes a synergy unlocked when the player owns all Required items.
type SynergyDef struct {
	ID          SynergyID
	NameIT      string
	Description string
	Required    []ItemID
}

// WeaponCategory separates close-quarters melee from ranged projectile weapons.
type WeaponCategory int

const (
	WeaponMelee WeaponCategory = iota
	WeaponRanged
)

// WeaponID uniquely identifies one of the 6 player weapons (3 melee + 3 ranged).
type WeaponID string

const (
	// 3 Melee weapons
	WeaponKineticBlade   WeaponID = "kinetic_blade"   // Lama Cinetica: fendente rapido
	WeaponGravityHammer  WeaponID = "gravity_hammer"  // Martello Gravitazionale: colpo pesante ad alta spinta
	WeaponPulseGauntlets WeaponID = "pulse_gauntlets" // Guanti ad Impulso: scarica rapida ad onda d'urto

	// 3 Ranged weapons
	WeaponShardPistol   WeaponID = "shard_pistol"   // Pistola a Schegge: precisa, fuoco bilanciato
	WeaponScatterCannon WeaponID = "scatter_cannon" // Cannone a Rosa: rosa di proiettili ravvicinata
	WeaponRailCarbine   WeaponID = "rail_carbine"   // Carabina a Rotaia: dardo ad alta velocità e grande portata
)

// WeaponDef defines a weapon's combat properties, color, and jiggle recoil impulse.
type WeaponDef struct {
	ID          WeaponID
	NameIT      string
	Description string
	Category    WeaponCategory
	Damage      float64
	FireRate    float64 // attacks per second
	Range       float64 // meters (effective melee reach or ranged travel distance)
	Knockback   float64 // m/s impulse applied to hit enemy
	ProjSpeed   float64 // m/s (0 for melee hitscan/arc)
	Pellets     int     // >= 1
	SpreadRad   float64 // angular spread in radians
	Color       color.RGBA
	RecoilKick  Vec3 // jiggle impulse injected into WeaponJiggle/ViewJiggle on fire
}

// SlotResultKind summarizes the outcome of a Slot Machine spin.
type SlotResultKind int

const (
	SlotResultNone SlotResultKind = iota
	SlotResultMiss
	SlotResultCoins
	SlotResultItem
	SlotResultWeapon
	SlotResultJackpot
)

// SlotMachine is a 3D RNG gambling shrine placed inside tower rooms.
type SlotMachine struct {
	ID              int
	Pos             Vec3 // base center position in meters
	Yaw             float64
	SelectedTier    int // index 0..4 into SlotBetTiers {10, 50, 100, 200, 1000}
	SpinTimer       float64
	Spinning        bool
	LastResult      SlotResultKind
	LastResultText  string
	LastWon         bool
	LastOutcomeText string
	Uses            int
	MaxUses         int // default SlotMaxUses (3)
	LeverJiggle     JiggleSpring1D
	ReelAngles      [3]float64
}

// CurrentBet returns the coin cost for the machine's currently selected tier.
func (s SlotMachine) CurrentBet() int {
	idx := s.SelectedTier
	if idx < 0 {
		idx = 0
	}
	if idx >= len(SlotBetTiers) {
		idx = len(SlotBetTiers) - 1
	}
	return SlotBetTiers[idx]
}

// UsesRemaining returns how many spins remain on this Slot Machine (0 when exhausted).
func (s SlotMachine) UsesRemaining() int {
	maxUses := s.MaxUses
	if maxUses <= 0 {
		maxUses = SlotMaxUses
	}
	rem := maxUses - s.Uses
	if rem < 0 {
		return 0
	}
	return rem
}

// Exhausted reports whether the Slot Machine has reached its maximum allowed uses.
func (s SlotMachine) Exhausted() bool {
	maxUses := s.MaxUses
	if maxUses <= 0 {
		maxUses = SlotMaxUses
	}
	return s.Uses >= maxUses
}

// ParkourIdol is a 3D risk-reward shrine that grants a random run-long buff or debuff.
type ParkourIdol struct {
	ID             int
	Pos            Vec3
	Yaw            float64
	Used           bool
	LastEffectText string
	WasBuff        bool
	BobJiggle      JiggleSpring
	BobPhase       float64
}

// LootChest is a 3D treasure chest placed on side/risk platforms that opens into an item drop.
type LootChest struct {
	ID                  int
	Pos                 Vec3
	Yaw                 float64
	Opened              bool
	GuaranteedMinRarity Rarity
	LidJiggle           JiggleSpring1D
	SpawnedItem         ItemID
	SpawnedRarity       Rarity
	HasSpawnedItem      bool
}

// CoinDrop is a 3D spinning gold coin pickup dropped by enemies, bosses, or rooms.
type CoinDrop struct {
	ID        int
	Pos       Vec3
	Vel       Vec3
	Value     int
	Collected bool
	SpinPhase float64
}

// ItemDrop3D is a floating collectible item pickup in 3D space.
type ItemDrop3D struct {
	ID        int
	ItemID    ItemID
	Rarity    Rarity
	Pos       Vec3
	BaseY     float64
	Collected bool
	BobPhase  float64
}

// IdolModifier tracks cumulative random buff/debuff stat deltas applied by Parkour Idols.
type IdolModifier struct {
	JumpMultDelta     float64
	SpeedMultDelta    float64
	GravityMultDelta  float64
	DamageMultDelta   float64
	KnockbackResDelta float64
	LavaSpeedDelta    float64
	LuckDelta         float64
}

// PlayerStats holds all effective computed stats for a player after items, synergies, and idols.
type PlayerStats struct {
	MoveSpeedMult    float64
	JumpVelMult      float64
	GravityMult      float64
	WallJumpMult     float64
	WallRunMult      float64
	WallClimbMult    float64 // multiplies base WallClimbMaxTime (smooth wall-climb stamina)
	KnockbackResist  float64 // 0..MaxKnockbackResist
	DamageMult       float64
	FireRateMult     float64
	CooldownMult     float64 // MinCooldownMult..1.0
	LavaSlowMult     float64 // < 1 slows lava rise, > 1 speeds it up
	LuckBonus        float64 // shifts RNG odds upward for chests/slots/drops
	CoinMult         float64 // multiplier on coin pickups
	PickupRadius     float64 // meters
	ExtraJumps       int
	HasAirDash       bool
	HasGrapple       bool
	GrappleRangeMult float64
	HasParachute     bool
	ParachuteUpdraft bool // Thermal Glide synergy: lava heat lifts parachute
	HasJetpack       bool
	JetpackFuelMax   float64
	HasBlink         bool
	HasShockwave     bool
	ShieldPerFloor   int
	PhoenixRevives   int

	// Synergy flags
	SynSkyHook       bool // Grapple -> Parachute grants upward boost & resets grapple CD
	SynLightningPull bool // Air Dash resets grapple CD & grapple pulls faster
	SynMeteorSlam    bool // Hard landing/stomp deals large stun shockwave & bounces higher
	SynSpiderMaster  bool // Extended wall-run + wall-jump resets grapple CD
	SynWindWalker    bool // Faster dash + boosted air control
	SynAegisCounter  bool // Shield break emits radial stun shockwave
	SynRocketGlider  bool // Jetpack + Parachute: recharging thermal glide
	SynGoldenFever   bool // Lucky Dice + Magnet Charm: bonus coins & higher slot/chest odds
}

// DefaultPlayerStats returns base un-upgraded 3D player stats.
func DefaultPlayerStats() PlayerStats {
	return PlayerStats{
		MoveSpeedMult:    1.0,
		JumpVelMult:      1.0,
		GravityMult:      1.0,
		WallJumpMult:     1.0,
		WallRunMult:      1.0,
		WallClimbMult:    1.0,
		KnockbackResist:  0.0,
		DamageMult:       1.0,
		FireRateMult:     1.0,
		CooldownMult:     1.0,
		LavaSlowMult:     1.0,
		LuckBonus:        0.0,
		CoinMult:         1.0,
		PickupRadius:     1.65,
		GrappleRangeMult: 1.0,
	}
}
