package items

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"the-babel-tower/internal/model"
)

// Hard caps and physics-safety bounds aligning with internal/model/constants.go.
const (
	capMoveSpeedBonus   = model.MaxMoveSpeedMult - 1.0 // max MoveSpeedMult = 2.15
	capJumpVelBonus     = model.MaxJumpVelMult - 1.0   // max JumpVelMult = 1.70
	capDamageBonus      = model.MaxDamageMult - 1.0    // max DamageMult = 3.50
	capFireRateBonus    = 1.20                         // max FireRateMult = 2.20
	capWallJumpBonus    = 0.50                         // max WallJumpMult = 1.50
	capWallRunBonus     = 0.90                         // max WallRunMult = 1.90
	capWallClimbBonus   = 1.60                         // max WallClimbMult = 2.60
	capPickupRadius     = 9.50                         // meters
	capGrappleRangeMult = 1.50
	capJetpackFuelBase  = 3.20 // seconds
	capJetpackFuelSyn   = 4.20 // seconds with Rocket Glider
	capShieldPerFloor   = 2
	capPhoenixRevives   = 1
	capLuckBonus        = 1.50
	capCoinMult         = 3.00

	// Safe cumulative idol debuff floors/ceilings so bad RNG never makes a floor unclimbable.
	minIdolSpeedDelta    = -0.18 // >= 0.82x move speed with 0 items
	maxIdolSpeedDelta    = 0.60
	minIdolJumpDelta     = -0.15 // >= 0.85x jump velocity with 0 items
	maxIdolJumpDelta     = 0.45
	minIdolGravityDelta  = -0.30
	maxIdolGravityDelta  = 0.25 // <= 1.25x gravity with 0 items
	minIdolDamageDelta   = -0.35 // >= 0.65x damage with 0 items
	maxIdolDamageDelta   = 1.25
	minIdolKBDelta       = -0.25
	maxIdolKBDelta       = 0.50
	minIdolLavaDelta     = -0.30
	maxIdolLavaDelta     = 0.45
	minIdolLuckDelta     = -0.25
	maxIdolLuckDelta     = 1.00
)

// Compile-time interface assertions.
var (
	_ model.ItemRoller3D = (*System)(nil)
	_ model.ItemSystem3D = (*System)(nil)
)

// idolOutcome defines one random Buff or Debuff outcome from a Parkour Idol.
type idolOutcome struct {
	TitleIT     string
	EffectIT    string
	IsBuff      bool
	Color       color.RGBA
	ApplyMod    func(m *model.IdolModifier)
}

// System implements model.ItemSystem3D with all 28 canonical items across 5 rarity tiers,
// 6 weapons (3 melee + 3 ranged), 9 synergies, diminishing-returns stat calculation with
// Parkour Idol modifiers and hard safety caps, 5-tier Slot Machine RNG, and Loot Chests.
type System struct {
	catalog     []model.ItemDef
	byID        map[model.ItemID]model.ItemDef
	byRarity    [5][]model.ItemDef
	synergies   []model.SynergyDef
	synByID     map[model.SynergyID]model.SynergyDef
	weapons     []model.WeaponDef
	weaponByID  map[model.WeaponID]model.WeaponDef
	idolBuffs   []idolOutcome
	idolDebuffs []idolOutcome
}

// NewSystem builds and indexes the complete 3D item catalog, weapon arsenal,
// synergy table, and Parkour Idol outcomes.
func NewSystem() *System {
	catalog := buildCatalog()
	byID := make(map[model.ItemID]model.ItemDef, len(catalog))
	var byRarity [5][]model.ItemDef
	for _, def := range catalog {
		byID[def.ID] = def
		if def.Rarity >= model.RarityCommon && def.Rarity <= model.RarityUltraRare {
			byRarity[def.Rarity] = append(byRarity[def.Rarity], def)
		}
	}

	synergies := buildSynergies()
	synByID := make(map[model.SynergyID]model.SynergyDef, len(synergies))
	for _, syn := range synergies {
		synByID[syn.ID] = syn
	}

	weapons := buildWeapons()
	weaponByID := make(map[model.WeaponID]model.WeaponDef, len(weapons))
	for _, w := range weapons {
		weaponByID[w.ID] = w
	}

	buffs, debuffs := buildIdolOutcomes()

	return &System{
		catalog:     catalog,
		byID:        byID,
		byRarity:    byRarity,
		synergies:   synergies,
		synByID:     synByID,
		weapons:     weapons,
		weaponByID:  weaponByID,
		idolBuffs:   buffs,
		idolDebuffs: debuffs,
	}
}

