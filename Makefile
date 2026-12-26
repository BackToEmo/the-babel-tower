APP_NAME := TheBabelTower
DIST_DIR := dist
WIN_DIR := $(DIST_DIR)/$(APP_NAME)
WIN_ZIP := $(DIST_DIR)/$(APP_NAME)-Windows.zip
CMD_PKG := ./cmd/babeltower

.PHONY: all test test-model vet build-windows build-linux clean

all: test build-windows

test:
	go test -v -count=1 -race ./...

test-model:
	go test -v -count=1 -race ./internal/model/...

vet:
	go vet ./...

build-windows:
	@rm -rf $(WIN_DIR) $(WIN_ZIP) $(DIST_DIR)/$(APP_NAME).exe
	@mkdir -p $(WIN_DIR)/assets/fonts $(WIN_DIR)/assets/icons $(WIN_DIR)/assets/models
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o $(WIN_DIR)/$(APP_NAME).exe $(CMD_PKG)
	@cp assets/fonts/*.ttf $(WIN_DIR)/assets/fonts/
	@cp assets/icons/*.png $(WIN_DIR)/assets/icons/
	@cp assets/models/*.obj $(WIN_DIR)/assets/models/
	@printf '%s\n' \
		'============================================================' \
		'  THE BABEL TOWER 3D v2 — Guida Rapida per Windows' \
		'============================================================' \
		'' \
		'AVVIO:' \
		'  1. Estrai l intera cartella TheBabelTower/ mantenendo intatta' \
		'     la sottocartella assets/ accanto a TheBabelTower.exe.' \
		'  2. Fai doppio clic su TheBabelTower.exe (nessuna DLL richiesta).' \
		'  3. Usa il mouse sulla Home Page: GIOCA, COMANDI, COMPENDIO, ESCI.' \
		'' \
		'COMANDI PRINCIPALI:' \
		'  W A S D              Movimento 3D' \
		'  Mouse / Frecce       Visuale 360 gradi' \
		'  Spazio               Salto / Doppio Salto / Wall-Jump / Paracadute' \
		'  W + Spazio su muro   Arrampicata su parete (Wall-Climb)' \
		'  Shift / K            Corsa / Scatto Aereo / Lampo' \
		'  Ctrl / C             Scivolata cinetica (Slide)' \
		'  Click SX / DX        Fuoco primario / Attacco Mischia rapido' \
		'  1 / 2 / Tab          Cambia arma (Distanza / Mischia)' \
		'  E                    Interagisci (Casse, Slot Machine, Idoli)' \
		'  Q / Z / Rotella      Cambia puntata Slot (10/50/100/200/1000)' \
		'  F / G / Click Centr. Rampino 3D (se raccolto)' \
		'  V / F5               Visuale 1a / 3a Persona' \
		'  ESC / P              Pausa / Menu' \
		'  R                    Nuova Run' \
		'  M                    Muto / Audio' \
		'' \
		'ECONOMIA PER PIANO:' \
		'  - 2 Casse del Tesoro, 1 Slot Machine (max 3 tentativi con' \
		'    vincite e perdite reali), 1 Idolo del Parkour.' \
		'  - Scala 100 piani (48m x 48m) e sconfiggi i 5 Boss (20/40/60/80/100)!' \
		> $(WIN_DIR)/README.txt
	@(cd $(DIST_DIR) && zip -qr $(APP_NAME)-Windows.zip $(APP_NAME))
	@file $(WIN_DIR)/$(APP_NAME).exe
	@ls -lh $(WIN_DIR)/$(APP_NAME).exe $(WIN_ZIP)

build-linux:
	@mkdir -p $(DIST_DIR)
	GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/$(APP_NAME) $(CMD_PKG)
	@ls -lh $(DIST_DIR)/$(APP_NAME)

clean:
	rm -rf $(DIST_DIR)
