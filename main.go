package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"weather-brief/internal/brief"
	"weather-brief/internal/llm"
	"weather-brief/internal/weather"
)

type PageData struct {
	Title       string
	Error       string
	City        string
	Commute     string
	Sensitivity string
	Tone        string
	Result      string
}

var homeTmpl = template.Must(template.New("home").Parse(`
<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>{{.Title}}</title>
  <style>
    body { font-family: system-ui, Arial; max-width: 900px; margin: 40px auto; padding: 0 16px; }
    .card { border: 1px solid #ddd; border-radius: 10px; padding: 16px; }
    label { display:block; margin-top: 10px; font-weight: 600; }
    input, select { width: 100%; padding: 10px; margin-top: 6px; }
    button { margin-top: 14px; padding: 10px 14px; cursor:pointer; }
    pre { white-space: pre-wrap; background:#f6f8fa; padding: 14px; border-radius: 8px; }
    .err { color: #b00020; font-weight: 600; }
    .row { display:grid; grid-template-columns: 1fr 1fr 1fr; gap: 12px; }
    @media (max-width: 800px) { .row { grid-template-columns: 1fr; } }
  </style>
</head>
<body>
  <h1>{{.Title}}</h1>

  <div class="card">
    {{if .Error}}<div class="err">{{.Error}}</div>{{end}}
    <form method="POST" action="/brief">
      <label>City</label>
      <input name="city" placeholder="e.g., Nairobi" value="{{.City}}" required />

      <div class="row">
        <div>
          <label>Commute</label>
          <select name="commute">
            <option value="walk" {{if eq .Commute "walk"}}selected{{end}}>walk</option>
            <option value="drive" {{if eq .Commute "drive"}}selected{{end}}>drive</option>
            <option value="motorbike" {{if eq .Commute "motorbike"}}selected{{end}}>motorbike</option>
            <option value="public" {{if eq .Commute "public"}}selected{{end}}>public</option>
          </select>
        </div>

        <div>
          <label>Sensitivity</label>
          <select name="sensitivity">
            <option value="normal" {{if eq .Sensitivity "normal"}}selected{{end}}>normal</option>
            <option value="cold" {{if eq .Sensitivity "cold"}}selected{{end}}>cold</option>
            <option value="heat" {{if eq .Sensitivity "heat"}}selected{{end}}>heat</option>
          </select>
        </div>

        <div>
          <label>Tone</label>
          <select name="tone">
            <option value="concise" {{if eq .Tone "concise"}}selected{{end}}>concise</option>
            <option value="friendly" {{if eq .Tone "friendly"}}selected{{end}}>friendly</option>
            <option value="professional" {{if eq .Tone "professional"}}selected{{end}}>professional</option>
          </select>
        </div>
      </div>

      <button type="submit">Generate Brief</button>
    </form>
  </div>

  {{if .Result}}
    <h2>Result</h2>
    <pre>{{.Result}}</pre>
  {{end}}
</body>
</html>
`))

func main() {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	var provider weather.Provider
	if os.Getenv("BRIEF_USE_MOCK") == "1" {
		provider = weather.NewMockProvider()
	} else {
		provider = weather.NewOpenMeteoProvider(weather.OpenMeteoConfig{Timeout: 10 * time.Second})
	}

	var enhancer brief.Enhancer = brief.NoopEnhancer{}
	if os.Getenv("BRIEF_USE_LLM") == "1" {
		c, err := llm.NewFromEnv()
		if err != nil {
			log.Printf("LLM disabled (env/config error): %v", err)
		} else {
			enhancer = brief.LLMEnhancer{Client: c}
		}
	}

	svc := brief.Service{Weather: provider, Enhance: enhancer}

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data := PageData{
			Title:       "Personal Daily Weather Brief",
			Commute:     "walk",
			Sensitivity: "normal",
			Tone:        "concise",
		}
		_ = homeTmpl.Execute(w, data)
	})

	http.HandleFunc("/brief", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = homeTmpl.Execute(w, PageData{Title: "Personal Daily Weather Brief", Error: "Invalid form submission."})
			return
		}

		city := strings.TrimSpace(r.FormValue("city"))
		prefs := brief.Preferences{
			Commute:     strings.TrimSpace(r.FormValue("commute")),
			Sensitivity: strings.TrimSpace(r.FormValue("sensitivity")),
			Tone:        strings.TrimSpace(r.FormValue("tone")),
		}

		data := PageData{
			Title:       "Personal Daily Weather Brief",
			City:        city,
			Commute:     prefs.Commute,
			Sensitivity: prefs.Sensitivity,
			Tone:        prefs.Tone,
		}

		if city == "" {
			data.Error = "City is required."
			_ = homeTmpl.Execute(w, data)
			return
		}

		res, err := svc.Generate(city, prefs)
		if err != nil {
			data.Error = fmt.Sprintf("Failed to generate brief: %v", err)
			_ = homeTmpl.Execute(w, data)
			return
		}

		data.Result = res.Text
		_ = homeTmpl.Execute(w, data)
	})

	addr := "0.0.0.0:" + port
	log.Printf("Web app running on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
