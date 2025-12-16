package brief

import (
	"encoding/json"
	"fmt"

	"weather-brief/internal/llm"
)

type NoopEnhancer struct{}

func (NoopEnhancer) Enhance(raw Result, prefs Preferences) (Result, error) {
	return raw, nil
}

type LLMEnhancer struct {
	Client *llm.Client
}

func (e LLMEnhancer) Enhance(raw Result, prefs Preferences) (Result, error) {
	if e.Client == nil {
		return raw, nil
	}

	payload := map[string]any{
		"city": raw.Forecast.City,
		"date": raw.Forecast.Date.Format("2006-01-02"),
		"tomorrow": map[string]any{
			"temp_min_c":           raw.Forecast.TempMinC,
			"temp_max_c":           raw.Forecast.TempMaxC,
			"rain_probability_pct": raw.Forecast.PrecipProbPct,
			"wind_kph":             raw.Forecast.WindKph,
			"condition":            raw.Forecast.Condition,
			"source":               raw.Forecast.Source,
		},
		"preferences": map[string]any{
			"commute":     prefs.Commute,
			"sensitivity": prefs.Sensitivity,
			"tone":        prefs.Tone,
		},
		"rules": []string{
			"Use ONLY the JSON input. Do not invent numbers or conditions.",
			"Return 5–7 bullet points plus one short closing line.",
		},
	}

	b, _ := json.Marshal(payload)

	prompt := fmt.Sprintf(
		"You are a helpful workplace assistant. Use ONLY the JSON input below to write a personal daily weather brief.

JSON:
%s",
		string(b),
	)

	text, err := e.Client.Generate(prompt)
	if err != nil {
		return raw, err
	}

	raw.Text = text
	return raw, nil
}
