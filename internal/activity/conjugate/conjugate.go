package conjugate

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/grade"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/language"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/ui"
)

const activityID = "conjugate"

const (
	KindMixed     = "mixed"
	KindIdentify  = "identify"
	KindTable     = "table"
	KindTranslate = "translate"
	KindProduce   = "produce"
	InputTable    = "table"
)

// ErrNone means the selected difficulty band has no verbs.
var ErrNone = errors.New("no matching verbs")

var errPrompt = errors.New("invalid conjugation prompt")

type Service struct {
	Rand *rand.Rand
}

type Choice struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type Cell struct {
	Slot       string
	Text       string
	Normalized string
	Filled     bool
}

type Prompt struct {
	VerbID       int64
	Kind         string
	PromptLang   string
	AnswerLang   string
	Slot         string
	Requested    string
	Text         string
	Input        string
	Choices      []Choice
	Cells        []Cell
	ValidSlots   []string
	Accepted     []string
	AcceptedNorm []string
	Instruction  string
	ChoiceLegend string
	TypeLabel    string
	Summary      string
}

type Request struct {
	UserLang    string
	TargetLang  string
	Exercise    string
	Band        int
	Input       string
	OptionCount int
	Distractors string
	Exclude     []int64
}

type Submission struct {
	Answer string
	Cells  map[string]string
}

func (s *Service) Info() activity.Info {
	return activity.Info{ID: activityID, Name: ui.T("activity.conjugate")}
}

func (s *Service) Settings() []activity.Setting {
	langs := []activity.Option{
		{Value: language.English.Code, Label: ui.T("lang.eng")},
		{Value: language.Russian.Code, Label: ui.T("lang.rus")},
	}
	openExercise := &activity.ShowWhen{Key: "exercise", Values: []string{KindMixed, KindIdentify, KindTranslate, KindProduce}}
	return []activity.Setting{
		{Key: "user_lang", Category: "languages", Label: ui.T("setting.user_lang"), Help: ui.T("setting.user_lang.help"), Kind: activity.KindSelect, Options: langs, Default: language.English.Code},
		{Key: "target_lang", Category: "languages", Label: ui.T("setting.target_lang"), Help: ui.T("setting.target_lang.help"), Kind: activity.KindSelect, Options: langs, Default: language.Russian.Code},
		{Key: "exercise", Category: "exercises", Label: ui.T("setting.exercise"), Help: ui.T("setting.exercise.help"), Kind: activity.KindSelect, Default: KindMixed, Options: []activity.Option{
			{Value: KindMixed, Label: ui.T("setting.exercise.mixed")},
			{Value: KindIdentify, Label: ui.T("setting.exercise.identify")},
			{Value: KindTable, Label: ui.T("setting.exercise.table")},
			{Value: KindTranslate, Label: ui.T("setting.exercise.translate")},
			{Value: KindProduce, Label: ui.T("setting.exercise.produce")},
		}},
		{Key: "mode", Category: "session", Label: ui.T("setting.mode"), Help: ui.T("setting.mode.help"), Kind: activity.KindSelect, Default: "instant", Options: []activity.Option{
			{Value: "instant", Label: ui.T("setting.mode.instant")},
			{Value: "quiz", Label: ui.T("setting.mode.quiz")},
		}},
		{Key: "quiz_size", Category: "session", Label: ui.T("setting.quiz_size"), Help: ui.T("setting.quiz_size.verbs.help"), Kind: activity.KindInt, Min: 1, Max: 50, Default: "10", ShowWhen: &activity.ShowWhen{Key: "mode", Values: []string{"quiz"}}},
		{Key: "tap_translation", Category: "answer", Label: ui.T("setting.tap_answer"), Help: ui.T("setting.tap_answer.help"), Kind: activity.KindBool, Default: "1"},
		{Key: "input", Category: "answer", Label: ui.T("setting.input"), Help: ui.T("setting.input.verbs.help"), Kind: activity.KindSelect, Default: "choice", ShowWhen: openExercise, Options: []activity.Option{
			{Value: "choice", Label: ui.T("setting.input.choice")},
			{Value: "type", Label: ui.T("setting.input.type")},
			{Value: "mixed", Label: ui.T("setting.input.mixed")},
		}},
		{Key: "option_count", Category: "answer", Label: ui.T("setting.option_count"), Help: ui.T("setting.option_count.help"), Kind: activity.KindInt, Min: 3, Max: 6, Default: "4", ShowWhen: shownForInput("choice", "mixed")},
		{Key: "distractors", Category: "answer", Label: ui.T("setting.distractors"), Help: ui.T("setting.distractors.help"), Kind: activity.KindSelect, Default: "random", ShowWhen: shownForInput("choice", "mixed"), Options: []activity.Option{
			{Value: "random", Label: ui.T("setting.distractors.random")},
			{Value: "length", Label: ui.T("setting.distractors.length")},
		}},
		{Key: "tolerance_neighbor", Category: "tolerance", Label: ui.T("setting.tolerance.neighbor"), Help: ui.T("setting.tolerance.neighbor.help"), Kind: activity.KindInt, Min: 0, Max: 3, Default: "1", ShowWhen: shownForInput("type", "mixed")},
		{Key: "tolerance_letters", Category: "tolerance", Label: ui.T("setting.tolerance.letters"), Help: ui.T("setting.tolerance.letters.help"), Kind: activity.KindInt, Min: 0, Max: 3, Default: "1", ShowWhen: shownForInput("type", "mixed")},
		{Key: "tolerance_swap", Category: "tolerance", Label: ui.T("setting.tolerance.swap"), Help: ui.T("setting.tolerance.swap.help"), Kind: activity.KindInt, Min: 0, Max: 3, Default: "1", ShowWhen: shownForInput("type", "mixed")},
		{Key: "difficulty", Category: "verbs", Label: ui.T("setting.difficulty"), Help: ui.T("setting.difficulty.verbs.help"), Kind: activity.KindSelect, Default: "0", Options: []activity.Option{
			{Value: "0", Label: ui.T("setting.difficulty.any")},
			{Value: "1", Label: ui.T("setting.difficulty.1")},
			{Value: "2", Label: ui.T("setting.difficulty.2")},
			{Value: "3", Label: ui.T("setting.difficulty.3")},
			{Value: "4", Label: ui.T("setting.difficulty.4")},
			{Value: "5", Label: ui.T("setting.difficulty.5")},
		}},
	}
}

