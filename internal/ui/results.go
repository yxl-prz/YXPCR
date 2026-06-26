package ui

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"YXPCR/internal/sources"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

//

type resultsScreen struct {
	app    *App
	record *sources.ProviderRecord
	w      fyne.Window
}

func newResultsScreen(a *App, r *sources.ProviderRecord) *resultsScreen {
	return &resultsScreen{app: a, record: r, w: a.Window()}
}

func (s *resultsScreen) copyVal(v string) {
	s.w.Clipboard().SetContent(v)
	ShowToast(s.w, "Copied.")
}

func (s *resultsScreen) build() fyne.CanvasObject {

	backBtn := widget.NewButton("← New Search", func() { s.app.ShowSearch() })
	backBtn.Importance = widget.LowImportance

	npi := s.record.NPI
	npiLabel := canvas.NewText("NPI: "+npi, palette.TextSecond)
	npiLabel.TextSize = 11

	copyNPIBtn := widget.NewButton("Copy NPI", func() {
		s.w.Clipboard().SetContent(npi)
		ShowToast(s.w, "Copied.")
	})
	copyNPIBtn.Importance = widget.LowImportance

	exportBtn := widget.NewButton("Export PDF", func() { s.showExportDialog() })
	exportBtn.Importance = widget.MediumImportance

	tableBtn := widget.NewButton("Copy as Table", func() {
		tsv := BuildComparisonTable(s.record)
		s.w.Clipboard().SetContent(tsv)
		ShowToast(s.w, "Copied.")
	})
	tableBtn.Importance = widget.LowImportance

	topBar := container.NewHBox(
		backBtn,
		layout.NewSpacer(),
		npiLabel,
		copyNPIBtn,
		exportBtn,
		tableBtn,
	)

	var errorBanner fyne.CanvasObject
	if s.record.HasErrors() {
		msgs := make([]string, len(s.record.Errors))
		for i, e := range s.record.Errors {
			msgs[i] = e.Error()
		}
		errorBanner = ErrorBanner(msgs)
	} else {
		errorBanner = container.NewWithoutLayout()
	}

	var optOutBanner fyne.CanvasObject
	if s.record.IsOptedOut() {
		oo := s.record.OptOut
		optOutBanner = OptOutBanner(sources.FormatDate(oo.EffectiveDate), sources.FormatDate(oo.EndDate))
	} else {
		optOutBanner = container.NewWithoutLayout()
	}

	sections := []fyne.CanvasObject{
		topBar,
		errorBanner,
		optOutBanner,
		s.buildIdentityCard(),
		s.buildAddressCard(),
		s.buildAllAddressesCard(),
		s.buildSpecialtyCard(),
		s.buildEnrollmentCard(),
		s.buildOrderReferCard(),
		s.buildProPublicaCard(),
		s.buildOptOutCard(),
		s.buildSunbizCard(),
	}

	if s.record.HasErrors() {
		sections = append(sections, s.buildErrorsCard())
	}

	content := container.NewVBox(sections...)
	scroll := container.NewVScroll(content)

	return container.NewPadded(scroll)
}

