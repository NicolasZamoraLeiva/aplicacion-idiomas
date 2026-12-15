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
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity/prefix"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity/translate"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/content"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/grade"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/language"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/profile"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/ui"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/web"
)

const importCommand = "go run ./cmd/import-tatoeba -eng testdata/tatoeba/eng_sentences.tsv -rus testdata/tatoeba/rus_sentences.tsv -links testdata/tatoeba/links.tsv -db data/content.db"

type App struct {
	content    *sql.DB
	profile    *sql.DB
	player     *translate.Service
	prefixes   *prefix.Service
	activities []activity.Activity
	tmpl       *template.Template
	static     http.Handler
	mu         sync.Mutex
}

func New(contentDB, profileDB *sql.DB) (*App, error) {
	tmpl, err := template.New("app").Funcs(template.FuncMap{"t": ui.T}).ParseFS(web.FS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	staticFS, err := fs.Sub(web.FS, "static")
	if err != nil {
		return nil, err
	}
	player := &translate.Service{Content: content.Store{DB: contentDB}}
	prefixes := &prefix.Service{}
	return &App{
		content:    contentDB,
		profile:    profileDB,
		player:     player,
		prefixes:   prefixes,
		activities: []activity.Activity{player, prefixes},
		tmpl:       tmpl,
		static:     http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))),
	}, nil
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", a.handleHome)
	mux.HandleFunc("GET /activities/translate", a.handleTranslateGET)
	mux.HandleFunc("POST /activities/translate/answer", a.handleTranslatePOST)
	mux.HandleFunc("GET /activities/prefix", a.handlePrefixGET)
	mux.HandleFunc("POST /activities/prefix/answer", a.handlePrefixPOST)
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
	values, err := a.loadSettings(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	view := a.settingsView(values, "")
	view.Saved = r.URL.Query().Get("saved") == "1"
	a.render(w, view, false)
}

func (a *App) handleSettingsPOST(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.fail(w, err)
		return
	}
	submitted := map[string]map[string]string{}
	stored := map[string]string{}
	for _, act := range a.activities {
		id := act.Info().ID
		fields := map[string]string{}
		for _, def := range act.Settings() {
			fields[def.Key] = r.FormValue(id + "." + def.Key)
		}
		submitted[id] = fields
		clean, err := act.Validate(fields)
		if err != nil {
			msg := ui.T("error.invalid")
			if translate.IsSameLanguage(err) || prefix.IsSameLanguage(err) {
				msg = ui.T("error.same_language")
			}
			w.WriteHeader(http.StatusUnprocessableEntity)
			a.render(w, a.settingsView(submitted, msg), false)
			return
		}
		for k, v := range clean {
			stored[id+"."+k] = v
		}
	}
	if err := profile.SaveSettings(r.Context(), a.profile, stored); err != nil {
		a.fail(w, err)
		return
	}
	http.Redirect(w, r, "/settings?saved=1", http.StatusSeeOther)
}

func (a *App) handleSummary(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		a.notFound(w)
		return
	}
	sess, err := profile.LoadSession(r.Context(), a.profile, id)
	if err != nil {
		if err == sql.ErrNoRows {
			a.notFound(w)
			return
		}
		a.fail(w, err)
		return
	}
	attempts, err := profile.Attempts(r.Context(), a.profile, id)
	if err != nil {
		a.fail(w, err)
		return
	}
	view := a.base()
	view.Kind = "summary"
	view.Title = ui.T("summary.title")
	view.SessionID = sess.ID
	view.ShowScore = sess.Mode == "quiz"
	view.Total = formatScore(sess.Score)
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
			Outcome: outcomeLabel(attempt.Outcome),
			Points:  formatScore(attempt.Points),
		})
	}
	a.render(w, view, false)
}

func (a *App) settingsView(values map[string]map[string]string, message string) View {
	view := a.base()
	view.Kind = "settings"
	view.Title = ui.T("settings.title")
	view.SettingsActive = true
	view.Error = message
	view.ShowActivityTitles = len(a.activities) > 1
	for _, act := range a.activities {
		id := act.Info().ID
		fields := map[string]string{}
		if values != nil {
			fields = values[id]
		}
		view.Groups = append(view.Groups, settingsGroup(act, fields))
	}
	return view
}

