package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"YXPCR/internal/sources"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

//

const historyMaxEntries = 50

func historyPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("could not find OS config dir: %w", err)
	}
	return filepath.Join(dir, "yxpcr", "history.json"), nil
}

type HistoryEntry struct {
	NPI        string    `json:"npi"`
	Name       string    `json:"name"`
	Mode       string    `json:"mode"`
	SearchedAt time.Time `json:"searched_at"`
}

func LoadHistory() ([]HistoryEntry, error) {
	path, err := historyPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return []HistoryEntry{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading history: %w", err)
	}

	var entries []HistoryEntry
	if err := json.Unmarshal(data, &entries); err != nil {

		return []HistoryEntry{}, nil
	}
	return entries, nil
}

func SaveHistoryEntry(entry HistoryEntry) error {
	entries, err := LoadHistory()
	if err != nil {
		entries = []HistoryEntry{}
	}

	filtered := entries[:0]
	for _, e := range entries {
		if e.NPI != entry.NPI {
			filtered = append(filtered, e)
		}
	}

	filtered = append([]HistoryEntry{entry}, filtered...)

	if len(filtered) > historyMaxEntries {
		filtered = filtered[:historyMaxEntries]
	}

	return writeHistory(filtered)
}

func ClearHistory() error {
	return writeHistory([]HistoryEntry{})
}

func writeHistory(entries []HistoryEntry) error {
	path, err := historyPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating yxpcr config dir: %w", err)
	}

	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding history: %w", err)
	}

	return os.WriteFile(path, data, 0644)
}

func RelativeTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		m := int(d.Minutes())
		if m == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", m)
	case d < 24*time.Hour:
		h := int(d.Hours())
		if h == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", h)
	case d < 7*24*time.Hour:
		days := int(d.Hours() / 24)
		if days == 1 {
			return "yesterday"
		}
		return fmt.Sprintf("%d days ago", days)
	default:
		return t.Format("Jan 2, 2006")
	}
}

func RecordSearch(record *sources.ProviderRecord, mode string) {
	name := ""
	if record.NPPES != nil {
		name = record.NPPES.DisplayName()
	}
	err := SaveHistoryEntry(HistoryEntry{
		NPI:        record.NPI,
		Name:       name,
		Mode:       mode,
		SearchedAt: time.Now(),
	})
	if err != nil {

		fmt.Fprintf(os.Stderr, "yxpcr: could not save history: %v\n", err)
	}
}

func BuildHistoryPanel(a *App, onSelect func(npi string)) fyne.CanvasObject {
	entries, err := LoadHistory()
	if err != nil || len(entries) == 0 {
		return container.NewWithoutLayout()
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].SearchedAt.After(entries[j].SearchedAt)
	})

	rows := make([]fyne.CanvasObject, 0, len(entries))
	for _, e := range entries {
		entry := e
		rows = append(rows, buildHistoryRow(entry, func() { onSelect(entry.NPI) }))
	}

	scroll := container.NewVScroll(container.NewVBox(rows...))
	scroll.SetMinSize(fyne.NewSize(0, 180))

	clearBtn := widget.NewButton("Clear History", func() {
		_ = ClearHistory()

		a.ShowSearch()
	})
	clearBtn.Importance = widget.LowImportance

	headerLbl := canvas.NewText("Recent Searches", palette.TextSecond)
	headerLbl.TextSize = 11
	headerLbl.TextStyle = fyne.TextStyle{Bold: true}

	content := container.NewVBox(scroll, container.NewHBox(layout.NewSpacer(), clearBtn))

	accordion := widget.NewAccordion(
		widget.NewAccordionItem("Recent Searches", content),
	)

	return accordion
}

func buildHistoryRow(e HistoryEntry, onTap func()) fyne.CanvasObject {
	name := canvas.NewText(e.Name, palette.TextPrimary)
	name.TextSize = 13
	name.TextStyle = fyne.TextStyle{Bold: true}

	npiLabel := canvas.NewText("NPI: "+e.NPI, palette.TextSecond)
	npiLabel.TextSize = 11

	when := canvas.NewText(RelativeTime(e.SearchedAt), palette.TextSecond)
	when.TextSize = 11

	info := container.NewVBox(name, npiLabel)
	row := container.NewBorder(nil, nil, nil, when, info)

	bg := canvas.NewRectangle(palette.Surface)
	bg.CornerRadius = 5

	tapBtn := widget.NewButton("", onTap)
	tapBtn.Importance = widget.LowImportance

	padded := container.NewPadded(row)
	return container.NewStack(bg, padded, tapBtn)
}