func shownForInput(values ...string) *activity.ShowWhen {
	return &activity.ShowWhen{
		Key:    "input",
		Values: values,
		And:    &activity.ShowWhen{Key: "exercise", Values: []string{KindMixed, KindIdentify, KindTranslate, KindProduce}},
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

func (s *Service) Next(_ context.Context, req Request) (Prompt, error) {
	verb, err := s.pick(req.Band, req.Exclude)
	if err != nil {
		return Prompt{}, err
	}
	kind := req.Exercise
	switch kind {
	case KindIdentify, KindTable, KindTranslate, KindProduce:
	default:
		kind = []string{KindIdentify, KindTable, KindTranslate, KindProduce}[s.rng().IntN(4)]
	}
	slot := Slots[s.rng().IntN(len(Slots))]
	p := Prompt{
		VerbID:     verb.ID,
		Kind:       kind,
		Slot:       slot,
		PromptLang: req.TargetLang,
		AnswerLang: req.TargetLang,
		Input:      s.inputMode(req.Input),
	}
	switch kind {
	case KindTable:
		p.Input = InputTable
	case KindTranslate:
		p.PromptLang = req.UserLang
	case KindProduce:
		p.Requested = Slots[s.rng().IntN(len(Slots))]
		if s.rng().IntN(2) == 0 {
			p.PromptLang = req.UserLang
		}
	}
	p = materialize(verb, p)
	if (p.Kind == KindTranslate || p.Kind == KindProduce) && (len(p.AcceptedNorm) == 0 || p.AcceptedNorm[0] == "") {
		return Prompt{}, fmt.Errorf("conjugate: empty answer")
	}
	if p.Input == "choice" {
		p.Choices = s.choices(p, req.OptionCount, req.Distractors == "length")
	}
	return p, nil
}

func materialize(verb Verb, p Prompt) Prompt {
	switch p.Kind {
	case KindIdentify:
		p.Text = verb.Form(p.AnswerLang, p.Slot)
		p.ValidSlots = verb.Matching(p.AnswerLang, p.Text)
		p.Accepted = nil
		p.AcceptedNorm = nil
		for _, slot := range p.ValidSlots {
			label := SlotLabel(slot)
			p.Accepted = append(p.Accepted, label)
			p.AcceptedNorm = append(p.AcceptedNorm, fold(label))
		}
		p.Instruction = ui.T("prompt.identify")
		p.ChoiceLegend = ui.T("prompt.choose.identify")
		p.TypeLabel = ui.T("prompt.type.identify")
		p.Summary = p.Text
	case KindTable:
		p.Text = verb.Form(p.AnswerLang, p.Slot)
		p.Cells = paradigmCells(verb, p.AnswerLang, p.Slot)
		p.Accepted = nil
		for _, cell := range p.Cells {
			p.Accepted = append(p.Accepted, SlotLabel(cell.Slot)+": "+cell.Text)
		}
		p.Instruction = fmt.Sprintf(ui.T("prompt.table"), langPhrase(p.AnswerLang))
		p.Summary = fmt.Sprintf("%s · %s: %s", ui.T("prompt.table.short"), SlotLabel(p.Slot), p.Text)
	case KindTranslate:
		p.Text = verb.Form(p.PromptLang, p.Slot)
		p.Accepted = []string{verb.Form(p.AnswerLang, p.Slot)}
		p.AcceptedNorm = []string{verb.Norm(p.AnswerLang, p.Slot)}
		p.Instruction = fmt.Sprintf(ui.T("prompt.same_form"), langPhrase(p.AnswerLang), lowerFirst(SlotLabel(p.Slot)))
		p.ChoiceLegend = ui.T("prompt.choose.form")
		p.TypeLabel = ui.T("prompt.type.form")
		p.Summary = p.Text + " · " + SlotLabel(p.Slot)
	case KindProduce:
		p.Text = verb.Form(p.PromptLang, p.Slot)
		p.Accepted = []string{verb.Form(p.AnswerLang, p.Requested)}
		p.AcceptedNorm = []string{verb.Norm(p.AnswerLang, p.Requested)}
		p.Instruction = fmt.Sprintf(ui.T("prompt.produce"), langPhrase(p.AnswerLang), lowerFirst(SlotLabel(p.Requested)))
		p.ChoiceLegend = ui.T("prompt.choose.form")
		p.TypeLabel = ui.T("prompt.type.form")
		p.Summary = p.Text + " → " + SlotLabel(p.Requested)
	}
	return p
}

func paradigmCells(verb Verb, lang, filled string) []Cell {
	out := make([]Cell, 0, len(Slots))
	for _, slot := range Slots {
		out = append(out, Cell{
			Slot:       slot,
			Text:       verb.Form(lang, slot),
			Normalized: verb.Norm(lang, slot),
			Filled:     slot == filled,
		})
	}
	return out
}

// Restore rebuilds a stored prompt from the verb list so the answer key stays
// the one the learner was shown.
func Restore(p Prompt) (Prompt, error) {
	verb, ok := ByID(p.VerbID)
	if !ok || p.Slot == "" {
		return Prompt{}, errPrompt
	}
	switch p.Kind {
	case KindIdentify, KindTable, KindTranslate:
	case KindProduce:
		if p.Requested == "" {
			return Prompt{}, errPrompt
		}
	default:
		return Prompt{}, errPrompt
	}
	return materialize(verb, p), nil
}

func (s *Service) Grade(p Prompt, sub Submission, limits grade.Limits) grade.Result {
	switch {
	case p.Input == InputTable:
		return gradeTable(p, sub.Cells, limits)
	case p.Kind == KindIdentify && p.Input == "choice":
		return gradeSlot(sub.Answer, p.ValidSlots)
	case p.Kind == KindIdentify:
		return gradeLabel(sub.Answer, p.ValidSlots, limits)
	default:
		if p.Input == "choice" {
			limits = grade.Limits{}
		}
		prof, _ := language.ByCode(p.AnswerLang)
		return grade.Evaluate(prof.Normalize(sub.Answer), p.AcceptedNorm, limits, prof.Script)
	}
}

func DisplayGiven(p Prompt, sub Submission) string {
	if p.Input == InputTable {
		parts := make([]string, 0, len(p.Cells))
		for _, cell := range p.Cells {
			text := cell.Text
			if !cell.Filled {
				text = strings.TrimSpace(sub.Cells[cell.Slot])
				if text == "" {
					text = "—"
				}
			}
			parts = append(parts, SlotLabel(cell.Slot)+": "+text)
		}
		return strings.Join(parts, " · ")
	}
	if p.Input == "choice" {
		for _, choice := range p.Choices {
			if choice.Value == sub.Answer {
				return choice.Label
			}
		}
	}
	return sub.Answer
}

// CellMark is one row of the correction table. Filled rows were the clue,
// so they are not graded.
type CellMark struct {
	Slot     string
	Given    string
	Expected string
	Filled   bool
	Outcome  string
	Points   float64
	Distance int
}

func Marks(p Prompt, given map[string]string, limits grade.Limits) []CellMark {
	prof, _ := language.ByCode(p.AnswerLang)
	out := make([]CellMark, 0, len(p.Cells))
	for _, cell := range p.Cells {
		mark := CellMark{Slot: cell.Slot, Expected: cell.Text, Filled: cell.Filled}
		if cell.Filled {
			mark.Given = cell.Text
			mark.Outcome = "given"
			out = append(out, mark)
			continue
		}
		raw := ""
		if given != nil {
			raw = strings.TrimSpace(given[cell.Slot])
		}
		mark.Given = raw
		got := grade.Evaluate(prof.Normalize(raw), []string{cell.Normalized}, limits, prof.Script)
		mark.Outcome = got.Outcome
		mark.Points = got.Points
		mark.Distance = got.Distance
		out = append(out, mark)
	}
	return out
}

func gradeTable(p Prompt, given map[string]string, limits grade.Limits) grade.Result {
	var points float64
	n := 0
	outcome := grade.Exact
	distance := 0
	for _, mark := range Marks(p, given, limits) {
		if mark.Filled {
			continue
		}
		n++
		points += mark.Points
		outcome = worse(outcome, mark.Outcome)
		if mark.Distance > 0 {
			distance += mark.Distance
		}
	}
	if n == 0 {
		return grade.Result{Outcome: grade.Wrong, Distance: -1}
	}
	return grade.Result{Outcome: outcome, Points: points / float64(n), Distance: distance}
}

func gradeSlot(given string, slots []string) grade.Result {
	for _, slot := range slots {
		if given == slot {
			return grade.Result{Outcome: grade.Exact, Points: 1}
		}
	}
	return grade.Result{Outcome: grade.Wrong, Distance: -1}
}

func gradeLabel(given string, slots []string, limits grade.Limits) grade.Result {
	folded := fold(given)
	if folded == "" {
		return grade.Result{Outcome: grade.Wrong, Distance: -1}
	}
	longs := make([]string, 0, len(slots))
	for _, slot := range slots {
		long := fold(SlotLabel(slot))
		if folded == long {
			return grade.Result{Outcome: grade.Exact, Points: 1, Matched: long}
		}
		for _, alias := range shortAliases[slot] {
			if folded == alias {
				return grade.Result{Outcome: grade.Exact, Points: 1, Matched: alias}
			}
		}
		longs = append(longs, long)
	}
	return grade.Evaluate(folded, longs, limits, "Latn")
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

func (s *Service) choices(p Prompt, count int, similar bool) []Choice {
	if count < 2 {
		count = 2
	}
	var correct Choice
	var pool []Choice
	if p.Kind == KindIdentify {
		correct = Choice{Value: p.Slot, Label: SlotLabel(p.Slot)}
		valid := map[string]bool{}
		for _, slot := range p.ValidSlots {
			valid[slot] = true
		}
		for _, slot := range Slots {
			if valid[slot] {
				continue
			}
			pool = append(pool, Choice{Value: slot, Label: SlotLabel(slot)})
		}
	} else {
		correct = Choice{Value: p.AcceptedNorm[0], Label: p.Accepted[0]}
		pool = sameVerbForms(p)
	}
	return assemble(s.rng(), correct, pool, count, similar)
}

// sameVerbForms is every other surface of the prompted verb in the answer
// language. Repeated surfaces, such as the English persons that match the
// infinitive, count once.
func sameVerbForms(p Prompt) []Choice {
	verb, ok := ByID(p.VerbID)
	if !ok || len(p.AcceptedNorm) == 0 {
		return nil
	}
	var out []Choice
	for _, slot := range Slots {
		norm := verb.Norm(p.AnswerLang, slot)
		if norm == "" || norm == p.AcceptedNorm[0] {
			continue
		}
		out = append(out, Choice{Value: norm, Label: verb.Form(p.AnswerLang, slot)})
	}
	return out
}

func assemble(rng *rand.Rand, correct Choice, pool []Choice, count int, similar bool) []Choice {
	targetLen := utf8.RuneCountInString(correct.Label)
	seen := map[string]bool{correct.Value: true}
	var primary, rest []Choice
	for _, choice := range pool {
		if seen[choice.Value] || choice.Value == "" {
			continue
		}
		seen[choice.Value] = true
		if similar && abs(utf8.RuneCountInString(choice.Label)-targetLen) <= 1 {
			primary = append(primary, choice)
		} else {
			rest = append(rest, choice)
		}
	}
	rng.Shuffle(len(primary), func(i, j int) { primary[i], primary[j] = primary[j], primary[i] })
	rng.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	out := []Choice{correct}
	for _, choice := range append(primary, rest...) {
		if len(out) >= count {
			break
		}
		out = append(out, choice)
	}
	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func (s *Service) pick(band int, exclude []int64) (Verb, error) {
	verb, err := s.pickFrom(band, exclude)
	if errors.Is(err, ErrNone) && len(exclude) > 0 {
		verb, err = s.pickFrom(band, nil)
	}
	return verb, err
}

func (s *Service) pickFrom(band int, exclude []int64) (Verb, error) {
	skip := map[int64]bool{}
	for _, id := range exclude {
		skip[id] = true
	}
	var pool []Verb
	for id := int64(1); ; id++ {
		verb, ok := ByID(id)
		if !ok {
			break
		}
		if skip[verb.ID] || (band != 0 && verb.Band != band) {
			continue
		}
		pool = append(pool, verb)
	}
	if len(pool) == 0 {
		return Verb{}, ErrNone
	}
	return pool[s.rng().IntN(len(pool))], nil
}

func (s *Service) inputMode(input string) string {
	if input == "mixed" {
		if s.rng().IntN(2) == 0 {
			return "type"
		}
		return "choice"
	}
	if input == "type" {
		return "type"
	}
	return "choice"
}

func (s *Service) rng() *rand.Rand {
	if s.Rand == nil {
		s.Rand = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}
	return s.Rand
}

func SlotLabel(slot string) string {
	return ui.T("slot." + slot)
}

func langPhrase(code string) string {
	return lowerFirst(ui.T("lang." + code))
}

func lowerFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToLower(r)) + s[size:]
}

func fold(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(text)) {
		switch r {
		case 'á', 'à', 'ä', 'â':
			r = 'a'
		case 'é', 'è', 'ë', 'ê':
			r = 'e'
		case 'í', 'ì', 'ï', 'î':
			r = 'i'
		case 'ó', 'ò', 'ö', 'ô':
			r = 'o'
		case 'ú', 'ù', 'ü', 'û':
			r = 'u'
		}
		if unicode.IsLetter(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// shortAliases are exact only. Fuzzy matching stays on the full person label,
// so a one-letter slip cannot turn "yo" into another person.
var shortAliases = map[string][]string{
	"s1": {"yo", "primerapersonasingular"},
	"s2": {"tu", "segundapersonasingular"},
	"s3": {"el", "ella", "tercerapersonasingular"},
	"p1": {"nosotros", "nosotras", "primerapersonaplural"},
	"p2": {"vosotros", "vosotras", "ustedes", "segundapersonaplural"},
	"p3": {"ellos", "ellas", "tercerapersonaplural"},
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