func buildCatalog() []model.ItemDef {
	return []model.ItemDef{
		// --- COMUNE (6 items) ---
		{
			ID:          model.ItemFeatherDust,
			NameIT:      "Polvere di Piuma",
			Description: "+3% salto e -4% gravità in caduta",
			Rarity:      model.RarityCommon,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "feather",
		},
		{
			ID:          model.ItemSwiftSandals,
			NameIT:      "Sandali Rapidi",
			Description: "+4% velocità di corsa e sprint",
			Rarity:      model.RarityCommon,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "boot",
		},
		{
			ID:          model.ItemChalkGrip,
			NameIT:      "Gesso da Presa",
			Description: "+12% durata corsa sui muri e +10% arrampicata",
			Rarity:      model.RarityCommon,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "chalk",
		},
		{
			ID:          model.ItemIronSole,
			NameIT:      "Suole di Ferro",
			Description: "+6% resistenza al contraccolpo",
			Rarity:      model.RarityCommon,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "sole",
		},
		{
			ID:          model.ItemSpringCoil,
			NameIT:      "Molla di Rame",
			Description: "+6% spinta wall-jump e rimbalzo",
			Rarity:      model.RarityCommon,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "spring",
		},
		{
			ID:          model.ItemWhetstone,
			NameIT:      "Pietra d'Affilatura",
			Description: "+10% danno di tutte le armi",
			Rarity:      model.RarityCommon,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "whetstone",
		},

		// --- NON COMUNE (7 items) ---
		{
			ID:          model.ItemWindBoots,
			NameIT:      "Stivali del Vento",
			Description: "+7% velocità di movimento e +5% salto",
			Rarity:      model.RarityUncommon,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "wind_boot",
		},
		{
			ID:          model.ItemGeckoGloves,
			NameIT:      "Guanti del Geco",
			Description: "+20% wall-run, +12% wall-jump e +25% arrampicata",
			Rarity:      model.RarityUncommon,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "gecko",
		},
		{
			ID:          model.ItemWallClaws,
			NameIT:      "Artigli da Parete",
			Description: "+45% durata arrampicata su superfici lisce e +6% wall-jump",
			Rarity:      model.RarityUncommon,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "claws",
		},
		{
			ID:          model.ItemHeavyCloak,
			NameIT:      "Mantello Pesante",
			Description: "+16% resistenza alla spinta nemica",
			Rarity:      model.RarityUncommon,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "cloak",
		},
		{
			ID:          model.ItemKineticSpring,
			NameIT:      "Molla Cinetica",
			Description: "+9% altezza salto e atterraggio ammortizzato",
			Rarity:      model.RarityUncommon,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "steel_spring",
		},
		{
			ID:          model.ItemCooldownRune,
			NameIT:      "Runa del Ritmo",
			Description: "-12% ricarica abilità e +10% cadenza armi",
			Rarity:      model.RarityUncommon,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "rune",
		},
		{
			ID:          model.ItemLuckyDice,
			NameIT:      "Dado Fortunato",
			Description: "+15% Fortuna (Casse e Slot) e +20% Monete",
			Rarity:      model.RarityUncommon,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "dice",
		},

		// --- RARO (5 items) ---
		{
			ID:          model.ItemDoubleJump,
			NameIT:      "Ali di Mercurio",
			Description: "+1 salto aereo extra (max 3)",
			Rarity:      model.RarityRare,
			MaxStacks:   model.MaxExtraJumps,
			MinFloor:    1,
			IconTag:     "wing",
		},
		{
			ID:          model.ItemAirDash,
			NameIT:      "Scatto Aereo",
			Description: "Sblocca Scatto Aereo 3D; stack extra riduce ricarica",
			Rarity:      model.RarityRare,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "dash",
		},
		{
			ID:          model.ItemAnchorBelt,
			NameIT:      "Cintura Ancora",
			Description: "+30% resistenza alla spinta e zero danni da caduta",
			Rarity:      model.RarityRare,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "anchor",
		},
		{
			ID:          model.ItemLavaWard,
			NameIT:      "Amuleto Lavico",
			Description: "Rallenta la salita della lava del 12%",
			Rarity:      model.RarityRare,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "ward",
		},
		{
			ID:          model.ItemMagnetCharm,
			NameIT:      "Talismano Magnetico",
			Description: "Attira monete (+2,2 m raggio), +10% Monete e +8% Fortuna",
			Rarity:      model.RarityRare,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "magnet",
		},

		// --- SUPER RARO (5 items) ---
		{
			ID:          model.ItemAegisShield,
			NameIT:      "Scudo Egida",
			Description: "Assorbe 1 colpo o spinta nemica per piano (max 2)",
			Rarity:      model.RaritySuperRare,
			MaxStacks:   capShieldPerFloor,
			MinFloor:    1,
			IconTag:     "shield",
		},
		{
			ID:          model.ItemShockwaveStomp,
			NameIT:      "Onda d'Urto",
			Description: "Atterraggi violenti stordiscono i nemici vicini (+12% danno)",
			Rarity:      model.RaritySuperRare,
			MaxStacks:   1,
			MinFloor:    1,
			IconTag:     "shockwave",
		},
		{
			ID:          model.ItemTimeDilator,
			NameIT:      "Clessidra di Babele",
			Description: "Rallenta lava e nemici del 18%, -12% ricarica abilità",
			Rarity:      model.RaritySuperRare,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "hourglass",
		},
		{
			ID:          model.ItemPhoenixEmber,
			NameIT:      "Brace della Fenice",
			Description: "1 salvataggio automatico dalla lava per corsa",
			Rarity:      model.RaritySuperRare,
			MaxStacks:   capPhoenixRevives,
			MinFloor:    1,
			IconTag:     "phoenix",
		},
		{
			ID:          model.ItemSkyStrider,
			NameIT:      "Ali di Icaro",
			Description: "+1 salto aereo e -14% gravità",
			Rarity:      model.RaritySuperRare,
			MaxStacks:   2,
			MinFloor:    1,
			IconTag:     "icarus",
		},

		// --- ULTRA RARO (5 items) ---
		{
			ID:          model.ItemGrapplingHook,
			NameIT:      "Rampino 3D",
			Description: "Mira in 3D e aggancia muri, piattaforme o nemici a 24 m",
			Rarity:      model.RarityUltraRare,
			MaxStacks:   1,
			MinFloor:    1,
			IconTag:     "grapple",
		},
		{
			ID:          model.ItemParachute,
			NameIT:      "Paracadute 3D",
			Description: "Tieni Spazio in caduta per planare con massimo controllo",
			Rarity:      model.RarityUltraRare,
			MaxStacks:   1,
			MinFloor:    1,
			IconTag:     "parachute",
		},
		{
			ID:          model.ItemJetpack,
			NameIT:      "Propulsori a Vapore",
			Description: "Spinta verticale continua a mezz'aria, ricaricabile a terra",
			Rarity:      model.RarityUltraRare,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "jetpack",
		},
		{
			ID:          model.ItemBlinkOrb,
			NameIT:      "Globo Lampo",
			Description: "Teletrasporto istantaneo 3D lungo la linea di mira",
			Rarity:      model.RarityUltraRare,
			MaxStacks:   1,
			MinFloor:    1,
			IconTag:     "blink",
		},
		{
			ID:          model.ItemChronoCrown,
			NameIT:      "Corona del Tempo",
			Description: "+14% velocità, +10% salto, +22% danno, -20% ricarica, -18% lava",
			Rarity:      model.RarityUltraRare,
			MaxStacks:   0,
			MinFloor:    1,
			IconTag:     "crown",
		},
	}
}

func buildWeapons() []model.WeaponDef {
	return []model.WeaponDef{
		// --- 3 MELEE WEAPONS ---
		{
			ID:          model.WeaponKineticBlade,
			NameIT:      "Lama Cinetica",
			Description: "Fendente rapido e bilanciato per respingere i nemici nel vuoto",
			Category:    model.WeaponMelee,
			Damage:      32.0,
			FireRate:    2.10,
			Range:       3.30,
			Knockback:   14.0,
			ProjSpeed:   0.0,
			Pellets:     1,
			SpreadRad:   0.0,
			Color:       color.RGBA{R: 88, G: 224, B: 255, A: 255},
			RecoilKick:  model.Vec3{X: -0.35, Y: -0.18, Z: -0.45},
		},
		{
			ID:          model.WeaponGravityHammer,
			NameIT:      "Martello Gravitazionale",
			Description: "Colpo pesante ad altissima spinta che scaglia i nemici nella lava",
			Category:    model.WeaponMelee,
			Damage:      78.0,
			FireRate:    0.95,
			Range:       3.80,
			Knockback:   24.5,
			ProjSpeed:   0.0,
			Pellets:     1,
			SpreadRad:   0.0,
			Color:       color.RGBA{R: 255, G: 168, B: 48, A: 255},
			RecoilKick:  model.Vec3{X: -0.55, Y: -0.45, Z: -0.80},
		},
		{
			ID:          model.WeaponPulseGauntlets,
			NameIT:      "Guanti ad Impulso",
			Description: "Scarica ravvicinata fulminea ad onde d'urto cinetiche",
			Category:    model.WeaponMelee,
			Damage:      22.0,
			FireRate:    3.80,
			Range:       2.80,
			Knockback:   11.5,
			ProjSpeed:   0.0,
			Pellets:     1,
			SpreadRad:   0.0,
			Color:       color.RGBA{R: 196, G: 108, B: 255, A: 255},
			RecoilKick:  model.Vec3{X: 0.22, Y: 0.12, Z: -0.32},
		},

		// --- 3 RANGED WEAPONS ---
		{
			ID:          model.WeaponShardPistol,
			NameIT:      "Pistola a Schegge",
			Description: "Precisa e affidabile: dardi al plasma ideali contro i nemici volanti",
			Category:    model.WeaponRanged,
			Damage:      22.0,
			FireRate:    4.00,
			Range:       55.0,
			Knockback:   7.5,
			ProjSpeed:   58.0,
			Pellets:     1,
			SpreadRad:   0.012,
			Color:       color.RGBA{R: 72, G: 215, B: 255, A: 255},
			RecoilKick:  model.Vec3{X: 0.04, Y: 0.22, Z: 0.42},
		},
		{
			ID:          model.WeaponScatterCannon,
			NameIT:      "Cannone a Rosa",
			Description: "Rosa di 6 schegge cristalline con spinta devastante a corto raggio",
			Category:    model.WeaponRanged,
			Damage:      16.0,
			FireRate:    1.35,
			Range:       26.0,
			Knockback:   4.2,
			ProjSpeed:   48.0,
			Pellets:     6,
			SpreadRad:   0.13,
			Color:       color.RGBA{R: 255, G: 110, B: 64, A: 255},
			RecoilKick:  model.Vec3{X: 0.08, Y: 0.48, Z: 0.95},
		},
		{
			ID:          model.WeaponRailCarbine,
			NameIT:      "Carabina a Rotaia",
			Description: "Dardo magnetico ad altissima velocità, grande portata e rinculo secco",
			Category:    model.WeaponRanged,
			Damage:      84.0,
			FireRate:    1.15,
			Range:       85.0,
			Knockback:   18.5,
			ProjSpeed:   92.0,
			Pellets:     1,
			SpreadRad:   0.002,
			Color:       color.RGBA{R: 255, G: 216, B: 72, A: 255},
			RecoilKick:  model.Vec3{X: 0.02, Y: 0.36, Z: 0.78},
		},
	}
}

