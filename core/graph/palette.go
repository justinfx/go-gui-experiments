package graph

// Colors for the custom-drawn graph, as "#rrggbb" strings. Every UI uses
// exactly these; everything else uses the framework's default theme.
type Palette struct {
	Canvas     string // graph background
	Grid       string // dot or line grid
	NodeBody   string
	NodeBorder string
	NodeText   string
	Selected   string            // selected node outline (2 px) and selected link
	Link       map[string]string // by port type
	Port       map[string]string // by port type
	Kind       map[string]string // title bar fill by node kind
	KindText   string            // title bar text
	Status     map[Status]string // status dot in the title bar
}

var lightPalette = Palette{
	Canvas: "#f4f5f7", Grid: "#d9dce1",
	NodeBody: "#ffffff", NodeBorder: "#c4c8cf", NodeText: "#1f2328",
	Selected: "#2563eb",
	Link:     map[string]string{"image": "#6b7280", "mask": "#a855f7", "number": "#0d9488"},
	Port:     map[string]string{"image": "#4b5563", "mask": "#9333ea", "number": "#0f766e"},
	Kind: map[string]string{
		"Read": "#2f6f4f", "Write": "#8a3b3b", "Merge": "#3b5b8a", "Grade": "#8a6d2f",
		"Blur": "#5b4a8a", "Transform": "#2f6f78", "Keyer": "#7a3f6e", "Switch": "#55606e",
	},
	KindText: "#ffffff",
	Status:   map[Status]string{StatusOK: "#22c55e", StatusStale: "#f59e0b", StatusError: "#ef4444", StatusDisabled: "#9ca3af"},
}

var darkPalette = Palette{
	Canvas: "#1b1d21", Grid: "#2c3036",
	NodeBody: "#2a2d33", NodeBorder: "#43474f", NodeText: "#e6e8eb",
	Selected: "#60a5fa",
	Link:     map[string]string{"image": "#9ca3af", "mask": "#c084fc", "number": "#2dd4bf"},
	Port:     map[string]string{"image": "#d1d5db", "mask": "#d8b4fe", "number": "#5eead4"},
	Kind: map[string]string{
		"Read": "#3d8a63", "Write": "#a84d4d", "Merge": "#4d72a8", "Grade": "#a8873d",
		"Blur": "#7260a8", "Transform": "#3d8a96", "Keyer": "#965088", "Switch": "#6b7685",
	},
	KindText: "#ffffff",
	Status:   map[Status]string{StatusOK: "#4ade80", StatusStale: "#fbbf24", StatusError: "#f87171", StatusDisabled: "#6b7280"},
}

// Colors returns the light or dark palette.
func Colors(dark bool) Palette {
	if dark {
		return darkPalette
	}
	return lightPalette
}
