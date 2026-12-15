package prefix

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/grade"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/language"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/ui"
)

const activityID = "prefix"

const (
	KindMixed  = "mixed"
	KindGloss  = "gloss"
	KindPrefix = "prefix"
)

// ErrNone means the selected difficulty band has no verbs.
var ErrNone = errors.New("no matching verbs")

var errPrompt = errors.New("invalid prefix prompt")

type Service struct {
	Rand *rand.Rand
}

// Row is one line of the table. Slot is an opaque id. Show is the cell that
// is already filled. Base is the infinitive written after the prefix field;
// it is empty when the blank is the translation. Answer is the text to type.
type Row struct {
	Slot       string `json:"slot"`
	Show       string `json:"show"`
	Base       string `json:"base,omitempty"`
	Answer     string `json:"answer"`
	AnswerNorm string `json:"norm"`
	Full       string `json:"full"`
}

type Prompt struct {
	FamilyID    int64  `json:"id"`
	Kind        string `json:"kind"`
	UserLang    string `json:"user"`
	TargetLang  string `json:"target"`
	Base        string `json:"base"`
	Rows        []Row  `json:"rows"`
	Instruction string `json:"-"`
	Summary     string `json:"-"`
}

type Request struct {
	UserLang   string
	TargetLang string
	Exercise   string
	Band       int
	Exclude    []int64
}

type Submission struct {
	Cells map[string]string
}

// CellMark is one row of the correction table.
type CellMark struct {
	Slot     string
	Cue      string
	Given    string
	Expected string
	Outcome  string
	Points   float64
	Distance int
}

type Family struct {
	ID      int64
	Band    int
	rusBase string
	engBase string
	forms   []pair
}

var catalog []Family

func (s *Service) Info() activity.Info {
	return activity.Info{ID: activityID, Name: ui.T("activity.prefix")}
}

func (s *Service) Settings() []activity.Setting {
	langs := []activity.Option{
		{Value: language.English.Code, Label: ui.T("lang.eng")},
		{Value: language.Russian.Code, Label: ui.T("lang.rus")},
	}
	return []activity.Setting{
		{Key: "user_lang", Category: "languages", Label: ui.T("setting.user_lang"), Help: ui.T("setting.user_lang.help"), Kind: activity.KindSelect, Options: langs, Default: language.English.Code},
		{Key: "target_lang", Category: "languages", Label: ui.T("setting.target_lang"), Help: ui.T("setting.target_lang.help"), Kind: activity.KindSelect, Options: langs, Default: language.Russian.Code},
		{Key: "exercise", Category: "exercises", Label: ui.T("setting.exercise"), Help: ui.T("setting.exercise.prefix.help"), Kind: activity.KindSelect, Default: KindMixed, Options: []activity.Option{
			{Value: KindMixed, Label: ui.T("setting.exercise.mixed")},
			{Value: KindGloss, Label: ui.T("setting.exercise.gloss")},
			{Value: KindPrefix, Label: ui.T("setting.exercise.prefix")},
		}},
		{Key: "mode", Category: "session", Label: ui.T("setting.mode"), Help: ui.T("setting.mode.help"), Kind: activity.KindSelect, Default: "instant", Options: []activity.Option{
			{Value: "instant", Label: ui.T("setting.mode.instant")},
			{Value: "quiz", Label: ui.T("setting.mode.quiz")},
		}},
		{Key: "quiz_size", Category: "session", Label: ui.T("setting.quiz_size"), Help: ui.T("setting.quiz_size.verbs.help"), Kind: activity.KindInt, Min: 1, Max: 50, Default: "10", ShowWhen: &activity.ShowWhen{Key: "mode", Values: []string{"quiz"}}},
		{Key: "tolerance_neighbor", Category: "tolerance", Label: ui.T("setting.tolerance.neighbor"), Help: ui.T("setting.tolerance.neighbor.help"), Kind: activity.KindInt, Min: 0, Max: 3, Default: "1"},
		{Key: "tolerance_letters", Category: "tolerance", Label: ui.T("setting.tolerance.letters"), Help: ui.T("setting.tolerance.letters.help"), Kind: activity.KindInt, Min: 0, Max: 3, Default: "1"},
		{Key: "tolerance_swap", Category: "tolerance", Label: ui.T("setting.tolerance.swap"), Help: ui.T("setting.tolerance.swap.help"), Kind: activity.KindInt, Min: 0, Max: 3, Default: "1"},
		{Key: "difficulty", Category: "verbs", Label: ui.T("setting.difficulty"), Help: ui.T("setting.difficulty.prefix.help"), Kind: activity.KindSelect, Default: "0", Options: []activity.Option{
			{Value: "0", Label: ui.T("setting.difficulty.any")},
			{Value: "1", Label: ui.T("setting.difficulty.1")},
			{Value: "2", Label: ui.T("setting.difficulty.2")},
			{Value: "3", Label: ui.T("setting.difficulty.3")},
			{Value: "4", Label: ui.T("setting.difficulty.4")},
			{Value: "5", Label: ui.T("setting.difficulty.5")},
		}},
	}
}

