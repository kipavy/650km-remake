package web

import (
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
)

// 17:32:56 UTC = 18:32:56 in Paris (winter time).
var fixedNow = time.Date(2026, 11, 21, 17, 32, 56, 0, time.UTC)

type testEnv struct {
	h     http.Handler
	st    *store.Store
	path  string
	clock time.Time // read by the handler and the store; starts at fixedNow
}

func newEnv(t *testing.T, assets string) *testEnv {
	t.Helper()
	return newEnvData(t, assets, "../content/testdata/mini")
}

func newEnvData(t *testing.T, assets, data string) *testEnv {
	t.Helper()
	return newEnvCfg(t, assets, data, nil)
}

// newEnvCfg is newEnvData with a hook to adjust the configuration.
func newEnvCfg(t *testing.T, assets, data string, tweak func(*config.Config)) *testEnv {
	t.Helper()
	return newEnvWith(t, assets, data, tweak, nil)
}

// newEnvWith is newEnvCfg with a hook to edit the loaded content and server options.
func newEnvWith(t *testing.T, assets, data string, tweak func(*config.Config), edit func(*content.Content), opts ...Option) *testEnv {
	t.Helper()
	cfg := config.Default()
	cfg.Assets = assets
	if tweak != nil {
		tweak(&cfg)
	}
	c, err := content.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	if edit != nil {
		edit(c)
	}
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	e := &testEnv{st: st, path: dbPath, clock: fixedNow}
	now := func() time.Time { return e.clock }
	st.SetClock(now)
	e.h = New(cfg, c, st, now, opts...)
	return e
}

func (e *testEnv) do(t *testing.T, method, target string, form url.Values, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if form != nil {
		req = httptest.NewRequest(method, target, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func sessionCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == "JSESSIONID" && c.Value != "" {
			return c
		}
	}
	return nil
}

func (e *testEnv) register(t *testing.T, login, pass string) {
	t.Helper()
	code, err := e.st.CreateInvite(0)
	if err != nil {
		t.Fatal(err)
	}
	rec := e.do(t, "POST", "/public/inscription.html", url.Values{
		"joueur.login": {login}, "joueur.password": {pass}, "password2": {pass},
		"invitation": {" " + strings.ToLower(code) + " "}, "reglementChk": {"reglement"}, "objet": {"19"},
	})
	if rec.Code != http.StatusFound {
		t.Fatalf("register: status %d, body:\n%s", rec.Code, rec.Body.String())
	}
}

func (e *testEnv) login(t *testing.T, login, pass string, remember bool) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{"j_username": {login}, "j_password": {pass}}
	if remember {
		form.Set("_acegi_security_remember_me", "on")
	}
	return e.do(t, "POST", "/j_security_check", form)
}

func TestStaticAssets(t *testing.T) {
	e := newEnv(t, "../../assets")
	cases := []struct{ path, ctype string }{
		{"/media/7/css/style.css", "text/css"},
		{"/ruffle/ruffle.js", "javascript"},
		{"/ruffle/172de42e6619eac8f371.wasm", "application/wasm"},
		{"/media/7/images/heure.swf", "application/x-shockwave-flash"},
		{"/javascript/infobulle.js", "javascript"},
		{"/favicon.ico", ""},
	}
	for _, c := range cases {
		rec := e.do(t, "GET", c.path, nil)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status %d", c.path, rec.Code)
			continue
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, c.ctype) {
			t.Errorf("%s: Content-Type %q, want %q", c.path, ct, c.ctype)
		}
	}
	for _, p := range []string{"/media/7/css/", "/media/", "/README.md", "/media/7/css/nope.css"} {
		if rec := e.do(t, "GET", p, nil); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", p, rec.Code)
		}
	}
}

