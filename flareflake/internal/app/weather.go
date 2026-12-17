package app

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // the image is distroless and has no zoneinfo files
)

// Checked against the operational file on 2026-12-03: the newest DATETIME was
// 09:00 while UTC was 09:28 and Europe/Riga was 11:28, so DATETIME is UTC.
// SNOWA and HSNOW are centimetres (meteo_parametri.csv).
const (
	stationID = "RIGASLU"
	lat       = "56.9548"
	lon       = "24.1047"

	operationalCSV = "https://data.gov.lv/dati/dataset/40d80be5-0c09-47c4-80f3-fad4bec19f33/resource/17460efb-ae99-4d1d-8144-1068f184b05f/download/meteo_operativie_dati.csv"
	archiveCSV     = "https://data.gov.lv/dati/dataset/40d80be5-0c09-47c4-80f3-fad4bec19f33/resource/339f73e4-20cf-4cea-be65-dcfd4b3b742c/download/meteo_arhiva_dati_fakt.csv"

	archiveMeteo  = "https://archive-api.open-meteo.com/v1/archive"
	forecastMeteo = "https://api.open-meteo.com/v1/forecast"

	// archiveCSV is about 160 MB; the cap leaves room for it to grow.
	maxCSV  = 200 << 20
	maxJSON = 1 << 20
)

// Snow reads the official station and the Open-Meteo cross-check for the
// calendar date of resolveAt in Europe/Riga.
type Snow interface {
	Observe(ctx context.Context, resolveAt uint64) (Observation, error)
}

// Observation is the depth the TEE signs. OpenMeteoMm is -1 when that source
// is missing. LVĢMC decides the outcome either way.
type Observation struct {
	LVGMCMm     int32
	OpenMeteoMm int32
}

type endpoints struct {
	operational   string
	archive       string
	archiveMeteo  string
	forecastMeteo string
}

var productionEndpoints = endpoints{
	operational:   operationalCSV,
	archive:       archiveCSV,
	archiveMeteo:  archiveMeteo,
	forecastMeteo: forecastMeteo,
}

// LiveSnow fetches the sources over TLS. It follows no redirect.
type LiveSnow struct {
	client *http.Client
	urls   endpoints
}

// NewClient is the sources' client over base. A nil base uses DefaultTransport.
func NewClient(base http.RoundTripper) *http.Client {
	if base == nil {
		base = http.DefaultTransport
	}
	return &http.Client{
		Transport:     base,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// NewLiveSnow reads the production URLs, which are part of the attested image.
func NewLiveSnow(client *http.Client) *LiveSnow {
	return &LiveSnow{client: client, urls: productionEndpoints}
}

func (s *LiveSnow) Observe(ctx context.Context, resolveAt uint64) (Observation, error) {
	target, from, to := window(resolveAt)
	rows, err := s.station(ctx, s.urls.operational, from, to)
	if err != nil {
		return Observation{}, err
	}
	mm, ok := choose(rows, target, from, to)
	if !ok {
		rows, err = s.station(ctx, s.urls.archive, from, to)
		if err != nil {
			return Observation{}, err
		}
		mm, ok = choose(rows, target, from, to)
	}
	if !ok {
		return Observation{}, errors.New("no RIGASLU snow reading in the window")
	}
	openMm := int32(-1)
	if v, ok, err := s.openMeteo(ctx, target); err != nil {
		return Observation{}, err
	} else if ok {
		openMm = v
	}
	return Observation{LVGMCMm: mm, OpenMeteoMm: openMm}, nil
}

func (s *LiveSnow) station(ctx context.Context, rawURL string, from, to time.Time) ([]reading, error) {
	body, err := s.get(ctx, rawURL, maxCSV)
	if err != nil {
		return nil, err
	}
	defer func() { _ = body.Close() }()
	return parseLVGMC(body, from, to)
}

func (s *LiveSnow) openMeteo(ctx context.Context, target time.Time) (int32, bool, error) {
	day := target.In(riga).Format("2006-01-02")
	for _, base := range []string{s.urls.forecastMeteo, s.urls.archiveMeteo} {
		u, err := meteoURL(base, day)
		if err != nil {
			return 0, false, err
		}
		body, err := s.get(ctx, u, maxJSON)
		if err != nil {
			continue
		}
		mm, ok, err := parseOpenMeteo(body, target)
		if cerr := body.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return 0, false, err
		}
		if ok {
			return mm, true, nil
		}
	}
	return 0, false, nil
}

func (s *LiveSnow) get(ctx context.Context, rawURL string, limit int64) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "flareflake/0.1")
	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		_ = res.Body.Close()
		return nil, fmt.Errorf("status %d", res.StatusCode)
	}
	return &limited{ReadCloser: res.Body, left: limit}, nil
}

type limited struct {
	io.ReadCloser
	left int64
	over bool
}

func (l *limited) Read(p []byte) (int, error) {
	if l.left <= 0 {
		l.over = true
		return 0, errors.New("answer over the limit")
	}
	if int64(len(p)) > l.left {
		p = p[:l.left]
	}
	n, err := l.ReadCloser.Read(p)
	l.left -= int64(n)
	return n, err
}

func meteoURL(base, day string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("latitude", lat)
	q.Set("longitude", lon)
	q.Set("hourly", "snow_depth")
	q.Set("timezone", "Europe/Riga")
	q.Set("start_date", day)
	q.Set("end_date", day)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

var riga = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Riga")
	if err != nil {
		panic(err)
	}
	return loc
}()

