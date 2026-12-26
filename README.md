# The Babel Tower 3D (v2)

**The Babel Tower 3D** è un videogioco **roguelike parkour verticale 3D** (ispirato al ritmo ragionato di *The Binding of Isaac* unito allo stile pulito di *SUPERHOT*, *PEAK* e *Risk of Rain 2*), distribuito in un **pacchetto Windows stile Steam** (`TheBabelTower.exe` standalone con `CGO_ENABLED=0`, nessuna DLL o installazione richiesta, accompagnato da asset esterni modificabili in `assets/`).

Scala una torre procedurale 3D di **100 piani** (arena spaziosa `48m × 48m × 100m` per piano, **10.000 metri** totali) mentre la **lava fusa sale dal basso**, padroneggia il parkour acrobatico in **1ª o 3ª persona**, supera **5 nuovi ostacoli dinamici 3D**, combatti nemici terrestri e volanti, sfida **Slot Machine** (con max 3 tentativi e vincite/perdite reali) e **Idoli del Parkour**, e sconfiggi i **5 Boss della Torre**.

---

## Novità della Versione 2

- **Home Page Moderna & Menu Cliccabili col Mouse**: schermata iniziale interattiva con **anteprima 3D live orbitante** della torre, pulsanti moderni (*GIOCA*, *COMANDI*, *COMPENDIO OGGETTI*, *ESCI*), menu di Pausa e Fine Partita navigabili col mouse (cursore sempre visibile nei menu, catturato solo in partita).
- **UI Moderna & Icone Pixel-Art 32×32**: tipografia TrueType nitida (`ui_regular.ttf` / `ui_bold.ttf`), HUD pulito ad alto contrasto e **34 icone pixel-art 32×32** (28 oggetti + 6 armi) visibili sia in HUD che nel Compendio.
- **Modelli 3D Scolpiti Smooth (`.obj`)**: **32 mesh `.obj`** con normali smooth e illuminazione Gouraud per personaggi, armi, nemici, 5 Boss, casse, slot machine, idoli, portali e ostacoli.
- **Arena Più Ampia (`48m × 48m`) & Ritmo Calibrato**: campo di gioco allargato (`RoomHalfWidth = 24m`), 4 silhouette di piattaforme (terrazze ampie, pad parkour, passerelle strette, pietre di precisione), fisica più leggibile, lava graduale e nemici con telegrafi chiari fin dal Piano 1.
- **5 Nuovi Ostacoli Dinamici 3D**: *Pendolo Oscilante*, *Lama Rotante*, *Barriera Laser* (con preavviso), *Corrente Ascensionale* e *Respingente Elastico*.
- **Economia Bilanciata per Piano**: esattamente **2 Casse del Tesoro**, **1 Slot Machine** (massimo **3 tentativi** per piano, con probabilità reali di perdita e premi crescenti su 5 puntate `10 / 50 / 100 / 200 / 1000`) e **1 Idolo del Parkour** su ogni piano.

---

## Come avviare su Windows (Pacchetto Stile Steam)

### Opzione 1 — Download diretto dell'archivio ZIP
1. Scarica `dist/TheBabelTower-Windows.zip`.
2. Estrai l'intera cartella `TheBabelTower/` sul tuo PC.
3. Apri la cartella `TheBabelTower/` e fai doppio clic su **`TheBabelTower.exe`**.

