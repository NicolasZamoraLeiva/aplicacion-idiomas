package conjugate

import (
	"context"
	"math/rand/v2"
	"testing"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity/translate"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/grade"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/language"
)

func TestCatalog(t *testing.T) {
	if len(catalog) != len(entries) || len(catalog) < 30 {
		t.Fatalf("catalog = %d entries", len(catalog))
	}
	engOwner := map[string]int64{}
	rusOwner := map[string]int64{}
	for _, verb := range catalog {
		if verb.ID == 0 || verb.Band < 1 || verb.Band > 5 {
			t.Fatalf("verb %+v", verb)
		}
		seenRus := map[string]string{}
		for _, slot := range Slots {
			eng := verb.Form(language.English.Code, slot)
			rus := verb.Form(language.Russian.Code, slot)
			if eng == "" || rus == "" || verb.Norm(language.English.Code, slot) == "" || verb.Norm(language.Russian.Code, slot) == "" {
				t.Fatalf("empty form %d %s", verb.ID, slot)
			}
			if slot != "s3" && eng != verb.Form(language.English.Code, "inf") {
				t.Fatalf("english %s slot %s = %s", verb.Form(language.English.Code, "inf"), slot, eng)
			}
			if slot == "s3" && eng == verb.Form(language.English.Code, "inf") {
				t.Fatalf("english third person should change: %s", eng)
			}
			if prev, ok := seenRus[verb.Norm(language.Russian.Code, slot)]; ok {
				t.Fatalf("verb %d repeats %s in %s and %s", verb.ID, rus, prev, slot)
			}
			seenRus[verb.Norm(language.Russian.Code, slot)] = slot
			if owner, ok := engOwner[verb.Norm(language.English.Code, slot)]; ok && owner != verb.ID {
				t.Fatalf("english form %s belongs to %d and %d", eng, owner, verb.ID)
			}
			engOwner[verb.Norm(language.English.Code, slot)] = verb.ID
			if owner, ok := rusOwner[verb.Norm(language.Russian.Code, slot)]; ok && owner != verb.ID {
				t.Fatalf("russian form %s belongs to %d and %d", rus, owner, verb.ID)
			}
			rusOwner[verb.Norm(language.Russian.Code, slot)] = verb.ID
		}
	}
	goVerb := mustVerb(t, "go")
	if goVerb.Form("rus", "s1") != "иду" || goVerb.Form("rus", "s3") != "идёт" || goVerb.Form("eng", "s3") != "goes" {
		t.Fatalf("go: %+v", goVerb.rus)
	}
	if mustVerb(t, "eat").Form("rus", "p3") != "едят" || mustVerb(t, "want").Form("rus", "s1") != "хочу" || mustVerb(t, "want").Form("rus", "p3") != "хотят" {
		t.Fatal("irregular present")
	}
	live := mustVerb(t, "live")
	if live.Norm("rus", "s2") != language.Russian.Normalize("живешь") || live.Form("rus", "s2") != "живёшь" {
		t.Fatalf("live: %s", live.Form("rus", "s2"))
	}
	work := mustVerb(t, "work")
	got := work.Matching("eng", "work")
	if len(got) != 6 || contains(got, "s3") {
		t.Fatalf("work matches %+v", got)
	}
	if slots := work.Matching("eng", "works"); len(slots) != 1 || slots[0] != "s3" {
		t.Fatalf("works matches %+v", slots)
	}
}

