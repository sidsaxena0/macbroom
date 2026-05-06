package cleaner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"time"

	"macbroom/internal/scanner"
)

// Event is one streamed update during a clean run.
type Event struct {
	Type        string `json:"type"`        // "start", "category", "item", "done", "error", "log"
	CategoryID  string `json:"categoryId,omitempty"`
	Path        string `json:"path,omitempty"`
	Bytes       int64  `json:"bytes,omitempty"`
	BytesFreed  int64  `json:"bytesFreed,omitempty"`
	Message     string `json:"message,omitempty"`
	DryRun      bool   `json:"dryRun,omitempty"`
}

// Sink receives streamed events.
type Sink interface {
	Send(Event)
}

type Run struct {
	IDs    []string
	DryRun bool
	Sink   Sink

	totalFreed atomic.Int64
}

// Execute runs the cleanup synchronously, sending events on Sink.
func (r *Run) Execute(ctx context.Context) {
	r.Sink.Send(Event{Type: "start", DryRun: r.DryRun})
	for _, id := range r.IDs {
		c := scanner.ByID(id)
		if c == nil {
			r.Sink.Send(Event{Type: "error", Message: "unknown category: " + id})
			continue
		}
		r.Sink.Send(Event{
			Type:       "category",
			CategoryID: c.ID,
			Message:    "starting " + c.Name,
			DryRun:     r.DryRun,
		})
		freed := r.runOne(ctx, *c)
		r.totalFreed.Add(freed)
		r.Sink.Send(Event{
			Type:       "category",
			CategoryID: c.ID,
			Message:    "finished " + c.Name,
			BytesFreed: freed,
			DryRun:     r.DryRun,
		})
	}
	r.Sink.Send(Event{
		Type:       "done",
		BytesFreed: r.totalFreed.Load(),
		DryRun:     r.DryRun,
	})
	r.appendHistory()
}

func (r *Run) runOne(ctx context.Context, c scanner.Category) int64 {
	switch c.Kind {
	case scanner.KindPaths:
		return r.cleanPaths(c, 0)
	case scanner.KindPathsAge:
		return r.cleanPaths(c, c.MinAgeDays)
	case scanner.KindTrash:
		return r.cleanPaths(scanner.Category{
			ID:    c.ID,
			Paths: []string{"~/.Trash/*"},
		}, 0)
	case scanner.KindHomebrew:
		return r.cleanHomebrew(ctx, c)
	case scanner.KindSimUnusedRuntimes:
		return r.cleanUnusedSimRuntimes(ctx, c)
	case scanner.KindAndroidOldStudios:
		return r.cleanOldAndroidStudios(c)
	}
	return 0
}

func (r *Run) cleanPaths(c scanner.Category, minAgeDays int) int64 {
	matches, _ := scannerScanPaths(c.Paths, minAgeDays)
	var freed int64
	for _, m := range matches {
		r.Sink.Send(Event{
			Type:       "item",
			CategoryID: c.ID,
			Path:       m.Path,
			Bytes:      m.Bytes,
			DryRun:     r.DryRun,
		})
		if r.DryRun {
			freed += m.Bytes
			continue
		}
		if err := os.RemoveAll(m.Path); err != nil {
			r.Sink.Send(Event{Type: "error", CategoryID: c.ID, Path: m.Path, Message: err.Error()})
			continue
		}
		freed += m.Bytes
	}
	return freed
}

// scannerScanPaths is a thin wrapper because we keep glob expansion logic in scanner.
// To avoid an import cycle we duplicate minimally here.
func scannerScanPaths(globs []string, minAgeDays int) ([]scanner.Match, int64) {
	// reuse exported scanner helpers indirectly by calling a Scan-equivalent.
	// Implementation: we walk the same way scanner.scanPaths would. To avoid
	// duplicating logic, we expose an exported helper in scanner.
	return scanner.GlobMatches(globs, minAgeDays)
}

