package lexicon

import (
	"testing"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/language"
)

func TestLookupInflectedNoun(t *testing.T) {
	entry, ok := Lookup(language.Russian.Code, language.Russian.Normalize("воду"))
	if !ok {
		t.Fatal("воду should resolve to the lemma")
	}
	if entry.Headword != "вода" || entry.Class != Noun || entry.Gender != Fem {
		t.Fatalf("entry = %+v", entry)
	}
	if got := cell(t, entry, "dict.case.acc", 0); got != "воду" {
		t.Fatalf("accusative singular = %s", got)
	}
	if got := cell(t, entry, "dict.case.gen", 1); got != "вод" {
		t.Fatalf("genitive plural = %s", got)
	}
	folded, ok := Lookup(language.Russian.Code, language.Russian.Normalize("Ёж"))
	if !ok || folded.Headword != "ёж" || folded.Gender != Masc {
		t.Fatalf("ёж = %+v %v", folded, ok)
	}
	if got := cell(t, folded, "dict.case.acc", 0); got != "ежа" {
		t.Fatalf("ёж accusative = %s", got)
	}
}

func TestLookupVerbAndClosedClass(t *testing.T) {
	verb, ok := Lookup(language.Russian.Code, language.Russian.Normalize("делать"))
	if !ok || verb.Class != Verb || verb.Headword != "делать" {
		t.Fatalf("verb = %+v %v", verb, ok)
	}
	if got := cell(t, verb, "dict.person.1", 0); got != "делаю" {
		t.Fatalf("1sg = %s", got)
	}
	if got := cell(t, verb, "dict.person.3", 1); got != "делают" {
		t.Fatalf("3pl = %s", got)
	}
	hello, ok := Lookup(language.English.Code, "hello")
	if !ok || hello.Class != Interjection || hello.Note != "invariant" || len(hello.Tables) != 0 {
		t.Fatalf("hello = %+v", hello)
	}
	if _, ok := Lookup(language.Russian.Code, "компьютер"); ok {
		t.Fatal("unknown word should stay unclassified")
	}
}

func TestAdjectiveFeminineForm(t *testing.T) {
	entry, ok := Lookup(language.Russian.Code, language.Russian.Normalize("новую"))
	if !ok || entry.Headword != "новый" || entry.Class != Adjective {
		t.Fatalf("feminine form = %+v %v", entry, ok)
	}
	if got := cell(t, entry, "dict.case.nom", 1); got != "новая" {
		t.Fatalf("feminine nominative = %s", got)
	}
	if got := cell(t, entry, "dict.case.acc", 1); got != "новую" {
		t.Fatalf("feminine accusative = %s", got)
	}
}

func TestEnglishNounPlural(t *testing.T) {
	book, ok := Lookup(language.English.Code, "book")
	if !ok || book.Gender != "" {
		t.Fatalf("book = %+v", book)
	}
	if got := cell(t, book, "dict.number.pl", 0); got != "books" {
		t.Fatalf("plural = %s", got)
	}
	water, ok := Lookup(language.English.Code, "water")
	if !ok || water.Note != "uncountable" || len(water.Tables) != 0 {
		t.Fatalf("water = %+v", water)
	}
}

func cell(t *testing.T, entry Entry, label string, col int) string {
	t.Helper()
	for _, table := range entry.Tables {
		for _, row := range table.Rows {
			if row.Label == label {
				if col < 0 || col >= len(row.Cells) {
					t.Fatalf("column %d of %s", col, label)
				}
				return row.Cells[col]
			}
		}
	}
	t.Fatalf("missing row %s", label)
	return ""
}