### Opzione 2 — Da repository clonato
1. Apri la cartella `dist/TheBabelTower/`.
2. Avvia **`TheBabelTower.exe`** (mantieni la sottocartella `assets/` accanto all'eseguibile).

### Struttura della cartella di distribuzione (stile Steam)
```text
dist/TheBabelTower/
├── TheBabelTower.exe   # Eseguibile Windows x64 standalone (CGO_ENABLED=0, nessuna DLL)
├── README.txt          # Guida rapida in italiano per il giocatore
└── assets/
    ├── fonts/          # Font TrueType UI (ui_regular.ttf, ui_bold.ttf)
    ├── icons/          # 34 icone pixel-art 32x32 PNG (28 oggetti + 6 armi)
    └── models/         # 32 modelli 3D smooth .obj (personaggi, armi, boss, ostacoli)
```

---

## Comandi

| Azione | Tasti / Mouse |
| :--- | :--- |
| Navigazione Menu / Home Page | `Mouse` (Click Sinistro) oppure `Invio` / `ESC` |
| Movimento 3D | `W` `A` `S` `D` |
| Visuale 360° | `Mouse` (catturato solo in partita) oppure `Frecce` |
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
- **Movimento fluido in 3D**: corsa, salto variabile con *coyote time* e *jump buffer*, scivolata cinetica in discesa su rampe, **Wall-Run** con inclinazione della telecamera (`CameraRoll`), **Wall-Jump**, **Arrampicata su pareti lisce** con indicatore di stamina (potenziabile con *Artigli da Parete*) e **Ledge-Grab + Mantle** automatico sui bordi delle piattaforme.
- **Visuale 1ª e 3ª Persona (`V`)**: passa istantaneamente tra 1ª persona (con armi 3D `.obj` animate, head-bob e inclinazione sui muri) e 3ª persona (corridore umanoide articolato con animazioni parkour, sciarpa fluttuante e pull-in anticollisione).
- **Effetti Jiggle tattili**: molle smorzate 3D su piattaforme all'atterraggio, rinculo armi, impatti su nemici/boss, ostacoli, coperchi delle casse e leve delle Slot Machine.

### 2. 100 Piani Procedurali 3D (`48m × 48m`), 5 Biomi & 5 Ostacoli Dinamici
Ogni piano (`48m × 48m × 100m`) è generato proceduralmente e **validato tramite BFS 3D** per garantire sempre la scalabilità anche con statistiche base:
- **Piani 1–20:** Fondamenta di Pietra
- **Piani 21–40:** Giardini Pensili
- **Piani 41–60:** Fonderia Meccanica
- **Piani 61–80:** Guglia d'Ossidiana
- **Piani 81–100:** Corona Celeste

Include piattaforme normali, pilastri arrampicabili, pannelli da Wall-Run, blocchi friabili, pedane di rimbalzo, piattaforme mobili, lastre di ghiaccio, rampe inclinate e **5 ostacoli dinamici 3D** (*Pendolo*, *Lama Rotante*, *Barriera Laser*, *Corrente Ascensionale*, *Respingente*).

### 3. Economia RNG: Monete, 2 Casse, 1 Slot Machine (3 Tentativi) & 1 Idolo per Piano
- **Monete & Bonus RING-OUT**: raccogli monete lungo i percorsi e abbatti i nemici (spingerli nella lava garantisce un **+50% di monete bonus**!).
- **2 Casse del Tesoro per Piano**: contengono oggetti dalle **5 rarità** (*Comune*, *Non Comune*, *Raro*, *Super Raro*, *Ultra Raro*) tra **28 oggetti** e **9 sinergie** (inclusi *Rampino 3D*, *Paracadute*, *Propulsori*, *Lampo*, *Corona del Tempo*, *Artigli da Parete*).
- **1 Slot Machine per Piano (Max 3 Tentativi)**: scegli tra **5 puntate (`10`, `50`, `100`, `200`, `1000` monete)**; ogni giro comporta un **rischio reale di perdita** o una vincita di rarità crescente fino al jackpot **Ultra Raro**. Esauriti i 3 tentativi, la Slot si disattiva per il resto del piano.
- **1 Idolo del Parkour per Piano**: altare ad alto rischio/ricompensa che modifica le tue statistiche per tutta la run con **Buff (~58%)** o **Debuff (~42%)** bilanciati.

### 4. Armi, Nemici 3D & 5 Boss Scalanti
- **6 Armi (Distanza + Mischia)**: *Pistola a Schegge*, *Cannone a Rosa*, *Carabina a Rotaia*, *Lama Cinetica*, *Martello Gravitazionale*, *Guanti ad Impulso*.
- **6 Archetipi di Nemici**: 3 terrestri (*Ariete*, *Frantumatore*, *Bastione* con scudo frontale) e 3 volanti (*Folletto del Vento*, *Drone*, *Spettro*) con difficoltà e velocità progressive dal Piano 1 al Piano 100.
- **5 Boss di Piano (`20`, `40`, `60`, `80`, `100`)**: *Colosso di Pietra*, *Serafino del Vento*, *Forgiatore Meccanico*, *Leviatano d'Ossidiana* e *Architetto di Babele*. Sui piani Boss il Portale d'Uscita rimane sigillato finché il Boss non viene sconfitto.

---

## Compilazione da sorgente

Requisiti: Go 1.25+, `zip`.

```bash
# Esegui tutti i test (con race detector) e analisi statica
make test
make vet

# Compila il pacchetto Windows stile Steam + archivio ZIP pronto al download
make build-windows
# Output:
#   dist/TheBabelTower/TheBabelTower.exe (+ README.txt + assets/)
#   dist/TheBabelTower-Windows.zip

# Compila per Linux
make build-linux
```
