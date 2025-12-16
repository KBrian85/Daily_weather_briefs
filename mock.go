package weather

import "time"

// MockProvider returns stable demo data so the capstone can be shown offline.
type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (m *MockProvider) Tomorrow(city string) (Forecast, error) {
	tomorrow := time.Now().Add(24 * time.Hour)
	return Forecast{
		City:          city,
		Lat:           -1.2864,
		Lon:           36.8172,
		Date:          time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 0, 0, 0, 0, time.Local),
		TempMinC:      19,
		TempMaxC:      27,
		PrecipProbPct: 55,
		WindKph:       18,
		Condition:     "partly cloudy",
		Source:        "MockProvider",
		RetrievedAt:   time.Now(),
	}, nil
}
