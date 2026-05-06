package scanner

// Safety level classifies how reversible/risky a category is.
type Safety string

const (
	SafetyAlways   Safety = "always"   // pure cache, fully regenerable, no user impact
	SafetyTimeCost Safety = "timecost" // regenerable but takes time/bandwidth
	SafetyDecision Safety = "decision" // user content; never default-on
)

// Kind picks how Scan/Clean handles a category.
type Kind string

const (
	KindPaths             Kind = "paths"             // glob list
	KindPathsAge          Kind = "paths_age"         // glob + min age in days
	KindHomebrew          Kind = "homebrew"          // brew cleanup --prune=all
	KindSimUnusedRuntimes Kind = "sim_unused"        // xcrun simctl runtime delete (only runtimes with no devices)
	KindAndroidOldStudios Kind = "android_studios"   // keep latest, remove the rest in App Support + Caches
	KindTrash             Kind = "trash"             // ~/.Trash/*
)

// Category is a single user-visible cleanup unit.
type Category struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Group       string   `json:"group"`
	Safety      Safety   `json:"safety"`
	Kind        Kind     `json:"kind"`
	Paths       []string `json:"-"`        // raw, may contain "~" and globs
	MinAgeDays  int      `json:"-"`        // for KindPathsAge
	Default     bool     `json:"default"`  // default-checked in UI?
}