func buildSynergies() []model.SynergyDef {
	return []model.SynergyDef{
		{
			ID:          model.SynergySkyHook,
			NameIT:      "Fionda del Cielo",
			Description: "Rampino + Paracadute: slancio verso l'alto, portata +15% e ricarica Rampino azzerata",
			Required:    []model.ItemID{model.ItemGrapplingHook, model.ItemParachute},
		},
		{
			ID:          model.SynergyLightningPull,
			NameIT:      "Arpione Fulminante",
			Description: "Rampino + Scatto Aereo: lo Scatto azzera il Rampino e ne potenzia la trazione",
			Required:    []model.ItemID{model.ItemGrapplingHook, model.ItemAirDash},
		},
		{
			ID:          model.SynergyThermalGlide,
			NameIT:      "Correnti Termiche",
			Description: "Paracadute + Amuleto Lavico/Brace Fenice: il calore della lava solleva il paracadute",
			Required:    []model.ItemID{model.ItemParachute, model.ItemLavaWard},
		},
		{
			ID:          model.SynergyMeteorSlam,
			NameIT:      "Sfondamento Sismico",
			Description: "Cintura Ancora + Onda d'Urto: atterraggi esplosivi ad ampio raggio (+15% danno)",
			Required:    []model.ItemID{model.ItemAnchorBelt, model.ItemShockwaveStomp},
		},
		{
			ID:          model.SynergySpiderMaster,
			NameIT:      "Signore dei Ragni",
			Description: "Guanti del Geco + Rampino: corsa e arrampicata potenziate, wall-jump azzera Rampino",
			Required:    []model.ItemID{model.ItemGeckoGloves, model.ItemGrapplingHook},
		},
		{
			ID:          model.SynergyWindWalker,
			NameIT:      "Camminatore del Vento",
			Description: "Ali di Mercurio + Scatto Aereo + Stivali del Vento: scatto rapido e +12% velocità",
			Required:    []model.ItemID{model.ItemDoubleJump, model.ItemAirDash, model.ItemWindBoots},
		},
		{
			ID:          model.SynergyAegisCounter,
			NameIT:      "Contrattacco d'Egida",
			Description: "Scudo Egida + Onda d'Urto: la rottura dello scudo stordisce tutti i nemici vicini",
			Required:    []model.ItemID{model.ItemAegisShield, model.ItemShockwaveStomp},
		},
		{
			ID:          model.SynergyRocketGlider,
			NameIT:      "Volo a Reazione",
			Description: "Propulsori + Paracadute: planata termica ricaricabile con +35% carburante",
			Required:    []model.ItemID{model.ItemJetpack, model.ItemParachute},
		},
		{
			ID:          model.SynergyGoldenFever,
			NameIT:      "Febbre dell'Oro",
			Description: "Dado Fortunato + Talismano Magnetico: +30% Monete, +20% Fortuna e +1,5 m raggio",
			Required:    []model.ItemID{model.ItemLuckyDice, model.ItemMagnetCharm},
		},
	}
}

func buildIdolOutcomes() (buffs []idolOutcome, debuffs []idolOutcome) {
	emerald := color.RGBA{R: 76, G: 217, B: 112, A: 255}
	cyan := color.RGBA{R: 56, G: 196, B: 255, A: 255}
	gold := color.RGBA{R: 255, G: 204, B: 48, A: 255}
	crimson := color.RGBA{R: 240, G: 68, B: 68, A: 255}
	magma := color.RGBA{R: 255, G: 115, B: 38, A: 255}

	buffs = []idolOutcome{
		{
			TitleIT:  "Benedizione del Salto",
			EffectIT: "+15% Altezza Salto",
			IsBuff:   true,
			Color:    emerald,
			ApplyMod: func(m *model.IdolModifier) { m.JumpMultDelta += 0.15 },
		},
		{
			TitleIT:  "Passo del Vento",
			EffectIT: "+18% Velocità di Movimento",
			IsBuff:   true,
			Color:    emerald,
			ApplyMod: func(m *model.IdolModifier) { m.SpeedMultDelta += 0.18 },
		},
		{
			TitleIT:  "Leggerezza Astrale",
			EffectIT: "-15% Gravità",
			IsBuff:   true,
			Color:    cyan,
			ApplyMod: func(m *model.IdolModifier) { m.GravityMultDelta -= 0.15 },
		},
		{
			TitleIT:  "Furia Cinetica",
			EffectIT: "+25% Danno Armi",
			IsBuff:   true,
			Color:    gold,
			ApplyMod: func(m *model.IdolModifier) { m.DamageMultDelta += 0.25 },
		},
		{
			TitleIT:  "Radici di Granito",
			EffectIT: "+20% Resistenza alla Spinta",
			IsBuff:   true,
			Color:    emerald,
			ApplyMod: func(m *model.IdolModifier) { m.KnockbackResDelta += 0.20 },
		},
		{
			TitleIT:  "Sguardo della Fortuna",
			EffectIT: "+40% Fortuna (Casse e Slot)",
			IsBuff:   true,
			Color:    gold,
			ApplyMod: func(m *model.IdolModifier) { m.LuckDelta += 0.40 },
		},
		{
			TitleIT:  "Gelo Abissale",
			EffectIT: "-15% Velocità Lava",
			IsBuff:   true,
			Color:    cyan,
			ApplyMod: func(m *model.IdolModifier) { m.LavaSpeedDelta -= 0.15 },
		},
	}

	debuffs = []idolOutcome{
		{
			TitleIT:  "Catene di Piombo",
			EffectIT: "-10% Altezza Salto",
			IsBuff:   false,
			Color:    crimson,
			ApplyMod: func(m *model.IdolModifier) { m.JumpMultDelta -= 0.10 },
		},
		{
			TitleIT:  "Sabbie Mobili",
			EffectIT: "-12% Velocità di Movimento",
			IsBuff:   false,
			Color:    crimson,
			ApplyMod: func(m *model.IdolModifier) { m.SpeedMultDelta -= 0.12 },
		},
		{
			TitleIT:  "Peso della Torre",
			EffectIT: "+15% Gravità",
			IsBuff:   false,
			Color:    crimson,
			ApplyMod: func(m *model.IdolModifier) { m.GravityMultDelta += 0.15 },
		},
		{
			TitleIT:  "Lama Smussata",
			EffectIT: "-15% Danno Armi",
			IsBuff:   false,
			Color:    crimson,
			ApplyMod: func(m *model.IdolModifier) { m.DamageMultDelta -= 0.15 },
		},
		{
			TitleIT:  "Furia Magmatica",
			EffectIT: "Lava +15% più veloce",
			IsBuff:   false,
			Color:    magma,
			ApplyMod: func(m *model.IdolModifier) { m.LavaSpeedDelta += 0.15 },
		},
	}
	return buffs, debuffs
}

// Catalog returns a defensive copy of all 28 canonical item definitions.
func (s *System) Catalog() []model.ItemDef {
	out := make([]model.ItemDef, len(s.catalog))
	copy(out, s.catalog)
	return out
}

// GetItem looks up an item definition by ID.
func (s *System) GetItem(id model.ItemID) (model.ItemDef, bool) {
	def, ok := s.byID[id]
	return def, ok
}

// Synergies returns a defensive copy of all 9 canonical synergy definitions.
func (s *System) Synergies() []model.SynergyDef {
	out := make([]model.SynergyDef, len(s.synergies))
	for i, syn := range s.synergies {
		req := make([]model.ItemID, len(syn.Required))
		copy(req, syn.Required)
		syn.Required = req
		out[i] = syn
	}
	return out
}

// GetSynergy looks up a synergy definition by ID.
func (s *System) GetSynergy(id model.SynergyID) (model.SynergyDef, bool) {
	syn, ok := s.synByID[id]
	if !ok {
		return model.SynergyDef{}, false
	}
	req := make([]model.ItemID, len(syn.Required))
	copy(req, syn.Required)
	syn.Required = req
	return syn, true
}