func (r *Run) cleanHomebrew(ctx context.Context, c scanner.Category) int64 {
	if _, err := exec.LookPath("brew"); err != nil {
		r.Sink.Send(Event{Type: "log", CategoryID: c.ID, Message: "brew not installed; skipping"})
		return 0
	}
	if r.DryRun {
		// dry-run reports estimate
		out, _ := exec.CommandContext(ctx, "brew", "cleanup", "--prune=all", "-n").CombinedOutput()
		r.Sink.Send(Event{Type: "log", CategoryID: c.ID, Message: string(out), DryRun: true})
		return 0
	}
	before, _ := scanner.Disk()
	out, err := exec.CommandContext(ctx, "brew", "cleanup", "--prune=all").CombinedOutput()
	if err != nil {
		r.Sink.Send(Event{Type: "error", CategoryID: c.ID, Message: err.Error()})
	}
	r.Sink.Send(Event{Type: "log", CategoryID: c.ID, Message: string(out)})
	after, _ := scanner.Disk()
	if before != nil && after != nil {
		return after.FreeBytes - before.FreeBytes
	}
	return 0
}

func (r *Run) cleanUnusedSimRuntimes(ctx context.Context, c scanner.Category) int64 {
	rts, err := scanner.SimRuntimesUnused()
	if err != nil {
		r.Sink.Send(Event{Type: "error", CategoryID: c.ID, Message: err.Error()})
		return 0
	}
	if len(rts) == 0 {
		return 0
	}
	before, _ := scanner.Disk()
	for _, rt := range rts {
		r.Sink.Send(Event{
			Type:       "item",
			CategoryID: c.ID,
			Path:       rt.Name + " (" + rt.Build + ")",
			DryRun:     r.DryRun,
		})
		if r.DryRun {
			continue
		}
		out, err := exec.CommandContext(ctx, "xcrun", "simctl", "runtime", "delete", rt.Identifier).CombinedOutput()
		if err != nil {
			r.Sink.Send(Event{Type: "error", CategoryID: c.ID, Path: rt.Name, Message: err.Error() + ": " + string(out)})
		}
	}
	after, _ := scanner.Disk()
	if before != nil && after != nil && !r.DryRun {
		return after.FreeBytes - before.FreeBytes
	}
	if r.DryRun {
		return int64(len(rts)) * 10 * 1024 * 1024 * 1024
	}
	return 0
}

func (r *Run) cleanOldAndroidStudios(c scanner.Category) int64 {
	matches, _ := scanner.OldAndroidStudios()
	var freed int64
	for _, m := range matches {
		r.Sink.Send(Event{Type: "item", CategoryID: c.ID, Path: m.Path, Bytes: m.Bytes, DryRun: r.DryRun})
		if r.DryRun {
			freed += m.Bytes
			continue
		}
		if err := os.RemoveAll(m.Path); err != nil {
			r.Sink.Send(Event{Type: "error", CategoryID: c.ID, Path: m.Path, Message: err.Error()})
			continue
		}
		freed += m.Bytes
	}
	return freed
}

// ── History ─────────────────────────────────────────────────────────────────

type HistoryEntry struct {
	When       time.Time `json:"when"`
	IDs        []string  `json:"ids"`
	BytesFreed int64     `json:"bytesFreed"`
	DryRun     bool      `json:"dryRun"`
}

func historyPath() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".macbroom", "history.json")
}

func (r *Run) appendHistory() {
	if r.DryRun {
		return
	}
	p := historyPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return
	}
	var hist []HistoryEntry
	if data, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(data, &hist)
	}
	hist = append(hist, HistoryEntry{
		When:       time.Now(),
		IDs:        r.IDs,
		BytesFreed: r.totalFreed.Load(),
		DryRun:     r.DryRun,
	})
	if data, err := json.MarshalIndent(hist, "", "  "); err == nil {
		_ = os.WriteFile(p, data, 0o644)
	}
}

// ReadHistory returns past run records.
func ReadHistory() ([]HistoryEntry, error) {
	p := historyPath()
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var hist []HistoryEntry
	if err := json.Unmarshal(data, &hist); err != nil {
		return nil, fmt.Errorf("history parse: %w", err)
	}
	return hist, nil
}
