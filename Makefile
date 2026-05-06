APP_NAME      := MacBroom
BINARY        := macbroom
VERSION       := 0.1.0
BUILD_DIR     := dist
APP_BUNDLE    := $(BUILD_DIR)/$(APP_NAME).app
DMG_FILE      := $(BUILD_DIR)/$(APP_NAME)-$(VERSION).dmg

GO_FILES      := $(shell find . -name '*.go' -not -path './web/*' 2>/dev/null)
WEB_DIST      := web/dist/index.html

.PHONY: all clean dev frontend backend bundle dmg run icon

all: icon dmg

# Icon: prefer a user-provided 1024×1024 PNG at assets/AppIcon-source.png.
# If absent, generate one with scripts/make-icon.go.
# Either way: sips → multiple sizes → iconutil → .icns
icon: assets/AppIcon.icns

BROOM_SRC := $(wildcard assets/broom-source.png)

assets/AppIcon.icns: scripts/make-icon.go $(BROOM_SRC)
	@echo "→ Building app icon..."
	@mkdir -p assets/AppIcon.iconset
	@if [ -n "$(BROOM_SRC)" ]; then \
		echo "  compositing $(BROOM_SRC) on gradient background"; \
		sips -z 740 740 $(BROOM_SRC) --out /tmp/macbroom-overlay.png >/dev/null; \
		OVERLAY=/tmp/macbroom-overlay.png go run scripts/make-icon.go > assets/AppIcon.iconset/icon_512x512@2x.png; \
		rm -f /tmp/macbroom-overlay.png; \
	else \
		echo "  no broom-source.png; using procedural sparkles"; \
		go run scripts/make-icon.go > assets/AppIcon.iconset/icon_512x512@2x.png; \
	fi
	@for sz in 16 32 64 128 256 512; do \
		sips -z $$sz $$sz assets/AppIcon.iconset/icon_512x512@2x.png --out "assets/AppIcon.iconset/icon_$${sz}x$${sz}.png" >/dev/null; \
		double=$$((sz*2)); \
		sips -z $$double $$double assets/AppIcon.iconset/icon_512x512@2x.png --out "assets/AppIcon.iconset/icon_$${sz}x$${sz}@2x.png" >/dev/null; \
	done
	@iconutil -c icns assets/AppIcon.iconset -o assets/AppIcon.icns
	@rm -rf assets/AppIcon.iconset
	@echo "✓ assets/AppIcon.icns"

# Frontend build (Vite)
$(WEB_DIST): web/package.json web/src
	@echo "→ Building frontend..."
	@cd web && pnpm install --silent && pnpm run build

frontend: $(WEB_DIST)

# Go binary (with embedded frontend)
$(BINARY): $(WEB_DIST) $(GO_FILES) go.mod
	@echo "→ Building Go binary..."
	@CGO_ENABLED=0 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BINARY) ./cmd/macbroom

backend: $(BINARY)

# .app bundle
bundle: $(BINARY)
	@echo "→ Assembling $(APP_NAME).app..."
	@rm -rf $(APP_BUNDLE)
	@mkdir -p $(APP_BUNDLE)/Contents/MacOS $(APP_BUNDLE)/Contents/Resources
	@cp $(BINARY) $(APP_BUNDLE)/Contents/MacOS/$(APP_NAME)
	@chmod +x $(APP_BUNDLE)/Contents/MacOS/$(APP_NAME)
	@sed "s/{{VERSION}}/$(VERSION)/g" assets/Info.plist > $(APP_BUNDLE)/Contents/Info.plist
	@if [ -f assets/AppIcon.icns ]; then cp assets/AppIcon.icns $(APP_BUNDLE)/Contents/Resources/; fi
	@touch $(APP_BUNDLE)
	@echo "✓ $(APP_BUNDLE)"

# .dmg installer
dmg: bundle
	@echo "→ Creating $(DMG_FILE)..."
	@bash scripts/build-dmg.sh "$(APP_NAME)" "$(VERSION)" "$(BUILD_DIR)"
	@echo "✓ $(DMG_FILE)"

# run the binary directly (for testing)
run: $(BINARY)
	./$(BINARY)

# dev mode: backend + frontend in two terminals (you'll need two)
dev:
	@echo "Run in two terminals:"
	@echo "  1) go run ./cmd/macbroom"
	@echo "  2) cd web && pnpm run dev"

clean:
	rm -rf $(BUILD_DIR) $(BINARY) web/dist assets/AppIcon.icns assets/AppIcon.iconset

help:
	@echo "Targets:"
	@echo "  make            - build everything (frontend, binary, .app, .dmg)"
	@echo "  make backend    - just the Go binary"
	@echo "  make frontend   - just the React build"
	@echo "  make bundle     - .app only"
	@echo "  make dmg        - .dmg only (default)"
	@echo "  make run        - build and run the binary"
	@echo "  make clean      - remove build artifacts"
