package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity/conjugate"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity/translate"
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
	if !strings.Contains(settings, "<legend>Idiomas</legend>") || !strings.Contains(settings, "<legend>Tolerancia</legend>") || !strings.Contains(settings, "Tecla vecina") || !strings.Contains(settings, "Letra de más o de menos") || !strings.Contains(settings, "Mezclado") || !strings.Contains(settings, "Conjugaciones") {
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
	if !strings.Contains(page, "fragment=1") || !strings.Contains(page, "Traduce al ruso") || !strings.Contains(page, `class="hint word"`) || !strings.Contains(page, `href="/activities/conjugate"`) {
		t.Fatal("prompt page is missing the form, the direction, the tappable word, or the conjugation link")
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
}

func defaultSettings() url.Values {
	values := url.Values{}
	for _, act := range []activity.Activity{&translate.Service{}, &conjugate.Service{}} {
		id := act.Info().ID
		for _, def := range act.Settings() {
			values.Set(id+"."+def.Key, def.Default)
		}
	}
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

func TestConjugateFlow(t *testing.T) {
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

	save := func(exercise, input, mode, size string) {
		t.Helper()
		values := defaultSettings()
		values.Set("conjugate.exercise", exercise)
		values.Set("conjugate.input", input)
		values.Set("conjugate.tap_translation", "0")
		values.Set("conjugate.mode", mode)
		values.Set("conjugate.quiz_size", size)
		res, body := post(t, srv.URL+"/settings", values)
		if res.StatusCode != http.StatusSeeOther {
			t.Fatalf("save %s: %d %s", exercise, res.StatusCode, body)
		}
	}
	open := func() (string, conjugate.Verb) {
		t.Helper()
		page := get(t, srv.URL+"/activities/conjugate")
		itemID := find(t, page, `name="item_id" value="([^"]+)"`)
		id, err := strconv.ParseInt(itemID, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		verb, ok := conjugate.ByID(id)
		if !ok {
			t.Fatalf("verb %s", itemID)
		}
		return page, verb
	}
	answerOf := func(page string) url.Values {
		t.Helper()
		values := url.Values{}
		values.Set("session_id", find(t, page, `name="session_id" value="([^"]+)"`))
		values.Set("item_id", find(t, page, `name="item_id" value="([^"]+)"`))
		return values
	}

	save(conjugate.KindIdentify, "type", "quiz", "1")
	page, verb := open()
	if !strings.Contains(page, "Identifica la conjugación") || strings.Contains(page, `class="hint word"`) || strings.Contains(page, "paradigm") {
		t.Fatalf("identify prompt:\n%s", page)
	}
	word := find(t, page, `class="word" lang="[^"]+">([^<]+)</p>`)
	slots := verb.Matching("rus", word)
	if len(slots) == 0 {
		t.Fatalf("word %s", word)
	}
	answer := answerOf(page)
	answer.Set("answer", conjugate.SlotLabel(slots[0]))
	_, body := post(t, srv.URL+"/activities/conjugate/answer", answer)
	if !strings.Contains(body, "result-exact") || !strings.Contains(body, "Resultado") {
		t.Fatalf("identify result:\n%s", body)
	}

	save(conjugate.KindTable, "choice", "quiz", "2")
	page, verb = open()
	if strings.Count(page, `class="given-form"`) != 1 || strings.Count(page, `name="cell_`) != 6 {
		t.Fatalf("table shape:\n%s", page)
	}
	answer = answerOf(page)
	for _, slot := range conjugate.Slots {
		if strings.Contains(page, `name="cell_`+slot+`"`) {
			answer.Set("cell_"+slot, verb.Form("rus", slot))
		}
	}
	_, body = post(t, srv.URL+"/activities/conjugate/answer", answer)
	if !strings.Contains(body, "result-exact") || !strings.Contains(body, "Corrección") || !strings.Contains(body, "Siguiente") || strings.Contains(body, `name="cell_`) || strings.Contains(body, "Ver la respuesta") {
		t.Fatalf("table correction:\n%s", body)
	}
	for _, slot := range conjugate.Slots {
		if !strings.Contains(body, verb.Form("rus", slot)) {
			t.Fatalf("correction missing %s\n%s", verb.Form("rus", slot), body)
		}
	}
	again := get(t, srv.URL+"/activities/conjugate")
	if !strings.Contains(again, "Corrección") || strings.Contains(again, `name="cell_`) {
		t.Fatalf("refresh should keep the correction:\n%s", again)
	}
	answer.Set("continue", "1")
	_, body = post(t, srv.URL+"/activities/conjugate/answer", answer)
	if strings.Contains(body, "Corrección") || strings.Contains(body, "Resultado") || !strings.Contains(body, "conjugate/answer") {
		t.Fatalf("after correction:\n%s", body)
	}
	page = body
	itemID := find(t, page, `name="item_id" value="([^"]+)"`)
	id, err := strconv.ParseInt(itemID, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	verb, ok := conjugate.ByID(id)
	if !ok {
		t.Fatalf("verb %s", itemID)
	}
	answer = answerOf(page)
	for _, slot := range conjugate.Slots {
		if strings.Contains(page, `name="cell_`+slot+`"`) {
			answer.Set("cell_"+slot, verb.Form("rus", slot))
		}
	}
	_, body = post(t, srv.URL+"/activities/conjugate/answer", answer)
	if !strings.Contains(body, "Ver resultado") {
		t.Fatalf("last correction:\n%s", body)
	}
	answer.Set("continue", "1")
	_, body = post(t, srv.URL+"/activities/conjugate/answer", answer)
	if !strings.Contains(body, "Resultado") {
		t.Fatalf("score after correction:\n%s", body)
	}

	save(conjugate.KindTranslate, "choice", "quiz", "1")
	page, verb = open()
	if !strings.Contains(page, "Traduce al ruso") {
		t.Fatalf("translate prompt:\n%s", page)
	}
	slot := slotIn(t, page)
	norm := verb.Norm("rus", slot)
	if !strings.Contains(page, `value="`+norm+`"`) {
		t.Fatalf("missing choice %s\n%s", norm, page)
	}
	answer = answerOf(page)
	answer.Set("answer", norm)
	_, body = post(t, srv.URL+"/activities/conjugate/answer", answer)
	if !strings.Contains(body, "result-exact") {
		t.Fatalf("translate result:\n%s", body)
	}

	save(conjugate.KindProduce, "type", "quiz", "1")
	page, verb = open()
	if !strings.Contains(page, "Escribe esta forma en ruso") {
		t.Fatalf("produce prompt:\n%s", page)
	}
	slot = slotIn(t, page)
	answer = answerOf(page)
	answer.Set("answer", verb.Form("rus", slot))
	_, body = post(t, srv.URL+"/activities/conjugate/answer", answer)
	if !strings.Contains(body, "result-exact") || strings.Contains(body, "paradigm") {
		t.Fatalf("produce result:\n%s", body)
	}

	save(conjugate.KindTable, "type", "quiz", "1")
	page, _ = open()
	if strings.Contains(page, "required") {
		t.Fatalf("table requires an answer:\n%s", page)
	}
	answer = answerOf(page)
	_, body = post(t, srv.URL+"/activities/conjugate/answer", answer)
	if !strings.Contains(body, "Corrección") || !strings.Contains(body, "Incorrecto") || strings.Count(body, "—") < 6 {
		t.Fatalf("blank table:\n%s", body)
	}

	save(conjugate.KindProduce, "type", "quiz", "1")
	page, _ = open()
	if strings.Contains(page, "required") {
		t.Fatalf("typed exercise requires an answer:\n%s", page)
	}
	_, body = post(t, srv.URL+"/activities/conjugate/answer", answerOf(page))
	if !strings.Contains(body, "result-wrong") || !strings.Contains(body, "—") {
		t.Fatalf("blank typed answer:\n%s", body)
	}

	save(conjugate.KindIdentify, "choice", "quiz", "1")
	page, _ = open()
	if strings.Contains(page, "required") {
		t.Fatalf("choices require an answer:\n%s", page)
	}
	_, body = post(t, srv.URL+"/activities/conjugate/answer", answerOf(page))
	if !strings.Contains(body, "result-wrong") || !strings.Contains(body, "—") {
		t.Fatalf("blank choice:\n%s", body)
	}
}

func slotIn(t *testing.T, page string) string {
	t.Helper()
	found := ""
	for _, slot := range conjugate.Slots {
		if strings.Contains(strings.ToLower(page), strings.ToLower(conjugate.SlotLabel(slot))) {
			if found != "" {
				t.Fatalf("two forms in %s", page)
			}
			found = slot
		}
	}
	if found == "" {
		t.Fatalf("no form label in %s", page)
	}
	return found
}

func sampleDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "tatoeba")
}
