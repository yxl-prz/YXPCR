package ui

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func SectionCard(title string, content fyne.CanvasObject) fyne.CanvasObject {
	accent := canvas.NewRectangle(palette.Accent)
	accent.SetMinSize(fyne.NewSize(3, 20))

	titleLabel := canvas.NewText(title, palette.Accent)
	titleLabel.TextSize = 14
	titleLabel.TextStyle = fyne.TextStyle{Bold: true}

	titleRow := container.NewHBox(accent, widget.NewSeparator(), titleLabel)

	bg := canvas.NewRectangle(palette.Surface)
	bg.CornerRadius = 8

	body := container.NewVBox(
		titleRow,
		widget.NewSeparator(),
		content,
	)

	padded := container.NewPadded(body)
	return container.NewStack(bg, padded)
}

func SectionCardColored(title string, accentColor color.RGBA, content fyne.CanvasObject) fyne.CanvasObject {
	accentBar := canvas.NewRectangle(accentColor)
	accentBar.SetMinSize(fyne.NewSize(3, 20))

	titleLabel := canvas.NewText(title, accentColor)
	titleLabel.TextSize = 14
	titleLabel.TextStyle = fyne.TextStyle{Bold: true}

	titleRow := container.NewHBox(accentBar, widget.NewSeparator(), titleLabel)

	bg := canvas.NewRectangle(palette.Surface)
	bg.CornerRadius = 8

	body := container.NewVBox(
		titleRow,
		widget.NewSeparator(),
		content,
	)

	padded := container.NewPadded(body)
	return container.NewStack(bg, padded)
}

func KeyValueRow(label, value string) fyne.CanvasObject {
	if value == "" {
		value = "—"
	}

	lbl := canvas.NewText(label, palette.TextSecond)
	lbl.TextSize = 12

	val := canvas.NewText(value, palette.TextPrimary)
	val.TextSize = 13

	return container.New(
		layout.NewFormLayout(),
		lbl, val,
	)
}

func KeyValueCopyRow(label, value string, w fyne.Window) fyne.CanvasObject {
	if value == "" {
		value = "—"
	}

	lbl := canvas.NewText(label, palette.TextSecond)
	lbl.TextSize = 12

	val := CopyableLabel(value, w)

	return container.New(
		layout.NewFormLayout(),
		lbl, val,
	)
}

func StatusBadge(label string, bgColor color.RGBA) fyne.CanvasObject {
	text := canvas.NewText(label, palette.TextPrimary)
	text.TextSize = 11
	text.TextStyle = fyne.TextStyle{Bold: true}

	bg := canvas.NewRectangle(bgColor)
	bg.CornerRadius = 4

	padded := container.NewPadded(text)
	return container.NewStack(bg, padded)
}

func YesNoBadge(yes bool) fyne.CanvasObject {
	if yes {
		return StatusBadge("Yes", palette.Success)
	}
	return StatusBadge("No", palette.Disabled)
}

func SectionHeader(text string) fyne.CanvasObject {
	lbl := canvas.NewText(text, palette.Accent)
	lbl.TextSize = 13
	lbl.TextStyle = fyne.TextStyle{Bold: true}
	return lbl
}

func Divider() fyne.CanvasObject {
	return container.NewVBox(
		layout.NewSpacer(),
		widget.NewSeparator(),
		layout.NewSpacer(),
	)
}

func LabeledBadgeRow(label string, yes bool) fyne.CanvasObject {
	lbl := canvas.NewText(label, palette.TextSecond)
	lbl.TextSize = 12

	badge := YesNoBadge(yes)

	return container.NewHBox(lbl, layout.NewSpacer(), badge)
}

func ErrorBanner(messages []string) fyne.CanvasObject {
	if len(messages) == 0 {
		return container.NewWithoutLayout()
	}

	icon := widget.NewIcon(theme.WarningIcon())

	headerLbl := canvas.NewText(
		"Some data sources could not be reached — results may be incomplete.",
		palette.TextPrimary,
	)
	headerLbl.TextSize = 12
	headerLbl.TextStyle = fyne.TextStyle{Bold: true}

	headerRow := container.NewHBox(icon, headerLbl)

	rows := []fyne.CanvasObject{headerRow}
	for _, msg := range messages {
		t := canvas.NewText("  • "+msg, palette.TextPrimary)
		t.TextSize = 11
		rows = append(rows, t)
	}

	body := container.NewVBox(rows...)

	bg := canvas.NewRectangle(color.RGBA{R: 0xE7, G: 0x4C, B: 0x3C, A: 0x33})
	bg.CornerRadius = 6

	padded := container.NewPadded(body)
	return container.NewStack(bg, padded)
}

