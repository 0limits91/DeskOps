package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// weather: meteo attuale da Open-Meteo (gratuito, senza chiave). Si attiva solo se nelle
// impostazioni ci sono latitudine e longitudine: senza, nessuna richiesta esce dal PC.
type weather struct {
	mu   sync.Mutex
	temp float64
	code int
	ok   bool
	stop chan struct{} // chiude il ciclo precedente quando cambia la posizione
}

func (w *weather) get() (temp float64, code int, ok bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.temp, w.code, w.ok
}

func (w *weather) start(lat, lon float64) {
	if w.stop != nil {
		close(w.stop)
	}
	stop := make(chan struct{})
	w.stop = stop
	go func() {
		url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%.2f&longitude=%.2f&current=temperature_2m,weather_code", lat, lon)
		cl := &http.Client{Timeout: 15 * time.Second}
		for {
			var r struct {
				Current struct {
					Temp float64 `json:"temperature_2m"`
					Code int     `json:"weather_code"`
				} `json:"current"`
			}
			if resp, err := cl.Get(url); err == nil {
				if resp.StatusCode == 200 && json.NewDecoder(resp.Body).Decode(&r) == nil {
					w.mu.Lock()
					w.temp, w.code, w.ok = r.Current.Temp, r.Current.Code, true
					w.mu.Unlock()
				}
				resp.Body.Close()
			}
			select {
			case <-stop:
				return
			case <-time.After(30 * time.Minute):
			}
		}
	}()
}

// wear: cosa indossa in base a stagione e meteo.
type wear struct {
	hat               int // 0 niente, 1 berretto di lana, 2 cappello di Babbo Natale, 3 cappellino
	scarf, shades     bool
	umbrella, snowing bool
	cold              bool // fa freddo: ogni tanto trema
}

const (
	hatNone = iota
	hatBeanie
	hatSanta
	hatCap
	hatParty  // compleanno
	hatWitch  // Halloween
	hatHelmet // casco da pompiere (guardaroba)
)

// days: ricorrenze del calendario.
type days struct {
	birthday, halloween, newYear, fridayPM bool
}

// calendarFor: birthday è "MM-GG" (vuoto = non impostato).
func calendarFor(now time.Time, birthday string) days {
	m, d, h := now.Month(), now.Day(), now.Hour()
	return days{
		birthday:  birthday != "" && now.Format("01-02") == birthday,
		halloween: m == time.October && d == 31,
		newYear:   (m == time.December && d == 31 && h >= 23) || (m == time.January && d == 1 && h < 1),
		fridayPM:  now.Weekday() == time.Friday && h >= 15,
	}
}

// rain e snow: codici WMO usati da Open-Meteo.
func isRain(code int) bool {
	return (code >= 51 && code <= 67) || (code >= 80 && code <= 82) || code >= 95
}
func isSnow(code int) bool { return (code >= 71 && code <= 77) || code == 85 || code == 86 }

func wearFor(now time.Time, temp float64, code int, ok bool, birthday string) wear {
	var w wear
	m, d := now.Month(), now.Day()
	winter := m == time.December || m == time.January || m == time.February
	summer := m >= time.June && m <= time.August
	if ok { // il meteo vero vince sulla stagione
		winter, summer = temp < 6, temp > 27
		w.umbrella, w.snowing = isRain(code), isSnow(code)
		winter = winter || w.snowing
	}
	if winter {
		w.hat, w.scarf, w.cold = hatBeanie, true, true
	}
	if summer && !w.umbrella {
		w.hat, w.shades = hatCap, true
	}
	if (m == time.December && d >= 8) || (m == time.January && d <= 6) {
		w.hat = hatSanta // periodo natalizio
	}
	switch cal := calendarFor(now, birthday); {
	case cal.birthday:
		w.hat = hatParty
	case cal.halloween:
		w.hat = hatWitch
	}
	return w
}
