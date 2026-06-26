package sources

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

//

//

//

const orderReferDatasetID = "2457ea29-fc82-48b0-86ec-3b0755de7515"

const (
	orColNPI          = 0
	orColMultiNPI     = 1
	orColPECOSCtlID   = 2
	orColEnrollmentID = 3
	orColTypeCode     = 4
	orColTypeDesc     = 5
	orColState        = 6
	orColFirstName    = 7
	orColMiddleName   = 8
	orColLastName     = 9
	orColOrgName      = 10
	orColCount        = 11
)

type OrderReferResult struct {
	NPI          string
	EnrollmentID string
	PECOSCtlID   string
	TypeCode     string
	TypeDesc     string
	State        string
	FirstName    string
	MiddleName   string
	LastName     string
	OrgName      string
	MultipleNPI  bool
}

func FetchOrderRefer(npi string) (*OrderReferResult, error) {
	endpoint := fmt.Sprintf(
		"https://data.cms.gov/data-api/v1/dataset/%s/data-viewer?size=10&offset=0&keyword=%s",
		orderReferDatasetID,
		url.QueryEscape(npi),
	)

	resp, err := httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("PECOS Order/Refer request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PECOS Order/Refer returned HTTP %d", resp.StatusCode)
	}

	var result cmsDataViewerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("PECOS Order/Refer parse error: %w", err)
	}

	if len(result.Data) == 0 {
		return nil, nil
	}

	row := findRowByNPI(result.Data, npi, orColNPI)
	if row == nil {
		return nil, nil
	}

	if len(row) < orColCount {
		return nil, fmt.Errorf("PECOS row has unexpected column count: %d", len(row))
	}

	return &OrderReferResult{
		NPI:          row[orColNPI],
		MultipleNPI:  row[orColMultiNPI] == "Y",
		PECOSCtlID:   row[orColPECOSCtlID],
		EnrollmentID: row[orColEnrollmentID],
		TypeCode:     row[orColTypeCode],
		TypeDesc:     row[orColTypeDesc],
		State:        row[orColState],
		FirstName:    row[orColFirstName],
		MiddleName:   row[orColMiddleName],
		LastName:     row[orColLastName],
		OrgName:      row[orColOrgName],
	}, nil
}
