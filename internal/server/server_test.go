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

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity/decline"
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
}

func TestDeclineFlow(t *testing.T) {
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
	save := defaultSettings()
	save.Set("decline.exercise", decline.KindProduce)
	save.Set("decline.prompt_lang", "target")
	save.Set("decline.input", "choice")
	save.Set("decline.option_count", "6")
	save.Set("decline.mode", "quiz")
	save.Set("decline.quiz_size", "1")
	res, body := post(t, srv.URL+"/settings", save)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("save: %d %s", res.StatusCode, body)
	}
	page := get(t, srv.URL+"/activities/decline")
	if !strings.Contains(page, "Escribe el") || !strings.Contains(page, "Declinación") {
		t.Fatalf("produce prompt:\n%s", page)
	}
	itemID := find(t, page, `name="item_id" value="([^"]+)"`)
	id, err := strconv.ParseInt(itemID, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	noun, ok := decline.ByID(id)
	if !ok {
		t.Fatalf("noun %s", itemID)
	}
	owned := map[string]bool{}
	for _, slot := range decline.Cases {
		owned[noun.Norm("rus", slot)] = true
	}
	values := regexp.MustCompile(`name="answer" value="([^"]+)"`).FindAllStringSubmatch(page, -1)
	if len(values) < 2 || len(values) > len(owned) {
		t.Fatalf("choices %d for %s", len(values), noun.Form("eng", "nom"))
	}
	for _, match := range values {
		if !owned[match[1]] {
			t.Fatalf("choice %s is not a form of %s", match[1], noun.Form("rus", "nom"))
		}
	}
	sessionID := find(t, page, `name="session_id" value="([^"]+)"`)
	caseName := find(t, page, `class="instruction">Escribe el ([^ ]+) en`)
	slot := caseSlot(t, caseName)
	answer := url.Values{}
	answer.Set("session_id", sessionID)
	answer.Set("item_id", itemID)
	answer.Set("answer", noun.Norm("rus", slot))
	res, body = post(t, srv.URL+"/activities/decline/answer", answer)
	if res.StatusCode != http.StatusOK || !strings.Contains(body, "Correcto") {
		t.Fatalf("produce answer: %d %s", res.StatusCode, body)
	}

	save.Set("decline.exercise", decline.KindTable)
	save.Set("decline.mode", "instant")
	res, body = post(t, srv.URL+"/settings", save)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("save table: %d %s", res.StatusCode, body)
	}
	page = get(t, srv.URL+"/activities/decline")
	if strings.Count(page, `class="given-form"`) != 1 || strings.Count(page, `name="cell_`) != len(decline.Cases)-1 {
		t.Fatalf("table cells:\n%s", page)
	}
	itemID = find(t, page, `name="item_id" value="([^"]+)"`)
	id, err = strconv.ParseInt(itemID, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	noun, ok = decline.ByID(id)
	if !ok {
		t.Fatal("table noun")
	}
	sessionID = find(t, page, `name="session_id" value="([^"]+)"`)
	answer = url.Values{}
	answer.Set("session_id", sessionID)
	answer.Set("item_id", itemID)
	for _, slot := range decline.Cases {
		if strings.Contains(page, `name="cell_`+slot+`"`) {
			answer.Set("cell_"+slot, noun.Form("rus", slot))
		}
	}
	res, body = post(t, srv.URL+"/activities/decline/answer", answer)
	if res.StatusCode != http.StatusOK || !strings.Contains(body, "Correcto") || !strings.Contains(body, "Corrección") {
		t.Fatalf("table answer: %d %s", res.StatusCode, body)
	}

	save.Set("decline.exercise", decline.KindIdentify)
	save.Set("decline.input", "choice")
	save.Set("decline.mode", "quiz")
	save.Set("decline.quiz_size", "1")
	res, _ = post(t, srv.URL+"/settings", save)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("save identify: %d", res.StatusCode)
	}
	answer = url.Values{}
	answer.Set("session_id", sessionID)
	answer.Set("item_id", itemID)
	answer.Set("continue", "1")
	res, body = post(t, srv.URL+"/activities/decline/answer", answer)
	if res.StatusCode != http.StatusOK || !strings.Contains(body, "Identifica el caso") {
		t.Fatalf("identify prompt: %d %s", res.StatusCode, body)
	}
	itemID = find(t, body, `name="item_id" value="([^"]+)"`)
	id, err = strconv.ParseInt(itemID, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	noun, ok = decline.ByID(id)
	if !ok {
		t.Fatal("identify noun")
	}
	word := find(t, body, `lang="ru">([^<]+)</`)
	var picked string
	for _, slot := range noun.Matching("rus", word) {
		if strings.Contains(body, `value="`+slot+`"`) {
			picked = slot
			break
		}
	}
	if picked == "" {
		t.Fatalf("no case choice for %s\n%s", word, body)
	}
	for _, match := range regexp.MustCompile(`name="answer" value="([^"]+)"`).FindAllStringSubmatch(body, -1) {
		if !containsSlot(match[1]) {
			t.Fatalf("identify choice %s", match[1])
		}
	}
	sessionID = find(t, body, `name="session_id" value="([^"]+)"`)
	itemID = find(t, body, `name="item_id" value="([^"]+)"`)
	answer = url.Values{}
	answer.Set("session_id", sessionID)
	answer.Set("item_id", itemID)
	answer.Set("answer", picked)
	res, body = post(t, srv.URL+"/activities/decline/answer", answer)
	if res.StatusCode != http.StatusOK || !strings.Contains(body, "Correcto") {
		t.Fatalf("identify answer: %d %s", res.StatusCode, body)
	}
}

func defaultSettings() url.Values {
	values := url.Values{}
	set := func(prefix, key, value string) { values.Set(prefix+key, value) }
	for _, prefix := range []string{"translate.", "decline."} {
		set(prefix, "user_lang", "eng")
		set(prefix, "target_lang", "rus")
		set(prefix, "mode", "instant")
		set(prefix, "quiz_size", "10")
		set(prefix, "tap_translation", "1")
		set(prefix, "input", "choice")
		set(prefix, "option_count", "4")
		set(prefix, "tolerance_neighbor", "1")
		set(prefix, "tolerance_letters", "1")
		set(prefix, "tolerance_swap", "1")
		set(prefix, "difficulty", "0")
		set(prefix, "distractors", "random")
	}
	set("translate.", "direction", "to_target")
	set("translate.", "max_tokens", "1")
	set("decline.", "exercise", "mixed")
	set("decline.", "prompt_lang", "mixed")
	return values
}

func caseSlot(t *testing.T, label string) string {
	t.Helper()
	for _, slot := range decline.Cases {
		if strings.EqualFold(label, strings.ToLower(decline.CaseLabel(slot))) {
			return slot
		}
	}
	t.Fatalf("unknown case %s", label)
	return ""
}

func containsSlot(value string) bool {
	for _, slot := range decline.Cases {
		if value == slot {
			return true
		}
	}
	return false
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
