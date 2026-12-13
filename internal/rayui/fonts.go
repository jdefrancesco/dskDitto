//go:build gui && cgo

package rayui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func loadFonts() fontSet {
	atlasSize := fontAtlasSize()
	glyphs := uiGlyphs()
	regular, regularLoaded := loadFontFromCandidates(fontCandidates(false), atlasSize, glyphs)
	mono, monoLoaded := loadFontFromCandidates(fontCandidates(true), atlasSize, glyphs)
	if !monoLoaded && regularLoaded {
		mono = regular
	}
	return fontSet{
		regular:       regular,
		mono:          mono,
		regularLoaded: regularLoaded,
		monoLoaded:    monoLoaded,
	}
}

func loadFontFromCandidates(paths []string, atlasSize int32, glyphs []rune) (rl.Font, bool) {
	glyphCount := boundedGlyphCount(glyphs)
	if glyphCount == 0 {
		return rl.Font{}, false
	}
	for _, path := range paths {
		if path == "" || !fileExists(path) {
			continue
		}
		font := rl.LoadFontEx(path, atlasSize, glyphs, glyphCount)
		if !rl.IsFontValid(font) {
			continue
		}
		rl.GenTextureMipmaps(&font.Texture)
		rl.SetTextureFilter(font.Texture, rl.FilterTrilinear)
		return font, true
	}
	return rl.Font{}, false
}

func boundedGlyphCount(glyphs []rune) int32 {
	if len(glyphs) > 1<<31-1 {
		return 0
	}
	return int32(len(glyphs)) // #nosec G115 -- guarded above for Raylib's int32 API.
}

func fontAtlasSize() int32 {
	dpi := rl.GetWindowScaleDPI()
	scale := max(dpi.X, dpi.Y)
	if scale < 1 {
		scale = 1
	}
	return int32(clamp(96*scale, 96, 192))
}

func uiGlyphs() []rune {
	glyphs := make([]rune, 0, 224)
	for r := rune(32); r <= 255; r++ {
		glyphs = append(glyphs, r)
	}
	return glyphs
}