func settingsGroup(act activity.Activity, values map[string]string) groupView {
	group := groupView{Name: act.Info().Name}
	index := map[string]int{}
	for _, def := range act.Settings() {
		category := def.Category
		if category == "" {
			category = "general"
		}
		at, ok := index[category]
		if !ok {
			help, _ := ui.Lookup("setting.category." + category + ".help")
			group.Categories = append(group.Categories, categoryView{
				Label: ui.T("setting.category." + category),
				Help:  help,
			})
			at = len(group.Categories) - 1
			index[category] = at
		}
		field := fieldView{
			Activity: act.Info().ID,
			Key:      def.Key,
			Label:    def.Label,
			Help:     def.Help,
			Kind:     def.Kind,
			Value:    values[def.Key],
			Min:      def.Min,
			Max:      def.Max,
		}
		if field.Value == "" {
			field.Value = def.Default
		}
		if def.ShowWhen != nil {
			field.WhenKey = def.ShowWhen.Key
			field.WhenValues = strings.Join(def.ShowWhen.Values, " ")
			current := values[def.ShowWhen.Key]
			if current == "" {
				current = settingDefault(act, def.ShowWhen.Key)
			}
			field.Hidden = !containsValue(def.ShowWhen.Values, current)
		}
		for _, opt := range def.Options {
			field.Options = append(field.Options, optionView{
				Value:    opt.Value,
				Label:    opt.Label,
				Selected: opt.Value == field.Value,
			})
		}
		group.Categories[at].Fields = append(group.Categories[at].Fields, field)
		group.Categories[at].Hidden = categoryHidden(group.Categories[at].Fields)
	}
	return group
}

func settingDefault(act activity.Activity, key string) string {
	for _, def := range act.Settings() {
		if def.Key == key {
			return def.Default
		}
	}
	return ""
}

func containsValue(values []string, current string) bool {
	for _, value := range values {
		if value == current {
			return true
		}
	}
	return false
}

func categoryHidden(fields []fieldView) bool {
	if len(fields) == 0 {
		return true
	}
	for _, field := range fields {
		if !field.Hidden {
			return false
		}
	}
	return true
}

func (a *App) loadSettings(ctx context.Context) (map[string]map[string]string, error) {
	raw, err := profile.LoadSettings(ctx, a.profile)
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]string{}
	for _, act := range a.activities {
		id := act.Info().ID
		prefix := id + "."
		stored := map[string]string{}
		for k, v := range raw {
			rest, ok := strings.CutPrefix(k, prefix)
			if ok {
				stored[rest] = v
			}
		}
		if id == a.player.Info().ID {
			inheritTolerance(stored)
		}
		out[id] = activity.Coerce(act.Settings(), stored)
	}
	return out, nil
}

// inheritTolerance copies the old single tolerance onto each error budget
// when a profile was saved before the budgets were split.
func inheritTolerance(stored map[string]string) {
	if _, exists := stored["tolerance_letters"]; !exists {
		switch {
		case stored["tolerance_missing"] != "":
			stored["tolerance_letters"] = stored["tolerance_missing"]
		case stored["tolerance_extra"] != "":
			stored["tolerance_letters"] = stored["tolerance_extra"]
		case stored["tolerance"] != "":
			stored["tolerance_letters"] = stored["tolerance"]
		}
	}
	old := stored["tolerance"]
	if old == "" {
		return
	}
	for _, key := range []string{"tolerance_neighbor", "tolerance_swap"} {
		if _, exists := stored[key]; !exists {
			stored[key] = old
		}
	}
}

func (a *App) translateSettings(ctx context.Context) (map[string]string, error) {
	return a.activitySettings(ctx, a.player.Info().ID)
}

func (a *App) activitySettings(ctx context.Context, activityID string) (map[string]string, error) {
	all, err := a.loadSettings(ctx)
	if err != nil {
		return nil, err
	}
	return all[activityID], nil
}

func (a *App) base() View {
	view := View{Activities: make([]activity.Info, 0, len(a.activities))}
	for _, act := range a.activities {
		view.Activities = append(view.Activities, act.Info())
	}
	return view
}

func (a *App) emptyView() View {
	view := a.base()
	view.Kind = "empty"
	view.Title = ui.T("activity.translate")
	view.CurrentActivity = a.player.Info().ID
	view.ImportCommand = importCommand
	return view
}

func (a *App) noItemsView() View {
	view := a.base()
	view.Kind = "message"
	view.Title = ui.T("activity.translate")
	view.CurrentActivity = a.player.Info().ID
	view.MessageTitle = ui.T("message.no_items_title")
	view.Message = ui.T("error.no_items")
	view.MessageLink = "/settings"
	view.MessageLinkLabel = ui.T("message.settings_link")
	return view
}

