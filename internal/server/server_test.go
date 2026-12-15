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
	dict := get(t, srv.URL+"/dictionary")
	if !strings.Contains(dict, "Diccionario") || !strings.Contains(dict, "import-tatoeba") || !strings.Contains(dict, `href="/dictionary" aria-current="page"`) {
		t.Fatal("empty dictionary should explain how to import")
	}
}

func TestDictionary(t *testing.T) {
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

	page := get(t, srv.URL+"/dictionary")
	if !strings.Contains(page, `href="/dictionary" aria-current="page"`) || !strings.Contains(page, `href="/settings"`) {
		t.Fatal("dictionary should sit next to settings")
	}
	if strings.Index(page, `href="/dictionary"`) > strings.Index(page, `href="/settings"`) {
		t.Fatal("dictionary link should precede settings")
	}
	for _, want := range []string{
		`name="q"`,
		`name="repo" value="eng"`,
		`name="repo" value="rus" checked`,
		`>Inglés</span>`,
		`>Ruso</span>`,
		`<summary data-empty="Todas">Todas</summary>`,
		`<details class="dict-multi"`,
		`type="checkbox" name="pos" value="noun"`,
		`type="checkbox" name="pos" value="verb"`,
		`type="checkbox" name="pos" value="adjective"`,
		`type="checkbox" name="pos" value="adverb"`,
		`type="checkbox" name="pos" value="particle"`,
		`<summary lang="ru">вода</summary>`,
		"Ruso · Sustantivo · Femenino",
		"<td lang=\"ru\">воду</td>",
		"<td lang=\"ru\">друзья</td>",
		`<summary lang="ru">ёж</summary>`,
		`<summary lang="en">hello</summary>`,
		`<summary lang="ru">да</summary>`,
		"No cambia de forma.",
		"No tiene plural de uso corriente.",
		"<td lang=\"en\">books</td>",
		"Inglés · book",
		`data-class="noun" data-lang="rus" data-search="вода `,
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("dictionary missing %s", want)
		}
	}
	if !strings.Contains(page, "water") || !regexp.MustCompile(`data-search="[^"]*\bwater\b[^"]*"[^>]*>\s*<summary lang="ru">вода</summary>`).MatchString(page) {
		t.Fatal("water should be searchable from the вода entry")
	}
	assertOrder(t, page,
		`<summary lang="en">book</summary>`,
		`<summary lang="en">hello</summary>`,
		`<summary lang="en">yes</summary>`,
		`<summary lang="ru">вода</summary>`,
		`<summary lang="ru">да</summary>`,
		`<summary lang="ru">дом</summary>`,
	)
	if strings.Contains(page, "<h2>Sustantivos</h2>") || strings.Contains(page, "Idioma origen") || strings.Contains(page, "placeholder=") || strings.Contains(page, "Cualquier forma") {
		t.Fatal("classes are a multi-select, the repository shows only the language, and the search has no placeholder")
	}
	if strings.Contains(page, `value=""`) && strings.Contains(page, ">Todas</option>") {
		t.Fatal("Todas is the closed label, not a selectable class")
	}
	if !regexp.MustCompile(`data-lang="eng" data-search="[^"]*" hidden>`).MatchString(page) {
		t.Fatal("the origin repository should stay hidden until it is chosen")
	}
	if regexp.MustCompile(`data-lang="rus" data-search="вода [^"]*" hidden>`).MatchString(page) {
		t.Fatal("the target repository should be the one on screen")
	}
	if strings.Contains(page, "waters") {
		t.Fatal("water should stay uncountable")
	}

	if _, err := contentDB.Exec(`INSERT INTO items(lang, text, normalized, frequency, band, token_count) VALUES
		('rus','книгу','книгу',1,3,1),
		('rus','делать','делать',1,3,1),
		('rus','новую','новую',1,3,1),
		('eng','quark','quark',1,5,1)`); err != nil {
		t.Fatal(err)
	}
	var bookID, verbID, adjID, quarkID int64
	if err := contentDB.QueryRow(`SELECT id FROM items WHERE normalized = 'книгу'`).Scan(&bookID); err != nil {
		t.Fatal(err)
	}
	if err := contentDB.QueryRow(`SELECT id FROM items WHERE normalized = 'делать'`).Scan(&verbID); err != nil {
		t.Fatal(err)
	}
	if err := contentDB.QueryRow(`SELECT id FROM items WHERE normalized = 'новую'`).Scan(&adjID); err != nil {
		t.Fatal(err)
	}
	if err := contentDB.QueryRow(`SELECT id FROM items WHERE normalized = 'quark'`).Scan(&quarkID); err != nil {
		t.Fatal(err)
	}
	if _, err := contentDB.Exec(`INSERT INTO item_answers(item_id, answer_lang, answer_text, normalized) VALUES
		(?, 'eng', 'book', 'book'),
		(?, 'eng', 'do', 'do'),
		(?, 'eng', 'new', 'new'),
		(?, 'rus', 'кварк', 'кварк')`, bookID, verbID, adjID, quarkID); err != nil {
		t.Fatal(err)
	}
	page = get(t, srv.URL+"/dictionary")
	if strings.Count(page, `<summary lang="ru">книга</summary>`) != 1 || strings.Contains(page, `<summary lang="ru">книгу</summary>`) {
		t.Fatal("an inflected form should be listed as the dictionary headword")
	}
	if strings.Contains(page, `<summary lang="ru">новую</summary>`) || strings.Count(page, `<summary lang="ru">новый</summary>`) != 1 {
		t.Fatal("a feminine adjective form should be listed under the dictionary headword")
	}
	if !regexp.MustCompile(`data-class="adjective" data-lang="rus" data-search="[^"]* новую [^"]*"`).MatchString(page) {
		t.Fatal("the feminine form should stay searchable")
	}
	for _, want := range []string{
		`data-class="verb"`,
		`<summary lang="ru">делать</summary>`,
		"Presente",
		"<td lang=\"ru\">делаю</td>",
		"<td lang=\"ru\">делают</td>",
		"Inglés · do",
		`data-class="other"`,
		`<summary lang="en">quark</summary>`,
		"Todavía no está clasificada",
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("extended dictionary missing %s", want)
		}
	}
	settings := get(t, srv.URL+"/settings")
	if !strings.Contains(settings, `href="/dictionary"`) || !strings.Contains(settings, `href="/settings" aria-current="page"`) {
		t.Fatal("settings sidebar should keep both links")
	}
}

func assertOrder(t *testing.T, page string, parts ...string) {
	t.Helper()
	last := -1
	for _, part := range parts {
		at := strings.Index(page, part)
		if at < 0 || at < last {
			t.Fatalf("%s is out of alphabetical order", part)
		}
		last = at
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
