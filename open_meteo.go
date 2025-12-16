package weather

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type OpenMeteoConfig struct {
	Timeout time.Duration
}

type OpenMeteoProvider struct {
	client *http.Client
}

func NewOpenMeteoProvider(cfg OpenMeteoConfig) *OpenMeteoProvider {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	return &OpenMeteoProvider{
		client: &http.Client{Timeout: timeout},
	}
}

func (p *OpenMeteoProvider) Tomorrow(city string) (Forecast, error) {
	city = strings.TrimSpace(city)
	if city == "" {
		return Forecast{}, errors.New("city is empty")
	}

	lat, lon, resolvedName, err := p.geocode(city)
	if err != nil {
		return Forecast{}, fmt.Errorf("geocoding failed: %w", err)
	}

	u := url.URL{
		Scheme: "https",
		Host:   "api.open-meteo.com",
		Path:   "/v1/forecast",
	}
	q := u.Query()
	q.Set("latitude", fmt.Sprintf("%.4f", lat))
	q.Set("longitude", fmt.Sprintf("%.4f", lon))
	q.Set("daily", "temperature_2m_max,temperature_2m_min,precipitation_probability_max,windspeed_10m_max,weathercode")
	q.Set("forecast_days", "2")
	q.Set("timezone", "auto")
	u.RawQuery = q.Encode()

	resp, err := p.client.Get(u.String())
	if err != nil {
		return Forecast{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return Forecast{}, fmt.Errorf("open-meteo forecast status %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}

	var fr forecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&fr); err != nil {
		return Forecast{}, err
	}

	if len(fr.Daily.Time) < 2 ||
		len(fr.Daily.TempMax) < 2 ||
		len(fr.Daily.TempMin) < 2 ||
		len(fr.Daily.PrecipProbMax) < 2 ||
		len(fr.Daily.WindMax) < 2 ||
		len(fr.Daily.WeatherCode) < 2 {
		return Forecast{}, errors.New("unexpected forecast shape (need at least 2 daily entries)")
	}

	tomorrowDate, err := time.Parse("2006-01-02", fr.Daily.Time[1])
	if err != nil {
		return Forecast{}, fmt.Errorf("date parse error: %w", err)
	}

	cond := decodeWeatherCode(fr.Daily.WeatherCode[1])

	return Forecast{
		City:          resolvedName,
		Lat:           lat,
		Lon:           lon,
		Date:          tomorrowDate,
		TempMinC:      fr.Daily.TempMin[1],
		TempMaxC:      fr.Daily.TempMax[1],
		PrecipProbPct: fr.Daily.PrecipProbMax[1],
		WindKph:       fr.Daily.WindMax[1],
		Condition:     cond,
		Source:        "Open-Meteo",
		RetrievedAt:   time.Now(),
	}, nil
}

func (p *OpenMeteoProvider) geocode(city string) (lat float64, lon float64, name string, err error) {
	u := url.URL{
		Scheme: "https",
		Host:   "geocoding-api.open-meteo.com",
		Path:   "/v1/search",
	}
	q := u.Query()
	q.Set("name", city)
	q.Set("count", "1")
	q.Set("language", "en")
	q.Set("format", "json")
	u.RawQuery = q.Encode()

	resp, err := p.client.Get(u.String())
	if err != nil {
		return 0, 0, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return 0, 0, "", fmt.Errorf("open-meteo geocoding status %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}

	var gr geocodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&gr); err != nil {
		return 0, 0, "", err
	}
	if len(gr.Results) == 0 {
		return 0, 0, "", fmt.Errorf("no results for city %q", city)
	}

	r := gr.Results[0]
	nameParts := []string{r.Name}
	if r.Admin1 != "" {
		nameParts = append(nameParts, r.Admin1)
	}
	if r.Country != "" {
		nameParts = append(nameParts, r.Country)
	}

	return r.Latitude, r.Longitude, strings.Join(nameParts, ", "), nil
}

type geocodeResponse struct {
	Results []struct {
		Name      string  `json:"name"`
		Admin1    string  `json:"admin1"`
		Country   string  `json:"country"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"results"`
}

type forecastResponse struct {
	Daily struct {
		Time          []string  `json:"time"`
		TempMax       []float64 `json:"temperature_2m_max"`
		TempMin       []float64 `json:"temperature_2m_min"`
		PrecipProbMax []float64 `json:"precipitation_probability_max"`
		WindMax       []float64 `json:"windspeed_10m_max"`
		WeatherCode   []int     `json:"weathercode"`
	} `json:"daily"`
}

func decodeWeatherCode(code int) string {
	switch {
	case code == 0:
		return "clear sky"
	case code == 1 || code == 2:
		return "mostly clear"
	case code == 3:
		return "overcast"
	case code == 45 || code == 48:
		return "fog"
	case code >= 51 && code <= 57:
		return "drizzle"
	case code >= 61 && code <= 67:
		return "rain"
	case code >= 71 && code <= 77:
		return "snow"
	case code >= 80 && code <= 82:
		return "rain showers"
	case code >= 95 && code <= 99:
		return "thunderstorms"
	default:
		return "conditions code " + strconv.Itoa(code)
	}
}
