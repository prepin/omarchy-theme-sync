package palette

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var hexValuePattern = regexp.MustCompile(`^#?[0-9a-fA-F]{6}$`)

type Palette struct {
	ThemeName  string
	SourceFile string
	Background string
	Foreground string
	Accent     string
	Color0     string
	Color1     string
	Color2     string
	Color3     string
	Color4     string
	Color5     string
	Color6     string
	Color7     string
	Color8     string
	Color9     string
	Color10    string
	Color11    string
	Color12    string
	Color13    string
	Color14    string
	Color15    string
}

func Load(themeName string) (Palette, error) {
	name, err := resolveThemeName(themeName)
	if err != nil {
		return Palette{}, err
	}

	source, err := resolvePaletteFile(name)
	if err != nil {
		return Palette{}, err
	}

	p := Palette{ThemeName: name, SourceFile: source}
	if strings.HasSuffix(source, "colors.toml") {
		if err := parseColorsToml(source, &p); err != nil {
			return Palette{}, err
		}
	} else {
		if err := parseAlacrittyToml(source, &p); err != nil {
			return Palette{}, err
		}
	}

	p.fillDefaults()
	if p.Background == "" || p.Foreground == "" {
		return Palette{}, fmt.Errorf("palette missing background/foreground in %s", source)
	}

	return p, nil
}

func resolveThemeName(themeName string) (string, error) {
	if strings.TrimSpace(themeName) != "" {
		return strings.TrimSpace(themeName), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}

	raw, err := os.ReadFile(filepath.Join(home, ".config", "omarchy", "current", "theme.name"))
	if err != nil {
		return "", fmt.Errorf("read current theme name: %w", err)
	}

	name := strings.TrimSpace(string(raw))
	if name == "" {
		return "", errors.New("current theme name is empty")
	}

	return name, nil
}

func resolvePaletteFile(themeName string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}

	candidates := []string{
		filepath.Join(home, ".local", "share", "omarchy", "themes", themeName, "colors.toml"),
		filepath.Join(home, ".config", "omarchy", "current", "theme", "colors.toml"),
		filepath.Join(home, ".local", "share", "omarchy", "themes", themeName, "alacritty.toml"),
		filepath.Join(home, ".config", "omarchy", "current", "theme", "alacritty.toml"),
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}

	return "", fmt.Errorf("no colors.toml or alacritty.toml found for theme %q", themeName)
}

func parseColorsToml(filePath string, p *Palette) error {
	fh, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("open colors.toml: %w", err)
	}
	defer fh.Close()

	scanner := bufio.NewScanner(fh)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		key := strings.TrimSpace(parts[0])
		val := normalizeHex(strings.Trim(strings.TrimSpace(parts[1]), "\"'"))

		switch key {
		case "background":
			p.Background = val
		case "foreground":
			p.Foreground = val
		case "accent":
			p.Accent = val
		case "color0":
			p.Color0 = val
		case "color1":
			p.Color1 = val
		case "color2":
			p.Color2 = val
		case "color3":
			p.Color3 = val
		case "color4":
			p.Color4 = val
		case "color5":
			p.Color5 = val
		case "color6":
			p.Color6 = val
		case "color7":
			p.Color7 = val
		case "color8":
			p.Color8 = val
		case "color9":
			p.Color9 = val
		case "color10":
			p.Color10 = val
		case "color11":
			p.Color11 = val
		case "color12":
			p.Color12 = val
		case "color13":
			p.Color13 = val
		case "color14":
			p.Color14 = val
		case "color15":
			p.Color15 = val
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan colors.toml: %w", err)
	}

	return nil
}

func parseAlacrittyToml(filePath string, p *Palette) error {
	fh, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("open alacritty.toml: %w", err)
	}
	defer fh.Close()

	section := ""
	scanner := bufio.NewScanner(fh)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.Trim(line, "[]")
			continue
		}

		if !strings.Contains(line, "=") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		key := strings.TrimSpace(parts[0])
		val := normalizeHex(strings.Trim(strings.TrimSpace(parts[1]), "\"'"))

		switch section + "." + key {
		case "colors.primary.background":
			p.Background = val
		case "colors.primary.foreground":
			p.Foreground = val
		case "colors.normal.red":
			p.Color1 = val
		case "colors.normal.green":
			p.Color2 = val
		case "colors.normal.yellow":
			p.Color3 = val
		case "colors.normal.blue":
			p.Color4 = val
			if p.Accent == "" {
				p.Accent = val
			}
		case "colors.normal.magenta":
			p.Color5 = val
		case "colors.normal.cyan":
			p.Color6 = val
		case "colors.normal.black":
			p.Color0 = val
		case "colors.normal.white":
			p.Color7 = val
		case "colors.bright.black":
			p.Color8 = val
		case "colors.bright.red":
			p.Color9 = val
		case "colors.bright.green":
			p.Color10 = val
		case "colors.bright.yellow":
			p.Color11 = val
		case "colors.bright.blue":
			p.Color12 = val
		case "colors.bright.magenta":
			p.Color13 = val
		case "colors.bright.cyan":
			p.Color14 = val
		case "colors.bright.white":
			p.Color15 = val
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan alacritty.toml: %w", err)
	}

	return nil
}

func normalizeHex(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "0x") {
		trimmed = "#" + strings.TrimPrefix(trimmed, "0x")
	}

	if !strings.HasPrefix(trimmed, "#") {
		trimmed = "#" + trimmed
	}

	if !hexValuePattern.MatchString(trimmed) {
		return ""
	}

	return strings.ToLower(trimmed)
}

func (p *Palette) fillDefaults() {
	if p.Accent == "" {
		p.Accent = firstNonEmpty(p.Color4, p.Foreground)
	}

	p.Color0 = firstNonEmpty(p.Color0, "#000000")
	p.Color1 = firstNonEmpty(p.Color1, "#ff4444")
	p.Color2 = firstNonEmpty(p.Color2, "#44ff44")
	p.Color3 = firstNonEmpty(p.Color3, "#ffff44")
	p.Color4 = firstNonEmpty(p.Color4, p.Accent)
	p.Color5 = firstNonEmpty(p.Color5, "#ff44ff")
	p.Color6 = firstNonEmpty(p.Color6, "#44ffff")
	p.Color7 = firstNonEmpty(p.Color7, p.Foreground)
	p.Color8 = firstNonEmpty(p.Color8, p.Color0)
	p.Color9 = firstNonEmpty(p.Color9, p.Color1)
	p.Color10 = firstNonEmpty(p.Color10, p.Color2)
	p.Color11 = firstNonEmpty(p.Color11, p.Color3)
	p.Color12 = firstNonEmpty(p.Color12, p.Color4)
	p.Color13 = firstNonEmpty(p.Color13, p.Color5)
	p.Color14 = firstNonEmpty(p.Color14, p.Color6)
	p.Color15 = firstNonEmpty(p.Color15, p.Color7)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}

	return ""
}