func (a *App) notFound(w http.ResponseWriter) {
	view := a.base()
	view.Kind = "message"
	view.Title = ui.T("summary.title")
	view.MessageTitle = ui.T("error.not_found")
	view.Message = ui.T("error.not_found")
	view.MessageLink = "/activities/translate"
	view.MessageLinkLabel = ui.T("summary.back")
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

func (a *App) fail(w http.ResponseWriter, err error) {
	log.Printf("error: %v", err)
	http.Error(w, ui.T("error.generic"), http.StatusInternalServerError)
}

func (a *App) countItems(r *http.Request) (int, error) {
	return content.Store{DB: a.content}.CountItems(r.Context())
}

type View struct {
	Kind               string
	Title              string
	CurrentActivity    string
	SettingsActive     bool
	Activities         []activity.Info
	HasResult          bool
	Outcome            string
	OutcomeLabel       string
	Given              string
	Accepted           []string
	ResultBCP47        string
	Points             string
	ShowScore          bool
	Progress           string
	Finished           bool
	HasPrompt          bool
	Word               string
	Instruction        string
	PromptProgress     string
	Input              string
	Choices            []translate.Choice
	SessionID          int64
	ItemID             int64
	PromptBCP47        string
	AnswerBCP47        string
	Hints              []string
	Total              string
	Max                string
	Percent            string
	Groups             []groupView
	ShowActivityTitles bool
	Error              string
	Saved              bool
	Rows               []rowView
	ImportCommand      string
	MessageTitle       string
	Message            string
	MessageLink        string
	MessageLinkLabel   string
	Layout             string
	Review             bool
	ContinueLabel      string
	PrefixMode         bool
	PromptLanguage     string
	AnswerLanguage     string
	CueHeading         string
	CueBCP47           string
	Table              []cellView
}

type cellView struct {
	Slot         string
	Show         string
	Base         string
	Cue          string
	Given        string
	Expected     string
	Outcome      string
	OutcomeLabel string
}

type groupView struct {
	Name       string
	Categories []categoryView
}

type categoryView struct {
	Label  string
	Help   string
	Hidden bool
	Fields []fieldView
}

type fieldView struct {
	Activity   string
	Key        string
	Label      string
	Help       string
	Kind       string
	Value      string
	WhenKey    string
	WhenValues string
	Hidden     bool
	Min        int
	Max        int
	Options    []optionView
}

type optionView struct {
	Value    string
	Label    string
	Selected bool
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

func (a *App) playView(sess profile.Session, p translate.Prompt, result *resultState) View {
	view := a.base()
	view.Kind = "play"
	view.Title = ui.T("activity.translate")
	view.CurrentActivity = a.player.Info().ID
	view.SessionID = sess.ID
	if result != nil {
		view.HasResult = true
		view.Outcome = result.Outcome
		view.OutcomeLabel = outcomeLabel(result.Outcome)
		view.Given = result.Given
		if strings.TrimSpace(view.Given) == "" {
			view.Given = "—"
		}
		view.Accepted = result.Accepted
		view.ResultBCP47 = bcp(result.AnswerLang)
		view.Points = formatScore(result.Points)
		if sess.Mode == "quiz" {
			view.ShowScore = true
			view.Progress = fmt.Sprintf(ui.T("result.running"), sess.Asked, sess.QuestionCount, formatScore(sess.Score))
		}
	}
	if sess.Finished {
		view.Finished = true
		view.ShowScore = true
		view.Total = formatScore(sess.Score)
		view.Max = strconv.Itoa(sess.QuestionCount)
		view.Percent = percent(sess.Score, sess.QuestionCount)
		return view
	}
	view.HasPrompt = true
	view.Word = p.Text
	view.Instruction = instruction(p.AnswerLang)
	view.Input = p.Input
	view.Choices = p.Choices
	view.ItemID = p.ItemID
	view.PromptBCP47 = bcp(p.PromptLang)
	view.AnswerBCP47 = bcp(p.AnswerLang)
	if sess.Mode == "quiz" {
		view.PromptProgress = fmt.Sprintf(ui.T("prompt.question"), sess.Asked+1, sess.QuestionCount)
	} else {
		view.PromptProgress = ui.T("prompt.instant")
	}
	return view
}

func outcomeLabel(outcome string) string {
	switch outcome {
	case grade.Exact:
		return ui.T("result.exact")
	case grade.Typo:
		return ui.T("result.typo")
	case grade.Slip:
		return ui.T("result.slip")
	case grade.Partial:
		return ui.T("result.partial")
	default:
		return ui.T("result.wrong")
	}
}

func instruction(answerLang string) string {
	if answerLang == language.Russian.Code {
		return ui.T("prompt.to_rus")
	}
	return ui.T("prompt.to_eng")
}

func bcp(code string) string {
	if lang, ok := language.ByCode(code); ok {
		return lang.BCP47()
	}
	return "und"
}

func formatScore(v float64) string {
	s := strconv.FormatFloat(v, 'f', 1, 64)
	s = strings.TrimSuffix(s, ".0")
	return strings.ReplaceAll(s, ".", ",")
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
