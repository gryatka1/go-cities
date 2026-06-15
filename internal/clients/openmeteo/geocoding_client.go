package openmeteo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type GeocodingClient struct {
	baseURL string
}

func NewGeocodingClient(baseURL string) *GeocodingClient {
	return &GeocodingClient{baseURL: baseURL}
}

type SearchParams struct {
	Name        string
	CountryCode string
}

type geocodingResponse struct {
	Results []geocodingResult `json:"results"`
}

type geocodingResult struct {
	Id        int     `json:"id"`
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	Region    string  `json:"admin1"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
}

func (gc *GeocodingClient) SearchCities(ctx context.Context, searchParams SearchParams) ([]geocodingResult, error) {
	link, err := url.Parse(gc.baseURL)

	if err != nil || link == nil {
		return nil, err
	}

	query := link.Query()

	query.Set("language", "en")
	query.Set("format", "json")
	query.Set("name", searchParams.Name)
	if searchParams.CountryCode != "" {
		query.Set("countryCode", searchParams.CountryCode)
	}

	link.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, link.String(), nil)

	if err != nil {
		return nil, err
	}

	response, err := http.DefaultClient.Do(request)

	if err != nil {
		return nil, fmt.Errorf("geocoding request: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geocoding api: status %d", response.StatusCode)
	}

	var body geocodingResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode geocoding response: %w", err)
	}

	return body.Results, nil
}

func (gc *GeocodingClient) GetCityInfo(ctx context.Context, id int) {
}