// All is the master list. Any new category goes here.
var All = []Category{
	// ── Xcode ─────────────────────────────────────────────────────────────
	{
		ID: "xcode-derived-data", Name: "Xcode build cache (DerivedData)",
		Description: "Build artifacts Xcode will recreate on next compile. Always safe.",
		Group:       "Xcode", Safety: SafetyAlways, Kind: KindPaths,
		Paths:   []string{"~/Library/Developer/Xcode/DerivedData/*"},
		Default: true,
	},
	{
		ID: "xcode-archives-old", Name: "Old Xcode archives (>180 days)",
		Description: "Old release archives. Recent archives may be needed for App Store; only items older than 180 days are touched.",
		Group:       "Xcode", Safety: SafetyDecision, Kind: KindPathsAge,
		Paths:      []string{"~/Library/Developer/Xcode/Archives/*/*"},
		MinAgeDays: 180,
	},
	{
		ID: "xcode-device-support", Name: "Xcode iOS DeviceSupport",
		Description: "Debug symbol caches for connected iOS devices. Re-downloaded next time you plug in a device.",
		Group:       "Xcode", Safety: SafetyTimeCost, Kind: KindPaths,
		Paths: []string{"~/Library/Developer/Xcode/iOS DeviceSupport/*"},
	},

	// ── iOS Simulators ────────────────────────────────────────────────────
	{
		ID: "ios-sim-unused", Name: "Unused iOS Simulator runtimes",
		Description: "iOS runtimes that have NO simulator devices configured. Active runtimes (with devices) are never touched. ~10 GB per runtime.",
		Group:       "iOS Simulators", Safety: SafetyDecision, Kind: KindSimUnusedRuntimes,
	},

	// ── IDEs ──────────────────────────────────────────────────────────────
	{
		ID: "jetbrains-caches", Name: "JetBrains IDE caches",
		Description: "WebStorm/PhpStorm/IntelliJ caches and indexes. Rebuilt automatically.",
		Group:       "IDEs", Safety: SafetyAlways, Kind: KindPaths,
		Paths:   []string{"~/Library/Caches/JetBrains/*"},
		Default: true,
	},
	{
		ID: "android-studio-caches", Name: "Android Studio caches",
		Description: "Caches for all installed Android Studio versions. Rebuilt automatically.",
		Group:       "IDEs", Safety: SafetyAlways, Kind: KindPaths,
		Paths:   []string{"~/Library/Caches/Google/AndroidStudio*"},
		Default: true,
	},
	{
		ID: "android-studio-old-versions", Name: "Old Android Studio config dirs",
		Description: "Application Support folders for older Android Studio versions you no longer launch. Keeps the highest-numbered version.",
		Group:       "IDEs", Safety: SafetyDecision, Kind: KindAndroidOldStudios,
	},

	// ── Dev caches (always-safe) ──────────────────────────────────────────
	{
		ID: "npm-cache", Name: "npm cache",
		Description: "npm download/_npx/log caches. Reinstalled on next install.",
		Group:       "Dev caches", Safety: SafetyAlways, Kind: KindPaths,
		Paths: []string{
			"~/.npm/_cacache",
			"~/.npm/_npx",
			"~/.npm/_logs",
		},
		Default: true,
	},
	{
		ID: "pnpm-tmp", Name: "pnpm tmp",
		Description: "pnpm temporary store entries. Safe to clear.",
		Group:       "Dev caches", Safety: SafetyAlways, Kind: KindPaths,
		Paths:   []string{"~/Library/pnpm/store/v3/tmp"},
		Default: true,
	},
	{
		ID: "bun-cache", Name: "Bun install cache",
		Description: "Bun package install cache.",
		Group:       "Dev caches", Safety: SafetyAlways, Kind: KindPaths,
		Paths:   []string{"~/.bun/install/cache"},
		Default: true,
	},
	{
		ID: "yarn-cache", Name: "Yarn cache",
		Description: "Yarn package install cache.",
		Group:       "Dev caches", Safety: SafetyAlways, Kind: KindPaths,
		Paths:   []string{"~/Library/Caches/Yarn"},
		Default: true,
	},
	{
		ID: "uv-cache", Name: "uv (Python) cache",
		Description: "uv's wheel/source cache. Re-downloaded on next install.",
		Group:       "Dev caches", Safety: SafetyAlways, Kind: KindPaths,
		Paths:   []string{"~/.cache/uv"},
		Default: true,
	},
	{
		ID: "pip-cache", Name: "pip cache",
		Description: "pip's wheel cache.",
		Group:       "Dev caches", Safety: SafetyAlways, Kind: KindPaths,
		Paths: []string{
			"~/Library/Caches/pip",
			"~/.cache/pip",
		},
		Default: true,
	},
	{
		ID: "go-build-cache", Name: "Go build cache",
		Description: "Go's build artifact cache. Rebuilt on next compile.",
		Group:       "Dev caches", Safety: SafetyAlways, Kind: KindPaths,
		Paths:   []string{"~/Library/Caches/go-build"},
		Default: true,
	},
	{
		ID: "gradle-cache", Name: "Gradle daemon + build cache",
		Description: "Gradle's daemon + build cache. Rebuilt automatically.",
		Group:       "Dev caches", Safety: SafetyAlways, Kind: KindPaths,
		Paths: []string{
			"~/.gradle/caches/build-cache-1",
			"~/.gradle/daemon",
		},
		Default: true,
	},
	{
		ID: "node-gyp-cache", Name: "node-gyp cache",
		Description: "node-gyp downloaded headers.",
		Group:       "Dev caches", Safety: SafetyAlways, Kind: KindPaths,
		Paths:   []string{"~/Library/Caches/node-gyp"},
		Default: true,
	},
	{
		ID: "cypress-cache", Name: "Cypress binary cache",
		Description: "Cypress binaries; re-downloaded if needed.",
		Group:       "Dev caches", Safety: SafetyAlways, Kind: KindPaths,
		Paths: []string{"~/Library/Caches/Cypress"},
	},
	{
		ID: "playwright-cache", Name: "Playwright browsers",
		Description: "Browsers installed for Playwright. Re-downloaded on next playwright install.",
		Group:       "Dev caches", Safety: SafetyTimeCost, Kind: KindPaths,
		Paths: []string{"~/Library/Caches/ms-playwright"},
	},
	{
		ID: "puppeteer-cache", Name: "Puppeteer browsers",
		Description: "Chromium installed for Puppeteer. Re-downloaded on next puppeteer install.",
		Group:       "Dev caches", Safety: SafetyTimeCost, Kind: KindPaths,
		Paths: []string{"~/.cache/puppeteer"},
	},
	{
		ID: "huggingface-cache", Name: "HuggingFace model cache",
		Description: "Cached HuggingFace models. Can be large; re-downloaded on next use.",
		Group:       "Dev caches", Safety: SafetyTimeCost, Kind: KindPaths,
		Paths: []string{"~/.cache/huggingface"},
	},
	{
		ID: "cocoapods-cache", Name: "CocoaPods external cache",
		Description: "External pod sources. Re-fetched on next pod install.",
		Group:       "Dev caches", Safety: SafetyAlways, Kind: KindPaths,
		Paths: []string{"~/Library/Caches/CocoaPods/Pods/External"},
	},

	// ── System ────────────────────────────────────────────────────────────
	{
		ID: "homebrew-cleanup", Name: "Homebrew cleanup",
		Description: "Runs `brew cleanup --prune=all`: removes old versions, caches, broken links.",
		Group:       "System", Safety: SafetyAlways, Kind: KindHomebrew,
		Default: true,
	},
	{
		ID: "trash", Name: "Empty Trash",
		Description: "Permanently delete everything in your Trash.",
		Group:       "System", Safety: SafetyAlways, Kind: KindTrash,
	},

	// ── User content (decision required) ──────────────────────────────────
	{
		ID: "ios-backups-old", Name: "Old iOS device backups (>180 days)",
		Description: "iPhone/iPad backups in MobileSync that haven't been touched in over 180 days.",
		Group:       "User content", Safety: SafetyDecision, Kind: KindPathsAge,
		Paths:      []string{"~/Library/Application Support/MobileSync/Backup/*"},
		MinAgeDays: 180,
	},
	{
		ID: "screen-recordings-old", Name: "Old screen recordings (>60 days)",
		Description: "Screen recordings (Cmd-Shift-5) older than 60 days.",
		Group:       "User content", Safety: SafetyDecision, Kind: KindPathsAge,
		Paths:      []string{"~/Library/Group Containers/group.com.apple.screencapture/ScreenRecordings/*"},
		MinAgeDays: 60,
	},
	{
		ID: "whatsapp-media", Name: "WhatsApp downloaded media",
		Description: "Photos, videos, voice notes saved by WhatsApp. Chats themselves are preserved.",
		Group:       "User content", Safety: SafetyDecision, Kind: KindPaths,
		Paths: []string{"~/Library/Group Containers/group.net.whatsapp.WhatsApp.shared/Message"},
	},
	{
		ID: "ollama-models", Name: "Ollama LLM models",
		Description: "All models downloaded via `ollama pull`. Removes only data, not the Ollama app.",
		Group:       "User content", Safety: SafetyDecision, Kind: KindPaths,
		Paths: []string{"~/.ollama/models"},
	},
	{
		ID: "claude-vm-bundles", Name: "Claude Code VM bundles",
		Description: "VM disk images used by Claude Code's sandboxed/VM mode. Only matters if you use that feature.",
		Group:       "User content", Safety: SafetyDecision, Kind: KindPaths,
		Paths: []string{"~/Library/Application Support/Claude/vm_bundles"},
	},
}

// ByID returns the category with the given ID, or nil.
func ByID(id string) *Category {
	for i := range All {
		if All[i].ID == id {
			return &All[i]
		}
	}
	return nil
}
