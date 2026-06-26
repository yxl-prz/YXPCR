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

const optOutDatasetID = "9887a515-7552-4693-bf58-735c77af46d7"

const (
	ooColFirstName    = 0
	ooColLastName     = 1
	ooColNPI          = 2
	ooColSpecialty    = 3
	ooColEffDate      = 4
	ooColEndDate      = 5
	ooColAddress1     = 6
	ooColAddress2     = 7
	ooColCity         = 8
	ooColState        = 9
	ooColZip          = 10
	ooColEligOrderRef = 11
	ooColLastUpdated  = 12
	ooColCount        = 13
)

type OptOutResult struct {
	NPI              string
	FirstName        string
	LastName         string
	Specialty        string
	EffectiveDate    string
	EndDate          string
	Address1         string
	Address2         string
	City             string
	State            string
	Zip              string
	EligToOrderRefer bool
	LastUpdated      string
}

func FetchOptOut(npi string) (*OptOutResult, error) {
	endpoint := fmt.Sprintf(
		"https://data.cms.gov/data-api/v1/dataset/%s/data-viewer?size=5&offset=0&keyword=%s",
		optOutDatasetID,
		url.QueryEscape(npi),
	)

	resp, err := httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("CMS Opt-Out request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("CMS Opt-Out returned HTTP %d", resp.StatusCode)
	}

	var result cmsDataViewerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("CMS Opt-Out parse error: %w", err)
	}

	if len(result.Data) == 0 {
		return nil, nil
	}

	row := findRowByNPI(result.Data, npi, ooColNPI)
	if row == nil {
		return nil, nil
	}

	if len(row) < ooColCount {
		return nil, fmt.Errorf("Opt-Out row has unexpected column count: %d", len(row))
	}

	return &OptOutResult{
		NPI:              row[ooColNPI],
		FirstName:        row[ooColFirstName],
		LastName:         row[ooColLastName],
		Specialty:        row[ooColSpecialty],
		EffectiveDate:    row[ooColEffDate],
		EndDate:          row[ooColEndDate],
		Address1:         row[ooColAddress1],
		Address2:         row[ooColAddress2],
		City:             row[ooColCity],
		State:            row[ooColState],
		Zip:              row[ooColZip],
		EligToOrderRefer: row[ooColEligOrderRef] == "Y",
		LastUpdated:      row[ooColLastUpdated],
	}, nil
}