// Weapons returns a defensive copy of all 6 weapon definitions (3 melee + 3 ranged).
func (s *System) Weapons() []model.WeaponDef {
	out := make([]model.WeaponDef, len(s.weapons))
	copy(out, s.weapons)
	return out
}

// GetWeapon looks up a weapon definition by ID.
func (s *System) GetWeapon(id model.WeaponID) (model.WeaponDef, bool) {
	w, ok := s.weaponByID[id]
	return w, ok
}

// PlayerLuck computes the player's effective Luck bonus in [0.0, 1.50]
// from inventory items, Golden Fever synergy, and Parkour Idol modifiers.
func (s *System) PlayerLuck(player *model.Player3D) float64 {
	if player == nil {
		return 0
	}
	var luck float64
	if player.Inventory != nil {
		luck += 0.15*float64(player.Inventory[model.ItemLuckyDice]) +
			0.08*float64(player.Inventory[model.ItemMagnetCharm])
		if player.Inventory[model.ItemLuckyDice] > 0 && player.Inventory[model.ItemMagnetCharm] > 0 {
			luck += 0.20 // SynergyGoldenFever
		}
	}
	luck += model.Clamp(player.IdolMod.LuckDelta, minIdolLuckDelta, maxIdolLuckDelta)
	return model.Clamp(luck, 0.0, capLuckBonus)
}

// RarityWeights returns normalized drop probabilities for the 5 rarities
// given floor depth (1..100) and luck bonus L in [0.0, 1.50].
func (s *System) RarityWeights(floor int, luck float64) [5]float64 {
	var w [5]float64
	switch {
	case floor <= 20:
		w = [5]float64{50, 29, 14, 5, 2}
	case floor <= 40:
		w = [5]float64{38, 31, 19, 8, 4}
	case floor <= 60:
		w = [5]float64{26, 29, 24, 14, 7}
	case floor <= 80:
		w = [5]float64{16, 25, 27, 20, 12}
	default:
		w = [5]float64{10, 19, 28, 25, 18}
	}

	luck = model.Clamp(luck, 0.0, capLuckBonus)
	if luck > 0 {
		commonMult := math.Max(0.25, 1.0-0.60*luck)
		w[model.RarityCommon] *= commonMult
		w[model.RarityRare] *= 1.0 + 0.50*luck
		w[model.RaritySuperRare] *= 1.0 + 0.90*luck
		w[model.RarityUltraRare] *= 1.0 + 1.30*luck
	}

	return normalizeWeights(w)
}

// SlotLossChance returns the probability in [0.18, 0.42] that a Slot Machine spin
// loses (grants no item) for a given bet tier and player luck bonus.
// Player LuckBonus slightly reduces loss chance, capped at a minimum 18% risk of losing.
func (s *System) SlotLossChance(bet int, luck float64) float64 {
	var baseLoss float64
	switch {
	case bet <= model.SlotBetTiers[0]: // 10 coins: ~42% loss
		baseLoss = 0.42
	case bet <= model.SlotBetTiers[1]: // 50 coins: ~40% loss
		baseLoss = 0.40
	case bet <= model.SlotBetTiers[2]: // 100 coins: ~38% loss
		baseLoss = 0.38
	case bet <= model.SlotBetTiers[3]: // 200 coins: ~36% loss
		baseLoss = 0.36
	default: // 1000 coins: ~30% loss (high-stakes)
		baseLoss = 0.30
	}

	luck = model.Clamp(luck, 0.0, capLuckBonus)
	loss := baseLoss - 0.08*luck
	if loss < 0.18 {
		loss = 0.18
	}
	return loss
}

// SlotRarityWeights returns normalized conditional rarity probabilities (given a winning spin)
// for one of the 5 Slot Machine bet tiers (10, 50, 100, 200, 1000) adjusted by luck bonus L in [0.0, 1.50].
// Combined with SlotLossChance at 0 luck:
//   - Bet   10: ~42% LOSS, ~46% Comune, ~12% Non Comune
//   - Bet   50: ~40% LOSS, ~40% Non Comune, ~18% Raro, ~2% Super Raro
//   - Bet  100: ~38% LOSS, ~40% Raro, ~19% Super Raro, ~3% Ultra Raro
//   - Bet  200: ~36% LOSS, ~44% Super Raro, ~20% Ultra Raro
//   - Bet 1000: ~30% LOSS, ~25% Super Raro, ~45% Ultra Raro
func (s *System) SlotRarityWeights(bet int, luck float64) [5]float64 {
	var w [5]float64
	switch {
	case bet <= model.SlotBetTiers[0]: // 10 coins
		w = [5]float64{46, 12, 0, 0, 0}
	case bet <= model.SlotBetTiers[1]: // 50 coins
		w = [5]float64{0, 40, 18, 2, 0}
	case bet <= model.SlotBetTiers[2]: // 100 coins
		w = [5]float64{0, 0, 40, 19, 3}
	case bet <= model.SlotBetTiers[3]: // 200 coins
		w = [5]float64{0, 0, 0, 44, 20}
	default: // 1000 coins — high-stakes Ultra Rare tier
		w = [5]float64{0, 0, 0, 25, 45}
	}

	luck = model.Clamp(luck, 0.0, capLuckBonus)
	if luck > 0 {
		if w[model.RarityCommon] > 0 {
			w[model.RarityCommon] *= math.Max(0.45, 1.0-0.35*luck)
		}
		if w[model.RarityUncommon] > 0 {
			if w[model.RarityCommon] == 0 {
				w[model.RarityUncommon] *= math.Max(0.60, 1.0-0.25*luck)
			} else {
				w[model.RarityUncommon] *= 1.0 + 0.35*luck
			}
		}
		if w[model.RarityRare] > 0 {
			if w[model.RarityUncommon] == 0 {
				w[model.RarityRare] *= math.Max(0.65, 1.0-0.20*luck)
			} else {
				w[model.RarityRare] *= 1.0 + 0.35*luck
			}
		}
		if w[model.RaritySuperRare] > 0 {
			if w[model.RarityRare] == 0 {
				w[model.RaritySuperRare] *= math.Max(0.70, 1.0-0.15*luck)
			} else {
				w[model.RaritySuperRare] *= 1.0 + 0.60*luck
			}
		}
		if w[model.RarityUltraRare] > 0 {
			w[model.RarityUltraRare] *= 1.0 + 0.75*luck
		}
	}

	return normalizeWeights(w)
}

func normalizeWeights(w [5]float64) [5]float64 {
	var sum float64
	for _, v := range w {
		if v > 0 {
			sum += v
		}
	}
	if sum <= 0 {
		return [5]float64{1, 0, 0, 0, 0}
	}
	for i := range w {
		if w[i] < 0 {
			w[i] = 0
		}
		w[i] /= sum
	}
	return w
}

// RollDrop satisfies model.ItemRoller3D, rolling an item for floor with luck scaling
// and a minimum guaranteed rarity.
func (s *System) RollDrop(floor int, luck float64, minRarity model.Rarity, rng *rand.Rand) (model.ItemID, model.Rarity) {
	return s.RollDropWithOwned(floor, luck, minRarity, nil, rng)
}

// RollDropWithOwned rolls an item for floor with luck scaling, minimum rarity enforcement,
// and duplicate protection against items in owned that have reached their MaxStacks limit.
func (s *System) RollDropWithOwned(floor int, luck float64, minRarity model.Rarity, owned map[model.ItemID]int, rng *rand.Rand) (model.ItemID, model.Rarity) {
	if rng == nil {
		rng = rand.New(rand.NewSource(int64(floor)*31 + 17))
	}
	if minRarity < model.RarityCommon {
		minRarity = model.RarityCommon
	}
	if minRarity > model.RarityUltraRare {
		minRarity = model.RarityUltraRare
	}

	w := s.RarityWeights(floor, luck)
	for r := model.RarityCommon; r < minRarity; r++ {
		w[r] = 0
	}
	var sum float64
	for _, v := range w {
		sum += v
	}
	if sum <= 0 {
		w = [5]float64{}
		w[minRarity] = 1.0
	} else {
		w = normalizeWeights(w)
	}

	rarity := sampleRarity(w, rng.Float64())
	if rarity < minRarity {
		rarity = minRarity
	}
	return s.pickFromRarity(floor, rarity, minRarity, owned, rng)
}

