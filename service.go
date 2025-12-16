package brief

import (
	"fmt"
	"strings"
	"time"

	"weather-brief/internal/weather"
)

type Service struct {
	Weather weather.Provider
	Enhance Enhancer
}

func (s Service) Generate(city string, prefs Preferences) (Result, error) {
	if s.Weather == nil {
		return Result{}, fmt.Errorf("weather provider not set")
	}
	if s.Enhance == nil {
		s.Enhance = NoopEnhancer{}
	}

	fc, err := s.Weather.Tomorrow(city)
	if err != nil {
		return Result{}, err
	}

	rawText, md := buildRuleBrief(fc, prefs)

	res := Result{
		Text:     rawText,
		Markdown: md,
		Forecast: fc,
	}

	enhanced, err := s.Enhance.Enhance(res, prefs)
	if err != nil {
		return res, nil
	}

	return enhanced, nil
}

func buildRuleBrief(fc weather.Forecast, prefs Preferences) (string, string) {
	title := fmt.Sprintf("Daily Weather Brief — %s", fc.City)
	dateStr := fc.Date.Format("Mon, 02 Jan 2006")

	bullets := []string{
		fmt.Sprintf("Date: %s", dateStr),
		fmt.Sprintf("Conditions: %s", sentenceCase(fc.Condition)),
		fmt.Sprintf("Temperature: %.0f–%.0f°C", fc.TempMinC, fc.TempMaxC),
		fmt.Sprintf("Rain chance (max): %.0f%%", fc.PrecipProbPct),
		fmt.Sprintf("Wind (max): %.0f kph", fc.WindKph),
	}

	recs := buildRecommendations(fc, prefs)

	var sb strings.Builder
	sb.WriteString(title + "
")
	for _, b := range bullets {
		sb.WriteString("- " + b + "
")
	}
	for _, r := range recs {
		sb.WriteString("- " + r + "
")
	}
	sb.WriteString(fmt.Sprintf("- Source: %s
", fc.Source))

	var md strings.Builder
	md.WriteString("# " + title + "

")
	md.WriteString(fmt.Sprintf("_Generated: %s • Source: %s_

", time.Now().Format(time.RFC1123), fc.Source))
	md.WriteString("## Forecast for tomorrow
")
	for _, b := range bullets {
		md.WriteString("- " + b + "
")
	}
	if len(recs) > 0 {
		md.WriteString("
## Recommendations
")
		for _, r := range recs {
			md.WriteString("- " + r + "
")
		}
	}
	md.WriteString("
## Notes
")
	md.WriteString("- This tool summarizes an existing forecast; it does not generate a new meteorological model prediction.
")
	md.WriteString("- Verify with official local alerts for severe conditions.
")

	return sb.String(), md.String()
}

func buildRecommendations(fc weather.Forecast, prefs Preferences) []string {
	var recs []string

	if fc.PrecipProbPct >= 50 {
		recs = append(recs, "Carry an umbrella or light rain jacket.")
	} else if fc.PrecipProbPct >= 25 {
		recs = append(recs, "Consider a compact umbrella just in case.")
	}

	switch strings.ToLower(prefs.Sensitivity) {
	case "cold":
		if fc.TempMinC <= 18 {
			recs = append(recs, "Bring a light sweater for the cooler morning/evening.")
		}
	case "heat":
		if fc.TempMaxC >= 30 {
			recs = append(recs, "Hydrate well and wear breathable clothing.")
		}
	default:
		if fc.TempMaxC >= 29 {
			recs = append(recs, "Light layers should keep you comfortable.")
		}
	}

	if fc.WindKph >= 30 {
		recs = append(recs, "Expect gusty conditions; secure loose items.")
	}

	switch strings.ToLower(prefs.Commute) {
	case "motorbike":
		if fc.PrecipProbPct >= 40 {
			recs = append(recs, "Riding note: consider waterproof gear and reduced speed on wet roads.")
		}
	case "walk":
		if fc.PrecipProbPct >= 40 {
			recs = append(recs, "Walking note: wear water-resistant shoes if possible.")
		}
	case "public":
		if fc.PrecipProbPct >= 40 {
			recs = append(recs, "Public transit note: allow extra time for delays during rain.")
		}
	case "drive":
		if fc.PrecipProbPct >= 40 {
			recs = append(recs, "Driving note: watch for reduced visibility and slippery roads.")
		}
	}

	return recs
}

func sentenceCase(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
