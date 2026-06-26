package sources

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

//

//

const enrollmentDatasetID = "cfc2ffea-0510-459b-9f04-6f25c7eff433"

const (
	enrollColNPI      = 0
	enrollColLastName = 1
	enrollColFirst    = 2
	enrollColPartB    = 3
	enrollColDME      = 4
	enrollColHHA      = 5
	enrollColPMD      = 6
	enrollColHospice  = 7
	enrollColCount    = 8
)

type EnrollmentResult struct {
	NPI      string
	LastName string
	First    string

	PartB   bool
	DME     bool
	HHA     bool
	PMD     bool
	Hospice bool
}

type cmsDataViewerResponse struct {
	Data [][]string `json:"data"`
}

func FetchEnrollment(npi string) (*EnrollmentResult, error) {
	endpoint := fmt.Sprintf(
		"https://data.cms.gov/data-api/v1/dataset/%s/data-viewer?size=10&offset=0&keyword=%s",
		enrollmentDatasetID,
		url.QueryEscape(npi),
	)

	resp, err := httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("CMS enrollment request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("CMS enrollment returned HTTP %d", resp.StatusCode)
	}

	var result cmsDataViewerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("CMS enrollment parse error: %w", err)
	}

	if len(result.Data) == 0 {
		return nil, nil
	}

	row := findRowByNPI(result.Data, npi, enrollColNPI)
	if row == nil {
		return nil, nil
	}

	if len(row) < enrollColCount {
		return nil, fmt.Errorf("CMS enrollment row has unexpected column count: %d", len(row))
	}

	return &EnrollmentResult{
		NPI:      row[enrollColNPI],
		LastName: row[enrollColLastName],
		First:    row[enrollColFirst],
		PartB:    row[enrollColPartB] == "Y",
		DME:      row[enrollColDME] == "Y",
		HHA:      row[enrollColHHA] == "Y",
		PMD:      row[enrollColPMD] == "Y",
		Hospice:  row[enrollColHospice] == "Y",
	}, nil
}

func findRowByNPI(rows [][]string, npi string, npiCol int) []string {
	for _, row := range rows {
		if len(row) > npiCol && row[npiCol] == npi {
			return row
		}
	}
	return nil
}