// window is 08:00 Europe/Riga on the calendar date of resolveAt, and the
// fallback span 06:00–10:00 inclusive. resolveAt itself is only the date.
func window(resolveAt uint64) (target, from, to time.Time) {
	t := time.Unix(int64(resolveAt), 0).In(riga)
	y, m, d := t.Date()
	target = time.Date(y, m, d, 8, 0, 0, 0, riga)
	from = time.Date(y, m, d, 6, 0, 0, 0, riga)
	to = time.Date(y, m, d, 10, 0, 0, 0, riga)
	return target, from, to
}

type reading struct {
	at   time.Time
	kind string
	mm   int32
}

func parseLVGMC(r io.Reader, from, to time.Time) ([]reading, error) {
	cr := csv.NewReader(bufio.NewReader(r))
	cr.ReuseRecord = true
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, err
	}
	col, err := columns(header)
	if err != nil {
		return nil, err
	}
	var out []reading
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if col.station >= len(rec) || col.abbr >= len(rec) || col.when >= len(rec) || col.value >= len(rec) {
			continue
		}
		if rec[col.station] != stationID {
			continue
		}
		kind := rec[col.abbr]
		if kind != "SNOWA" && kind != "HSNOW" {
			continue
		}
		at, err := time.ParseInLocation("2006.01.02 15:04:05", rec[col.when], time.UTC)
		if err != nil {
			continue
		}
		if at.Before(from) || at.After(to) {
			continue
		}
		mm, err := centimetresToMm(rec[col.value])
		if err != nil {
			continue
		}
		out = append(out, reading{at: at, kind: kind, mm: mm})
	}
	return out, nil
}

type idx struct{ station, abbr, when, value int }

func columns(header []string) (idx, error) {
	c := idx{-1, -1, -1, -1}
	for i, h := range header {
		h = strings.TrimPrefix(strings.TrimSpace(h), "\uFEFF")
		switch h {
		case "STATION_ID":
			c.station = i
		case "ABBREVIATION":
			c.abbr = i
		case "DATETIME":
			c.when = i
		case "VALUE":
			c.value = i
		}
	}
	if c.station < 0 || c.abbr < 0 || c.when < 0 || c.value < 0 {
		return c, errors.New("unexpected LVĢMC header")
	}
	return c, nil
}

func centimetresToMm(s string) (int32, error) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, errors.New("bad depth")
	}
	mm := math.Round(f * 10)
	if mm > math.MaxInt32 || mm < math.MinInt32 {
		return 0, errors.New("depth out of range")
	}
	return int32(mm), nil
}

// choose prefers SNOWA at 08:00, then the nearest SNOWA in the window (an
// earlier time wins a tie), then HSNOW the same way.
func choose(rows []reading, target, from, to time.Time) (int32, bool) {
	var snowa, hsnow []reading
	for _, r := range rows {
		if r.at.Before(from) || r.at.After(to) {
			continue
		}
		switch r.kind {
		case "SNOWA":
			snowa = append(snowa, r)
		case "HSNOW":
			hsnow = append(hsnow, r)
		}
	}
	if r, ok := nearest(snowa, target); ok {
		return r.mm, true
	}
	if r, ok := nearest(hsnow, target); ok {
		return r.mm, true
	}
	return 0, false
}

func nearest(rows []reading, target time.Time) (reading, bool) {
	var best reading
	var found bool
	for _, r := range rows {
		if r.at.Equal(target) {
			return r, true
		}
		if !found || closer(r.at, best.at, target) {
			best = r
			found = true
		}
	}
	return best, found
}

// closer reports whether a is a better fallback than b: nearer, or the same
// distance and earlier.
func closer(a, b, target time.Time) bool {
	da := absDur(a.Sub(target))
	db := absDur(b.Sub(target))
	if da == db {
		return a.Before(b)
	}
	return da < db
}

func absDur(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

type meteoBody struct {
	Hourly struct {
		Time      []string   `json:"time"`
		SnowDepth []*float64 `json:"snow_depth"`
	} `json:"hourly"`
}

func parseOpenMeteo(r io.Reader, target time.Time) (int32, bool, error) {
	var body meteoBody
	dec := json.NewDecoder(io.LimitReader(r, maxJSON))
	if err := dec.Decode(&body); err != nil {
		return 0, false, err
	}
	var rows []reading
	n := min(len(body.Hourly.Time), len(body.Hourly.SnowDepth))
	for i := range n {
		if body.Hourly.SnowDepth[i] == nil {
			continue
		}
		at, err := time.ParseInLocation("2006-01-02T15:04", body.Hourly.Time[i], riga)
		if err != nil {
			continue
		}
		mm, err := metresToMm(*body.Hourly.SnowDepth[i])
		if err != nil {
			continue
		}
		rows = append(rows, reading{at: at, kind: "SNOWA", mm: mm})
	}
	from := target.Add(-2 * time.Hour)
	to := target.Add(2 * time.Hour)
	if r, ok := nearest(rows, target); ok && !r.at.Before(from) && !r.at.After(to) {
		return r.mm, true, nil
	}
	return 0, false, nil
}

func metresToMm(m float64) (int32, error) {
	if math.IsNaN(m) || math.IsInf(m, 0) || m < 0 {
		return 0, errors.New("bad depth")
	}
	mm := math.Round(m * 1000)
	if mm > math.MaxInt32 {
		return 0, errors.New("depth out of range")
	}
	return int32(mm), nil
}
