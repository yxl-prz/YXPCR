package ui

import (
	"YXPCR/internal/sources"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

//

type App struct {
	fyneApp   fyne.App
	window    fyne.Window
	mainQueue chan func()
}

func NewApp(a fyne.App, w fyne.Window) *App {
	appInst := &App{
		fyneApp:   a,
		window:    w,
		mainQueue: make(chan func(), 32),
	}
	go appInst.pumpMainQueue()
	return appInst
}

func (a *App) Window() fyne.Window {
	return a.window
}

func (a *App) pumpMainQueue() {
	for fn := range a.mainQueue {
		fn()
	}
}

func (a *App) scheduleOnMain(fn func()) {
	a.mainQueue <- fn
}

func (a *App) ShowSearch() {
	search := newSearchScreen(a)
	a.window.SetContent(search.build())
}

func (a *App) ShowResults(record *sources.ProviderRecord, searchMode string) {

	RecordSearch(record, searchMode)

	results := newResultsScreen(a, record)
	a.window.SetContent(results.build())
}

func (a *App) ShowLoading(label string) {
	spinner := SpinnerLabel(label)
	a.window.SetContent(container.NewCenter(spinner))
}

func (a *App) ShowNamePicker(results []sources.NPPESResult, onSelect func(sources.NPPESResult)) {
	picker := newPickerModal(a, results, onSelect)
	picker.show()
}

func (a *App) runSearch(npi string) {
	a.runSearchWithMode(npi, "npi")
}

func (a *App) runSearchWithMode(npi, mode string) {
	a.ShowLoading("Searching all sources for NPI " + npi + "…")

	go func() {
		record, err := sources.Lookup(npi)
		if err != nil {
			a.showErrorAndReturn(err.Error())
			return
		}
		a.ShowResults(record, mode)
	}()
}

func (a *App) showErrorAndReturn(message string) {
	a.scheduleOnMain(func() {
		dialog := widget.NewModalPopUp(
			buildErrorContent(message, func() { a.ShowSearch() }),
			a.window.Canvas(),
		)
		dialog.Show()
	})
}

func buildErrorContent(message string, onDismiss func()) fyne.CanvasObject {
	lbl := widget.NewLabel(message)
	lbl.Wrapping = fyne.TextWrapWord

	btn := widget.NewButton("OK — Go Back", onDismiss)
	btn.Importance = widget.DangerImportance

	return container.NewVBox(
		widget.NewLabelWithStyle("Search Failed", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		lbl,
		btn,
	)
}
