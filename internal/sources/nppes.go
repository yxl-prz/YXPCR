package sources

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 15 * time.Second}

//

//

type NPPESResponse struct {
	ResultCount int           `json:"result_count"`
	Results     []NPPESResult `json:"results"`
}

type NPPESResult struct {
	Number string `json:"number"`

	EnumerationType string `json:"enumeration_type"`

	CreatedEpoch     string `json:"created_epoch"`
	LastUpdatedEpoch string `json:"last_updated_epoch"`

	Basic      NPPESBasic       `json:"basic"`
	Addresses  []NPPESAddress   `json:"addresses"`
	Taxonomies []NPPESTaxonomy  `json:"taxonomies"`
	OtherNames []NPPESOtherName `json:"other_names"`
}

type NPPESBasic struct {
	FirstName  string `json:"first_name"`
	MiddleName string `json:"middle_name"`
	LastName   string `json:"last_name"`
	Sex        string `json:"sex"`

	OrganizationName string `json:"organization_name"`

	Status string `json:"status"`

	SoleProprietor    string `json:"sole_proprietor"`
	EnumerationDate   string `json:"enumeration_date"`
	LastUpdated       string `json:"last_updated"`
	CertificationDate string `json:"certification_date"`
}

type NPPESAddress struct {
	AddressPurpose string `json:"address_purpose"`

	AddressType string `json:"address_type"`

	Address1        string `json:"address_1"`
	Address2        string `json:"address_2"`
	City            string `json:"city"`
	State           string `json:"state"`
	PostalCode      string `json:"postal_code"`
	CountryCode     string `json:"country_code"`
	CountryName     string `json:"country_name"`
	TelephoneNumber string `json:"telephone_number"`
	FaxNumber       string `json:"fax_number"`
}

type NPPESTaxonomy struct {
	Code          string `json:"code"`
	Desc          string `json:"desc"`
	Primary       bool   `json:"primary"`
	License       string `json:"license"`
	State         string `json:"state"`
	TaxonomyGroup string `json:"taxonomy_group"`
}

type NPPESOtherName struct {
	Code             string `json:"code"`
	Type             string `json:"type"`
	OrganizationName string `json:"organization_name"`
}

func (r NPPESResult) DisplayName() string {
	if r.EnumerationType == "NPI-2" {
		return r.Basic.OrganizationName
	}
	parts := []string{r.Basic.FirstName}
	if r.Basic.MiddleName != "" {
		parts = append(parts, r.Basic.MiddleName)
	}
	parts = append(parts, r.Basic.LastName)
	return strings.Title(strings.ToLower(strings.Join(parts, " ")))
}

func (r NPPESResult) LocationAddress() *NPPESAddress {
	for i := range r.Addresses {
		if r.Addresses[i].AddressPurpose == "LOCATION" {
			return &r.Addresses[i]
		}
	}
	for i := range r.Addresses {
		if r.Addresses[i].AddressPurpose == "MAILING" {
			return &r.Addresses[i]
		}
	}
	return nil
}

func (r NPPESResult) MailingAddress() *NPPESAddress {
	for i := range r.Addresses {
		if r.Addresses[i].AddressPurpose == "MAILING" {
			return &r.Addresses[i]
		}
	}
	return r.LocationAddress()
}

func (r NPPESResult) PrimaryTaxonomy() *NPPESTaxonomy {
	for i := range r.Taxonomies {
		if r.Taxonomies[i].Primary {
			return &r.Taxonomies[i]
		}
	}
	if len(r.Taxonomies) > 0 {
		return &r.Taxonomies[0]
	}
	return nil
}

func (a NPPESAddress) FormatZIP() string {
	z := strings.TrimSpace(a.PostalCode)
	if len(z) == 9 {
		return z[:5] + "-" + z[5:]
	}
	return z
}

func (b NPPESBasic) StatusLabel() string {
	switch b.Status {
	case "A":
		return "Active"
	case "D":
		return "Deactivated"
	default:
		return b.Status
	}
}

func FetchByNPI(npi string) (*NPPESResult, error) {
	endpoint := fmt.Sprintf(
		"https://npiregistry.cms.hhs.gov/api/?number=%s&version=2.1",
		url.QueryEscape(npi),
	)

	resp, err := httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("NPPES request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("NPPES returned HTTP %d", resp.StatusCode)
	}

	var result NPPESResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("NPPES response parse error: %w", err)
	}

	if result.ResultCount == 0 || len(result.Results) == 0 {
		return nil, nil
	}

	return &result.Results[0], nil
}

func SearchByName(firstName, lastName string, limit int) ([]NPPESResult, error) {
	if limit <= 0 {
		limit = 20
	}

	params := url.Values{}
	params.Set("version", "2.1")
	params.Set("limit", fmt.Sprintf("%d", limit))
	if firstName != "" {
		params.Set("first_name", firstName)
	}
	if lastName != "" {
		params.Set("last_name", lastName)
	}

	endpoint := "https://npiregistry.cms.hhs.gov/api/?" + params.Encode()

	resp, err := httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("NPPES name search failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("NPPES returned HTTP %d", resp.StatusCode)
	}

	var result NPPESResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("NPPES response parse error: %w", err)
	}

	return result.Results, nil
}

func FormatDate(d string) string {
	d = strings.TrimSpace(d)
	if d == "" || d == "—" {
		return d
	}
	if t, err := time.Parse("2006-01-02", d); err == nil {
		return t.Format("01/02/2006")
	}
	if t, err := time.Parse(time.RFC3339, d); err == nil {
		return t.Format("01/02/2006")
	}
	return d
}

func FormatMoney(val float64) string {
	sign := ""
	if val < 0 {
		sign = "-"
		val = -val
	}
	parts := strings.Split(fmt.Sprintf("%.2f", val), ".")
	intPart := parts[0]
	decPart := parts[1]

	var result []string
	for i := len(intPart); i > 0; i -= 3 {
		start := i - 3
		if start < 0 {
			start = 0
		}
		result = append([]string{intPart[start:i]}, result...)
	}
	return sign + "$" + strings.Join(result, ",") + "." + decPart
}

func FormatInt(val int) string {
	sign := ""
	if val < 0 {
		sign = "-"
		val = -val
	}
	intPart := fmt.Sprintf("%d", val)
	var result []string
	for i := len(intPart); i > 0; i -= 3 {
		start := i - 3
		if start < 0 {
			start = 0
		}
		result = append([]string{intPart[start:i]}, result...)
	}
	return sign + strings.Join(result, ",")
}