func TestPathTraversal(t *testing.T) {
	root := t.TempDir()
	assets := filepath.Join(root, "assets")
	if err := os.MkdirAll(filepath.Join(assets, "media"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "config.yaml"), []byte("SECRET"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := newEnv(t, assets)
	for _, p := range []string{"/media/../config.yaml", "/media/../../config.yaml", "/media/%2e%2e/%2e%2e/config.yaml", "/media/..%2f..%2fconfig.yaml"} {
		rec := e.do(t, "GET", p, nil)
		if rec.Code == http.StatusOK || strings.Contains(rec.Body.String(), "SECRET") {
			t.Errorf("%s: status %d, body %q", p, rec.Code, rec.Body.String())
		}
	}
}

func TestRootRedirects(t *testing.T) {
	e := newEnv(t, "../../assets")
	rec := e.do(t, "GET", "/", nil)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/public/accueil.html" {
		t.Fatalf("status %d, Location %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestAccueilRenders(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.register(t, "Robinson", "vendredi")
	rec := e.do(t, "GET", "/public/accueil.html", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("Content-Type %q", ct)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`id="menu-connexion"`, `heure.swf`, `name="j_username"`, `name="_acegi_security_remember_me"`,
		`action="/j_security_check"`, `/media/7/css/style.css`, `publicPath:"/ruffle/"`,
		`heure=18&amp;mn=32&amp;sec=56`, `<li id="enligne" class="stats">0</li>`,
		`<li id="nbinscrits" class="stats">1</li>`, `header.swf`, `accueil.swf`, `charset=UTF-8`,
		`Perdu dans l'océan`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("accueil lacks %q", want)
		}
	}
	lower := strings.ToLower(body)
	for _, bad := range []string{"patreon", "nemopointisland", "nemo point", "infolettre", "dekronia.com", "iso-8859"} {
		if strings.Contains(lower, bad) {
			t.Errorf("accueil contains %q", bad)
		}
	}
	if strings.Contains(body, "Identifiant ou mot de passe incorrect.") {
		t.Error("error message shown without erreur=1")
	}
	rec = e.do(t, "GET", "/public/accueil.html?erreur=1", nil)
	if !strings.Contains(rec.Body.String(), "Identifiant ou mot de passe incorrect.") {
		t.Error("erreur=1 does not show the message")
	}
}

func TestOtherPublicPagesRender(t *testing.T) {
	e := newEnv(t, "../../assets")
	for path, want := range map[string]string{
		"/public/inscription.html":     `name="invitation"`,
		"/public/reglement.html":       `id="reglement"`,
		"/public/confidentialite.html": `id="reglement"`,
	} {
		rec := e.do(t, "GET", path, nil)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status %d", path, rec.Code)
			continue
		}
		body := rec.Body.String()
		if !strings.Contains(body, want) || !strings.Contains(body, `id="menu-connexion"`) {
			t.Errorf("%s lacks %q or the login menu", path, want)
		}
		if strings.Contains(strings.ToLower(body), "patreon") {
			t.Errorf("%s mentions patreon", path)
		}
	}
	if rec := e.do(t, "GET", "/public/nope.html", nil); rec.Code != http.StatusNotFound {
		t.Errorf("unknown public page: status %d", rec.Code)
	}
}

func TestRegisterWithInvite(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.register(t, "Robinson", "vendredi")
	rec := e.login(t, "Robinson", "vendredi", false)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/jeu/jouer.html" {
		t.Fatalf("login: status %d, Location %q", rec.Code, rec.Header().Get("Location"))
	}
	c := sessionCookie(rec)
	if c == nil {
		t.Fatal("no JSESSIONID cookie")
	}
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.Secure {
		t.Errorf("cookie attributes: %+v", c)
	}
	if !c.Expires.IsZero() || c.MaxAge != 0 {
		t.Errorf("non-remembered cookie must be a session cookie: %+v", c)
	}
	rec = e.do(t, "GET", "/jeu/jouer.html", nil, c)
	if rec.Code != http.StatusOK {
		t.Fatalf("jouer with session: status %d", rec.Code)
	}
	if n, _ := e.st.CountActiveSessions(fixedNow); n != 1 {
		t.Errorf("active sessions = %d", n)
	}
}

func TestLoginRememberMe(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.register(t, "Robinson", "vendredi")
	c := sessionCookie(e.login(t, "Robinson", "vendredi", true))
	if c == nil {
		t.Fatal("no cookie")
	}
	if want := fixedNow.Add(30 * 24 * time.Hour); !c.Expires.Equal(want) {
		t.Errorf("Expires = %v, want %v", c.Expires, want)
	}
}

