package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
	"km650/internal/web"
)

// The fixture player. Only for a local instance or the in-memory server: never a real account.
const (
	fixtureLogin    = "Relecture"
	fixturePassword = "relecture"
)

// fixtureNow is the instant of the capture: 12:07 in Paris, when the account woke from the coma.
var fixtureNow = time.Date(2026, 11, 28, 11, 7, 0, 0, time.UTC)

// fixtureState builds the player of a named state of pages.yaml.
//   - capture: level 0, Shaolan B-3 (crash site), no camp, out of the coma: energy 100, the other gauges 50,
//     50 sachets de thé and 3 tubes d'aspirine;
//   - coma: the same, in the coma for 30 more minutes;
//   - campement: the same, with the camp on its cell.
func fixtureState(name string, c *content.Content, cfg config.Config, now time.Time) (game.State, error) {
	crash := game.Pos{Island: "shaolan", Row: 1, Col: 2}
	if _, ok := game.TerrainAt(c, crash); !ok {
		return game.State{}, fmt.Errorf("fixture: shaolan B-3 missing from the content")
	}
	st := game.NewState(c, cfg, crash, now)
	for _, v := range []content.Vital{content.Sante, content.Faim, content.Soif, content.Hygiene} {
		st.Vitals[v] = 50
	}
	st.Vitals[content.Energie] = 100
	st.Inventory = map[string]int{"sachet_de_the": 50, "tube_d_aspirine": 3}
	switch name {
	case "", "capture":
	case "coma":
		st.InComa = true
		st.ComaUntil = now.Add(30 * time.Minute)
		st.Vitals[content.Sante] = 0
	case "campement":
		camp := crash
		st.Camp = &camp
	default:
		return game.State{}, fmt.Errorf("fixture: unknown state %q", name)
	}
	return st, nil
}

// fixture is an in-memory server with the fixture player logged in.
type fixture struct {
	h      http.Handler
	st     *store.Store
	c      *content.Content
	cfg    config.Config
	uid    int64
	cookie *http.Cookie
	now    time.Time
}

// seedPlayer creates the fixture account and its state in st.
func seedPlayer(st *store.Store, c *content.Content, cfg config.Config, state string, now time.Time) (int64, error) {
	code, err := st.CreateInvite(0)
	if err != nil {
		return 0, err
	}
	uid, err := st.Register(fixtureLogin, fixturePassword, code, "")
	if err != nil {
		return 0, err
	}
	s, err := fixtureState(state, c, cfg, now)
	if err != nil {
		return 0, err
	}
	return uid, st.CreatePlayer(uid, s)
}

func newFixture(dbPath, dataDir, assets string) (*fixture, error) {
	c, err := content.Load(dataDir)
	if err != nil {
		return nil, err
	}
	cfg := config.Default()
	cfg.Assets = assets
	cfg.Ops.Log.Access = false
	st, err := store.Open(dbPath)
	if err != nil {
		return nil, err
	}
	f := &fixture{st: st, c: c, cfg: cfg, now: fixtureNow}
	st.SetClock(func() time.Time { return f.now })
	if f.uid, err = seedPlayer(st, c, cfg, "capture", f.now); err != nil {
		st.Close()
		return nil, err
	}
	f.h = web.New(cfg, c, st, func() time.Time { return f.now }, web.WithRNG(game.NewRNG(1)))
	rec := f.do("POST", "/j_security_check", url.Values{"j_username": {fixtureLogin}, "j_password": {fixturePassword}})
	for _, k := range rec.Result().Cookies() {
		if k.Name == "JSESSIONID" && k.Value != "" {
			f.cookie = k
		}
	}
	if f.cookie == nil {
		st.Close()
		return nil, fmt.Errorf("fixture: login failed (status %d)", rec.Code)
	}
	return f, nil
}

func (f *fixture) Close() error { return f.st.Close() }

func (f *fixture) do(method, target string, form url.Values) *httptest.ResponseRecorder {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req := httptest.NewRequest(method, target, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if f.cookie != nil {
		req.AddCookie(f.cookie)
	}
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	return rec
}

// page puts the player in state and returns our rendering of path.
func (f *fixture) page(path, state string) (string, error) {
	s, err := fixtureState(state, f.c, f.cfg, f.now)
	if err != nil {
		return "", err
	}
	if err := f.st.WithPlayer(f.uid, func(p *game.State) error { *p = s; return nil }); err != nil {
		return "", err
	}
	rec := f.do("GET", path, nil)
	if rec.Code != http.StatusOK {
		return "", fmt.Errorf("GET %s (%s): status %d", path, state, rec.Code)
	}
	return rec.Body.String(), nil
}