func (s *Service) Validate(values map[string]string) (map[string]string, error) {
	clean, err := activity.Check(s.Settings(), values)
	if err != nil {
		return nil, err
	}
	if clean["user_lang"] == clean["target_lang"] {
		return nil, errSameLanguage
	}
	return clean, nil
}

type sameLanguageError struct{}

func (sameLanguageError) Error() string { return "same language" }

var errSameLanguage = sameLanguageError{}

func IsSameLanguage(err error) bool { return err == errSameLanguage }

func (s *Service) Next(req Request) (Prompt, error) {
	fam, err := s.pick(req.TargetLang, req.Band, req.Exclude)
	if err != nil {
		return Prompt{}, err
	}
	kind := req.Exercise
	if kind != KindGloss && kind != KindPrefix {
		kind = []string{KindGloss, KindPrefix}[s.rng().IntN(2)]
	}
	return materialize(fam, kind, req.UserLang, req.TargetLang), nil
}

func materialize(fam Family, kind, user, target string) Prompt {
	rows := fam.rows(target)
	p := Prompt{
		FamilyID:   fam.ID,
		Kind:       kind,
		UserLang:   user,
		TargetLang: target,
		Base:       fam.base(target),
		Rows:       make([]Row, 0, len(rows)),
	}
	answerLang := user
	if kind == KindPrefix {
		answerLang = target
	}
	for i, form := range rows {
		targetSide := fam.side(form, target)
		userSide := fam.side(form, user)
		row := Row{
			Slot: strconv.Itoa(i),
			Full: targetSide.text,
		}
		if kind == KindPrefix {
			row.Show = userSide.text
			row.Base = p.Base
			row.Answer = targetSide.prefix
		} else {
			row.Show = targetSide.text
			row.Answer = userSide.text
		}
		row.AnswerNorm = normalize(answerLang, row.Answer)
		p.Rows = append(p.Rows, row)
	}
	return p.withText()
}

func (p Prompt) withText() Prompt {
	name := lowerFirst(ui.T("lang." + p.TypedLang()))
	if p.Kind == KindPrefix {
		p.Instruction = fmt.Sprintf(ui.T("prompt.prefix.write"), name)
		p.Summary = p.Base + " · " + ui.T("prompt.prefix.summary.write")
	} else {
		p.Instruction = fmt.Sprintf(ui.T("prompt.prefix.gloss"), name)
		p.Summary = p.Base + " · " + ui.T("prompt.prefix.summary.gloss")
	}
	return p
}

// TypedLang is the language of the blanks.
func (p Prompt) TypedLang() string {
	if p.Kind == KindPrefix {
		return p.TargetLang
	}
	return p.UserLang
}

func (s *Service) Grade(p Prompt, sub Submission, limits grade.Limits) grade.Result {
	marks := Marks(p, sub.Cells, limits)
	if len(marks) == 0 {
		return grade.Result{Outcome: grade.Wrong, Distance: -1}
	}
	var points float64
	outcome := grade.Exact
	distance := 0
	for _, mark := range marks {
		points += mark.Points
		outcome = worse(outcome, mark.Outcome)
		if mark.Distance > 0 {
			distance += mark.Distance
		}
	}
	return grade.Result{Outcome: outcome, Points: points / float64(len(marks)), Distance: distance}
}

func Marks(p Prompt, given map[string]string, limits grade.Limits) []CellMark {
	lang := p.TypedLang()
	script := ""
	if prof, ok := language.ByCode(lang); ok {
		script = prof.Script
	}
	out := make([]CellMark, 0, len(p.Rows))
	for _, row := range p.Rows {
		raw := ""
		if given != nil {
			raw = given[row.Slot]
		}
		got := gradeCell(raw, row, lang, script, limits)
		out = append(out, CellMark{
			Slot:     row.Slot,
			Cue:      row.Show,
			Given:    displayAnswer(raw, row),
			Expected: displayExpected(row),
			Outcome:  got.Outcome,
			Points:   got.Points,
			Distance: got.Distance,
		})
	}
	return out
}

func gradeCell(raw string, row Row, lang, script string, limits grade.Limits) grade.Result {
	if row.AnswerNorm == "" {
		if strings.TrimSpace(raw) == "" {
			return grade.Result{Outcome: grade.Exact, Points: 1}
		}
		return grade.Result{Outcome: grade.Wrong, Distance: utf8.RuneCountInString(strings.TrimSpace(raw))}
	}
	return grade.Evaluate(normalize(lang, raw), []string{row.AnswerNorm}, limits, script)
}

