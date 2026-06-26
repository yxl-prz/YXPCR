package ui

import (
	"fmt"

	"YXPCR/internal/sources"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

//

//

type pickerModal struct {
	app      *App
	results  []sources.NPPESResult
	onSelect func(sources.NPPESResult)
	popup    *widget.PopUp
}

func newPickerModal(a *App, results []sources.NPPESResult, onSelect func(sources.NPPESResult)) *pickerModal {
	return &pickerModal{
		app:      a,
		results:  results,
		onSelect: onSelect,
	}
}

func (p *pickerModal) show() {
	content := p.buildContent()

	sized := container.NewGridWrap(fyne.NewSize(620, 460), content)
	padded := container.NewPadded(sized)

	p.popup = widget.NewModalPopUp(padded, p.app.window.Canvas())
	p.popup.Show()
}

func (p *pickerModal) buildContent() fyne.CanvasObject {

	heading := canvas.NewText(
		fmt.Sprintf("%d providers found — select the correct one:", len(p.results)),
		palette.TextPrimary,
	)
	heading.TextSize = 14
	heading.TextStyle = fyne.TextStyle{Bold: true}

	cancelBtn := widget.NewButton("Cancel", func() {
		if p.popup != nil {
			p.popup.Hide()
		}

		p.app.ShowSearch()
	})

	headerRow := container.NewHBox(heading, layout.NewSpacer(), cancelBtn)

	rows := make([]fyne.CanvasObject, 0, len(p.results))
	for i, result := range p.results {
		r := result
		rows = append(rows, p.buildResultRow(i, r))
	}

	list := container.NewVBox(rows...)
	scroll := container.NewVScroll(list)
	scroll.SetMinSize(fyne.NewSize(580, 360))

	bg := canvas.NewRectangle(palette.Surface)
	bg.CornerRadius = 10

	body := container.NewVBox(
		headerRow,
		widget.NewSeparator(),
		scroll,
	)

	return container.NewStack(bg, container.NewPadded(body))
}

func (p *pickerModal) buildResultRow(index int, result sources.NPPESResult) fyne.CanvasObject {

	name := canvas.NewText(result.DisplayName(), palette.TextPrimary)
	name.TextSize = 14
	name.TextStyle = fyne.TextStyle{Bold: true}

	loc := ""
	if addr := result.LocationAddress(); addr != nil {
		loc = fmt.Sprintf("%s, %s", addr.City, addr.State)
	}
	secondary := fmt.Sprintf("NPI: %s  |  %s", result.Number, loc)
	npiLoc := canvas.NewText(secondary, palette.TextSecond)
	npiLoc.TextSize = 12

	specialty := ""
	if t := result.PrimaryTaxonomy(); t != nil {
		specialty = t.Desc
	}
	specLabel := canvas.NewText(specialty, palette.TextSecond)
	specLabel.TextSize = 11

	enumBadge := StatusBadge(result.EnumerationType, palette.Accent)

	textCol := container.NewVBox(name, npiLoc, specLabel)
	row := container.NewBorder(nil, nil, nil, enumBadge, textCol)

	var bg *canvas.Rectangle
	if index%2 == 0 {
		bg = canvas.NewRectangle(palette.Surface)
	} else {
		bg = canvas.NewRectangle(palette.Background)
	}
	bg.CornerRadius = 6

	tapArea := widget.NewButton("", func() {
		if p.popup != nil {
			p.popup.Hide()
		}
		p.onSelect(result)
	})

	tapArea.Importance = widget.LowImportance

	padded := container.NewPadded(row)
	return container.NewStack(bg, padded, tapArea)
}