// RollSlotMachine rolls an item using the exact Slot Machine bet tier table
// (10, 50, 100, 200, 1000) with Luck scaling and unique MaxStacks==1 duplicate protection.
func (s *System) RollSlotMachine(bet int, luck float64, owned map[model.ItemID]int, rng *rand.Rand) (model.ItemID, model.Rarity) {
	if rng == nil {
		rng = rand.New(rand.NewSource(int64(bet)*97 + 13))
	}
	w := s.SlotRarityWeights(bet, luck)
	minRarity := model.RarityCommon
	for r := model.RarityCommon; r <= model.RarityUltraRare; r++ {
		if w[r] > 0 {
			minRarity = r
			break
		}
	}
	rarity := sampleRarity(w, rng.Float64())
	if rarity < minRarity {
		rarity = minRarity
	}
	return s.pickFromRarity(model.TotalFloors, rarity, minRarity, owned, rng)
}

func sampleRarity(weights [5]float64, roll float64) model.Rarity {
	acc := 0.0
	lastNonZero := model.RarityCommon
	for i, w := range weights {
		if w > 0 {
			lastNonZero = model.Rarity(i)
		}
		acc += w
		if roll < acc {
			return model.Rarity(i)
		}
	}
	return lastNonZero
}

func (s *System) pickFromRarity(floor int, rarity, minRarity model.Rarity, owned map[model.ItemID]int, rng *rand.Rand) (model.ItemID, model.Rarity) {
	if floor < 1 {
		floor = 1
	}

	// Search target rarity first, then step upward (preserving minRarity guarantees),
	// then downward within [minRarity..rarity-1], and finally below minRarity as last resort.
	order := make([]model.Rarity, 0, 5)
	order = append(order, rarity)
	for r := rarity + 1; r <= model.RarityUltraRare; r++ {
		order = append(order, r)
	}
	for r := rarity - 1; r >= minRarity; r-- {
		order = append(order, r)
	}
	for r := minRarity - 1; r >= model.RarityCommon; r-- {
		order = append(order, r)
	}

	for _, r := range order {
		candidates := s.eligibleInTier(floor, r, owned)
		if len(candidates) > 0 {
			chosen := candidates[rng.Intn(len(candidates))]
			return chosen.ID, chosen.Rarity
		}
	}

	// Fallback: unlimited Ultra Rare or Common item.
	if minRarity >= model.RaritySuperRare {
		return model.ItemChronoCrown, model.RarityUltraRare
	}
	return model.ItemSwiftSandals, model.RarityCommon
}

func (s *System) eligibleInTier(floor int, rarity model.Rarity, owned map[model.ItemID]int) []model.ItemDef {
	if rarity < model.RarityCommon || rarity > model.RarityUltraRare {
		return nil
	}
	pool := s.byRarity[rarity]
	var out []model.ItemDef
	for _, def := range pool {
		if def.MinFloor > floor {
			continue
		}
		if def.MaxStacks > 0 && owned != nil && owned[def.ID] >= def.MaxStacks {
			continue
		}
		out = append(out, def)
	}
	return out
}

// ApplyPickup adds an item to the player's inventory (respecting MaxStacks),
// recalculates stats and active synergies, and returns any newly unlocked synergies.
func (s *System) ApplyPickup(player *model.Player3D, id model.ItemID) []model.SynergyDef {
	if player == nil {
		return nil
	}
	def, ok := s.byID[id]
	if !ok {
		return nil
	}
	if player.Inventory == nil {
		player.Inventory = make(map[model.ItemID]int)
	}

	prevSyns := make(map[model.SynergyID]bool, len(player.ActiveSynergies))
	for _, sid := range player.ActiveSynergies {
		prevSyns[sid] = true
	}

	prevCount := player.Inventory[id]
	if def.MaxStacks == 0 || prevCount < def.MaxStacks {
		if prevCount == 0 {
			player.ItemOrder = append(player.ItemOrder, id)
		}
		player.Inventory[id] = prevCount + 1
	}

	s.RecalculateStats(player)

	// Immediate usability grants on pickup.
	if id == model.ItemAegisShield && player.ShieldCharges < player.Stats.ShieldPerFloor {
		player.ShieldCharges++
	}
	if id == model.ItemJetpack && player.JetpackFuel < player.Stats.JetpackFuelMax {
		player.JetpackFuel = player.Stats.JetpackFuelMax
	}
	if id == model.ItemWallClaws || id == model.ItemGeckoGloves || id == model.ItemChalkGrip {
		if maxStam := player.MaxWallClimbStamina(); player.WallClimbStamina < maxStam {
			player.WallClimbStamina = maxStam
		}
	}
	if (id == model.ItemDoubleJump || id == model.ItemSkyStrider) && player.Grounded {
		player.JumpsRemaining = player.Stats.ExtraJumps
	}

	var newlyUnlocked []model.SynergyDef
	for _, sid := range player.ActiveSynergies {
		if !prevSyns[sid] {
			if syn, exists := s.GetSynergy(sid); exists {
				newlyUnlocked = append(newlyUnlocked, syn)
			}
		}
	}
	return newlyUnlocked
}

