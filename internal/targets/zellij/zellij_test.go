package zellij

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bearded-theme-ports/internal/model"
)

func TestRenderProducesLegacyKDLThemeBlock(t *testing.T) {
	content, _ := render(model.ThemeFile{
		Slug: "bearded-theme-monokai-stone",
		Theme: model.VSCodeTheme{
			Colors: map[string]string{
				"editor.background":                        "#1b1e27",
				"terminal.foreground":                      "#d0d3de",
				"terminal.ansiRed":                         "#fc6a67",
				"terminal.ansiYellow":                      "#fecb6d",
				"terminal.ansiBlue":                        "#78dce8",
				"activityBarBadge.background":              "#ffb86c",
				"gitDecoration.modifiedResourceForeground": "",
			},
		},
	})

	output := string(content)
	for _, want := range []string{
		"// name: Bearded Theme Monokai Stone",
		`themes {`,
		`    bearded-theme-monokai-stone {`,
		`        fg "#d0d3de"`,
		`        bg "#1b1e27"`,
		`        red "#fc6a67"`,
		`        yellow "#fecb6d"`,
		`        blue "#78dce8"`,
		`        orange "#ffb86c"`,
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("expected output to contain %q\n%s", want, output)
		}
	}
	if !strings.HasSuffix(strings.TrimSpace(output), "}") {
		t.Fatalf("expected output to end with closing brace, got:\n%s", output)
	}
}

func TestRender_FallsBackToAnsiYellowWhenNoOrangeCandidate(t *testing.T) {
	content, _ := render(model.ThemeFile{
		Slug: "bearded-theme-test",
		Theme: model.VSCodeTheme{
			Colors: map[string]string{
				"editor.background":   "#101010",
				"terminal.ansiYellow": "#facc15",
			},
		},
	})
	if !strings.Contains(string(content), `orange "#facc15"`) {
		t.Fatalf("expected orange to fall back to ANSI yellow:\n%s", content)
	}
}

func TestBuildProducesSeparateTerminalConfig(t *testing.T) {
	root := t.TempDir()
	slug := "bearded-theme-monokai-stone"
	paths, err := Build(root, []model.ThemeFile{{
		Slug: slug,
		Theme: model.VSCodeTheme{Colors: map[string]string{
			"editor.background":         "#1b1e27",
			"terminal.background":       "#101010",
			"terminal.foreground":       "#d0d3de",
			"terminalCursor.foreground": "#ffffff80",
			"terminalCursor.background": "#222222",
			"terminal.ansiRed":          "#fc6a67",
			"terminal.ansiBrightRed":    "#ff9693",
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	dist := filepath.Join(root, "dist", "zellij")
	wantPaths := []string{filepath.Join(dist, slug+".kdl"), filepath.Join(dist, "terminal", slug+".kdl")}
	if !slices.Equal(paths, wantPaths) {
		t.Fatalf("Build() paths = %v, want %v", paths, wantPaths)
	}

	content, err := os.ReadFile(paths[1])
	if err != nil {
		t.Fatal(err)
	}
	_, block, _ := strings.Cut(string(content), "\n\n")
	want := `terminal {
    theme {
        foreground "#d0d3de"
        background "#101010"
        cursor "#7d7d7d"
        black "#000000"
        red "#fc6a67"
        green "#00ff00"
        yellow "#ffff00"
        blue "#0000ff"
        magenta "#ff00ff"
        cyan "#00ffff"
        white "#ffffff"
        bright_black "#808080"
        bright_red "#ff9693"
        bright_green "#80ff80"
        bright_yellow "#ffff80"
        bright_blue "#8080ff"
        bright_magenta "#ff80ff"
        bright_cyan "#80ffff"
        bright_white "#ffffff"
    }
}
`
	if block != want {
		t.Fatalf("terminal config =\n%s\nwant:\n%s", block, want)
	}
}
