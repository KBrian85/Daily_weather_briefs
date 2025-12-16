package weather

import "time"

// Forecast represents a simplified daily forecast for tomorrow.
type Forecast struct {
	City          string
	Lat           float64
	Lon           float64
	Date          time.Time
	TempMinC      float64
	TempMaxC      float64
	PrecipProbPct float64
	WindKph       float64
	Condition     string
	Source        string
	RetrievedAt   time.Time
}

type Provider interface {
	Tomorrow(city string) (Forecast, error)
}