// fontCandidates selects fonts based on users platform
func fontCandidates(mono bool) []string {
	if mono {
		candidates := []string{os.Getenv("DSKDITTO_RAYLIB_MONO_FONT")}
		homeDir, _ := os.UserHomeDir()
		switch runtime.GOOS {
		case "darwin":
			if homeDir != "" {
				candidates = append(candidates,
					filepath.Join(homeDir, "Library", "Fonts", "JetBrainsMono-Regular.ttf"),
					filepath.Join(homeDir, "Library", "Fonts", "JetBrainsMonoNL-Regular.ttf"),
					filepath.Join(homeDir, "Library", "Fonts", "JetBrainsMono-Medium.ttf"),
					filepath.Join(homeDir, "Library", "Fonts", "JetBrainsMonoNL-Medium.ttf"),
				)
			}
			candidates = append(candidates,
				"/Library/Fonts/JetBrainsMono-Regular.ttf",
				"/Library/Fonts/JetBrainsMonoNL-Regular.ttf",
				"/System/Library/Fonts/SFNSMono.ttf",
				"/System/Library/Fonts/Menlo.ttc",
				"/System/Library/Fonts/Supplemental/Courier New.ttf",
			)
		case "windows":
			winDir := os.Getenv("WINDIR")
			localAppData := os.Getenv("LOCALAPPDATA")
			if localAppData != "" {
				candidates = append(candidates,
					filepath.Join(localAppData, "Microsoft", "Windows", "Fonts", "JetBrainsMono-Regular.ttf"),
					filepath.Join(localAppData, "Microsoft", "Windows", "Fonts", "JetBrainsMonoNL-Regular.ttf"),
				)
			}
			candidates = append(candidates,
				filepath.Join(winDir, "Fonts", "JetBrainsMono-Regular.ttf"),
				filepath.Join(winDir, "Fonts", "JetBrainsMonoNL-Regular.ttf"),
				filepath.Join(winDir, "Fonts", "CascadiaMono.ttf"),
				filepath.Join(winDir, "Fonts", "consola.ttf"),
			)
		default:
			if homeDir != "" {
				candidates = append(candidates,
					filepath.Join(homeDir, ".local", "share", "fonts", "JetBrainsMono-Regular.ttf"),
					filepath.Join(homeDir, ".local", "share", "fonts", "JetBrainsMonoNL-Regular.ttf"),
					filepath.Join(homeDir, ".fonts", "JetBrainsMono-Regular.ttf"),
					filepath.Join(homeDir, ".fonts", "JetBrainsMonoNL-Regular.ttf"),
				)
			}
			candidates = append(candidates,
				"/usr/share/fonts/truetype/jetbrains-mono/JetBrainsMono-Regular.ttf",
				"/usr/share/fonts/truetype/jetbrainsmono/JetBrainsMono-Regular.ttf",
				"/usr/share/fonts/TTF/JetBrainsMono-Regular.ttf",
				"/usr/share/fonts/jetbrains-mono/JetBrainsMono-Regular.ttf",
				"/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
				"/usr/share/fonts/truetype/liberation2/LiberationMono-Regular.ttf",
				"/usr/share/fonts/truetype/noto/NotoSansMono-Regular.ttf",
			)
		}
		return candidates
	}

	candidates := []string{os.Getenv("DSKDITTO_RAYLIB_FONT")}
	switch runtime.GOOS {
	case "darwin":
		candidates = append(candidates,
			"/System/Library/Fonts/Supplemental/Arial.ttf",
			"/System/Library/Fonts/Helvetica.ttc",
			"/System/Library/Fonts/SFNS.ttf",
		)
	case "windows":
		winDir := os.Getenv("WINDIR")
		candidates = append(candidates,
			filepath.Join(winDir, "Fonts", "segoeui.ttf"),
			filepath.Join(winDir, "Fonts", "arial.ttf"),
		)
	default:
		candidates = append(candidates,
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
			"/usr/share/fonts/truetype/liberation2/LiberationSans-Regular.ttf",
			"/usr/share/fonts/truetype/noto/NotoSans-Regular.ttf",
		)
	}
	return candidates
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func (f fontSet) regularFont() rl.Font {
	if rl.IsFontValid(f.regular) {
		return f.regular
	}
	return rl.GetFontDefault()
}

func (f fontSet) monoFont() rl.Font {
	if rl.IsFontValid(f.mono) {
		return f.mono
	}
	return f.regularFont()
}

func (f fontSet) unload() {
	if f.monoLoaded && f.mono.Texture.ID != f.regular.Texture.ID {
		rl.UnloadFont(f.mono)
	}
	if f.regularLoaded {
		rl.UnloadFont(f.regular)
	}
}

func drawText(text string, x, y float32, size int32, color rl.Color) {
	rl.DrawTextEx(activeFonts.regularFont(), text, rl.NewVector2(x, y), float32(size), 0, color)
}

func drawMonoText(text string, x, y float32, size int32, color rl.Color) {
	rl.DrawTextEx(activeFonts.monoFont(), text, rl.NewVector2(x, y), float32(size), 0, color)
}

func drawHashHeaderText(text string, x, y float32, size int32, color rl.Color) {
	rl.DrawTextEx(activeFonts.monoFont(), text, rl.NewVector2(x, y), float32(size), hashHeaderLetterSpacing, color)
}

func measureText(text string, size int32) float32 {
	if text == "" {
		return 0
	}
	return rl.MeasureTextEx(activeFonts.regularFont(), text, float32(size), 0).X
}

func measureHashHeaderText(text string, size int32) float32 {
	if text == "" {
		return 0
	}
	return rl.MeasureTextEx(activeFonts.monoFont(), text, float32(size), hashHeaderLetterSpacing).X
}

func truncateText(text string, size int32, maxWidth float32) string {
	if maxWidth <= 0 {
		return ""
	}
	return truncateMeasuredText(text, size, maxWidth, measureText)
}

func truncateHashHeaderText(text string, size int32, maxWidth float32) string {
	if maxWidth <= 0 {
		return ""
	}
	return truncateMeasuredText(text, size, maxWidth, measureHashHeaderText)
}

func truncateMeasuredText(text string, size int32, maxWidth float32, measure func(string, int32) float32) string {
	if measure(text, size) <= maxWidth {
		return text
	}
	const suffix = "..."
	if measure(suffix, size) > maxWidth {
		return ""
	}

	runes := []rune(text)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		candidate := string(runes[:mid]) + suffix
		if measure(candidate, size) <= maxWidth {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return strings.TrimSpace(string(runes[:lo])) + suffix
}