// RecalculateStats recomputes player.Stats and player.ActiveSynergies from
// player.Inventory, active synergies, and player.IdolMod using diminishing returns
// and strict physics-safety clamps.
func (s *System) RecalculateStats(player *model.Player3D) {
	if player == nil {
		return
	}
	stats := model.DefaultPlayerStats()
	inv := player.Inventory

	// 1. Evaluate active synergies first so synergy stat bonuses apply cleanly.
	var activeSyns []model.SynergyID
	hasSyn := make(map[model.SynergyID]bool, len(s.synergies))
	if inv != nil {
		for _, syn := range s.synergies {
			if s.synergySatisfied(syn, inv) {
				activeSyns = append(activeSyns, syn.ID)
				hasSyn[syn.ID] = true
			}
		}
	}
	player.ActiveSynergies = activeSyns

	// Apply synergy flags.
	stats.SynSkyHook = hasSyn[model.SynergySkyHook]
	stats.SynLightningPull = hasSyn[model.SynergyLightningPull]
	stats.ParachuteUpdraft = hasSyn[model.SynergyThermalGlide]
	stats.SynMeteorSlam = hasSyn[model.SynergyMeteorSlam]
	stats.SynSpiderMaster = hasSyn[model.SynergySpiderMaster]
	stats.SynWindWalker = hasSyn[model.SynergyWindWalker]
	stats.SynAegisCounter = hasSyn[model.SynergyAegisCounter]
	stats.SynRocketGlider = hasSyn[model.SynergyRocketGlider]
	stats.SynGoldenFever = hasSyn[model.SynergyGoldenFever]

	// Stack counts (safe even if inv == nil).
	feather := float64(inv[model.ItemFeatherDust])
	sandals := float64(inv[model.ItemSwiftSandals])
	chalk := float64(inv[model.ItemChalkGrip])
	ironSole := float64(inv[model.ItemIronSole])
	springCoil := float64(inv[model.ItemSpringCoil])
	whetstone := float64(inv[model.ItemWhetstone])

	windBoots := float64(inv[model.ItemWindBoots])
	gecko := float64(inv[model.ItemGeckoGloves])
	wallClaws := float64(inv[model.ItemWallClaws])
	heavyCloak := float64(inv[model.ItemHeavyCloak])
	kineticSpring := float64(inv[model.ItemKineticSpring])
	cooldownRune := float64(inv[model.ItemCooldownRune])
	luckyDice := float64(inv[model.ItemLuckyDice])

	doubleJump := inv[model.ItemDoubleJump]
	airDash := inv[model.ItemAirDash]
	anchorBelt := float64(inv[model.ItemAnchorBelt])
	lavaWard := float64(inv[model.ItemLavaWard])
	magnetCharm := float64(inv[model.ItemMagnetCharm])

	aegis := inv[model.ItemAegisShield]
	shockwave := inv[model.ItemShockwaveStomp]
	timeDilator := float64(inv[model.ItemTimeDilator])
	phoenix := inv[model.ItemPhoenixEmber]
	skyStrider := inv[model.ItemSkyStrider]

	grapple := inv[model.ItemGrapplingHook]
	parachute := inv[model.ItemParachute]
	jetpack := inv[model.ItemJetpack]
	blink := inv[model.ItemBlinkOrb]
	chronoCrown := float64(inv[model.ItemChronoCrown])

	idol := player.IdolMod

	// 2. Move speed multiplier: diminishing returns + clamped idol delta + hard cap.
	rawSpeed := 0.04*sandals + 0.07*windBoots + 0.14*chronoCrown
	if stats.SynWindWalker {
		rawSpeed += 0.12
	}
	var speedItemBonus float64
	if rawSpeed > 0 {
		speedItemBonus = math.Min(capMoveSpeedBonus, rawSpeed/(1.0+0.35*rawSpeed))
	}
	idolSpeed := model.Clamp(idol.SpeedMultDelta, minIdolSpeedDelta, maxIdolSpeedDelta)
	stats.MoveSpeedMult = model.Clamp(1.0+speedItemBonus+idolSpeed, model.MinMoveSpeedMult, model.MaxMoveSpeedMult)

	// 3. Jump velocity multiplier: diminishing returns + clamped idol delta + hard cap.
	rawJump := 0.03*feather + 0.05*windBoots + 0.09*kineticSpring + 0.10*chronoCrown
	var jumpItemBonus float64
	if rawJump > 0 {
		jumpItemBonus = math.Min(capJumpVelBonus, rawJump/(1.0+0.40*rawJump))
	}
	idolJump := model.Clamp(idol.JumpMultDelta, minIdolJumpDelta, maxIdolJumpDelta)
	stats.JumpVelMult = model.Clamp(1.0+jumpItemBonus+idolJump, model.MinJumpVelMult, model.MaxJumpVelMult)

	// 4. Gravity multiplier: diminishing reduction + clamped idol delta + safety clamps.
	rawGravRed := 0.04*feather + 0.14*float64(skyStrider)
	var gravRed float64
	if rawGravRed > 0 {
		gravRed = math.Min(model.MaxGravityReduction, rawGravRed/(1.0+0.35*rawGravRed))
	}
	idolGrav := model.Clamp(idol.GravityMultDelta, minIdolGravityDelta, maxIdolGravityDelta)
	stats.GravityMult = model.Clamp(1.0-gravRed+idolGrav, 1.0-model.MaxGravityReduction, model.MaxGravityMult)

	// 5. Wall jump, wall-run duration, and smooth wall-climb stamina multipliers.
	rawWallJump := 0.06*springCoil + 0.12*gecko + 0.06*wallClaws
	if rawWallJump > 0 {
		stats.WallJumpMult = 1.0 + math.Min(capWallJumpBonus, rawWallJump/(1.0+0.40*rawWallJump))
	}

	rawWallRun := 0.12*chalk + 0.20*gecko
	if stats.SynSpiderMaster {
		rawWallRun += 0.25
	}
	if rawWallRun > 0 {
		stats.WallRunMult = 1.0 + math.Min(capWallRunBonus, rawWallRun/(1.0+0.35*rawWallRun))
	}

	rawWallClimb := 0.10*chalk + 0.25*gecko + 0.45*wallClaws
	if stats.SynSpiderMaster {
		rawWallClimb += 0.35
	}
	if rawWallClimb > 0 {
		stats.WallClimbMult = 1.0 + math.Min(capWallClimbBonus, rawWallClimb/(1.0+0.30*rawWallClimb))
	}

	// 6. Knockback resistance: hyperbolic diminishing returns + idol delta + hard cap.
	rawKB := 0.06*ironSole + 0.16*heavyCloak + 0.30*anchorBelt
	var kbItem float64
	if rawKB > 0 {
		kbItem = rawKB / (1.0 + rawKB)
	}
	idolKB := model.Clamp(idol.KnockbackResDelta, minIdolKBDelta, maxIdolKBDelta)
	stats.KnockbackResist = model.Clamp(kbItem+idolKB, 0.0, model.MaxKnockbackResist)

	// 7. Weapon damage & fire rate multipliers.
	rawDmg := 0.10*whetstone + 0.12*float64(shockwave) + 0.22*chronoCrown
	if stats.SynMeteorSlam {
		rawDmg += 0.15
	}
	var dmgItemBonus float64
	if rawDmg > 0 {
		dmgItemBonus = math.Min(capDamageBonus, rawDmg/(1.0+0.20*rawDmg))
	}
	idolDmg := model.Clamp(idol.DamageMultDelta, minIdolDamageDelta, maxIdolDamageDelta)
	stats.DamageMult = model.Clamp(1.0+dmgItemBonus+idolDmg, model.MinDamageMult, model.MaxDamageMult)

	rawFireRate := 0.10*cooldownRune + 0.16*chronoCrown
	if rawFireRate > 0 {
		stats.FireRateMult = 1.0 + math.Min(capFireRateBonus, rawFireRate/(1.0+0.30*rawFireRate))
	}

	// 8. Cooldown multiplier: multiplicative reduction, floored at MinCooldownMult (0.35).
	cdMult := math.Pow(0.88, cooldownRune) *
		math.Pow(0.88, timeDilator) *
		math.Pow(0.80, chronoCrown)
	if airDash > 1 {
		cdMult *= math.Pow(0.92, float64(airDash-1))
	}
	if stats.SynLightningPull {
		cdMult *= 0.90
	}
	stats.CooldownMult = model.Clamp(cdMult, model.MinCooldownMult, 1.0)

	// 9. Lava speed multiplier: multiplicative slow + idol delta, clamped [MinLavaSlowMult, MaxLavaSlowMult].
	lavaMult := math.Pow(0.88, lavaWard) *
		math.Pow(0.82, timeDilator) *
		math.Pow(0.82, chronoCrown)
	if stats.ParachuteUpdraft {
		lavaMult *= 0.92
	}
	idolLava := model.Clamp(idol.LavaSpeedDelta, minIdolLavaDelta, maxIdolLavaDelta)
	stats.LavaSlowMult = model.Clamp(lavaMult+idolLava, model.MinLavaSlowMult, model.MaxLavaSlowMult)

	// 10. Luck, Coin multiplier, and 3D pickup radius (meters).
	stats.LuckBonus = s.PlayerLuck(player)

	coinMult := 1.0 + 0.20*luckyDice + 0.10*magnetCharm
	if stats.SynGoldenFever {
		coinMult += 0.30
	}
	stats.CoinMult = model.Clamp(coinMult, 1.0, capCoinMult)

	pickupRad := stats.PickupRadius + 2.20*magnetCharm
	if stats.SynGoldenFever {
		pickupRad += 1.50
	}
	stats.PickupRadius = model.Clamp(pickupRad, 1.65, capPickupRadius)

	// 11. Extra mid-air jumps (capped at model.MaxExtraJumps = 3).
	extraJumps := doubleJump + skyStrider
	if extraJumps > model.MaxExtraJumps {
		extraJumps = model.MaxExtraJumps
	}
	stats.ExtraJumps = extraJumps

	// 12. Active & defensive powers.
	stats.HasAirDash = airDash > 0
	stats.HasGrapple = grapple > 0
	if stats.HasGrapple {
		rangeMult := 1.0
		if stats.SynSkyHook {
			rangeMult += 0.15
		}
		stats.GrappleRangeMult = math.Min(rangeMult, capGrappleRangeMult)
	}
	stats.HasParachute = parachute > 0
	stats.HasJetpack = jetpack > 0
	if stats.HasJetpack {
		fuel := math.Min(capJetpackFuelBase, model.BaseJetpackFuel+0.45*float64(jetpack-1))
		if stats.SynRocketGlider {
			fuel = math.Min(capJetpackFuelSyn, fuel*1.35)
		}
		stats.JetpackFuelMax = fuel
	}
	stats.HasBlink = blink > 0
	stats.HasShockwave = shockwave > 0

	if aegis > capShieldPerFloor {
		aegis = capShieldPerFloor
	}
	stats.ShieldPerFloor = aegis

	if phoenix > capPhoenixRevives {
		phoenix = capPhoenixRevives
	}
	stats.PhoenixRevives = phoenix

	player.Stats = stats
}