func TestPrompts(t *testing.T) {
	svc := &Service{Rand: rand.New(rand.NewPCG(1, 2))}
	ctx := context.Background()
	base := Request{UserLang: "eng", TargetLang: "rus", Band: 0, Input: "choice", OptionCount: 4}
	seenKind := map[string]bool{}
	seenInf, seenFinite := false, false
	seenChoice, seenType := false, false
	seenUser, seenTarget := false, false
	seenSame, seenOther := false, false
	for i := 0; i < 200; i++ {
		req := base
		req.Exercise = KindMixed
		req.Input = "mixed"
		p, err := svc.Next(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		seenKind[p.Kind] = true
		if p.Kind == KindTable {
			if p.Input != InputTable {
				t.Fatalf("table input %s", p.Input)
			}
			filled := 0
			if len(p.Cells) != len(Slots) {
				t.Fatalf("cells %d", len(p.Cells))
			}
			for i, cell := range p.Cells {
				if cell.Slot != Slots[i] {
					t.Fatalf("cell order %v", p.Cells)
				}
				if cell.Filled {
					filled++
					if cell.Slot != p.Slot || cell.Text != p.Text {
						t.Fatalf("filled cell %+v prompt %+v", cell, p)
					}
				}
			}
			if filled != 1 {
				t.Fatalf("filled %d", filled)
			}
			continue
		}
		if p.Slot == "inf" {
			seenInf = true
		} else {
			seenFinite = true
		}
		if p.Input == "choice" {
			seenChoice = true
			if len(p.Choices) < 2 {
				t.Fatalf("choices %+v", p.Choices)
			}
			found := false
			seenValue := map[string]bool{}
			for _, choice := range p.Choices {
				if seenValue[choice.Value] {
					t.Fatalf("repeated choice %+v", p.Choices)
				}
				seenValue[choice.Value] = true
				if p.Kind == KindIdentify && choice.Value == p.Slot {
					found = true
				}
				if p.Kind != KindIdentify && choice.Value == p.AcceptedNorm[0] {
					found = true
				}
				if p.Kind != KindIdentify && !choiceBelongs(p, choice) {
					t.Fatalf("choice from another verb: %+v prompt %+v", choice, p)
				}
			}
			if !found {
				t.Fatalf("correct choice missing: %+v", p)
			}
		}
		if p.Input == "type" && len(p.Choices) == 0 {
			seenType = true
		}
		verb, ok := ByID(p.VerbID)
		if !ok {
			t.Fatal("missing verb")
		}
		switch p.Kind {
		case KindIdentify:
			if p.PromptLang != "rus" || p.Text != verb.Form("rus", p.Slot) || !contains(p.ValidSlots, p.Slot) {
				t.Fatalf("identify %+v", p)
			}
		case KindTranslate:
			if p.PromptLang != "eng" || p.AnswerLang != "rus" || p.Text != verb.Form("eng", p.Slot) || p.Accepted[0] != verb.Form("rus", p.Slot) {
				t.Fatalf("translate %+v", p)
			}
		case KindProduce:
			if p.Accepted[0] != verb.Form("rus", p.Requested) || p.Text != verb.Form(p.PromptLang, p.Slot) {
				t.Fatalf("produce %+v", p)
			}
			if p.PromptLang == "eng" {
				seenUser = true
			}
			if p.PromptLang == "rus" {
				seenTarget = true
			}
			if p.Requested == p.Slot {
				seenSame = true
			} else {
				seenOther = true
			}
		default:
			t.Fatalf("kind %s", p.Kind)
		}
	}
	for _, kind := range []string{KindIdentify, KindTable, KindTranslate, KindProduce} {
		if !seenKind[kind] {
			t.Fatalf("missing kind %s", kind)
		}
	}
	if !seenInf || !seenFinite || !seenChoice || !seenType || !seenUser || !seenTarget || !seenSame || !seenOther {
		t.Fatalf("coverage inf=%v finite=%v choice=%v type=%v user=%v target=%v same=%v other=%v", seenInf, seenFinite, seenChoice, seenType, seenUser, seenTarget, seenSame, seenOther)
	}

	only, err := svc.Next(ctx, Request{UserLang: "eng", TargetLang: "rus", Exercise: KindTable, Input: "choice", OptionCount: 4, Band: 5})
	if err != nil {
		t.Fatal(err)
	}
	verb, _ := ByID(only.VerbID)
	if verb.Band != 5 || only.Input != InputTable {
		t.Fatalf("band filter %+v band %d", only, verb.Band)
	}
	var ids []int64
	for id := int64(1); ; id++ {
		if _, ok := ByID(id); !ok {
			break
		}
		ids = append(ids, id)
	}
	again, err := svc.Next(ctx, Request{UserLang: "eng", TargetLang: "rus", Exercise: KindIdentify, Input: "type", Exclude: ids})
	if err != nil {
		t.Fatal(err)
	}
	if again.VerbID == 0 {
		t.Fatal("exclude should recycle the list")
	}

	for _, kind := range []string{KindTranslate, KindProduce} {
		wide, err := svc.Next(ctx, Request{UserLang: "eng", TargetLang: "rus", Exercise: kind, Input: "choice", OptionCount: 6})
		if err != nil {
			t.Fatal(err)
		}
		if len(wide.Choices) != 6 {
			t.Fatalf("%s choices = %d, want 6: %+v", kind, len(wide.Choices), wide.Choices)
		}
		for _, choice := range wide.Choices {
			if !choiceBelongs(wide, choice) {
				t.Fatalf("%s outside the verb: %+v", kind, choice)
			}
		}
	}
	english, err := svc.Next(ctx, Request{UserLang: "rus", TargetLang: "eng", Exercise: KindTranslate, Input: "choice", OptionCount: 6})
	if err != nil {
		t.Fatal(err)
	}
	if len(english.Choices) != 2 {
		t.Fatalf("english surfaces = %d, want the base and the third person: %+v", len(english.Choices), english.Choices)
	}
	for _, choice := range english.Choices {
		if !choiceBelongs(english, choice) {
			t.Fatalf("english choice outside the verb: %+v", choice)
		}
	}
}

func TestGrade(t *testing.T) {
	svc := &Service{Rand: rand.New(rand.NewPCG(3, 4))}
	ctx := context.Background()
	identify, err := svc.Next(ctx, Request{UserLang: "eng", TargetLang: "rus", Exercise: KindIdentify, Input: "type"})
	if err != nil {
		t.Fatal(err)
	}
	label := SlotLabel(identify.ValidSlots[0])
	if got := svc.Grade(identify, Submission{Answer: label}, grade.Limits{}); got.Outcome != grade.Exact {
		t.Fatalf("label: %+v", got)
	}
	runes := []rune(label)
	if got := svc.Grade(identify, Submission{Answer: string(runes[:len(runes)-1])}, grade.Limits{Letters: 1}); got.Points != 0.5 {
		t.Fatalf("label slip: %+v", got)
	}
	work := mustVerb(t, "work")
	ambiguous := Prompt{Kind: KindIdentify, Input: "type", ValidSlots: work.Matching("eng", "work")}
	if got := svc.Grade(ambiguous, Submission{Answer: "yo"}, grade.Limits{}); got.Outcome != grade.Exact {
		t.Fatalf("yo: %+v", got)
	}
	if got := svc.Grade(ambiguous, Submission{Answer: "él"}, grade.Limits{Letters: 3}); got.Outcome != grade.Wrong {
		t.Fatalf("él should not match work: %+v", got)
	}
	choice := identify
	choice.Input = "choice"
	if got := svc.Grade(choice, Submission{Answer: identify.Slot}, grade.Limits{Letters: 5}); got.Outcome != grade.Exact {
		t.Fatalf("choice slot: %+v", got)
	}
	if got := svc.Grade(choice, Submission{Answer: "nope"}, grade.Limits{Letters: 5}); got.Outcome != grade.Wrong {
		t.Fatalf("choice ignores tolerance: %+v", got)
	}

	live := mustVerb(t, "live")
	typed := Prompt{
		Kind: KindTranslate, Input: "type", AnswerLang: "rus",
		Accepted: []string{live.Form("rus", "s2")}, AcceptedNorm: []string{live.Norm("rus", "s2")},
	}
	if got := svc.Grade(typed, Submission{Answer: "живешь"}, grade.Limits{}); got.Outcome != grade.Exact {
		t.Fatalf("yo letter: %+v", got)
	}
	if got := svc.Grade(typed, Submission{Answer: "живеш"}, grade.Limits{Letters: 1}); got.Outcome != grade.Slip {
		t.Fatalf("missing letter: %+v", got)
	}

	table := Prompt{Kind: KindTable, Input: InputTable, AnswerLang: "rus", Cells: paradigmCells(live, "rus", "inf")}
	cells := map[string]string{}
	for _, cell := range table.Cells {
		if !cell.Filled {
			cells[cell.Slot] = cell.Text
		}
	}
	if got := svc.Grade(table, Submission{Cells: cells}, grade.Limits{}); got.Outcome != grade.Exact || got.Points != 1 {
		t.Fatalf("full table: %+v", got)
	}
	cells["s1"] = "живуу"
	got := svc.Grade(table, Submission{Cells: cells}, grade.Limits{})
	if got.Outcome != grade.Wrong || got.Points >= 1 {
		t.Fatalf("one wrong cell: %+v", got)
	}
	cells["s1"] = "живу"
	cells["s2"] = "живеш"
	got = svc.Grade(table, Submission{Cells: cells}, grade.Limits{Letters: 1})
	if got.Outcome != grade.Slip || got.Points == 1 || got.Points == 0 {
		t.Fatalf("one slip: %+v", got)
	}
	marks := Marks(table, cells, grade.Limits{Letters: 1})
	if len(marks) != len(Slots) || marks[0].Outcome != "given" || marks[0].Expected == "" {
		t.Fatalf("clue row: %+v", marks[0])
	}
	var slip CellMark
	for _, mark := range marks {
		if mark.Slot == "s2" {
			slip = mark
		}
	}
	if slip.Outcome != grade.Slip || slip.Expected != live.Form("rus", "s2") || slip.Given != "живеш" {
		t.Fatalf("slip row: %+v", slip)
	}
}

func TestValidateAndSettings(t *testing.T) {
	svc := &Service{}
	values := map[string]string{}
	for _, def := range svc.Settings() {
		values[def.Key] = def.Default
	}
	if _, err := svc.Validate(values); err != nil {
		t.Fatal(err)
	}
	values["target_lang"] = values["user_lang"]
	if _, err := svc.Validate(values); !IsSameLanguage(err) {
		t.Fatalf("err = %v", err)
	}
	want := map[string]bool{}
	for _, def := range (&translate.Service{}).Settings() {
		switch def.Key {
		case "tap_translation", "input", "option_count", "distractors", "tolerance_neighbor", "tolerance_letters", "tolerance_swap":
			want[def.Key] = true
		}
	}
	for _, def := range svc.Settings() {
		delete(want, def.Key)
		if def.Key == "option_count" && (def.ShowWhen == nil || def.ShowWhen.And == nil || !contains(def.ShowWhen.And.Values, KindIdentify) || contains(def.ShowWhen.And.Values, KindTable)) {
			t.Fatalf("option count gate: %+v", def.ShowWhen)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing answer settings %v", want)
	}
}

func mustVerb(t *testing.T, infinitive string) Verb {
	t.Helper()
	for id := int64(1); ; id++ {
		verb, ok := ByID(id)
		if !ok {
			t.Fatalf("no verb %s", infinitive)
		}
		if verb.Form("eng", "inf") == infinitive {
			return verb
		}
	}
}

func choiceBelongs(p Prompt, choice Choice) bool {
	verb, ok := ByID(p.VerbID)
	if !ok {
		return false
	}
	for _, slot := range Slots {
		if verb.Norm(p.AnswerLang, slot) == choice.Value && verb.Form(p.AnswerLang, slot) == choice.Label {
			return true
		}
	}
	return false
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
