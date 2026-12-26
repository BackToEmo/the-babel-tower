# The Babel Tower 3D

**The Babel Tower 3D** è un videogioco **roguelike parkour verticale 3D minimalista** (ispirato allo stile visivo pulito e reattivo di *SUPERHOT*, *PEAK* e *Risk of Rain 2*), compilato in un **singolo eseguibile Windows `.exe` standalone** (`CGO_ENABLED=0`, nessuna DLL o installazione richiesta, pensato per girare fluido a 60 FPS anche su PC a basse prestazioni).

Scala una torre procedurale 3D di **100 piani** (`30m × 30m × 100m` per piano, **10.000 metri** totali) mentre la **lava fusa sale dal basso**, padroneggia il parkour acrobatico in **1ª o 3ª persona**, combatti nemici terrestri e volanti, sfida **Slot Machine** e **Idoli del Parkour**, e sconfiggi i **5 Boss della Torre**.

---

## Come avviare su Windows

1. Copia o scarica l'eseguibile singolo `dist/TheBabelTower.exe`.
2. Fai doppio clic su `TheBabelTower.exe` (nessuna dipendenza esterna o runtime necessario).
3. Premi **INVIO** o **SPAZIO** nella schermata iniziale per iniziare la scalata.

---

## Comandi

| Azione | Tasti / Mouse |
| :--- | :--- |
| Movimento 3D | `W` `A` `S` `D` |
| Visuale 360° | `Mouse` (catturato in partita) oppure `Frecce` |
| Salto / Doppio Salto / **Wall-Jump** | `Spazio` |
| **Arrampicata su pareti lisce** (Wall-Climb) | `W` + `Spazio` contro una parete verticale |
| **Aggrapparsi ai bordi & Scavalcare** (Ledge-Grab / Mantle) | Automatico vicino a un bordo; `Spazio`/`W` scavalca, `Ctrl` lascia |
| Corsa / **Scatto Aereo** / **Globo Lampo (Blink)** (se sbloccati) | `Shift` (oppure `K` per Scatto / Lampo) |
| **Scivolata Cinetica** (Slide) | `Ctrl` oppure `C` mentre corri |
| Spara / Attacca con arma attiva | `Click Sinistro` |
| Attacco Mischia Rapido | `Click Destro` |
| Cambia Arma (Distanza / Mischia) | `1` / `2` oppure `Tab` |
| **Interagisci** (Casse, Slot Machine, Idoli) | `E` (quando appare il prompt su schermo) |
| **Rampino 3D** (se raccolto) | `F` / `G` / `Click Centrale` oppure `E` (in campo aperto) |
| **Paracadute / Propulsori** (se raccolti) | Tieni premuto `Spazio` in aria |
| Cambia Puntata Slot Machine (`10 / 50 / 100 / 200 / 1000`) | `Q` / `Z` oppure `Rotella del Mouse` |
| **Visuale 1ª / 3ª Persona** | `V` oppure `F5` |
| Pausa / Riprendi | `ESC` oppure `P` |
| Riavvia partita | `R` |
| Attiva / Disattiva audio | `M` |

---

## Caratteristiche Principali

### 1. Parkour 3D Acrobatico, Animazioni & Fisica Jiggle
- **Movimento completo in 3D**: corsa, salto variabile con *coyote time* e *jump buffer*, scivolata cinetica in discesa su rampe, **Wall-Run** con inclinazione della telecamera (`CameraRoll`), **Wall-Jump**, **Arrampicata su pareti lisce** con indicatore di stamina (potenziabile con *Artigli da Parete*) e **Ledge-Grab + Mantle** automatico sui bordi delle piattaforme.
- **Visuale 1ª e 3ª Persona (`V`)**: passa istantaneamente tra 1ª persona (con armi 3D animate, head-bob e inclinazione sui muri) e 3ª persona (corridore umanoide articolato a 12 parti con 17 animazioni parkour tra cui salti mortali 360°, wall-run, arrampicata, sciarpa fluttuante e pull-in anticollisione contro i muri).
- **Effetti Jiggle tattili**: molle smorzate 3D su piattaforme all'atterraggio, rinculo armi, impatti su nemici/boss, coperchi delle casse, leve delle Slot Machine e sciarpa del personaggio.

### 2. 100 Piani Procedurali 3D, 5 Biomi & 8 Tipi di Architettura
Ogni piano (`30m × 30m × 100m`) è generato proceduralmente e **validato tramite BFS 3D** per garantire sempre la scalabilità anche con statistiche base:
- **Piani 1–20:** Fondamenta di Pietra
- **Piani 21–40:** Giardini Pensili
- **Piani 41–60:** Fonderia Meccanica
- **Piani 61–80:** Guglia d'Ossidiana
- **Piani 81–100:** Corona Celeste

Piattaforme e ostacoli includono blocchi normali, pilastri arrampicabili, pannelli da Wall-Run, blocchi friabili, pedane di rimbalzo, piattaforme mobili, lastre di ghiaccio e rampe inclinate.

### 3. Economia RNG: Monete, Casse, Slot Machine & Idoli del Parkour
- **Monete & Bonus RING-OUT**: raccogli monete lungo i percorsi e abbatti i nemici (spingerli nella lava garantisce un **+50% di monete bonus**!).
- **Casse del Tesoro (`Loot Chest`)**: contengono 1 oggetto casuale dalle **5 rarità** (*Comune*, *Non Comune*, *Raro*, *Super Raro*, *Ultra Raro*) tra **28 oggetti** e **9 sinergie** (inclusi *Rampino 3D*, *Paracadute*, *Propulsori*, *Lampo*, *Corona del Tempo*, *Artigli da Parete*).
- **Slot Machine della Torre**: scommetti scegliendo tra **5 puntate esatte (`10`, `50`, `100`, `200`, `1000` monete)**; puntate più alte sbloccano probabilità sempre migliori fino al jackpot **Ultra Raro**.
- **Idoli del Parkour**: altari ad alto rischio/ricompensa che alterano casualmente le tue statistiche per tutta la run con **Buff (~60%)** o **Debuff (~40%)** bilanciati.

### 4. Armi, Nemici 3D & 5 Boss Scalanti
- **6 Armi (Distanza + Mischia)**: *Pistola a Schegge*, *Cannone a Rosa*, *Carabina a Rotaia*, *Lama Cinetica*, *Martello Gravitazionale*, *Guanti ad Impulso*.
- **6 Archetipi di Nemici**: 3 terrestri (*Ariete*, *Frantumatore*, *Bastione* con scudo frontale) e 3 volanti (*Folletto del Vento*, *Drone*, *Spettro*).
- **5 Boss di Piano (`20`, `40`, `60`, `80`, `100`)**: *Colosso di Pietra*, *Serafino del Vento*, *Forgiatore Meccanico*, *Leviatano d'Ossidiana* e *Architetto di Babele*. Sui piani Boss il Portale d'Uscita rimane sigillato finché il Boss non viene sconfitto.

---

## Compilazione da sorgente

Requisiti: Go 1.25+.

```bash
# Esegui tutti i test (con race detector) e analisi statica
make test
make vet

# Compila il singolo eseguibile Windows (.exe) senza CGO / senza DLL
make build-windows
# Output: dist/TheBabelTower.exe

# Compila per Linux
make build-linux
```
