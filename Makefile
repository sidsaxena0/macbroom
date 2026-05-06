APP_NAME      := MacBroom
BINARY        := macbroom
VERSION       := 0.1.0
BUILD_DIR     := dist
APP_BUNDLE    := $(BUILD_DIR)/$(APP_NAME).app
DMG_FILE      := $(BUILD_DIR)/$(APP_NAME)-$(VERSION).dmg

GO_FILES      := $(shell find . -name '*.go' -not -path './web/*' 2>/dev/null)
WEB_DIST      := web/dist/index.html

.PHONY: all clean dev frontend backend bundle dmg run

all: dmg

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
	rm -rf $(BUILD_DIR) $(BINARY) web/dist

help:
	@echo "Targets:"
	@echo "  make            - build everything (frontend, binary, .app, .dmg)"
	@echo "  make backend    - just the Go binary"
	@echo "  make frontend   - just the React build"
	@echo "  make bundle     - .app only"
	@echo "  make dmg        - .dmg only (default)"
	@echo "  make run        - build and run the binary"
	@echo "  make clean      - remove build artifacts"