func TestRegisterErrors(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.register(t, "Robinson", "vendredi")
	code, err := e.st.CreateInvite(0)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		login, pass, pass2, invite string
		want                       string
	}{
		{"Crusoe", "vendredi", "vendredi", "ZZZZZZZZZZZZ", "Code d'invitation invalide ou déjà utilisé."},
		{"robinson", "vendredi", "vendredi", code, "Ce nom d'aventurier est déjà pris."},
		{"a", "vendredi", "vendredi", code, "Le login doit faire 3 à 20 caractères (lettres, chiffres, _ ou -)."},
		{"Crusoe", "court", "court", code, "Le mot de passe doit faire au moins 6 caractères."},
		{"Crusoe", strings.Repeat("x", 73), strings.Repeat("x", 73), code, "Le mot de passe est trop long (72 octets maximum)."},
		{"Crusoe", "vendredi", "samedi", code, "Les deux mots de passe ne correspondent pas."},
	}
	for _, c := range cases {
		rec := e.do(t, "POST", "/public/inscription.html", url.Values{
			"joueur.login": {c.login}, "joueur.password": {c.pass}, "password2": {c.pass2},
			"invitation": {c.invite}, "reglementChk": {"reglement"}, "objet": {"19"},
		})
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status %d", c.want, rec.Code)
			continue
		}
		body := rec.Body.String()
		if !strings.Contains(body, html.EscapeString(c.want)) {
			t.Errorf("missing message %q", c.want)
		}
		if !strings.Contains(body, `name="joueur.login" value="`+html.EscapeString(c.login)+`"`) {
			t.Errorf("%s: login not re-filled", c.want)
		}
	}
	rec := e.do(t, "POST", "/public/inscription.html", url.Values{
		"joueur.login": {"Crusoe"}, "joueur.password": {"vendredi"}, "password2": {"vendredi"}, "invitation": {code}, "objet": {"19"},
	})
	if !strings.Contains(rec.Body.String(), html.EscapeString("Vous devez accepter les conditions d'utilisation.")) {
		t.Error("unchecked reglement accepted")
	}
	if n, _ := e.st.CountUsers(); n != 1 {
		t.Errorf("users = %d, want 1 (no failed registration may create an account)", n)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.register(t, "Robinson", "vendredi")
	for _, form := range []url.Values{
		{"j_username": {"Robinson"}, "j_password": {"samedi"}},
		{"j_username": {"Personne"}, "j_password": {"vendredi"}},
	} {
		rec := e.do(t, "POST", "/j_security_check", form)
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/public/accueil.html?erreur=1" {
			t.Errorf("status %d, Location %q", rec.Code, rec.Header().Get("Location"))
		}
		if sessionCookie(rec) != nil {
			t.Error("session cookie set on failed login")
		}
	}
}

func TestJeuRequiresLogin(t *testing.T) {
	e := newEnv(t, "../../assets")
	for _, cookies := range [][]*http.Cookie{nil, {{Name: "JSESSIONID", Value: "bogus"}}} {
		rec := e.do(t, "GET", "/jeu/jouer.html", nil, cookies...)
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/public/accueil.html" {
			t.Errorf("status %d, Location %q", rec.Code, rec.Header().Get("Location"))
		}
	}
}

func TestLogout(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.register(t, "Robinson", "vendredi")
	c := sessionCookie(e.login(t, "Robinson", "vendredi", false))
	if c == nil {
		t.Fatal("no cookie")
	}
	rec := e.do(t, "GET", "/j_acegi_logout", nil, c)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/public/accueil.html" {
		t.Errorf("logout: status %d, Location %q", rec.Code, rec.Header().Get("Location"))
	}
	var cleared bool
	for _, k := range rec.Result().Cookies() {
		if k.Name == "JSESSIONID" && k.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Error("cookie not cleared")
	}
	if _, err := e.st.SessionUser(c.Value); err != store.ErrNoSession {
		t.Errorf("session still valid: %v", err)
	}
	if rec := e.do(t, "GET", "/jeu/jouer.html", nil, c); rec.Code != http.StatusFound {
		t.Errorf("jouer after logout: status %d", rec.Code)
	}
}

func TestCSRF(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.register(t, "Robinson", "vendredi")
	c := sessionCookie(e.login(t, "Robinson", "vendredi", false))
	s := e.h.(*server)
	req := httptest.NewRequest("POST", "/jeu/x", nil)
	req.AddCookie(c)
	var tok string
	var okGood, okBad, okNone bool
	s.requireUser(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok = csrfToken(r)
		r.PostForm = url.Values{"_csrf": {tok}}
		okGood = checkCSRF(r)
		r.PostForm = url.Values{"_csrf": {"00" + tok[2:]}}
		okBad = checkCSRF(r)
		r.PostForm = url.Values{}
		okNone = checkCSRF(r)
	})).ServeHTTP(httptest.NewRecorder(), req)
	if len(tok) != 64 || !okGood || okBad && tok[:2] != "00" || okNone {
		t.Errorf("tok=%q good=%v bad=%v none=%v", tok, okGood, okBad, okNone)
	}
	if csrfToken(httptest.NewRequest("GET", "/", nil)) != "" {
		t.Error("csrf token without session")
	}
}