func displayAnswer(raw string, row Row) string {
	raw = strings.TrimSpace(raw)
	if row.Base == "" {
		if raw == "" {
			return "—"
		}
		return raw
	}
	raw = strings.Map(func(r rune) rune {
		if r == '-' || r == '‐' || r == '‑' || r == '–' || r == '—' || unicode.IsSpace(r) {
			return -1
		}
		return r
	}, raw)
	if raw == "" {
		return row.Base
	}
	return raw + row.Base
}

func displayExpected(row Row) string {
	if row.Base == "" {
		if row.Answer == "" {
			return "—"
		}
		return row.Answer
	}
	return row.Full
}

// DisplayGiven is the attempt line stored for the summary.
func DisplayGiven(p Prompt, cells map[string]string) string {
	parts := make([]string, 0, len(p.Rows))
	for _, row := range p.Rows {
		raw := ""
		if cells != nil {
			raw = cells[row.Slot]
		}
		parts = append(parts, row.Show+" → "+displayAnswer(raw, row))
	}
	return strings.Join(parts, " · ")
}

func (p Prompt) Marshal() (string, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func Unmarshal(raw string) (Prompt, error) {
	var p Prompt
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return Prompt{}, err
	}
	if p.FamilyID == 0 || (p.Kind != KindGloss && p.Kind != KindPrefix) || len(p.Rows) < 2 {
		return Prompt{}, errPrompt
	}
	if p.UserLang == "" || p.TargetLang == "" || p.UserLang == p.TargetLang || p.Base == "" {
		return Prompt{}, errPrompt
	}
	for _, row := range p.Rows {
		if row.Slot == "" || row.Show == "" || row.Full == "" {
			return Prompt{}, errPrompt
		}
		if p.Kind == KindPrefix && row.Base == "" {
			return Prompt{}, errPrompt
		}
	}
	return p.withText(), nil
}

// Answer is the text the learner should type for a visible cue.
// The cue is the filled cell: the target form when translating, the gloss
// when writing the prefix.
func Answer(targetLang, userLang, kind, cue string) (string, bool) {
	var found string
	n := 0
	for _, fam := range catalog {
		if len(fam.rows(targetLang)) < 2 {
			continue
		}
		for _, form := range fam.rows(targetLang) {
			targetSide := fam.side(form, targetLang)
			userSide := fam.side(form, userLang)
			switch kind {
			case KindGloss:
				if targetSide.text != cue {
					continue
				}
				found = userSide.text
			case KindPrefix:
				if userSide.text != cue {
					continue
				}
				found = targetSide.prefix
			default:
				return "", false
			}
			n++
		}
	}
	if n != 1 {
		return "", false
	}
	return found, true
}

func (f Family) base(lang string) string {
	if lang == language.English.Code {
		return f.engBase
	}
	return f.rusBase
}

func (f Family) side(form pair, lang string) side {
	if lang == language.English.Code {
		return form.eng
	}
	return form.rus
}

func (f Family) rows(lang string) []pair {
	base := f.base(lang)
	out := make([]pair, 0, len(f.forms))
	for _, form := range f.forms {
		s := f.side(form, lang)
		if s.prefix+base == s.text {
			out = append(out, form)
		}
	}
	return out
}

func (s *Service) pick(lang string, band int, exclude []int64) (Family, error) {
	fam, err := s.pickFrom(lang, band, exclude)
	if errors.Is(err, ErrNone) && len(exclude) > 0 {
		fam, err = s.pickFrom(lang, band, nil)
	}
	return fam, err
}

func (s *Service) pickFrom(lang string, band int, exclude []int64) (Family, error) {
	skip := map[int64]bool{}
	for _, id := range exclude {
		skip[id] = true
	}
	var pool []Family
	for _, fam := range catalog {
		if skip[fam.ID] || (band != 0 && fam.Band != band) || len(fam.rows(lang)) < 2 {
			continue
		}
		pool = append(pool, fam)
	}
	if len(pool) == 0 {
		return Family{}, ErrNone
	}
	return pool[s.rng().IntN(len(pool))], nil
}

func (s *Service) rng() *rand.Rand {
	if s.Rand == nil {
		s.Rand = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}
	return s.Rand
}

func normalize(lang, text string) string {
	prof, ok := language.ByCode(lang)
	if !ok {
		return strings.TrimSpace(text)
	}
	return prof.Normalize(text)
}

func worse(a, b string) string {
	if outcomeRank(a) >= outcomeRank(b) {
		return a
	}
	return b
}

func outcomeRank(outcome string) int {
	switch outcome {
	case grade.Exact:
		return 0
	case grade.Typo:
		return 1
	case grade.Slip:
		return 2
	case grade.Partial:
		return 3
	default:
		return 4
	}
}

func lowerFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToLower(r)) + s[size:]
}
