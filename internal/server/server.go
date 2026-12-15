package server

import (
	"context"
	"database/sql"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity/translate"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/content"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/grade"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/language"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/profile"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/ui"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/web"
)

const importCommand = "go run ./cmd/import-tatoeba -eng testdata/tatoeba/eng_sentences.tsv -rus testdata/tatoeba/rus_sentences.tsv -links testdata/tatoeba/links.tsv -db data/content.db"

const interfaceLangKey = "ui.lang"

type App struct {
	content    *sql.DB
	profile    *sql.DB
	player     *translate.Service
	activities []activity.Activity
	tmpl       *template.Template
	static     http.Handler
	mu         sync.Mutex
}

func New(contentDB, profileDB *sql.DB) (*App, error) {
	tmpl, err := template.New("app").ParseFS(web.FS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	staticFS, err := fs.Sub(web.FS, "static")
	if err != nil {
		return nil, err
	}
	player := &translate.Service{Content: content.Store{DB: contentDB}}
	return &App{
		content:    contentDB,
		profile:    profileDB,
		player:     player,
		activities: []activity.Activity{player},
		tmpl:       tmpl,
		static:     http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))),
	}, nil
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", a.handleHome)
	mux.HandleFunc("GET /activities/translate", a.handleTranslateGET)
	mux.HandleFunc("POST /activities/translate/answer", a.handleTranslatePOST)
	mux.HandleFunc("GET /settings", a.handleSettingsGET)
	mux.HandleFunc("POST /settings", a.handleSettingsPOST)
	mux.HandleFunc("GET /sessions/{id}", a.handleSummary)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.Handle("GET /static/", a.static)
	return mux
}

func (a *App) handleHome(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/activities/translate", http.StatusSeeOther)
}

func (a *App) handleSettingsGET(w http.ResponseWriter, r *http.Request) {
	lang, err := a.interfaceLang(r.Context())
	if err != nil {
		a.fail(w, r, err)
		return
	}
	values, err := a.translateSettings(r.Context())
	if err != nil {
		a.fail(w, r, err)
		return
	}
	view := a.settingsView(lang, values, "")
	view.Saved = r.URL.Query().Get("saved") == "1"
	a.render(w, view, false)
}

func (a *App) handleSettingsPOST(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.fail(w, r, err)
		return
	}
	current, err := a.interfaceLang(r.Context())
	if err != nil {
		a.fail(w, r, err)
		return
	}
	rawLang := r.FormValue(interfaceLangKey)
	langOK := rawLang == "" || ui.Supported(rawLang)
	displayLang := current
	if ui.Supported(rawLang) {
		displayLang = rawLang
	}
	submitted := map[string]string{}
	for _, def := range a.player.Settings(displayLang) {
		submitted[def.Key] = r.FormValue(def.Key)
	}
	clean, err := a.player.Validate(submitted)
	if err != nil || !langOK {
		msg := ui.T(displayLang, "error.invalid")
		if err != nil && translate.IsSameLanguage(err) && langOK {
			msg = ui.T(displayLang, "error.same_language")
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		a.render(w, a.settingsView(displayLang, submitted, msg), false)
		return
	}
	stored := map[string]string{}
	prefix := a.player.Info(displayLang).ID + "."
	for k, v := range clean {
		stored[prefix+k] = v
	}
	if ui.Supported(rawLang) {
		stored[interfaceLangKey] = rawLang
	}
	if err := profile.SaveSettings(r.Context(), a.profile, stored); err != nil {
		a.fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/settings?saved=1", http.StatusSeeOther)
}

func (a *App) handleSummary(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		a.notFound(w, r)
		return
	}
	lang, err := a.interfaceLang(r.Context())
	if err != nil {
		a.fail(w, r, err)
		return
	}
	sess, err := profile.LoadSession(r.Context(), a.profile, id)
	if err != nil {
		if err == sql.ErrNoRows {
			a.notFound(w, r)
			return
		}
		a.fail(w, r, err)
		return
	}
	attempts, err := profile.Attempts(r.Context(), a.profile, id)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	view := a.base(lang)
	view.Kind = "summary"
	view.Title = ui.T(lang, "summary.title")
	view.SessionID = sess.ID
	view.ShowScore = sess.Mode == "quiz"
	view.Total = formatScore(lang, sess.Score)
	view.Max = strconv.Itoa(sess.QuestionCount)
	view.Percent = percent(sess.Score, sess.QuestionCount)
	for _, attempt := range attempts {
		given := attempt.Given
		if strings.TrimSpace(given) == "" {
			given = "—"
		}
		view.Rows = append(view.Rows, rowView{
			Prompt:  attempt.PromptText,
			Given:   given,
			Outcome: outcomeLabel(lang, attempt.Outcome),
			Points:  formatScore(lang, attempt.Points),
		})
	}
	a.render(w, view, false)
}