func (s *System) synergySatisfied(syn model.SynergyDef, inv map[model.ItemID]int) bool {
	if syn.ID == model.SynergyThermalGlide {
		return inv[model.ItemParachute] > 0 &&
			(inv[model.ItemLavaWard] > 0 || inv[model.ItemPhoenixEmber] > 0)
	}
	for _, req := range syn.Required {
		if inv[req] <= 0 {
			return false
		}
	}
	return len(syn.Required) > 0
}

// ApplyParkourIdol rolls a random Parkour Idol Buff (~58%, up to 68% with Luck) or
// Debuff (~42%, down to 32% with Luck), mutates p.IdolMod, recalculates p.Stats with
// safe clamps, and returns a crisp Italian description plus wasBuff.
func (s *System) ApplyParkourIdol(p *model.Player3D, rng *rand.Rand) (desc string, wasBuff bool) {
	if p == nil {
		return "", false
	}
	if rng == nil {
		rng = rand.New(rand.NewSource(42))
	}

	luck := s.PlayerLuck(p)
	buffChance := 0.58 + 0.10*model.Clamp(luck/capLuckBonus, 0.0, 1.0)

	var chosen idolOutcome
	if rng.Float64() < buffChance {
		chosen = s.idolBuffs[rng.Intn(len(s.idolBuffs))]
	} else {
		chosen = s.idolDebuffs[rng.Intn(len(s.idolDebuffs))]
	}

	chosen.ApplyMod(&p.IdolMod)
	s.RecalculateStats(p)
	return fmt.Sprintf("%s: %s", chosen.TitleIT, chosen.EffectIT), chosen.IsBuff
}

// SpinSlotMachine handles a Slot Machine bet interaction: enforces max uses (default 3),
// validates and deducts coins for slot.CurrentBet(), triggers lever jiggle & spin animation,
// rolls a real win/loss outcome (with Luck slightly reducing loss risk down to an 18% floor),
// and queues Italian notifications, 3D particles, and sound events.
func (s *System) SpinSlotMachine(state *model.GameState3D, slot *model.SlotMachine, rng *rand.Rand) {
	if state == nil || slot == nil {
		return
	}
	if slot.Spinning && slot.SpinTimer > 0 {
		return
	}
	if slot.MaxUses <= 0 {
		slot.MaxUses = model.SlotMaxUses
	}
	if slot.Exhausted() {
		msg := fmt.Sprintf("Slot esaurita! (0/%d tentativi)", slot.MaxUses)
		slot.LastResult = model.SlotResultNone
		slot.LastResultText = msg
		state.QueueSoundAt(model.SoundSlotLose, slot.Pos, 0.70, 0.80)
		state.AddNotification(model.Notification{
			Title:    msg,
			Subtitle: "Hai usato tutti i tentativi di questa Slot Machine",
			Color:    color.RGBA{R: 185, G: 85, B: 85, A: 255},
			MaxTimer: 2.4,
		})
		return
	}
	if rng == nil {
		rng = rand.New(rand.NewSource(int64(state.TickCount) + int64(slot.ID)*37 + 1))
	}

	bet := slot.CurrentBet()
	if state.Player.Coins < bet {
		slot.LastResult = model.SlotResultNone
		slot.LastResultText = fmt.Sprintf("Servono %d Monete!", bet)
		state.QueueSoundAt(model.SoundSlotLose, slot.Pos, 0.75, 0.85)
		state.AddNotification(model.Notification{
			Title:    "Monete Insufficienti",
			Subtitle: fmt.Sprintf("Servono %d Monete per girare la Slot", bet),
			Color:    color.RGBA{R: 245, G: 110, B: 70, A: 255},
			MaxTimer: 2.2,
		})
		return
	}

	state.Player.Coins -= bet
	state.Stats.CoinsSpent += bet
	state.Stats.SlotsSpun++
	slot.Uses++
	slot.Spinning = true
	slot.SpinTimer = model.SlotSpinDuration
	slot.LeverJiggle.AddImpulse(-12.0)
	state.QueueSoundAt(model.SoundSlotSpin, slot.Pos, 0.85, 1.0)

	luck := s.PlayerLuck(&state.Player)
	rem := slot.UsesRemaining()
	maxUses := slot.MaxUses

	// Real loss chance on every spin (luck slightly reduces risk, capped at >= 18% loss).
	if rng.Float64() < s.SlotLossChance(bet, luck) {
		slot.LastWon = false
		slot.LastResult = model.SlotResultMiss
		slot.LastOutcomeText = "PERSO! Nessun premio"
		slot.LastResultText = slot.LastOutcomeText
		state.QueueSoundAt(model.SoundSlotLose, slot.Pos, 0.95, 0.90)

		sub := "PERSO! Nessun premio"
		if rem == 0 {
			sub = "PERSO! Nessun premio — Slot esaurita"
		}
		state.AddNotification(model.Notification{
			Title:    fmt.Sprintf("SLOT: Hai perso %d monete! (Rimasti: %d/%d)", bet, rem, maxUses),
			Subtitle: sub,
			Color:    color.RGBA{R: 195, G: 44, B: 44, A: 255},
			MaxTimer: 3.4,
		})
		spawnDustParticles(state, slot.Pos.Add(model.Vec3{Y: 1.35}), color.RGBA{R: 145, G: 28, B: 28, A: 255}, 14, rng)
		return
	}

	// Winning spin: roll item from bet tier's rarity distribution with duplicate protection.
	slot.LastWon = true
	itemID, rarity := s.RollSlotMachine(bet, luck, state.Player.Inventory, rng)
	newlyUnlocked := s.ApplyPickup(&state.Player, itemID)
	state.Stats.TotalItemsCollected++
	state.Stats.SynergiesUnlocked += len(newlyUnlocked)

	def, _ := s.GetItem(itemID)
	slot.LastOutcomeText = def.NameIT
	if rarity >= model.RaritySuperRare {
		slot.LastResult = model.SlotResultJackpot
		slot.LastResultText = fmt.Sprintf("JACKPOT! %s (%s)", def.NameIT, rarity.String())
		state.QueueSoundAt(model.SoundSlotJackpot, slot.Pos, 1.0, 1.0)
	} else {
		slot.LastResult = model.SlotResultItem
		slot.LastResultText = fmt.Sprintf("%s (%s)", def.NameIT, rarity.String())
		state.QueueSoundAt(model.SoundSlotWin, slot.Pos, 0.95, 1.0)
	}

	title := fmt.Sprintf("SLOT (%d M): %s (Rimasti: %d/%d)", bet, def.NameIT, rem, maxUses)
	if rarity >= model.RaritySuperRare {
		title = fmt.Sprintf("JACKPOT! %s [%s] (Rimasti: %d/%d)", def.NameIT, rarity.String(), rem, maxUses)
	}
	state.AddNotification(model.Notification{
		Title:    title,
		Subtitle: fmt.Sprintf("[%s] %s", rarity.String(), def.Description),
		Color:    rarity.Color(),
		MaxTimer: 3.6,
	})
	notifySynergies(state, newlyUnlocked)
	spawnBurstParticles(state, slot.Pos.Add(model.Vec3{Y: 1.4}), rarity.Color(), 14, rng)
}

