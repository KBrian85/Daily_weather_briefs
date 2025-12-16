package brief

import (
	"encoding/csv"
	"os"
	"strconv"
	"time"
)

func AppendCSV(path string, res Result, prefs Preferences) error {
	_, err := os.Stat(path)
	notExists := os.IsNotExist(err)

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	if notExists {
		header := []string{
			"date",
			"city",
			"temp_min_c",
			"temp_max_c",
			"rain_probability_pct",
			"wind_kph",
			"condition",
			"source",
			"retrieved_at",
			"commute",
			"sensitivity",
			"tone",
		}
		if err := w.Write(header); err != nil {
			return err
		}
	}

	row := []string{
		res.Forecast.Date.Format("2006-01-02"),
		res.Forecast.City,
		formatFloat(res.Forecast.TempMinC),
		formatFloat(res.Forecast.TempMaxC),
		formatFloat(res.Forecast.PrecipProbPct),
		formatFloat(res.Forecast.WindKph),
		res.Forecast.Condition,
		res.Forecast.Source,
		time.Now().Format(time.RFC3339),
		prefs.Commute,
		prefs.Sensitivity,
		prefs.Tone,
	}
	return w.Write(row)
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64)
}