func (s *resultsScreen) showExportDialog() {
	providerName := "provider"
	if s.record.NPPES != nil {
		providerName = strings.ToLower(strings.ReplaceAll(s.record.NPPES.DisplayName(), " ", "_"))
	}
	timestamp := time.Now().Format("20060102")
	baseFilename := fmt.Sprintf("yxpcr_%s_%s.pdf", providerName, timestamp)

	unifiedBtn := widget.NewButton("Unified Report", func() {
		destPath := DefaultExportPath(baseFilename)
		if err := ExportPDFUnified(s.record, destPath); err != nil {
			dialog.ShowError(err, s.w)
			return
		}
		dialog.ShowInformation("Exported", "Saved to:\n"+destPath, s.w)
	})
	unifiedBtn.Importance = widget.HighImportance

	sectionsBtn := widget.NewButton("Source-by-Source", func() {
		destPath := DefaultExportPath("sections_" + baseFilename)
		if err := ExportPDFSections(s.record, destPath); err != nil {
			dialog.ShowError(err, s.w)
			return
		}
		dialog.ShowInformation("Exported", "Saved to:\n"+destPath, s.w)
	})

	cancelBtn := widget.NewButton("Cancel", nil)

	note := widget.NewLabel("Sunbiz / Associated Entities are excluded from all PDF exports.")
	note.Wrapping = fyne.TextWrapWord

	content := container.NewVBox(
		widget.NewLabelWithStyle("Export PDF", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
		note,
		unifiedBtn,
		sectionsBtn,
		cancelBtn,
	)

	popup := widget.NewModalPopUp(container.NewPadded(content), s.w.Canvas())
	cancelBtn.OnTapped = func() { popup.Hide() }
	popup.Show()
}

func (s *resultsScreen) buildIdentityCard() fyne.CanvasObject {
	np := s.record.NPPES

	nameText := canvas.NewText(np.DisplayName(), palette.TextPrimary)
	nameText.TextSize = 22
	nameText.TextStyle = fyne.TextStyle{Bold: true}

	statusColor := palette.Success
	if np.Basic.Status != "A" {
		statusColor = palette.Danger
	}
	statusBadge := StatusBadge(np.Basic.StatusLabel(), statusColor)
	nameRow := container.NewHBox(nameText, statusBadge)

	typeLabel := "Individual (NPI-1)"
	if np.EnumerationType == "NPI-2" {
		typeLabel = "Organization (NPI-2)"
	}
	sexMap := map[string]string{"M": "Male", "F": "Female"}
	sexLabel := sexMap[np.Basic.Sex]
	if sexLabel == "" {
		sexLabel = np.Basic.Sex
	}

	rows := container.NewVBox(
		nameRow,
		s.kvCopy("NPI", np.Number),
		s.kvCopy("Type", typeLabel),
	)

	if np.EnumerationType == "NPI-1" {
		rows.Add(s.kvCopy("Sex", sexLabel))
		rows.Add(s.kvCopy("Sole Proprietor", strings.Title(strings.ToLower(np.Basic.SoleProprietor))))
	}

	rows.Add(s.kvCopy("Enumeration Date", sources.FormatDate(np.Basic.EnumerationDate)))
	rows.Add(s.kvCopy("Last Updated", sources.FormatDate(np.Basic.LastUpdated)))
	rows.Add(s.kvCopy("Certification Date", sources.FormatDate(np.Basic.CertificationDate)))

	return SectionCard("Provider Identity", rows)
}

func (s *resultsScreen) buildAddressCard() fyne.CanvasObject {
	np := s.record.NPPES
	rows := container.NewVBox()

	for _, purpose := range []string{"LOCATION", "MAILING"} {
		var addr *sources.NPPESAddress
		for i := range np.Addresses {
			if np.Addresses[i].AddressPurpose == purpose {
				addr = &np.Addresses[i]
				break
			}
		}

		label := map[string]string{
			"LOCATION": "Practice Location",
			"MAILING":  "Mailing Address",
		}[purpose]

		if addr == nil {
			rows.Add(KeyValueRow(label, "Not on record"))
			continue
		}

		rows.Add(SectionHeader(label))
		rows.Add(s.kvCopy("Address", formatAddress(addr)))
		rows.Add(s.kvCopy("Phone", addr.TelephoneNumber))
		if addr.FaxNumber != "" {
			rows.Add(s.kvCopy("Fax", addr.FaxNumber))
		}
	}

	return SectionCard("Contact & Addresses", rows)
}

func (s *resultsScreen) buildAllAddressesCard() fyne.CanvasObject {
	np := s.record.NPPES
	if np == nil || len(np.Addresses) == 0 {
		return container.NewWithoutLayout()
	}

	rows := container.NewVBox()
	for i := range np.Addresses {
		addr := &np.Addresses[i]
		purpose := addr.AddressPurpose
		if purpose == "LOCATION" {
			purpose = "Practice Location"
		} else if purpose == "MAILING" {
			purpose = "Mailing Address"
		}

		title := fmt.Sprintf("Address #%d: %s", i+1, purpose)
		rows.Add(SectionHeader(title))
		rows.Add(s.kvCopy("Address", formatAddress(addr)))
		if addr.TelephoneNumber != "" {
			rows.Add(s.kvCopy("Phone", addr.TelephoneNumber))
		}
		if addr.FaxNumber != "" {
			rows.Add(s.kvCopy("Fax", addr.FaxNumber))
		}

		if i < len(np.Addresses)-1 {
			rows.Add(widget.NewSeparator())
		}
	}

	return SectionCard("All Addresses", rows)
}

func (s *resultsScreen) buildSpecialtyCard() fyne.CanvasObject {
	np := s.record.NPPES

	if len(np.Taxonomies) == 0 {
		return SectionCard("Specialties & Licenses", widget.NewLabel("No taxonomy data on record."))
	}

	rows := container.NewVBox()
	for _, t := range np.Taxonomies {
		label := t.Desc
		if t.Primary {
			label += " ★"
		}
		specLabel := canvas.NewText(label, palette.TextPrimary)
		specLabel.TextSize = 13
		specLabel.TextStyle = fyne.TextStyle{Bold: t.Primary}

		rows.Add(specLabel)
		rows.Add(s.kvCopy("Taxonomy Code", t.Code))
		if t.License != "" {
			rows.Add(s.kvCopy("License", t.License+" ("+t.State+")"))
		}
		if t.TaxonomyGroup != "" {
			rows.Add(s.kvCopy("Group", t.TaxonomyGroup))
		}
		rows.Add(widget.NewSeparator())
	}

	return SectionCard("Specialties & Licenses", rows)
}

func (s *resultsScreen) buildEnrollmentCard() fyne.CanvasObject {
	if s.record.Enrollment == nil {
		notFound := container.NewVBox(
			widget.NewLabel("This provider was not found in the CMS Medicare Enrollment database."),
			widget.NewLabel("They may not be enrolled in any Medicare program."),
		)
		return SectionCard("Medicare Enrollment", notFound)
	}

	e := s.record.Enrollment
	rows := container.NewVBox(
		LabeledBadgeRow("Part B (Physician/Supplier)", e.PartB),
		LabeledBadgeRow("Durable Medical Equipment (DME)", e.DME),
		LabeledBadgeRow("Home Health Agency (HHA)", e.HHA),
		LabeledBadgeRow("Power Mobility Devices (PMD)", e.PMD),
		LabeledBadgeRow("Hospice", e.Hospice),
	)

	return SectionCard("Medicare Enrollment", rows)
}

func (s *resultsScreen) buildOrderReferCard() fyne.CanvasObject {
	if s.record.OrderRefer == nil {
		notFound := widget.NewLabel(
			"Not found in the PECOS Order & Refer database. " +
				"This provider may not be eligible to order or refer Medicare services.",
		)
		notFound.Wrapping = fyne.TextWrapWord
		return SectionCard("PECOS — Order & Refer", notFound)
	}

	or_ := s.record.OrderRefer
	eligBadge := StatusBadge("Eligible to Order & Refer", palette.Success)

	rows := container.NewVBox(
		container.NewCenter(eligBadge),
		widget.NewSeparator(),
		s.kvCopy("Enrollment ID", or_.EnrollmentID),
		s.kvCopy("PECOS Control ID", or_.PECOSCtlID),
		s.kvCopy("Provider Type", or_.TypeDesc),
		s.kvCopy("Type Code", or_.TypeCode),
		s.kvCopy("Enrollment State", or_.State),
	)

	if or_.MultipleNPI {
		warning := canvas.NewText("⚠ Multiple NPI records on file", palette.Warning)
		warning.TextSize = 12
		rows.Add(warning)
	}

	return SectionCard("PECOS — Order & Refer", rows)
}

func (s *resultsScreen) buildProPublicaCard() fyne.CanvasObject {
	if !sources.IsProPublicaConfigured() {
		return container.NewWithoutLayout()
	}

	if s.record.ProPublica == nil {
		note := widget.NewLabel(
			"No Open Payments records found for this provider in the ProPublica database.",
		)
		note.Wrapping = fyne.TextWrapWord
		return SectionCard("ProPublica Open Payments", note)
	}

	pp := s.record.ProPublica

	flagsText := "None"
	if len(pp.Flags) > 0 {
		flagsText = strings.Join(pp.Flags, ", ")
	}

	var flagsWidget fyne.CanvasObject
	if len(pp.Flags) > 0 {

		flagsWidget = StatusBadge("⚠ "+flagsText, palette.Danger)
	} else {
		flagsWidget = StatusBadge("No Flags / Sanctions", palette.Success)
	}

	rows := container.NewVBox(
		s.kvCopy("Name", pp.Name),
		s.kvCopy("Entity Type", pp.EntityType),
		s.kvCopy("Specialty", pp.Specialty),
		s.kvCopy("Payment Records", sources.FormatInt(pp.PaymentCount)),
		s.kvCopy("Total Open Payments", sources.FormatMoney(pp.TotalAmount)),
		container.NewHBox(
			canvas.NewText("Flags / Sanctions", palette.TextSecond),
			layout.NewSpacer(),
			flagsWidget,
		),
	)

	return SectionCard("ProPublica Open Payments", rows)
}

func (s *resultsScreen) buildOptOutCard() fyne.CanvasObject {
	if !s.record.IsOptedOut() {
		activeBadge := StatusBadge("Not Opted Out — Participates in Medicare", palette.Success)
		return SectionCard("Opt-Out Status", container.NewCenter(activeBadge))
	}

	oo := s.record.OptOut
	rows := container.NewVBox(
		s.kvCopy("Effective Date", sources.FormatDate(oo.EffectiveDate)),
		s.kvCopy("End Date", sources.FormatDate(oo.EndDate)),
		s.kvCopy("Specialty", oo.Specialty),
		s.kvCopy("Address", strings.TrimSpace(oo.Address1+" "+oo.Address2)),
		s.kvCopy("City / State / ZIP", fmt.Sprintf("%s, %s %s", oo.City, oo.State, oo.Zip)),
		LabeledBadgeRow("Still Eligible to Order & Refer", oo.EligToOrderRefer),
		s.kvCopy("Last Updated", sources.FormatDate(oo.LastUpdated)),
	)

	return SectionCard("Opt-Out Status", rows)
}

func (s *resultsScreen) buildSunbizCard() fyne.CanvasObject {
	sunbiz := s.record.Sunbiz

	disclaimer := widget.NewLabel(
		"⚠  These entities were found via public Sunbiz records associated with the provider's " +
			"name or address. Association is not confirmed.",
	)
	disclaimer.Wrapping = fyne.TextWrapWord

	if sunbiz == nil {

		return container.NewWithoutLayout()
	}

	if !sunbiz.Unavailable && len(sunbiz.NameMatches) == 0 && len(sunbiz.AddressMatches) == 0 {
		return container.NewWithoutLayout()
	}

	if sunbiz.Unavailable {
		note := widget.NewLabel(sunbiz.UnavailableMsg)
		note.Wrapping = fyne.TextWrapWord

		manualLink := widget.NewHyperlink(
			"Search Sunbiz manually →",
			parseURL("https://search.sunbiz.org"),
		)

		body := container.NewVBox(disclaimer, widget.NewSeparator(), note, manualLink)
		return SectionCardColored("Potential Associated Entities (Sunbiz)", palette.Warning, body)
	}

	rows := container.NewVBox(disclaimer, widget.NewSeparator())

	addEntities := func(title string, entities []sources.SunbizEntity) {
		if len(entities) == 0 {
			return
		}
		rows.Add(SectionHeader(title))
		for _, e := range entities {
			entity := e
			nameLabel := CopyableLabel(entity.EntityName, s.w)
			docLabel := CopyableLabel(entity.DocumentNumber, s.w)
			einLabel := CopyableLabel(func() string {
				if entity.EIN != "" {
					return entity.EIN
				}
				return "—"
			}(), s.w)

			entRow := container.NewVBox(
				container.NewHBox(nameLabel, layout.NewSpacer(), StatusBadge("ACTIVE", palette.Success)),
				container.NewHBox(
					canvas.NewText("Doc#", palette.TextSecond),
					docLabel,
					canvas.NewText("  EIN:", palette.TextSecond),
					einLabel,
				),
				widget.NewSeparator(),
			)
			rows.Add(entRow)
		}
	}

	addEntities("Name Matches", sunbiz.NameMatches)
	addEntities("Address Matches", sunbiz.AddressMatches)

	if len(sunbiz.NameMatches) == 0 && len(sunbiz.AddressMatches) == 0 {
		rows.Add(widget.NewLabel("No active entities found matching this provider."))
	}

	return SectionCardColored("Potential Associated Entities (Sunbiz)", palette.Warning, rows)
}

func (s *resultsScreen) buildErrorsCard() fyne.CanvasObject {
	rows := container.NewVBox()
	for _, e := range s.record.Errors {
		errText := widget.NewLabel("• " + e.Error())
		errText.Wrapping = fyne.TextWrapWord
		rows.Add(errText)
	}

	note := canvas.NewText(
		"These errors are non-fatal. All other sections display available data.",
		palette.TextSecond,
	)
	note.TextSize = 11
	rows.Add(note)

	return SectionCard("⚠ Data Source Errors", rows)
}

func (s *resultsScreen) kvCopy(label, value string) fyne.CanvasObject {
	return KeyValueCopyRow(label, value, s.w)
}

func formatAddress(a *sources.NPPESAddress) string {
	parts := []string{a.Address1}
	if a.Address2 != "" {
		parts = append(parts, a.Address2)
	}
	parts = append(parts, fmt.Sprintf("%s, %s %s", a.City, a.State, a.FormatZIP()))
	return strings.Join(parts, "\n")
}

func parseURL(rawURL string) *url.URL {
	u, err := url.Parse(rawURL)
	if err != nil {
		panic("invalid URL in state registry map: " + rawURL)
	}
	return u
}
