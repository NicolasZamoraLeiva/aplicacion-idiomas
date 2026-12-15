package prefix

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/grade"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/language"
)

func TestCatalogSplits(t *testing.T) {
	if len(catalog) < 8 {
		t.Fatalf("catalog %d", len(catalog))
	}
	glosses := map[string]bool{}
	forms := map[string]bool{}
	bands := map[int]bool{}
	englishBands := map[int]bool{}
	for _, fam := range catalog {
		if err := fam.valid(); err != nil {
			t.Fatal(err)
		}
		bands[fam.Band] = true
		if len(fam.rows(language.English.Code)) >= 2 {
			englishBands[fam.Band] = true
		}
		for _, form := range fam.forms {
			if forms[form.rus.text] {
				t.Fatalf("duplicate %s", form.rus.text)
			}
			forms[form.rus.text] = true
			if glosses[form.eng.text] {
				t.Fatalf("duplicate gloss %s", form.eng.text)
			}
			glosses[form.eng.text] = true
		}
	}
	for band := 1; band <= 5; band++ {
		if !bands[band] || !englishBands[band] {
			t.Fatalf("band %d missing a usable family", band)
		}
	}
}

func TestBothExercisesUseTheSameForms(t *testing.T) {
	fam := catalog[0]
	gloss := materialize(fam, KindGloss, "eng", "rus")
	write := materialize(fam, KindPrefix, "eng", "rus")
	if gloss.Base != "читать" || len(gloss.Rows) != len(write.Rows) || len(gloss.Rows) < 3 {
		t.Fatalf("rows %+v %+v", gloss, write)
	}
	if !strings.Contains(gloss.Instruction, "inglés") || !strings.Contains(write.Instruction, "ruso") {
		t.Fatalf("instructions %q %q", gloss.Instruction, write.Instruction)
	}
	for i, row := range gloss.Rows {
		other := write.Rows[i]
		if row.Full != other.Full || row.Slot != other.Slot {
			t.Fatalf("row %d %+v %+v", i, row, other)
		}
		if row.Base != "" || row.Show != row.Full {
			t.Fatalf("gloss row %+v", row)
		}
		if other.Base != "читать" || other.Show == "" {
			t.Fatalf("prefix row %+v", other)
		}
	}
	if gloss.Rows[0].Answer != "read" || write.Rows[0].Answer != "" {
		t.Fatalf("lemma %+v %+v", gloss.Rows[0], write.Rows[0])
	}
	if gloss.Rows[1].Answer != "reread" || write.Rows[1].Answer != "пере" {
		t.Fatalf("перечитать %+v %+v", gloss.Rows[1], write.Rows[1])
	}
}

func TestEnglishTargetDropsPhrasalGlosses(t *testing.T) {
	var fam Family
	for _, item := range catalog {
		if item.rusBase == "читать" {
			fam = item
		}
	}
	rows := fam.rows(language.English.Code)
	if len(rows) != 2 || fam.side(rows[0], "eng").text != "read" || fam.side(rows[1], "eng").text != "reread" {
		t.Fatalf("english rows %+v", rows)
	}
	p := materialize(fam, KindPrefix, "rus", "eng")
	if p.Base != "read" || p.Rows[1].Answer != "re" || p.Rows[1].Base != "read" || p.Rows[1].Show != "перечитать" {
		t.Fatalf("%+v", p)
	}
}

func TestGrade(t *testing.T) {
	fam := catalog[0]
	gloss := materialize(fam, KindGloss, "eng", "rus")
	limits := grade.Limits{Neighbor: 1, Letters: 1, Swap: 1}
	cells := map[string]string{}
	for _, row := range gloss.Rows {
		cells[row.Slot] = row.Answer
	}
	if got := (&Service{}).Grade(gloss, Submission{Cells: cells}, limits); got.Outcome != grade.Exact || got.Points != 1 {
		t.Fatalf("exact %+v", got)
	}
	cells[gloss.Rows[1].Slot] = "Read-through"
	if got := (&Service{}).Grade(gloss, Submission{Cells: cells}, limits); got.Outcome != grade.Wrong || got.Points <= 0 || got.Points >= 1 {
		t.Fatalf("partial %+v", got)
	}

	write := materialize(fam, KindPrefix, "eng", "rus")
	cells = map[string]string{}
	for _, row := range write.Rows {
		cells[row.Slot] = row.Answer
	}
	cells[write.Rows[1].Slot] = "пере-"
	if got := (&Service{}).Grade(write, Submission{Cells: cells}, limits); got.Outcome != grade.Exact || got.Points != 1 {
		t.Fatalf("hyphen %+v", got)
	}
	marks := Marks(write, cells, limits)
	if marks[0].Given != "читать" || marks[0].Expected != "читать" || marks[0].Outcome != grade.Exact {
		t.Fatalf("bare %+v", marks[0])
	}
	if marks[1].Given != "перечитать" || marks[1].Expected != "перечитать" {
		t.Fatalf("built %+v", marks[1])
	}
	cells[write.Rows[1].Slot] = "перечитать"
	if got := (&Service{}).Grade(write, Submission{Cells: cells}, grade.Limits{}); got.Outcome != grade.Wrong {
		t.Fatalf("full word in the prefix field %+v", got)
	}
}

func TestNextStaysTyped(t *testing.T) {
	svc := &Service{Rand: rand.New(rand.NewPCG(3, 9))}
	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		p, err := svc.Next(Request{UserLang: "eng", TargetLang: "rus", Exercise: KindMixed, Band: 0})
		if err != nil {
			t.Fatal(err)
		}
		if p.Kind != KindGloss && p.Kind != KindPrefix {
			t.Fatalf("kind %s", p.Kind)
		}
		seen[p.Kind] = true
		for _, row := range p.Rows {
			if row.Answer == "" && p.Kind == KindGloss {
				t.Fatalf("empty gloss %+v", row)
			}
		}
		raw, err := p.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		back, err := Unmarshal(raw)
		if err != nil || back.Kind != p.Kind || len(back.Rows) != len(p.Rows) {
			t.Fatalf("roundtrip %v %+v", err, back)
		}
	}
	if !seen[KindGloss] || !seen[KindPrefix] {
		t.Fatalf("mixed only produced %v", seen)
	}
}

func TestAnswerLookup(t *testing.T) {
	gloss, ok := Answer("rus", "eng", KindGloss, "перечитать")
	if !ok || gloss != "reread" {
		t.Fatalf("gloss %q %v", gloss, ok)
	}
	prefix, ok := Answer("rus", "eng", KindPrefix, "reread")
	if !ok || prefix != "пере" {
		t.Fatalf("prefix %q %v", prefix, ok)
	}
	if _, ok := Answer("rus", "eng", KindPrefix, "missing"); ok {
		t.Fatal("unknown cue")
	}
}

func TestRejectsSameLanguage(t *testing.T) {
	_, err := (&Service{}).Validate(map[string]string{
		"user_lang": "rus", "target_lang": "rus", "exercise": KindMixed,
		"mode": "instant", "quiz_size": "10",
		"tolerance_neighbor": "1", "tolerance_letters": "1", "tolerance_swap": "1",
		"difficulty": "0",
	})
	if !IsSameLanguage(err) {
		t.Fatal(err)
	}
}
