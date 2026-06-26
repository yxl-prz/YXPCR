package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

//

var palette = struct {
	Background   color.RGBA
	Surface      color.RGBA
	SurfaceHover color.RGBA
	Border       color.RGBA
	Accent       color.RGBA
	AccentHover  color.RGBA
	TextPrimary  color.RGBA
	TextSecond   color.RGBA
	Success      color.RGBA
	Warning      color.RGBA
	Danger       color.RGBA
	Disabled     color.RGBA
}{
	Background:   color.RGBA{R: 0x10, G: 0x12, B: 0x23, A: 0xFF},
	Surface:      color.RGBA{R: 0x1C, G: 0x1F, B: 0x38, A: 0xFF},
	SurfaceHover: color.RGBA{R: 0x25, G: 0x29, B: 0x48, A: 0xFF},
	Border:       color.RGBA{R: 0x2E, G: 0x33, B: 0x58, A: 0xFF},
	Accent:       color.RGBA{R: 0x00, G: 0xC9, B: 0xA7, A: 0xFF},
	AccentHover:  color.RGBA{R: 0x33, G: 0xD9, B: 0xBB, A: 0xFF},
	TextPrimary:  color.RGBA{R: 0xE8, G: 0xEA, B: 0xF2, A: 0xFF},
	TextSecond:   color.RGBA{R: 0x7C, G: 0x82, B: 0xAD, A: 0xFF},
	Success:      color.RGBA{R: 0x2E, G: 0xCC, B: 0x71, A: 0xFF},
	Warning:      color.RGBA{R: 0xF3, G: 0x9C, B: 0x12, A: 0xFF},
	Danger:       color.RGBA{R: 0xE7, G: 0x4C, B: 0x3C, A: 0xFF},
	Disabled:     color.RGBA{R: 0x44, G: 0x48, B: 0x6A, A: 0xFF},
}

type YXPCRTheme struct{}

var _ fyne.Theme = (*YXPCRTheme)(nil)

func (t *YXPCRTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return palette.Background
	case theme.ColorNameButton:
		return palette.Accent
	case theme.ColorNameDisabledButton:
		return palette.Disabled
	case theme.ColorNameDisabled:
		return palette.Disabled
	case theme.ColorNameError:
		return palette.Danger
	case theme.ColorNameFocus:
		return palette.Accent
	case theme.ColorNameForeground:
		return palette.TextPrimary
	case theme.ColorNameHeaderBackground:
		return palette.Surface
	case theme.ColorNameHover:
		return palette.SurfaceHover
	case theme.ColorNameInputBackground:
		return palette.Surface
	case theme.ColorNameInputBorder:
		return palette.Border
	case theme.ColorNameMenuBackground:
		return palette.Surface
	case theme.ColorNameOverlayBackground:
		return palette.Surface
	case theme.ColorNamePlaceHolder:
		return palette.TextSecond
	case theme.ColorNamePressed:
		return palette.AccentHover
	case theme.ColorNamePrimary:
		return palette.Accent
	case theme.ColorNameScrollBar:
		return palette.Border
	case theme.ColorNameSelection:
		return color.RGBA{R: 0x00, G: 0xC9, B: 0xA7, A: 0x40}
	case theme.ColorNameSeparator:
		return palette.Border
	case theme.ColorNameShadow:
		return color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x66}
	case theme.ColorNameSuccess:
		return palette.Success
	case theme.ColorNameWarning:
		return palette.Warning
	}

	return theme.DarkTheme().Color(name, variant)
}

func (t *YXPCRTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DarkTheme().Font(style)
}

func (t *YXPCRTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DarkTheme().Icon(name)
}

func (t *YXPCRTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameInnerPadding:
		return 6
	case theme.SizeNameText:
		return 14
	case theme.SizeNameHeadingText:
		return 22
	case theme.SizeNameSubHeadingText:
		return 16
	case theme.SizeNameCaptionText:
		return 11
	case theme.SizeNameInputBorder:
		return 2
	case theme.SizeNameScrollBar:
		return 4
	}
	return theme.DarkTheme().Size(name)
}