func OptOutBanner(effectiveDate, endDate string) fyne.CanvasObject {
	bg := canvas.NewRectangle(palette.Danger)
	bg.CornerRadius = 8

	msg := "⚠  This provider has OPTED OUT of Medicare"
	if effectiveDate != "" {
		msg += " (effective " + effectiveDate + ")"
	}
	if endDate != "" {
		msg += " through " + endDate
	}

	lbl := canvas.NewText(msg, palette.TextPrimary)
	lbl.TextSize = 13
	lbl.TextStyle = fyne.TextStyle{Bold: true}

	padded := container.NewPadded(lbl)
	return container.NewStack(bg, padded)
}

func SpinnerLabel(msg string) fyne.CanvasObject {
	spinner := widget.NewActivity()
	spinner.Start()

	label := canvas.NewText(msg, palette.TextSecond)
	label.TextSize = 14
	label.Alignment = fyne.TextAlignCenter

	return container.NewVBox(
		layout.NewSpacer(),
		container.NewCenter(spinner),
		container.NewCenter(label),
		layout.NewSpacer(),
	)
}

//
//

type copyableLabel struct {
	widget.BaseWidget

	value  string
	window fyne.Window

	hovered bool
}

func CopyableLabel(value string, w fyne.Window) fyne.CanvasObject {
	if value == "" || value == "—" {
		t := canvas.NewText("—", palette.TextSecond)
		t.TextSize = 13
		return t
	}
	c := &copyableLabel{value: value, window: w}
	c.ExtendBaseWidget(c)
	return c
}

func (c *copyableLabel) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 3

	text := canvas.NewText(c.value, palette.TextPrimary)
	text.TextSize = 13

	return &copyableLabelRenderer{
		label: c,
		bg:    bg,
		text:  text,
		objs:  []fyne.CanvasObject{bg, text},
	}
}

func (c *copyableLabel) Tapped(_ *fyne.PointEvent) {
	if c.window != nil {
		c.window.Clipboard().SetContent(c.value)
	}
	ShowToast(c.window, "Copied.")
}

func (c *copyableLabel) MouseIn(_ *desktop.MouseEvent) {
	c.hovered = true
	c.Refresh()
}

func (c *copyableLabel) MouseOut() {
	c.hovered = false
	c.Refresh()
}

func (c *copyableLabel) MouseMoved(_ *desktop.MouseEvent) {}

type copyableLabelRenderer struct {
	label *copyableLabel
	bg    *canvas.Rectangle
	text  *canvas.Text
	objs  []fyne.CanvasObject
}

func (r *copyableLabelRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.text.Resize(size)
}

func (r *copyableLabelRenderer) MinSize() fyne.Size {
	return r.text.MinSize()
}

func (r *copyableLabelRenderer) Refresh() {
	if r.label.hovered {
		r.bg.FillColor = palette.SurfaceHover
	} else {
		r.bg.FillColor = color.Transparent
	}
	r.bg.Refresh()
	r.text.Refresh()
}

func (r *copyableLabelRenderer) Objects() []fyne.CanvasObject {
	return r.objs
}

func (r *copyableLabelRenderer) Destroy() {}

func ShowToast(w fyne.Window, message string) {
	if w == nil {
		return
	}

	bg := canvas.NewRectangle(palette.Accent)
	bg.CornerRadius = 6

	lbl := canvas.NewText(message, palette.Background)
	lbl.TextSize = 12
	lbl.TextStyle = fyne.TextStyle{Bold: true}
	lbl.Alignment = fyne.TextAlignCenter

	content := container.NewStack(bg, container.NewPadded(lbl))

	popup := widget.NewPopUp(content, w.Canvas())

	winSize := w.Canvas().Size()
	toastSize := fyne.NewSize(110, 34)
	popup.Resize(toastSize)
	popup.Move(fyne.NewPos(winSize.Width-toastSize.Width-16, 16))
	popup.Show()

	go func() {
		time.Sleep(1500 * time.Millisecond)
		popup.Hide()
	}()
}