func (a *App) settingsView(lang string, values map[string]string, message string) View {
	view := a.base(lang)
	view.Kind = "settings"
	view.Title = ui.T(lang, "settings.title")
	view.SettingsActive = true
	view.Error = message
	if values == nil {
		values = activity.Coerce(a.player.Settings(lang), nil)
	}
	for _, def := range a.player.Settings(lang) {
		field := fieldView{
			Key:   def.Key,
			Label: def.Label,
			Help:  def.Help,
			Kind:  def.Kind,
			Value: values[def.Key],
			Min:   def.Min,
			Max:   def.Max,
		}
		if field.Value == "" {
			field.Value = def.Default
		}
		for _, opt := range def.Options {
			field.Options = append(field.Options, optionView{
				Value:    opt.Value,
				Label:    opt.Label,
				Selected: opt.Value == field.Value,
			})
		}
		switch def.Key {
		case "user_lang", "target_lang", "direction":
			view.LanguageFields = append(view.LanguageFields, field)
		default:
			view.Fields = append(view.Fields, field)
		}
	}
	return view
}

func (a *App) interfaceLang(ctx context.Context) (string, error) {
	raw, err := profile.LoadSettings(ctx, a.profile)
	if err != nil {
		return "", err
	}
	return ui.Normalize(raw[interfaceLangKey]), nil
}

func (a *App) translateSettings(ctx context.Context) (map[string]string, error) {
	raw, err := profile.LoadSettings(ctx, a.profile)
	if err != nil {
		return nil, err
	}
	prefix := a.player.Info(ui.Spanish).ID + "."
	stored := map[string]string{}
	for k, v := range raw {
		rest, ok := strings.CutPrefix(k, prefix)
		if ok {
			stored[rest] = v
		}
	}
	return activity.Coerce(a.player.Settings(ui.Spanish), stored), nil
}

func (a *App) base(lang string) View {
	view := View{Lang: lang, Activities: make([]activity.Info, 0, len(a.activities))}
	for _, act := range a.activities {
		view.Activities = append(view.Activities, act.Info(lang))
	}
	return view
}

func (a *App) emptyView(lang string) View {
	view := a.base(lang)
	view.Kind = "empty"
	view.Title = ui.T(lang, "activity.translate")
	view.CurrentActivity = a.player.Info(lang).ID
	view.ImportCommand = importCommand
	return view
}

func (a *App) noItemsView(lang string) View {
	view := a.base(lang)
	view.Kind = "message"
	view.Title = ui.T(lang, "activity.translate")
	view.CurrentActivity = a.player.Info(lang).ID
	view.MessageTitle = ui.T(lang, "message.no_items_title")
	view.Message = ui.T(lang, "error.no_items")
	view.MessageLink = "/settings"
	view.MessageLinkLabel = ui.T(lang, "message.settings_link")
	return view
}

func (a *App) notFound(w http.ResponseWriter, r *http.Request) {
	lang, err := a.interfaceLang(r.Context())
	if err != nil {
		a.fail(w, r, err)
		return
	}
	view := a.base(lang)
	view.Kind = "message"
	view.Title = ui.T(lang, "summary.title")
	view.MessageTitle = ui.T(lang, "error.not_found")
	view.Message = ui.T(lang, "error.not_found")
	view.MessageLink = "/activities/translate"
	view.MessageLinkLabel = ui.T(lang, "summary.back")
	w.WriteHeader(http.StatusNotFound)
	a.render(w, view, false)
}

func (a *App) render(w http.ResponseWriter, view View, fragment bool) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	name := "shell"
	if fragment {
		name = "stage"
	}
	if err := a.tmpl.ExecuteTemplate(w, name, view); err != nil {
		log.Printf("plantilla: %v", err)
	}
}

func (a *App) fail(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("error: %v", err)
	lang := ui.Spanish
	if loaded, loadErr := a.interfaceLang(r.Context()); loadErr == nil {
		lang = loaded
	}
	http.Error(w, ui.T(lang, "error.generic"), http.StatusInternalServerError)
}

func (a *App) countItems(r *http.Request) (int, error) {
	return content.Store{DB: a.content}.CountItems(r.Context())
}