// ActivateIdol triggers a Parkour Idol shrine once, applying a random Buff (~58%)
// or Debuff (~42%) to state.Player.IdolMod, recalculating stats safely, and queuing
// jiggle impulse, particles, sound, and an Italian HUD toast.
func (s *System) ActivateIdol(state *model.GameState3D, idol *model.ParkourIdol, rng *rand.Rand) {
	if state == nil || idol == nil || idol.Used {
		return
	}
	if rng == nil {
		rng = rand.New(rand.NewSource(int64(state.TickCount) + int64(idol.ID)*53 + 7))
	}

	idol.Used = true
	desc, wasBuff := s.ApplyParkourIdol(&state.Player, rng)
	idol.LastEffectText = desc
	idol.WasBuff = wasBuff
	idol.BobJiggle.AddImpulse(model.Vec3{X: 3.2, Y: 6.5, Z: -3.2})
	state.Stats.IdolsActivated++

	toastColor := color.RGBA{R: 76, G: 217, B: 112, A: 255}
	toastTitle := "Idolo del Parkour — Benedizione!"
	if wasBuff {
		state.QueueSoundAt(model.SoundIdolBuff, idol.Pos, 1.0, 1.05)
	} else {
		toastColor = color.RGBA{R: 240, G: 68, B: 68, A: 255}
		toastTitle = "Idolo del Parkour — Maledizione!"
		state.QueueSoundAt(model.SoundIdolDebuff, idol.Pos, 1.0, 0.88)
	}

	state.AddNotification(model.Notification{
		Title:    toastTitle,
		Subtitle: desc,
		Color:    toastColor,
		MaxTimer: 3.8,
	})
	spawnBurstParticles(state, idol.Pos.Add(model.Vec3{Y: 1.5}), toastColor, 14, rng)
}

// OpenChest opens an unopened Loot Chest, pops its lid jiggle spring, grants a
// zone-weighted (and duplicate-protected) item respecting chest.GuaranteedMinRarity,
// and optionally awards a non-starter weapon upgrade on rare chests.
func (s *System) OpenChest(state *model.GameState3D, chest *model.LootChest, rng *rand.Rand) {
	if state == nil || chest == nil || chest.Opened {
		return
	}
	if rng == nil {
		rng = rand.New(rand.NewSource(int64(state.TickCount) + int64(chest.ID)*71 + 3))
	}

	chest.Opened = true
	chest.LidJiggle.AddImpulse(11.0)
	state.Stats.ChestsOpened++

	floor := state.FloorNumber
	if floor < 1 {
		floor = 1
	}
	luck := s.PlayerLuck(&state.Player)

	var itemID model.ItemID
	var rarity model.Rarity
	if chest.HasSpawnedItem {
		if def, ok := s.GetItem(chest.SpawnedItem); ok &&
			def.Rarity >= chest.GuaranteedMinRarity &&
			(def.MaxStacks == 0 || state.Player.Inventory[def.ID] < def.MaxStacks) {
			itemID = def.ID
			rarity = def.Rarity
		}
	}
	if itemID == "" {
		itemID, rarity = s.RollDropWithOwned(floor, luck, chest.GuaranteedMinRarity, state.Player.Inventory, rng)
	}
	chest.SpawnedItem = itemID
	chest.SpawnedRarity = rarity
	chest.HasSpawnedItem = true

	newlyUnlocked := s.ApplyPickup(&state.Player, itemID)
	state.Stats.TotalItemsCollected++
	state.Stats.SynergiesUnlocked += len(newlyUnlocked)

	def, _ := s.GetItem(itemID)
	state.QueueSoundAt(model.SoundChestOpen, chest.Pos, 1.0, 1.0)
	state.QueueSound(pickupSoundForRarity(rarity))
	state.AddNotification(model.Notification{
		Title:    fmt.Sprintf("Cassa: %s", def.NameIT),
		Subtitle: fmt.Sprintf("[%s] %s", rarity.String(), def.Description),
		Color:    rarity.Color(),
		MaxTimer: 3.5,
	})
	notifySynergies(state, newlyUnlocked)
	spawnBurstParticles(state, chest.Pos.Add(model.Vec3{Y: 0.9}), rarity.Color(), 12, rng)

	// Bonus weapon upgrade roll if player is still holding a starter weapon.
	weaponChance := 0.20
	if chest.GuaranteedMinRarity >= model.RarityRare {
		weaponChance = 0.45
	}
	if rng.Float64() < weaponChance {
		if w, granted := s.tryUpgradeStarterWeapon(&state.Player, rng); granted {
			state.AddNotification(model.Notification{
				Title:    fmt.Sprintf("Nuova Arma: %s!", w.NameIT),
				Subtitle: w.Description,
				Color:    w.Color,
				MaxTimer: 3.6,
			})
		}
	}
}

func (s *System) tryUpgradeStarterWeapon(p *model.Player3D, rng *rand.Rand) (model.WeaponDef, bool) {
	if p == nil || rng == nil {
		return model.WeaponDef{}, false
	}
	var candidates []model.WeaponID
	if p.MeleeWeapon == model.WeaponKineticBlade || p.MeleeWeapon == "" {
		candidates = append(candidates, model.WeaponGravityHammer, model.WeaponPulseGauntlets)
	}
	if p.RangedWeapon == model.WeaponShardPistol || p.RangedWeapon == "" {
		candidates = append(candidates, model.WeaponScatterCannon, model.WeaponRailCarbine)
	}
	if len(candidates) == 0 {
		return model.WeaponDef{}, false
	}
	pick := candidates[rng.Intn(len(candidates))]
	w, ok := s.GetWeapon(pick)
	if !ok {
		return model.WeaponDef{}, false
	}
	if w.Category == model.WeaponMelee {
		p.MeleeWeapon = w.ID
	} else {
		p.RangedWeapon = w.ID
	}
	return w, true
}

func pickupSoundForRarity(r model.Rarity) model.SoundEventType {
	switch r {
	case model.RarityUltraRare, model.RaritySuperRare:
		return model.SoundItemPickupUltra
	case model.RarityRare:
		return model.SoundItemPickupRare
	default:
		return model.SoundItemPickupCommon
	}
}

func notifySynergies(state *model.GameState3D, unlocked []model.SynergyDef) {
	if state == nil || len(unlocked) == 0 {
		return
	}
	state.QueueSound(model.SoundSynergyUnlock)
	for _, syn := range unlocked {
		state.AddNotification(model.Notification{
			Title:    fmt.Sprintf("SINERGIA: %s!", syn.NameIT),
			Subtitle: syn.Description,
			Color:    color.RGBA{R: 255, G: 215, B: 64, A: 255},
			MaxTimer: 4.2,
		})
	}
}

func spawnBurstParticles(state *model.GameState3D, origin model.Vec3, col color.RGBA, count int, rng *rand.Rand) {
	if state == nil || rng == nil {
		return
	}
	for i := 0; i < count; i++ {
		angle := rng.Float64() * 2.0 * math.Pi
		speed := 1.8 + rng.Float64()*3.4
		state.SpawnParticle(model.Particle3D{
			Pos: origin,
			Vel: model.Vec3{
				X: math.Cos(angle) * speed,
				Y: 2.5 + rng.Float64()*4.2,
				Z: math.Sin(angle) * speed,
			},
			Size:     0.14 + rng.Float64()*0.10,
			Color:    col,
			Life:     0.65 + rng.Float64()*0.35,
			MaxLife:  1.0,
			Gravity:  11.0,
			Additive: true,
		})
	}
}

func spawnDustParticles(state *model.GameState3D, origin model.Vec3, col color.RGBA, count int, rng *rand.Rand) {
	if state == nil || rng == nil {
		return
	}
	for i := 0; i < count; i++ {
		angle := rng.Float64() * 2.0 * math.Pi
		speed := 0.8 + rng.Float64()*2.0
		state.SpawnParticle(model.Particle3D{
			Pos: origin,
			Vel: model.Vec3{
				X: math.Cos(angle) * speed,
				Y: 0.7 + rng.Float64()*1.8,
				Z: math.Sin(angle) * speed,
			},
			Size:     0.18 + rng.Float64()*0.14,
			Color:    col,
			Life:     0.55 + rng.Float64()*0.35,
			MaxLife:  0.9,
			Gravity:  4.5,
			Additive: false,
		})
	}
}

