package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity/prefix"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/content"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/storage"
)

func TestTranslateFlow(t *testing.T) {
	dir := t.TempDir()
	contentDB, err := storage.Open(filepath.Join(dir, "content.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { contentDB.Close() })
	profileDB, err := storage.Open(filepath.Join(dir, "profile.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { profileDB.Close() })
	if err := storage.MigrateContent(contentDB); err != nil {
		t.Fatal(err)
	}
	if err := storage.MigrateProfile(profileDB); err != nil {
		t.Fatal(err)
	}
	sample := sampleDir(t)
	if _, err := content.Import(contentDB, filepath.Join(sample, "eng_sentences.tsv"), filepath.Join(sample, "rus_sentences.tsv"), filepath.Join(sample, "links.tsv"), nil); err != nil {
		t.Fatal(err)
	}
	app, err := New(contentDB, profileDB)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)

	settings := get(t, srv.URL+"/settings")
	if !strings.Contains(settings, "<legend>Idiomas</legend>") || !strings.Contains(settings, "<legend>Tolerancia</legend>") || !strings.Contains(settings, "Tecla vecina") || !strings.Contains(settings, "Letra de más o de menos") || !strings.Contains(settings, "Mezclado") {
		t.Fatal("settings page is missing grouped fields")
	}
	if !strings.Contains(settings, `data-when-values="type mixed" hidden`) {
		t.Fatal("typing tolerances should be hidden when the answer is a list")
	}
	if strings.Contains(settings, `data-when-values="choice mixed" hidden`) {
		t.Fatal("list options should stay visible for a list answer")
	}
	bad := defaultSettings()
	bad.Set("translate.target_lang", "eng")
	res, body := post(t, srv.URL+"/settings", bad)
	if res.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, "tienen que ser distintos") {
		t.Fatalf("same language: %d %s", res.StatusCode, body)
	}

	page := get(t, srv.URL+"/activities/translate")
	if !strings.Contains(page, "fragment=1") || !strings.Contains(page, "Traduce al ruso") || !strings.Contains(page, `class="hint word"`) {
		t.Fatal("prompt page is missing the form, the direction, or the tappable word")
	}
	sessionID := find(t, page, `name="session_id" value="([^"]+)"`)
	itemID := find(t, page, `name="item_id" value="([^"]+)"`)
	rows, err := contentDB.Query(`SELECT normalized FROM item_answers WHERE item_id = ? AND answer_lang = 'rus'`, itemID)
	if err != nil {
		t.Fatal(err)
	}
	var accepted string
	for rows.Next() {
		var norm string
		if err := rows.Scan(&norm); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(page, `value="`+norm+`"`) {
			accepted = norm
		}
	}
	rows.Close()
	if accepted == "" {
		t.Fatal("correct choice is missing from the page")
	}
	answer := url.Values{}
	answer.Set("session_id", sessionID)
	answer.Set("item_id", itemID)
	answer.Set("answer", accepted)
	res, body = post(t, srv.URL+"/activities/translate/answer", answer)
	if res.StatusCode != http.StatusOK || !strings.Contains(body, "Correcto") {
		t.Fatalf("answer: %d %s", res.StatusCode, body)
	}

	typed := defaultSettings()
	typed.Set("translate.input", "type")
	typed.Set("translate.tap_translation", "0")
	typed.Set("translate.tolerance_letters", "1")
	typed.Set("translate.mode", "quiz")
	typed.Set("translate.quiz_size", "1")
	res, _ = post(t, srv.URL+"/settings", typed)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("save settings: %d", res.StatusCode)
	}
	page = get(t, srv.URL+"/activities/translate")
	if strings.Contains(page, `class="hint word"`) {
		t.Fatal("tap translation should stay off when the setting is disabled")
	}
	sessionID = find(t, page, `name="session_id" value="([^"]+)"`)
	itemID = find(t, page, `name="item_id" value="([^"]+)"`)
	if err := contentDB.QueryRow(`SELECT normalized FROM item_answers WHERE item_id = ? LIMIT 1`, itemID).Scan(&accepted); err != nil {
		t.Fatal(err)
	}
	_, size := utf8.DecodeRuneInString(accepted)
	almost := accepted[size:]
	answer = url.Values{}
	answer.Set("session_id", sessionID)
	answer.Set("item_id", itemID)
	answer.Set("answer", almost)
	_, body = post(t, srv.URL+"/activities/translate/answer", answer)
	if !strings.Contains(body, "Error de tecleo") || !strings.Contains(body, "Resultado") {
		t.Fatalf("quiz result:\n%s", body)
	}
}

func TestPrefixFlow(t *testing.T) {
	dir := t.TempDir()
	contentDB, err := storage.Open(filepath.Join(dir, "content.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { contentDB.Close() })
	profileDB, err := storage.Open(filepath.Join(dir, "profile.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { profileDB.Close() })
	if err := storage.MigrateContent(contentDB); err != nil {
		t.Fatal(err)
	}
	if err := storage.MigrateProfile(profileDB); err != nil {
		t.Fatal(err)
	}
	app, err := New(contentDB, profileDB)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)

	glossSettings := defaultSettings()
	glossSettings.Set("prefix.exercise", "gloss")
	res, _ := post(t, srv.URL+"/settings", glossSettings)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("save gloss settings: %d", res.StatusCode)
	}
	page := get(t, srv.URL+"/activities/prefix")
	if !strings.Contains(page, "Prefijos") || !strings.Contains(page, `href="/activities/prefix"`) || !strings.Contains(page, "Traduce cada forma") {
		t.Fatal("prefix activity is missing from the page")
	}
	if strings.Contains(page, `type="radio"`) || strings.Contains(page, "prefix-base") {
		t.Fatal("translation exercise should be a typed table, without prefix blanks or choices")
	}
	if !strings.Contains(page, "given-form") || !strings.Contains(page, `type="text"`) {
		t.Fatal("translation table is missing")
	}
	body := submitPrefix(t, srv.URL, page, prefix.KindGloss)
	if !strings.Contains(body, "Correcto") || !strings.Contains(body, "Corrección") {
		t.Fatalf("gloss review:\n%s", body)
	}

	writeSettings := defaultSettings()
	writeSettings.Set("prefix.exercise", "prefix")
	writeSettings.Set("prefix.mode", "quiz")
	writeSettings.Set("prefix.quiz_size", "1")
	res, _ = post(t, srv.URL+"/settings", writeSettings)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("save prefix settings: %d", res.StatusCode)
	}
	page = get(t, srv.URL+"/activities/prefix")
	if !strings.Contains(page, "prefix-base") || !strings.Contains(page, "Escribe el prefijo") || strings.Contains(page, `type="radio"`) {
		t.Fatalf("prefix exercise:\n%s", page)
	}
	body = submitPrefix(t, srv.URL, page, prefix.KindPrefix)
	if !strings.Contains(body, "Correcto") || !strings.Contains(body, "Ver el puntaje") {
		t.Fatalf("prefix review:\n%s", body)
	}
}

func submitPrefix(t *testing.T, base, page, kind string) string {
	t.Helper()
	cues := regexp.MustCompile(`<span class="given-form"[^>]*>([^<]+)</span>`).FindAllStringSubmatch(page, -1)
	names := regexp.MustCompile(`name="cell_([^"]+)"`).FindAllStringSubmatch(page, -1)
	if len(cues) < 2 || len(cues) != len(names) {
		t.Fatalf("cues %d names %d", len(cues), len(names))
	}
	answer := url.Values{}
	answer.Set("session_id", find(t, page, `name="session_id" value="([^"]+)"`))
	answer.Set("item_id", find(t, page, `name="item_id" value="([^"]+)"`))
	for i := range cues {
		value, ok := prefix.Answer("rus", "eng", kind, cues[i][1])
		if !ok {
			t.Fatalf("no answer for %q", cues[i][1])
		}
		answer.Set("cell_"+names[i][1], value)
	}
	res, body := post(t, base+"/activities/prefix/answer", answer)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("answer: %d %s", res.StatusCode, body)
	}
	return body
}

func TestEmptyLibrary(t *testing.T) {
	dir := t.TempDir()
	contentDB, err := storage.Open(filepath.Join(dir, "content.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { contentDB.Close() })
	profileDB, err := storage.Open(filepath.Join(dir, "profile.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { profileDB.Close() })
	if err := storage.MigrateContent(contentDB); err != nil {
		t.Fatal(err)
	}
	if err := storage.MigrateProfile(profileDB); err != nil {
		t.Fatal(err)
	}
	app, err := New(contentDB, profileDB)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	page := get(t, srv.URL+"/")
	if !strings.Contains(page, "import-tatoeba") {
		t.Fatal("empty state should explain how to import")
	}
}

func defaultSettings() url.Values {
	values := url.Values{}
	set := func(key, value string) { values.Set("translate."+key, value) }
	set("user_lang", "eng")
	set("target_lang", "rus")
	set("direction", "to_target")
	set("mode", "instant")
	set("quiz_size", "10")
	set("tap_translation", "1")
	set("input", "choice")
	set("option_count", "4")
	set("tolerance_neighbor", "1")
	set("tolerance_letters", "1")
	set("tolerance_swap", "1")
	set("difficulty", "0")
	set("distractors", "random")
	set("max_tokens", "1")
	setPrefix := func(key, value string) { values.Set("prefix."+key, value) }
	setPrefix("user_lang", "eng")
	setPrefix("target_lang", "rus")
	setPrefix("exercise", "mixed")
	setPrefix("mode", "instant")
	setPrefix("quiz_size", "10")
	setPrefix("tolerance_neighbor", "1")
	setPrefix("tolerance_letters", "1")
	setPrefix("tolerance_swap", "1")
	setPrefix("difficulty", "0")
	return values
}

func get(t *testing.T, rawURL string) string {
	t.Helper()
	res, err := http.Get(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: %d %s", rawURL, res.StatusCode, body)
	}
	return string(body)
}

func post(t *testing.T, rawURL string, values url.Values) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, rawURL, strings.NewReader(values.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res, string(body)
}

func find(t *testing.T, body, pattern string) string {
	t.Helper()
	m := regexp.MustCompile(pattern).FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("missing %s", pattern)
	}
	return m[1]
}

func sampleDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "tatoeba")
}
