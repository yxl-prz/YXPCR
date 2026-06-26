package ui

import (
	"fmt"
	"strings"

	"YXPCR/internal/sources"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type searchScreen struct {
	app *App
}

func newSearchScreen(a *App) *searchScreen {
	return &searchScreen{app: a}
}

func (s *searchScreen) build() fyne.CanvasObject {
	minimizeBtn := widget.NewButtonWithIcon("", theme.ViewRestoreIcon(), func() {
		s.app.window.Hide()
	})
	minimizeBtn.Importance = widget.LowImportance

	closeBtn := widget.NewButtonWithIcon("", theme.CancelIcon(), func() {
		s.app.fyneApp.Quit()
	})
	closeBtn.Importance = widget.DangerImportance

	winControls := container.NewHBox(layout.NewSpacer(), minimizeBtn, closeBtn)

	imgLogo := canvas.NewImageFromFile("img/logo.png")
	imgLogo.FillMode = canvas.ImageFillContain
	imgLogo.SetMinSize(fyne.NewSize(180, 50))

	subtitle := canvas.NewText("Provider Cross-Referencer", palette.TextSecond)
	subtitle.TextSize = 13
	subtitle.Alignment = fyne.TextAlignCenter

	header := container.NewVBox(
		container.NewCenter(imgLogo),
		container.NewCenter(subtitle),
	)

	npiPanel := s.buildNPIPanel()
	namePanel := s.buildNamePanel()

	tabs := container.NewAppTabs(
		container.NewTabItemWithIcon("By NPI", theme.SearchIcon(), npiPanel),
		container.NewTabItemWithIcon("By Name", theme.AccountIcon(), namePanel),
	)
	tabs.SetTabLocation(container.TabLocationTop)

	historyPanel := BuildHistoryPanel(s.app, func(npi string) {
		s.app.runSearchWithMode(npi, "history")
	})

	cardBg := canvas.NewRectangle(palette.Surface)
	cardBg.CornerRadius = 12

	cardContent := container.NewVBox(
		winControls,
		header,
		widget.NewSeparator(),
		tabs,
		widget.NewSeparator(),
		historyPanel,
	)

	card := container.NewStack(
		cardBg,
		container.NewPadded(cardContent),
	)

	return container.NewPadded(card)
}

func (s *searchScreen) buildNPIPanel() fyne.CanvasObject {
	errLabel := canvas.NewText("", palette.Danger)
	errLabel.TextSize = 12

	npiEntry := widget.NewEntry()
	npiEntry.SetPlaceHolder("Enter 10-digit NPI number…")
	npiEntry.OnChanged = func(v string) {
		errLabel.Text = ""
		errLabel.Refresh()
	}

	searchBtn := widget.NewButton("Search Provider", nil)
	searchBtn.Importance = widget.HighImportance

	searchBtn.OnTapped = func() {
		npi := strings.TrimSpace(npiEntry.Text)
		if err := validateNPI(npi); err != nil {
			errLabel.Text = err.Error()
			errLabel.Refresh()
			return
		}
		s.app.runSearchWithMode(npi, "npi")
	}

	npiEntry.OnSubmitted = func(v string) { searchBtn.OnTapped() }

	hint := canvas.NewText("NPIs are 10 digits issued by the NPPES registry.", palette.TextSecond)
	hint.TextSize = 11

	return container.NewVBox(
		layout.NewSpacer(),
		widget.NewLabel("NPI Number"),
		npiEntry,
		errLabel,
		hint,
		layout.NewSpacer(),
		searchBtn,
		layout.NewSpacer(),
	)
}

func (s *searchScreen) buildNamePanel() fyne.CanvasObject {
	errLabel := canvas.NewText("", palette.Danger)
	errLabel.TextSize = 12

	firstEntry := widget.NewEntry()
	firstEntry.SetPlaceHolder("First name")
	lastEntry := widget.NewEntry()
	lastEntry.SetPlaceHolder("Last name")

	clearError := func(_ string) {
		errLabel.Text = ""
		errLabel.Refresh()
	}
	firstEntry.OnChanged = clearError
	lastEntry.OnChanged = clearError

	searchBtn := widget.NewButton("Find Provider", nil)
	searchBtn.Importance = widget.HighImportance

	searchBtn.OnTapped = func() {
		first := strings.TrimSpace(firstEntry.Text)
		last := strings.TrimSpace(lastEntry.Text)

		if first == "" && last == "" {
			errLabel.Text = "Please enter at least a first or last name."
			errLabel.Refresh()
			return
		}

		query := buildNameQuery(first, last)
		s.app.ShowLoading(fmt.Sprintf("Searching NPPES for %q…", query))

		appRef := s.app
		go func() {
			results, err := sources.SearchByName(first, last, 25)
			if err != nil {
				appRef.showErrorAndReturn("Name search failed: " + err.Error())
				return
			}
			if len(results) == 0 {
				appRef.showErrorAndReturn("No providers found matching that name. Try a different spelling or use NPI search.")
				return
			}
			appRef.scheduleOnMain(func() {
				appRef.ShowSearch()
				appRef.ShowNamePicker(results, func(chosen sources.NPPESResult) {
					appRef.runSearchWithMode(chosen.Number, "name")
				})
			})
		}()
	}

	lastEntry.OnSubmitted = func(_ string) { searchBtn.OnTapped() }

	hint := canvas.NewText("You can search by first name, last name, or both.", palette.TextSecond)
	hint.TextSize = 11

	return container.NewVBox(
		layout.NewSpacer(),
		widget.NewLabel("First Name"),
		firstEntry,
		widget.NewLabel("Last Name"),
		lastEntry,
		errLabel,
		hint,
		layout.NewSpacer(),
		searchBtn,
		layout.NewSpacer(),
	)
}

func validateNPI(npi string) error {
	if len(npi) != 10 {
		return fmt.Errorf("NPI must be exactly 10 digits (you entered %d characters)", len(npi))
	}
	for _, c := range npi {
		if c < '0' || c > '9' {
			return fmt.Errorf("NPI must contain only digits (0–9)")
		}
	}
	return nil
}

func buildNameQuery(first, last string) string {
	parts := []string{}
	if first != "" {
		parts = append(parts, first)
	}
	if last != "" {
		parts = append(parts, last)
	}
	return strings.Join(parts, " ")
}
