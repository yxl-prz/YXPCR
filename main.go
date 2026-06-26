package main

import (
	"YXPCR/internal/ui"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

func main() {
	a := app.New()
	a.Settings().SetTheme(&ui.YXPCRTheme{})

	if icon, err := fyne.LoadResourceFromPath("img/logo-sq.png"); err == nil {
		a.SetIcon(icon)
	}

	w := a.NewWindow("YXPCR — Provider Cross-Referencer")

	w.Resize(fyne.NewSize(560, 875))
	w.SetMaster()

	controller := ui.NewApp(a, w)
	controller.ShowSearch()

	w.ShowAndRun()
}
