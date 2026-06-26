package sources

import (
	"fmt"
	"sync"
)

//

type ProviderRecord struct {
	NPI string

	NPPES *NPPESResult

	Enrollment *EnrollmentResult
	OrderRefer *OrderReferResult
	OptOut     *OptOutResult

	ProPublica *ProPublicaResult

	Sunbiz *SunbizResult

	Errors []SourceError
}

type SourceError struct {
	Source string
	Err    error
}

func (se SourceError) Error() string {
	return fmt.Sprintf("%s: %v", se.Source, se.Err)
}

//

//

func Lookup(npi string) (*ProviderRecord, error) {

	nppes, err := FetchByNPI(npi)
	if err != nil {
		return nil, fmt.Errorf("NPPES lookup failed: %w", err)
	}
	if nppes == nil {
		return nil, fmt.Errorf("no provider found for NPI %s", npi)
	}

	record := &ProviderRecord{
		NPI:   npi,
		NPPES: nppes,
	}

	var mu sync.Mutex
	var wg sync.WaitGroup

	type secondaryFetch struct {
		name string
		fn   func(string) error
	}

	sunbizName := ""
	sunbizAddr := ""
	if nppes.EnumerationType == "NPI-2" {
		sunbizName = nppes.Basic.OrganizationName
	}
	if addr := nppes.LocationAddress(); addr != nil {
		sunbizAddr = addr.Address1

		if sunbizName == "" && nppes.Basic.LastName != "" {
			sunbizName = nppes.Basic.LastName
		}
	}

	secondaries := []secondaryFetch{
		{
			name: "CMS Medicare Enrollment",
			fn: func(n string) error {
				res, err := FetchEnrollment(n)
				if err != nil {
					return err
				}
				record.Enrollment = res
				return nil
			},
		},
		{
			name: "PECOS Order & Refer",
			fn: func(n string) error {
				res, err := FetchOrderRefer(n)
				if err != nil {
					return err
				}
				record.OrderRefer = res
				return nil
			},
		},
		{
			name: "CMS Opt-Out Registry",
			fn: func(n string) error {
				res, err := FetchOptOut(n)
				if err != nil {
					return err
				}
				record.OptOut = res
				return nil
			},
		},
		{
			name: "ProPublica Doctors API",
			fn: func(n string) error {
				res, err := FetchProPublica(n)
				if err != nil {
					return err
				}
				record.ProPublica = res
				return nil
			},
		},
		{

			name: "Sunbiz Entity Search",
			fn: func(_ string) error {
				res, err := FetchSunbiz(sunbizName, sunbizAddr)
				if err != nil {
					return err
				}
				record.Sunbiz = res
				return nil
			},
		},
	}

	for _, s := range secondaries {
		wg.Add(1)
		go func(s secondaryFetch) {
			defer wg.Done()
			if err := s.fn(npi); err != nil {
				mu.Lock()
				record.Errors = append(record.Errors, SourceError{Source: s.name, Err: err})
				mu.Unlock()
			}
		}(s)
	}

	wg.Wait()
	return record, nil
}

func (r *ProviderRecord) IsOptedOut() bool {
	return r.OptOut != nil
}

func (r *ProviderRecord) IsEnrolled() bool {
	return r.Enrollment != nil
}

func (r *ProviderRecord) CanOrderAndRefer() bool {
	return r.OrderRefer != nil
}

func (r *ProviderRecord) HasErrors() bool {
	return len(r.Errors) > 0
}
