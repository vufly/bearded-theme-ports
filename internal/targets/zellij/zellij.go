// Package zellij renders legacy multiplexer themes and terminal window color
// overrides for Zellij. The terminal snippets go in a subdirectory so they
// stay separate from the loadable themes.
package zellij

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"bearded-theme-ports/internal/colorutil"
	"bearded-theme-ports/internal/model"
	"bearded-theme-ports/internal/palette"
	"bearded-theme-ports/internal/source"
	"bearded-theme-ports/internal/strutil"
)

func Build(root string, themes []model.ThemeFile) ([]string, error) {
	outputDir := source.ZellijOutputDir(root)
	if err := os.RemoveAll(outputDir); err != nil {
		return nil, err
	}
	terminalDir := filepath.Join(outputDir, "terminal")
	if err := os.MkdirAll(terminalDir, 0o755); err != nil {
		return nil, err
	}

	paths := make([]string, 0, 2*len(themes))
	for _, theme := range themes {
		name := theme.Slug + ".kdl"
		mux, window := render(theme)
		muxPath := filepath.Join(outputDir, name)
		windowPath := filepath.Join(terminalDir, name)
		if err := os.WriteFile(muxPath, mux, 0o644); err != nil {
			return nil, err
		}
		if err := os.WriteFile(windowPath, window, 0o644); err != nil {
			return nil, err
		}
		paths = append(paths, muxPath, windowPath)
	}

	return paths, nil
}

func render(input model.ThemeFile) (mux, window []byte) {
	terminal := palette.FromVSCode(input.Theme)

	// Zellij expects one "orange" slot alongside the 8 canonical ANSI
	// colors. Pick an existing theme accent so it harmonizes rather than
	// falling back to a generic CSS orange.
	orange := pickOrange(input.Theme.Colors, terminal.Ansi[3], terminal.Background)

	header := fmt.Sprintf("// name: %s\n// upstream: %s\n\n", strutil.FormatThemeName(input.Slug), source.UpstreamRepoURL)

	var muxBuffer bytes.Buffer
	muxBuffer.WriteString(header)
	fmt.Fprintln(&muxBuffer, "themes {")
	fmt.Fprintf(&muxBuffer, "    %s {\n", input.Slug)
	fmt.Fprintf(&muxBuffer, "        fg %q\n", terminal.Foreground)
	fmt.Fprintf(&muxBuffer, "        bg %q\n", terminal.Background)
	for i, label := range palette.AnsiLabels {
		fmt.Fprintf(&muxBuffer, "        %s %q\n", label, terminal.Ansi[i])
	}
	fmt.Fprintf(&muxBuffer, "        orange %q\n", orange)
	muxBuffer.WriteString("    }\n}\n")

	var windowBuffer bytes.Buffer
	windowBuffer.WriteString(header)
	windowBuffer.WriteString("terminal {\n    theme {\n")
	fmt.Fprintf(&windowBuffer, "        foreground %q\n", terminal.Foreground)
	fmt.Fprintf(&windowBuffer, "        background %q\n", terminal.Background)
	fmt.Fprintf(&windowBuffer, "        cursor %q\n", terminal.CursorBg)
	for i, label := range palette.AnsiLabels {
		fmt.Fprintf(&windowBuffer, "        %s %q\n", label, terminal.Ansi[i])
	}
	for i, label := range palette.AnsiLabels {
		fmt.Fprintf(&windowBuffer, "        bright_%s %q\n", label, terminal.Bright[i])
	}
	windowBuffer.WriteString("    }\n}\n")

	return muxBuffer.Bytes(), windowBuffer.Bytes()
}

// pickOrange tries VS Code UI keys that are usually orange-ish in Bearded
// themes (warning badges, modified-file decoration) before falling back to
// the theme's ANSI yellow. That keeps the Zellij `orange` slot visually
// distinct from `yellow` in most variants.
func pickOrange(colors map[string]string, fallback string, background string) string {
	candidates := []string{
		"activityBarBadge.background",
		"gitDecoration.modifiedResourceForeground",
		"editorWarning.foreground",
		"notificationsWarningIcon.foreground",
	}
	for _, key := range candidates {
		if value := colors[key]; value != "" {
			flattened := colorutil.Flatten(value, background)
			if flattened != "" {
				return flattened
			}
		}
	}
	return fallback
}
