package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	skills := t.TempDir()
	boardsDir := filepath.Join(skills, "tinygo-boards")
	refs := filepath.Join(boardsDir, "references")
	if err := os.MkdirAll(refs, 0o755); err != nil {
		t.Fatal(err)
	}
	skillMD := "---\nname: tinygo-boards\nmetadata:\n  tinygo-version: \"TODO\"\n---\n"
	if err := os.WriteFile(filepath.Join(boardsDir, "SKILL.md"), []byte(skillMD), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(refs, "stale.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := run("testdata/tinygo", "", skills); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(refs)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if got := strings.Join(names, " "); got != "myboard.md probeboard.md" {
		t.Errorf("references = %s", got)
	}

	want := map[string][]string{
		"myboard.md": {
			"TinyGo version: 1.2.3",
			"Serial output: usb",
			"Peripherals: i2c",
			"`src/machine/board_myboard.go`",
			"to the USB drive named `CHIPBOOT`",
			"resets the board into its bootloader",
			"tinygo doc -target=myboard machine.Pin",
		},
		"probeboard.md": {
			"OpenOCD with the `cmsis-dap` interface",
		},
	}
	for file, parts := range want {
		data, err := os.ReadFile(filepath.Join(refs, file))
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range parts {
			if !strings.Contains(string(data), part) {
				t.Errorf("%s does not contain %q", file, part)
			}
		}
	}

	data, err := os.ReadFile(filepath.Join(boardsDir, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `  tinygo-version: "1.2.3"`) {
		t.Errorf("SKILL.md version not set:\n%s", data)
	}
}
