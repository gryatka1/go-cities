package openmeteo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

type OpenmeteoClient struct {
	baseURL string
}

func NewOpenmeteoClient(baseURL string) *OpenmeteoClient {
	return &OpenmeteoClient{baseURL: baseURL}
}

type WeatherForecastRequest struct {
	Latitude  float64
	Longitude float64
}

type weatherForecastResponse struct {
	Results []weatherForecastResult `json:"hourly"`
}

type weatherForecastResult struct {
	Time        []string  `json:"time"`
	Temperature []float64 `json:"temperature_2m"`
}

func (gc *OpenmeteoClient) WeatherForecast(ctx context.Context, weatherForecastRequest WeatherForecastRequest) (weatherForecastResult, error) {
	link, err := url.Parse(gc.baseURL)

	if err != nil || link == nil {
		return weatherForecastResult{}, err
	}

	query := link.Query()

	query.Set("latitude", strconv.FormatFloat(weatherForecastRequest.Latitude, 'f', -1, 64))
	query.Set("longitude", strconv.FormatFloat(weatherForecastRequest.Longitude, 'f', -1, 64))
	query.Set("hourly", "temperature_2m")
	query.Set("timezone", "auto")
	query.Set("forecast_days", "1")

	link.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, link.String(), nil)

	if err != nil {
		return weatherForecastResult{}, err
	}

	response, err := http.DefaultClient.Do(request)

	if err != nil {
		return weatherForecastResult{}, fmt.Errorf("weather forecast request: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return weatherForecastResult{}, fmt.Errorf("weather forecast api: status %d", response.StatusCode)
	}

	var body weatherForecastResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		return weatherForecastResult{}, fmt.Errorf("decode weather forecast response: %w", err)
	}

	return body.Results[0], nil
}
