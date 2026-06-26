package sources

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

//

//

//

//

type ProPublicaResult struct {
	Name         string
	NPI          string
	EntityType   string
	Specialty    string
	PaymentCount int
	TotalAmount  float64
	Flags        []string
	RawSections  map[string]string
}

type propublicaDoctorResponse struct {
	Status  string             `json:"status"`
	Results []propublicaDoctor `json:"results"`
}

type propublicaDoctor struct {
	NPI          string   `json:"npi"`
	Name         string   `json:"name"`
	EntityType   string   `json:"entity_type"`
	Specialty    string   `json:"specialty"`
	PaymentCount int      `json:"payment_count"`
	TotalAmount  float64  `json:"total_amount"`
	Flags        []string `json:"flags"`
}

func propublicaAPIKey() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("could not locate OS config dir: %w", err)
	}

	keyPath := filepath.Join(configDir, "yxpcr", "propublica_api_key.txt")
	bytes, err := os.ReadFile(keyPath)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("reading ProPublica key from %s: %w", keyPath, err)
	}

	return strings.TrimSpace(string(bytes)), nil
}

//

func FetchProPublica(npi string) (*ProPublicaResult, error) {
	key, err := propublicaAPIKey()
	if err != nil {

		return nil, fmt.Errorf("ProPublica key error: %w", err)
	}
	if key == "" {

		return nil, nil
	}

	endpoint := fmt.Sprintf(
		"https://api.propublica.org/doctors/v2/doctors/%s.json",
		url.PathEscape(npi),
	)

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("ProPublica request build failed: %w", err)
	}
	req.Header.Set("X-API-Key", key)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ProPublica request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ProPublica returned HTTP %d", resp.StatusCode)
	}

	var result propublicaDoctorResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("ProPublica response parse error: %w", err)
	}

	if len(result.Results) == 0 {
		return nil, nil
	}

	d := result.Results[0]
	return &ProPublicaResult{
		Name:         d.Name,
		NPI:          d.NPI,
		EntityType:   d.EntityType,
		Specialty:    d.Specialty,
		PaymentCount: d.PaymentCount,
		TotalAmount:  d.TotalAmount,
		Flags:        d.Flags,
		RawSections:  map[string]string{},
	}, nil
}

func IsProPublicaConfigured() bool {
	key, err := propublicaAPIKey()
	return err == nil && key != ""
}
