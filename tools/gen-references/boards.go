package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"go/build/constraint"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// target holds the fields of a TinyGo target file that the references use.
// Inheritance follows overrideProperties in compileopts/target.go of the TinyGo source.
type target struct {
	Inherits         []string `json:"inherits"`
	InheritableOnly  bool     `json:"inheritable-only"`
	BuildTags        []string `json:"build-tags"`
	Serial           string   `json:"serial"`
	Emulator         string   `json:"emulator"`
	FlashMethod      string   `json:"flash-method"`
	FlashCommand     string   `json:"flash-command"`
	FlashVolume      []string `json:"msd-volume-name"`
	FlashFilename    string   `json:"msd-firmware-name"`
	PortReset        string   `json:"flash-1200-bps-reset"`
	OpenOCDInterface string   `json:"openocd-interface"`
}

func (t *target) override(child target) {
	set := func(dst *string, src string) {
		if src != "" {
			*dst = src
		}
	}
	t.InheritableOnly = child.InheritableOnly
	t.BuildTags = append(t.BuildTags, child.BuildTags...)
	t.FlashVolume = append(t.FlashVolume, child.FlashVolume...)
	set(&t.Serial, child.Serial)
	set(&t.Emulator, child.Emulator)
	set(&t.FlashMethod, child.FlashMethod)
	set(&t.FlashCommand, child.FlashCommand)
	set(&t.FlashFilename, child.FlashFilename)
	set(&t.PortReset, child.PortReset)
	set(&t.OpenOCDInterface, child.OpenOCDInterface)
}

type board struct {
	Name       string
	Target     target
	BoardFiles []string
}

func loadTarget(dir, name string, seen map[string]bool) (target, error) {
	if seen[name] {
		return target{}, fmt.Errorf("target %s inherits itself", name)
	}
	seen[name] = true
	defer delete(seen, name)

	data, err := os.ReadFile(filepath.Join(dir, name+".json"))
	if err != nil {
		return target{}, err
	}
	var child target
	if err := json.Unmarshal(data, &child); err != nil {
		return target{}, fmt.Errorf("%s.json: %w", name, err)
	}
	var t target
	for _, parent := range child.Inherits {
		p, err := loadTarget(dir, parent, seen)
		if err != nil {
			return target{}, err
		}
		t.override(p)
	}
	t.override(child)
	return t, nil
}

type boardFile struct {
	path string
	expr constraint.Expr
}

func loadBoardFiles(src string) ([]boardFile, error) {
	paths, err := filepath.Glob(filepath.Join(src, "src", "machine", "board_*.go"))
	if err != nil {
		return nil, err
	}
	var files []boardFile
	for _, p := range paths {
		expr, err := buildConstraint(p)
		if err != nil {
			return nil, err
		}
		if expr == nil {
			continue
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return nil, err
		}
		files = append(files, boardFile{filepath.ToSlash(rel), expr})
	}
	return files, nil
}

func buildConstraint(path string) (constraint.Expr, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if constraint.IsGoBuild(line) {
			return constraint.Parse(line)
		}
		if strings.HasPrefix(line, "package ") {
			break
		}
	}
	return nil, sc.Err()
}

func loadBoards(src string) ([]board, error) {
	targetDir := filepath.Join(src, "targets")
	paths, err := filepath.Glob(filepath.Join(targetDir, "*.json"))
	if err != nil {
		return nil, err
	}
	files, err := loadBoardFiles(src)
	if err != nil {
		return nil, err
	}

	var boards []board
	for _, p := range paths {
		name := strings.TrimSuffix(filepath.Base(p), ".json")
		t, err := loadTarget(targetDir, name, map[string]bool{})
		if err != nil {
			return nil, err
		}
		if t.InheritableOnly {
			continue
		}
		b := board{Name: name, Target: t}
		for _, f := range files {
			if f.expr.Eval(func(tag string) bool { return slices.Contains(t.BuildTags, tag) }) {
				b.BoardFiles = append(b.BoardFiles, f.path)
			}
		}
		if len(b.BoardFiles) > 0 {
			boards = append(boards, b)
		}
	}
	return boards, nil
}

