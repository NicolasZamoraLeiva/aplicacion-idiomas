package decline

import (
	"context"
	"math/rand/v2"
	"testing"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/grade"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/language"
)

func TestCatalog(t *testing.T) {
	if len(catalog) != len(entries) || len(catalog) < 40 {
		t.Fatalf("catalog = %d entries", len(catalog))
	}
	rusOwner := map[string]int64{}
	for _, noun := range catalog {
		if noun.ID == 0 || noun.Band < 1 || noun.Band > 5 {
			t.Fatalf("noun %+v", noun)
		}
		seenEn := map[string]bool{}
		for _, slot := range Cases {
			eng := noun.Form(language.English.Code, slot)
			rus := noun.Form(language.Russian.Code, slot)
			if eng == "" || rus == "" || noun.Norm(language.English.Code, slot) == "" || noun.Norm(language.Russian.Code, slot) == "" {
				t.Fatalf("empty form %d %s", noun.ID, slot)
			}
			if seenEn[noun.Norm(language.English.Code, slot)] {
				t.Fatalf("english %s repeats %s", noun.Form(language.English.Code, Nom), slot)
			}
			seenEn[noun.Norm(language.English.Code, slot)] = true
			if owner, ok := rusOwner[noun.Norm(language.Russian.Code, slot)]; ok && owner != noun.ID {
				t.Fatalf("russian form %s belongs to %d and %d", rus, owner, noun.ID)
			}
			rusOwner[noun.Norm(language.Russian.Code, slot)] = noun.ID
		}
	}
	book := mustNoun(t, "book")
	if book.Form("rus", Gen) != "книги" || book.Form("rus", Acc) != "книгу" || book.Form("rus", Ins) != "книгой" {
		t.Fatalf("book: %+v", book.rus)
	}
	if book.Norm("rus", Ins) != language.Russian.Normalize("книгой") {
		t.Fatal("book instrumental norm")
	}
	day := mustNoun(t, "day")
	if day.Form("rus", Ins) != "днём" || day.Norm("rus", Ins) != language.Russian.Normalize("днем") {
		t.Fatalf("day: %s", day.Form("rus", Ins))
	}
	table := mustNoun(t, "table")
	if slots := table.Matching("rus", "стол"); len(slots) != 2 || slots[0] != Nom || slots[1] != Acc {
		t.Fatalf("стол matches %+v", slots)
	}
	if slots := table.Matching("rus", "стола"); len(slots) != 1 || slots[0] != Gen {
		t.Fatalf("стола matches %+v", slots)
	}
	child := mustNoun(t, "child")
	if child.Form("rus", Gen) != "ребёнка" || child.Norm("rus", Gen) != "ребенка" {
		t.Fatalf("child: %s %s", child.Form("rus", Gen), child.Norm("rus", Gen))
	}
}