func TestRegisterStartItemChoice(t *testing.T) {
	e := newEnv(t, "../../assets")
	code, _ := e.st.CreateInvite(0)
	post := func(objet string) *httptest.ResponseRecorder {
		f := url.Values{"joueur.login": {"Crusoe"}, "joueur.password": {"vendredi"}, "password2": {"vendredi"},
			"invitation": {code}, "reglementChk": {"reglement"}}
		if objet != "" {
			f.Set("objet", objet)
		}
		return e.do(t, "POST", "/public/inscription.html", f)
	}
	for _, objet := range []string{"", "99", "abc"} {
		rec := post(objet)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Choisissez un objet de départ.") {
			t.Errorf("objet %q: status %d, message missing", objet, rec.Code)
		}
		if n, _ := e.st.CountUsers(); n != 0 {
			t.Fatalf("objet %q: account created", objet)
		}
	}
	if rec := post("99"); !strings.Contains(rec.Body.String(), "Choisissez un objet de départ.") {
		t.Fatal("no message")
	}
	if rec := post("19"); rec.Code != http.StatusFound {
		t.Fatalf("valid choice after refusals: status %d (invite must not be consumed)", rec.Code)
	}
}

func TestStartGiftsAtFirstVisit(t *testing.T) {
	for _, c := range []struct {
		objet, item string
		qty         int
	}{{"18", "tube_d_aspirine", 3}, {"19", "machette_a_bois", 1}, {"20", "barre_de_cereales", 3}} {
		e := newEnvData(t, "../../assets", "../../data")
		code, _ := e.st.CreateInvite(0)
		rec := e.do(t, "POST", "/public/inscription.html", url.Values{
			"joueur.login": {"Crusoe"}, "joueur.password": {"vendredi"}, "password2": {"vendredi"},
			"invitation": {code}, "reglementChk": {"reglement"}, "objet": {c.objet},
		})
		if rec.Code != http.StatusFound {
			t.Fatalf("register: %d", rec.Code)
		}
		ck := sessionCookie(e.login(t, "Crusoe", "vendredi", false))
		e.do(t, "GET", "/jeu/jouer.html", nil, ck)
		uid, err := e.st.Authenticate("Crusoe", "vendredi")
		if err != nil {
			t.Fatal(err)
		}
		st, err := e.st.GetPlayer(uid)
		if err != nil {
			t.Fatal(err)
		}
		if st.Inventory[c.item] != c.qty || st.Inventory["sachet_de_the"] != 50 || st.Inventory[game.AddonItem] != 1 || len(st.Inventory) != 3 {
			t.Errorf("objet %s: inventory %v", c.objet, st.Inventory)
		}
	}
}

func TestExistingAccountWithoutChoiceGetsOnlyTheAddon(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	code, _ := e.st.CreateInvite(0)
	if _, err := e.st.Register("Vieux", "vendredi", code, ""); err != nil {
		t.Fatal(err)
	}
	ck := sessionCookie(e.login(t, "Vieux", "vendredi", false))
	e.do(t, "GET", "/jeu/jouer.html", nil, ck)
	uid, _ := e.st.Authenticate("Vieux", "vendredi")
	st, err := e.st.GetPlayer(uid)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Inventory) != 1 || st.Inventory[game.AddonItem] != 1 {
		t.Errorf("inventory %v, want only the add-on", st.Inventory)
	}
}

func TestStartTeaConfigurable(t *testing.T) {
	e := newEnvCfg(t, "../../assets", "../../data", func(c *config.Config) { c.StartTea = 20 })
	e.register(t, "Crusoe", "vendredi")
	ck := sessionCookie(e.login(t, "Crusoe", "vendredi", false))
	e.do(t, "GET", "/jeu/jouer.html", nil, ck)
	uid, _ := e.st.Authenticate("Crusoe", "vendredi")
	st, _ := e.st.GetPlayer(uid)
	if st.Inventory["sachet_de_the"] != 20 || st.Inventory["machette_a_bois"] != 1 {
		t.Errorf("inventory %v", st.Inventory)
	}
}

func TestInscriptionObjetBlockMarkup(t *testing.T) {
	e := newEnv(t, "../../assets")
	body := e.do(t, "GET", "/public/inscription.html", nil).Body.String()
	for _, want := range []string{`class="objet-debuter"`, `<div class="souligne" style="width: 470px;"></div>`, `/media/7/images/ok.png`,
		`affiche(&quot;&quot;,&quot;3 tubes d'aspirine`, `afficheAvecImage(&quot;cache&quot;)`, `50 sachets de thé offerts`} {
		if !strings.Contains(body, want) {
			t.Errorf("inscription markup missing %q", want)
		}
	}
}