type View struct {
	Lang             string
	Kind             string
	Title            string
	CurrentActivity  string
	SettingsActive   bool
	Activities       []activity.Info
	HasResult        bool
	Outcome          string
	OutcomeLabel     string
	Given            string
	Accepted         []string
	ResultBCP47      string
	Points           string
	ShowScore        bool
	Progress         string
	Finished         bool
	HasPrompt        bool
	Word             string
	Instruction      string
	PromptProgress   string
	Input            string
	Choices          []translate.Choice
	SessionID        int64
	ItemID           int64
	PromptBCP47      string
	AnswerBCP47      string
	Total            string
	Max              string
	Percent          string
	LanguageFields   []fieldView
	Fields           []fieldView
	Error            string
	Saved            bool
	Rows             []rowView
	ImportCommand    string
	MessageTitle     string
	Message          string
	MessageLink      string
	MessageLinkLabel string
}

type fieldView struct {
	Key     string
	Label   string
	Help    string
	Kind    string
	Value   string
	Min     int
	Max     int
	Options []optionView
}

type optionView struct {
	Value    string
	Label    string
	Selected bool
}

func (v View) T(key string) string {
	return ui.T(v.Lang, key)
}

type rowView struct {
	Prompt  string
	Given   string
	Outcome string
	Points  string
}

type resultState struct {
	Outcome    string
	Given      string
	Accepted   []string
	AnswerLang string
	Points     float64
}

func (a *App) playView(lang string, sess profile.Session, p translate.Prompt, result *resultState) View {
	view := a.base(lang)
	view.Kind = "play"
	view.Title = ui.T(lang, "activity.translate")
	view.CurrentActivity = a.player.Info(lang).ID
	view.SessionID = sess.ID
	if result != nil {
		view.HasResult = true
		view.Outcome = result.Outcome
		view.OutcomeLabel = outcomeLabel(lang, result.Outcome)
		view.Given = result.Given
		if strings.TrimSpace(view.Given) == "" {
			view.Given = "—"
		}
		view.Accepted = result.Accepted
		view.ResultBCP47 = bcp(result.AnswerLang)
		view.Points = formatScore(lang, result.Points)
		if sess.Mode == "quiz" {
			view.ShowScore = true
			view.Progress = fmt.Sprintf(ui.T(lang, "result.running"), sess.Asked, sess.QuestionCount, formatScore(lang, sess.Score))
		}
	}
	if sess.Finished {
		view.Finished = true
		view.ShowScore = true
		view.Total = formatScore(lang, sess.Score)
		view.Max = strconv.Itoa(sess.QuestionCount)
		view.Percent = percent(sess.Score, sess.QuestionCount)
		return view
	}
	view.HasPrompt = true
	view.Word = p.Text
	view.Instruction = instruction(lang, p.AnswerLang)
	view.Input = p.Input
	view.Choices = p.Choices
	view.ItemID = p.ItemID
	view.PromptBCP47 = bcp(p.PromptLang)
	view.AnswerBCP47 = bcp(p.AnswerLang)
	if sess.Mode == "quiz" {
		view.PromptProgress = fmt.Sprintf(ui.T(lang, "prompt.question"), sess.Asked+1, sess.QuestionCount)
	} else {
		view.PromptProgress = ui.T(lang, "prompt.instant")
	}
	return view
}

func outcomeLabel(lang, outcome string) string {
	switch outcome {
	case grade.Exact:
		return ui.T(lang, "result.exact")
	case grade.Partial:
		return ui.T(lang, "result.partial")
	default:
		return ui.T(lang, "result.wrong")
	}
}

func instruction(lang, answerLang string) string {
	if answerLang == language.Russian.Code {
		return ui.T(lang, "prompt.to_rus")
	}
	return ui.T(lang, "prompt.to_eng")
}

func bcp(code string) string {
	if lang, ok := language.ByCode(code); ok {
		return lang.BCP47()
	}
	return "und"
}

func formatScore(lang string, v float64) string {
	s := strconv.FormatFloat(v, 'f', 1, 64)
	s = strings.TrimSuffix(s, ".0")
	if ui.Normalize(lang) != ui.English {
		s = strings.ReplaceAll(s, ".", ",")
	}
	return s
}

func percent(score float64, n int) string {
	if n <= 0 {
		return "0"
	}
	return strconv.Itoa(int(math.Round(score / float64(n) * 100)))
}

func atoi(s string, fallback int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return n
}
