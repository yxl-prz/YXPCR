package sources

import (
	"fmt"
)

//

//

//

//

type SunbizEntity struct {
	EntityName     string
	DocumentNumber string
	EIN            string
	Status         string
}

type SunbizResult struct {
	NameMatches    []SunbizEntity
	AddressMatches []SunbizEntity
	Unavailable    bool
	UnavailableMsg string
}

//

//

//

func FetchSunbiz(triggerName, triggerAddr string) (*SunbizResult, error) {
	if triggerName == "" && triggerAddr == "" {
		return nil, nil
	}

	return &SunbizResult{
		Unavailable: true,
		UnavailableMsg: fmt.Sprintf(
			"Sunbiz is protected by Cloudflare and cannot be accessed programmatically. "+
				"Search manually at https://search.sunbiz.org for %q.",
			triggerName,
		),
	}, nil
}
