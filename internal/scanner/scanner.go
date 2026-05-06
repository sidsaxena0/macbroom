package scanner

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Match is a single concrete path that would be cleaned, with its size.
type Match struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
}

// CategoryReport is what the UI renders per category.
type CategoryReport struct {
	Category
	Bytes   int64   `json:"bytes"`   // total reclaimable
	Items   int     `json:"items"`   // count of matches
	Matches []Match `json:"matches"` // up to 50 largest
}

// DiskInfo summarizes the boot volume.
type DiskInfo struct {
	TotalBytes int64 `json:"totalBytes"`
	UsedBytes  int64 `json:"usedBytes"`
	FreeBytes  int64 `json:"freeBytes"`
}

// Disk runs `df -k /` and parses the result.
func Disk() (*DiskInfo, error) {
	out, err := exec.Command("df", "-k", "/").Output()
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) < 2 {
		return nil, nil
	}
	fs := strings.Fields(lines[1])
	if len(fs) < 4 {
		return nil, nil
	}
	parseKB := func(s string) int64 { v, _ := strconv.ParseInt(s, 10, 64); return v * 1024 }
	return &DiskInfo{
		TotalBytes: parseKB(fs[1]),
		UsedBytes:  parseKB(fs[2]),
		FreeBytes:  parseKB(fs[3]),
	}, nil
}

// Scan returns a report for every category. Concurrent per category.
func Scan() []CategoryReport {
	out := make([]CategoryReport, len(All))
	var wg sync.WaitGroup
	for i := range All {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			out[i] = scanOne(All[i])
		}(i)
	}
	wg.Wait()
	return out
}

func scanOne(c Category) CategoryReport {
	rep := CategoryReport{Category: c}
	switch c.Kind {
	case KindPaths:
		rep.Matches, rep.Bytes = scanPaths(c.Paths, 0)
	case KindPathsAge:
		rep.Matches, rep.Bytes = scanPaths(c.Paths, c.MinAgeDays)
	case KindTrash:
		rep.Matches, rep.Bytes = scanPaths([]string{"~/.Trash/*"}, 0)
	case KindHomebrew:
		// estimated; brew cleanup --prune=all -n -v gives a real number, but slow.
		rep.Bytes = brewCleanupEstimate()
	case KindSimUnusedRuntimes:
		rep.Matches, rep.Bytes = scanUnusedSimRuntimes()
	case KindAndroidOldStudios:
		rep.Matches, rep.Bytes = scanOldAndroidStudios()
	}
	rep.Items = len(rep.Matches)
	limitMatches(&rep, 50)
	return rep
}

// GlobMatches expands globs (with ~) and returns matches + total size.
// If minAgeDays > 0, only matches older than that are returned.
// Exported so cleaner can reuse the same logic.
func GlobMatches(globs []string, minAgeDays int) ([]Match, int64) { return scanPaths(globs, minAgeDays) }

// OldAndroidStudios returns matches representing all-but-latest Android Studio versions.
func OldAndroidStudios() ([]Match, int64) { return scanOldAndroidStudios() }

// scanPaths expands globs (with ~) and returns matches + total size.
// If minAgeDays > 0, only matches older than that are returned.
func scanPaths(globs []string, minAgeDays int) ([]Match, int64) {
	var matches []Match
	var total int64
	cutoff := time.Now().AddDate(0, 0, -minAgeDays)
	for _, g := range globs {
		expanded, err := filepath.Glob(expandHome(g))
		if err != nil || len(expanded) == 0 {
			// glob may not match; if pattern has no metachars, treat as literal
			lit := expandHome(g)
			if strings.ContainsAny(lit, "*?[") {
				continue
			}
			expanded = []string{lit}
		}
		for _, p := range expanded {
			st, err := os.Lstat(p)
			if err != nil {
				continue
			}
			if minAgeDays > 0 && st.ModTime().After(cutoff) {
				continue
			}
			sz := dirSize(p)
			matches = append(matches, Match{Path: p, Bytes: sz})
			total += sz
		}
	}
	return matches, total
}

// dirSize uses `du -sk` for speed and APFS clone-aware accounting.
func dirSize(path string) int64 {
	out, err := exec.Command("du", "-sk", path).Output()
	if err != nil {
		return 0
	}
	fs := strings.Fields(string(out))
	if len(fs) == 0 {
		return 0
	}
	kb, _ := strconv.ParseInt(fs[0], 10, 64)
	return kb * 1024
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		h, _ := os.UserHomeDir()
		return filepath.Join(h, p[2:])
	}
	return p
}

func limitMatches(r *CategoryReport, n int) {
	if len(r.Matches) <= n {
		return
	}
	// keep the n largest
	for i := 0; i < len(r.Matches); i++ {
		for j := i + 1; j < len(r.Matches); j++ {
			if r.Matches[j].Bytes > r.Matches[i].Bytes {
				r.Matches[i], r.Matches[j] = r.Matches[j], r.Matches[i]
			}
		}
	}
	r.Matches = r.Matches[:n]
}

