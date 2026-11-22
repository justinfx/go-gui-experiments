package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"gguix/core/prefs"
)

// GraphPrefs are the preferences this app keeps between runs (BRIEF 4.4).
type GraphPrefs struct {
	Size         string `json:"size"`  // "small" | "large"
	Theme        string `json:"theme"` // "system" | "light" | "dark"
	WindowWidth  int    `json:"windowWidth"`
	WindowHeight int    `json:"windowHeight"`
}

func defaultPrefs() GraphPrefs { return GraphPrefs{Size: "large", Theme: "system"} }

func (p GraphPrefs) sanitize() GraphPrefs {
	d := defaultPrefs()
	if p.Size != "small" && p.Size != "large" {
		p.Size = d.Size
	}
	if p.Theme != "light" && p.Theme != "dark" && p.Theme != "system" {
		p.Theme = d.Theme
	}
	return p
}

// prefsFile stores GraphPrefs as JSON in the core prefs directory
// (GGUIX_PREFS_DIR if set). core.Prefs has no field for the graph size, so
// the app keeps its own small file next to it.
type prefsFile struct {
	mu   sync.Mutex
	path string
}

func newPrefsFile(appID string) *prefsFile {
	dir := os.Getenv(prefs.EnvDir)
	if dir == "" {
		dir = prefs.Dir(appID)
	}
	return &prefsFile{path: filepath.Join(dir, "graph-prefs.json")}
}

func (f *prefsFile) Load() GraphPrefs {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := defaultPrefs()
	if b, err := os.ReadFile(f.path); err == nil {
		_ = json.Unmarshal(b, &p)
	}
	return p.sanitize()
}

func (f *prefsFile) Update(fn func(*GraphPrefs)) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := defaultPrefs()
	if b, err := os.ReadFile(f.path); err == nil {
		_ = json.Unmarshal(b, &p)
	}
	fn(&p)
	p = p.sanitize()
	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(p, "", "  ")
	return os.WriteFile(f.path, b, 0o644)
}
