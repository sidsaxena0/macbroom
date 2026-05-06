# MacBroom

> Reclaim disk space on your Mac, safely.

MacBroom scans your system for cache files, build artifacts, old backups, and other reclaimable space — then lets you preview and clear them through a clean web UI.

![safety levels: green / amber / rose for safe / re-downloads / your-call](https://img.shields.io/badge/safety-tiered-emerald) ![macos](https://img.shields.io/badge/macOS-11%2B-stone)

## What it cleans

Categorised by reversibility:

- **🟢 Safe** (always regenerable) — Xcode build cache, JetBrains caches, Android Studio caches, npm/pnpm/bun/yarn caches, Python uv/pip caches, Go build cache, Gradle cache, node-gyp, Cypress, CocoaPods external, Homebrew cleanup, Trash.
- **🟡 Re-downloads** (regenerable with bandwidth) — Xcode iOS DeviceSupport, Playwright/Puppeteer browsers, HuggingFace models.
- **🔴 Your call** (user content / decisions) — old iOS device backups, old screen recordings, WhatsApp media, Ollama models, Claude Code VM bundles, unused iOS Simulator runtimes, old Android Studio versions.

**Never touched without explicit consent**: active iOS Simulator runtimes (those with devices), your Documents/Photos/projects.

## Install

Download the latest `.dmg` from [Releases](https://github.com/sidsaxena0/macbroom/releases), open it, drag MacBroom to Applications, then launch.

> **First launch**: macOS will say "MacBroom can't be opened because it is from an unidentified developer." Right-click the app and choose **Open**, or run `xattr -d com.apple.quarantine /Applications/MacBroom.app`.

Or build from source:

```bash
git clone https://github.com/sidsaxena0/macbroom
cd macbroom
make
open dist/MacBroom-0.1.0.dmg
```

## Usage

```
$ macbroom
┌─────────────────────────────────────────────┐
│  MacBroom is running at http://127.0.0.1:7327 │
│  Press Ctrl-C to stop                       │
└─────────────────────────────────────────────┘
```

The browser opens automatically. Pick categories, hit **Preview** to see what would be removed, then **Clean now**.

### CLI flags

```
--addr        listen address (default 127.0.0.1:7327)
--no-browser  don't auto-open the browser
```

## Build requirements

- Go 1.25+
- Node 20+ and pnpm
- macOS 11+ (for `hdiutil` to build the `.dmg`)

```
make            # frontend + binary + .app + .dmg
make backend    # just the Go binary
make frontend   # just the React build
make bundle     # .app only
make run        # build and launch
make clean      # remove build artifacts
```

## Architecture

```
.
├── cmd/macbroom/        # CLI entry: starts server, opens browser
├── internal/
│   ├── scanner/         # disk scanning + category catalogue
│   ├── cleaner/         # actual cleanup with SSE progress + history
│   └── server/          # HTTP API + embedded frontend
├── web/                 # React + Vite + Tailwind + Recharts
├── frontend.go          # //go:embed all:web/dist
├── assets/Info.plist    # .app bundle template
└── scripts/build-dmg.sh # hdiutil packaging
```

The Go binary embeds the frontend at build time. The `.app` is just a wrapper around the binary; launching it starts the server (port 7327 by default) and opens the browser at `localhost:7327`.

Run history is persisted to `~/.macbroom/history.json`.

## Safety model

1. **Default-on only for `🟢 Safe` categories.** Everything else requires opting in.
2. **Dry-run by default for risky categories.** Tick "Dry run" before clicking Clean to preview.
3. **iOS Simulators**: `xcrun simctl` is queried to find runtimes with **zero** devices. Only those are eligible.
4. **Apps in `/Applications`**: not touched by MacBroom (would require admin privileges; out of scope for v1).
5. **Per-category descriptions** explain what's deleted and the regen cost.

## License

MIT