// brewCleanupEstimate reports what `brew cleanup` would free, in bytes.
func brewCleanupEstimate() int64 {
	if _, err := exec.LookPath("brew"); err != nil {
		return 0
	}
	cmd := exec.Command("brew", "cleanup", "--prune=all", "-n")
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stdout
	if err := cmd.Run(); err != nil {
		return 0
	}
	// parse line like: "This operation would free approximately 47.7MB of disk space."
	for _, line := range strings.Split(stdout.String(), "\n") {
		if !strings.Contains(line, "would free") {
			continue
		}
		fs := strings.Fields(line)
		for i, f := range fs {
			if !strings.Contains(f, "B") {
				continue
			}
			num := strings.TrimRightFunc(f, func(r rune) bool { return !(r >= '0' && r <= '9') && r != '.' })
			n, err := strconv.ParseFloat(num, 64)
			if err != nil {
				continue
			}
			suffix := f[len(num):]
			if i+1 < len(fs) {
				_ = fs[i+1]
			}
			return int64(n * unitMultiplier(suffix))
		}
	}
	return 0
}

func unitMultiplier(suffix string) float64 {
	switch strings.ToUpper(suffix) {
	case "B":
		return 1
	case "KB":
		return 1024
	case "MB":
		return 1024 * 1024
	case "GB":
		return 1024 * 1024 * 1024
	case "TB":
		return 1024 * 1024 * 1024 * 1024
	}
	return 1
}

// ── iOS Simulators ──────────────────────────────────────────────────────────

// SimRuntime is one entry from `xcrun simctl list runtimes -j`.
type SimRuntime struct {
	Identifier   string `json:"identifier"`
	Name         string `json:"name"`
	Version      string `json:"version"`
	Availability string `json:"availability"`
	IsAvailable  bool   `json:"isAvailable"`
	Build        string `json:"buildversion"`
}

type simctlRuntimesResp struct {
	Runtimes []SimRuntime `json:"runtimes"`
}

type simctlDevicesResp struct {
	Devices map[string][]struct {
		UDID string `json:"udid"`
		Name string `json:"name"`
	} `json:"devices"`
}

// SimRuntimesUnused returns runtimes with zero devices.
func SimRuntimesUnused() ([]SimRuntime, error) {
	if _, err := exec.LookPath("xcrun"); err != nil {
		return nil, nil
	}
	rtBytes, err := exec.Command("xcrun", "simctl", "list", "runtimes", "-j").Output()
	if err != nil {
		return nil, err
	}
	devBytes, err := exec.Command("xcrun", "simctl", "list", "devices", "-j").Output()
	if err != nil {
		return nil, err
	}
	var rts simctlRuntimesResp
	if err := json.Unmarshal(rtBytes, &rts); err != nil {
		return nil, err
	}
	var devs simctlDevicesResp
	if err := json.Unmarshal(devBytes, &devs); err != nil {
		return nil, err
	}
	used := map[string]bool{}
	for k, list := range devs.Devices {
		if len(list) > 0 {
			used[k] = true
		}
	}
	var unused []SimRuntime
	for _, r := range rts.Runtimes {
		if !used[r.Identifier] {
			unused = append(unused, r)
		}
	}
	return unused, nil
}

// scanUnusedSimRuntimes builds Match entries from the unused runtimes.
// We can't easily get exact bytes per runtime; report ~10 GB each as estimate.
func scanUnusedSimRuntimes() ([]Match, int64) {
	rts, err := SimRuntimesUnused()
	if err != nil || len(rts) == 0 {
		return nil, 0
	}
	const estimateBytes int64 = 10 * 1024 * 1024 * 1024 // 10 GB per runtime
	matches := make([]Match, 0, len(rts))
	var total int64
	for _, r := range rts {
		matches = append(matches, Match{
			Path:  r.Name + " (" + r.Build + ") — " + r.Identifier,
			Bytes: estimateBytes,
		})
		total += estimateBytes
	}
	return matches, total
}

// ── Android Studio versions ─────────────────────────────────────────────────

// scanOldAndroidStudios finds Application Support/Google/AndroidStudio* dirs
// and marks all but the highest-versioned one for cleanup.
func scanOldAndroidStudios() ([]Match, int64) {
	root := expandHome("~/Library/Application Support/Google")
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, 0
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "AndroidStudio") {
			dirs = append(dirs, filepath.Join(root, e.Name()))
		}
	}
	if len(dirs) <= 1 {
		return nil, 0
	}
	// keep the lexicographically highest (Android Studio version names sort fine)
	keep := dirs[0]
	for _, d := range dirs[1:] {
		if filepath.Base(d) > filepath.Base(keep) {
			keep = d
		}
	}
	var matches []Match
	var total int64
	for _, d := range dirs {
		if d == keep {
			continue
		}
		sz := dirSize(d)
		matches = append(matches, Match{Path: d, Bytes: sz})
		total += sz
		// also corresponding cache dir
		cacheDir := filepath.Join(expandHome("~/Library/Caches/Google"), filepath.Base(d))
		if _, err := os.Stat(cacheDir); err == nil {
			csz := dirSize(cacheDir)
			matches = append(matches, Match{Path: cacheDir, Bytes: csz})
			total += csz
		}
	}
	return matches, total
}