func writeBoards(dir, version string, boards []board) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, b := range boards {
		if err := os.WriteFile(filepath.Join(dir, b.Name+".md"), []byte(boardMarkdown(version, b)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func boardMarkdown(version string, b board) string {
	var sb strings.Builder
	t := b.Target
	sb.WriteString(generatedHeader)
	fmt.Fprintf(&sb, "# %s\n\n", b.Name)
	fmt.Fprintf(&sb, "- Target: `%s`\n", b.Name)
	fmt.Fprintf(&sb, "- TinyGo version: %s\n", version)
	if t.Serial != "" {
		fmt.Fprintf(&sb, "- Serial output: %s\n", t.Serial)
	}
	if p := peripherals(t.BuildTags); len(p) > 0 {
		fmt.Fprintf(&sb, "- Peripherals: %s\n", strings.Join(p, ", "))
	}
	fmt.Fprintf(&sb, "- Board files: %s\n", "`"+strings.Join(b.BoardFiles, "`, `")+"`")

	sb.WriteString("\n## Flash\n\n")
	sb.WriteString(flashText(t))
	sb.WriteString("\n```sh\n")
	fmt.Fprintf(&sb, "tinygo flash -target=%s -monitor .\n", b.Name)
	sb.WriteString("```\n")

	if t.Emulator != "" {
		sb.WriteString("\n## Emulator\n\n")
		fmt.Fprintf(&sb, "`tinygo run -target=%s .` runs the program in `%s`.\n", b.Name, strings.Fields(t.Emulator)[0])
	}

	sb.WriteString("\n## Pins and peripherals\n\n")
	sb.WriteString("```sh\n")
	fmt.Fprintf(&sb, "tinygo doc -target=%s machine.Pin\n", b.Name)
	sb.WriteString("```\n")
	return sb.String()
}

func peripherals(tags []string) []string {
	var p []string
	for _, tag := range tags {
		if name, ok := strings.CutPrefix(tag, "machine."); ok {
			p = append(p, name)
		}
	}
	return p
}

func flashText(t target) string {
	switch t.FlashMethod {
	case "msd":
		s := fmt.Sprintf("TinyGo copies `%s` to the USB drive named `%s`.", t.FlashFilename, strings.Join(t.FlashVolume, "` or `"))
		if t.PortReset == "true" {
			return s + " It first resets the board into its bootloader over the serial port. If the drive does not show up, put the board in bootloader mode by hand and flash again.\n"
		}
		return s + " Put the board in bootloader mode first so the drive shows up.\n"
	case "openocd":
		if t.OpenOCDInterface != "" {
			return fmt.Sprintf("TinyGo runs OpenOCD with the `%s` interface. Install OpenOCD and connect the probe. Use `-programmer=<probe>` for a different probe.\n", t.OpenOCDInterface)
		}
		return "TinyGo runs OpenOCD. Install OpenOCD, connect a debug probe, and pass `-programmer=<probe>`.\n"
	case "bmp":
		return "TinyGo flashes through a Black Magic Probe with GDB. Install GDB for this architecture.\n"
	case "probe-rs":
		return "TinyGo runs probe-rs. Install probe-rs and connect a debug probe.\n"
	case "adb":
		return "TinyGo flashes with adb. Install adb.\n"
	case "esp32flash":
		return "TinyGo writes the firmware over the serial port. No extra tools needed.\n"
	case "esp32jtag":
		return "TinyGo writes the firmware over the built in USB serial and JTAG port. No extra tools needed.\n"
	}
	if t.FlashCommand != "" {
		return fmt.Sprintf("TinyGo runs `%s`. Install `%s` first.\n", t.FlashCommand, strings.Fields(t.FlashCommand)[0])
	}
	return "`tinygo flash` does not support this target. Build a file with `tinygo build -o` and load it with the vendor's tool.\n"
}