func TestPromptsAndSameWordChoices(t *testing.T) {
	svc := &Service{Rand: rand.New(rand.NewPCG(1, 2))}
	ctx := context.Background()
	base := Request{UserLang: "eng", TargetLang: "rus", Band: 0, Input: "choice", OptionCount: 6, PromptLang: "mixed"}
	seenKind := map[string]bool{}
	seenUser, seenTarget := false, false
	seenChoice, seenType := false, false
	for i := 0; i < 180; i++ {
		req := base
		req.Exercise = KindMixed
		req.Input = "mixed"
		p, err := svc.Next(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		seenKind[p.Kind] = true
		noun, ok := ByID(p.NounID)
		if !ok {
			t.Fatal("missing noun")
		}
		if p.Kind == KindTable {
			if p.Input != InputTable || len(p.Cells) != len(Cases) {
				t.Fatalf("table %+v", p)
			}
			filled := 0
			for i, cell := range p.Cells {
				if cell.Slot != Cases[i] || cell.Text != noun.Form("rus", cell.Slot) {
					t.Fatalf("cell %+v", cell)
				}
				if cell.Filled {
					filled++
					if cell.Slot != p.Slot {
						t.Fatalf("filled %+v", cell)
					}
				}
			}
			if filled != 1 {
				t.Fatalf("filled %d", filled)
			}
			continue
		}
		if p.Input == "choice" {
			seenChoice = true
			if len(p.Choices) < 2 {
				t.Fatalf("choices %+v", p.Choices)
			}
		}
		if p.Input == "type" && len(p.Choices) == 0 {
			seenType = true
		}
		switch p.Kind {
		case KindIdentify:
			if p.PromptLang != "rus" || p.Text != noun.Form("rus", p.Slot) || !contains(p.ValidSlots, p.Slot) {
				t.Fatalf("identify %+v", p)
			}
			for _, choice := range p.Choices {
				if !contains(Cases, choice.Value) {
					t.Fatalf("identify choice is not a case: %+v", choice)
				}
			}
		case KindProduce:
			if p.Text != noun.Form(p.PromptLang, Nom) || p.Accepted[0] != noun.Form("rus", p.Slot) {
				t.Fatalf("produce %+v", p)
			}
			if p.PromptLang == "rus" && p.Slot == Nom {
				t.Fatal("produce should not ask to copy the nominative")
			}
			if p.PromptLang == "eng" {
				seenUser = true
			}
			if p.PromptLang == "rus" {
				seenTarget = true
			}
			owned := map[string]bool{}
			for _, slot := range Cases {
				owned[noun.Norm("rus", slot)] = true
			}
			found := false
			for _, choice := range p.Choices {
				if !owned[choice.Value] {
					t.Fatalf("choice %q is not a form of %s", choice.Label, noun.Form("eng", Nom))
				}
				if choice.Value == p.AcceptedNorm[0] {
					found = true
				}
			}
			if p.Input == "choice" && !found {
				t.Fatalf("correct choice missing: %+v", p)
			}
		}
	}
	for _, kind := range []string{KindIdentify, KindTable, KindProduce} {
		if !seenKind[kind] {
			t.Fatalf("missing kind %s", kind)
		}
	}
	if !seenUser || !seenTarget || !seenChoice || !seenType {
		t.Fatalf("user %v target %v choice %v type %v", seenUser, seenTarget, seenChoice, seenType)
	}

	night := mustNoun(t, "night")
	p := materialize(night, Prompt{NounID: night.ID, Kind: KindProduce, PromptLang: "eng", AnswerLang: "rus", Slot: Gen, Input: "choice"})
	got := svc.choices(p, 6, false)
	if len(got) != 3 {
		t.Fatalf("night has 3 russian forms, got %+v", got)
	}
	for _, choice := range got {
		if !contains([]string{night.Norm("rus", Nom), night.Norm("rus", Gen), night.Norm("rus", Ins)}, choice.Value) {
			t.Fatalf("foreign choice %+v", choice)
		}
	}
}

func TestPromptLanguageAndGrade(t *testing.T) {
	svc := &Service{Rand: rand.New(rand.NewPCG(3, 4))}
	ctx := context.Background()
	onlyUser, err := svc.Next(ctx, Request{UserLang: "eng", TargetLang: "rus", Exercise: KindProduce, PromptLang: "user", Input: "type", Band: 1})
	if err != nil {
		t.Fatal(err)
	}
	if onlyUser.PromptLang != "eng" || onlyUser.Text != mustID(t, onlyUser.NounID).Form("eng", Nom) {
		t.Fatalf("user prompt %+v", onlyUser)
	}
	onlyTarget, err := svc.Next(ctx, Request{UserLang: "eng", TargetLang: "rus", Exercise: KindProduce, PromptLang: "target", Input: "type", Band: 1})
	if err != nil {
		t.Fatal(err)
	}
	if onlyTarget.PromptLang != "rus" || onlyTarget.Slot == Nom {
		t.Fatalf("target prompt %+v", onlyTarget)
	}
	book := mustNoun(t, "book")
	produced := materialize(book, Prompt{NounID: book.ID, Kind: KindProduce, PromptLang: "eng", AnswerLang: "rus", Slot: Gen, Input: "type"})
	if got := svc.Grade(produced, Submission{Answer: "книги"}, grade.Limits{}); got.Outcome != grade.Exact {
		t.Fatalf("exact %+v", got)
	}
	if got := svc.Grade(produced, Submission{Answer: "книга"}, grade.Limits{}); got.Outcome != grade.Wrong {
		t.Fatalf("wrong case %+v", got)
	}
	produced.Input = "choice"
	if got := svc.Grade(produced, Submission{}, grade.Limits{}); got.Outcome != grade.Wrong || got.Points != 0 {
		t.Fatalf("blank choice %+v", got)
	}
	produced.Input = "type"
	if got := svc.Grade(produced, Submission{Answer: "   "}, grade.Limits{Letters: 3}); got.Outcome != grade.Wrong || got.Points != 0 {
		t.Fatalf("blank type %+v", got)
	}
	identified := materialize(book, Prompt{NounID: book.ID, Kind: KindIdentify, AnswerLang: "rus", Slot: Dat, Input: "choice"})
	if got := svc.Grade(identified, Submission{}, grade.Limits{}); got.Outcome != grade.Wrong || got.Points != 0 {
		t.Fatalf("blank identify %+v", got)
	}
	if got := svc.Grade(identified, Submission{Answer: Dat}, grade.Limits{}); got.Outcome != grade.Exact {
		t.Fatalf("identify %+v", got)
	}
	if got := svc.Grade(identified, Submission{Answer: Pre}, grade.Limits{}); got.Outcome != grade.Exact {
		t.Fatalf("syncretic prepositional %+v", got)
	}
	typed := identified
	typed.Input = "type"
	if got := svc.Grade(typed, Submission{Answer: "dativo"}, grade.Limits{Letters: 1}); got.Outcome != grade.Exact && got.Points < 0.5 {
		t.Fatalf("typed case %+v", got)
	}
	table := materialize(book, Prompt{NounID: book.ID, Kind: KindTable, AnswerLang: "rus", Slot: Nom, Input: InputTable})
	cells := map[string]string{}
	for _, cell := range table.Cells {
		if !cell.Filled {
			cells[cell.Slot] = cell.Text
		}
	}
	if got := svc.Grade(table, Submission{Cells: cells}, grade.Limits{}); got.Outcome != grade.Exact || got.Points != 1 {
		t.Fatalf("table %+v", got)
	}
	cells[Gen] = "книга"
	if got := svc.Grade(table, Submission{Cells: cells}, grade.Limits{}); got.Outcome != grade.Wrong || got.Points >= 1 {
		t.Fatalf("partial table %+v", got)
	}
	if got := svc.Grade(table, Submission{}, grade.Limits{Letters: 3}); got.Outcome != grade.Wrong || got.Points != 0 {
		t.Fatalf("blank table %+v", got)
	}
	restored, err := Restore(Prompt{NounID: book.ID, Kind: KindProduce, PromptLang: "eng", AnswerLang: "rus", Slot: Acc, Input: "type"})
	if err != nil || restored.Accepted[0] != "книгу" {
		t.Fatalf("restore %+v %v", restored, err)
	}
}

func TestSettingsVisibility(t *testing.T) {
	svc := &Service{}
	for _, def := range svc.Settings() {
		switch def.Key {
		case "option_count", "tolerance_neighbor", "tolerance_letters", "tolerance_swap":
			if def.ShowWhen == nil || def.ShowWhen.And == nil || contains(def.ShowWhen.And.Values, KindTable) || !contains(def.ShowWhen.And.Values, KindIdentify) {
				t.Fatalf("%s show-when %+v", def.Key, def.ShowWhen)
			}
		case "distractors":
			if def.ShowWhen == nil || def.ShowWhen.And == nil || contains(def.ShowWhen.And.Values, KindIdentify) || contains(def.ShowWhen.And.Values, KindTable) {
				t.Fatalf("distractors %+v", def.ShowWhen)
			}
		case "input":
			if def.ShowWhen == nil || contains(def.ShowWhen.Values, KindTable) {
				t.Fatalf("input %+v", def.ShowWhen)
			}
		}
	}
	if _, err := svc.Validate(map[string]string{
		"user_lang": "eng", "target_lang": "eng", "exercise": KindMixed, "prompt_lang": "mixed",
		"mode": "instant", "quiz_size": "10", "tap_translation": "1", "input": "choice",
		"option_count": "4", "distractors": "random", "tolerance_neighbor": "1",
		"tolerance_letters": "1", "tolerance_swap": "1", "difficulty": "0",
	}); !IsSameLanguage(err) {
		t.Fatal(err)
	}
}

func mustNoun(t *testing.T, english string) Noun {
	t.Helper()
	for _, noun := range catalog {
		if noun.Form(language.English.Code, Nom) == english {
			return noun
		}
	}
	t.Fatalf("missing %s", english)
	return Noun{}
}

func mustID(t *testing.T, id int64) Noun {
	t.Helper()
	noun, ok := ByID(id)
	if !ok {
		t.Fatalf("missing %d", id)
	}
	return noun
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
