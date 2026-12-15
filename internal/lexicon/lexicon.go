// Package lexicon describes dictionary headwords and the forms that belong to them.
// Spanish labels are keys; the study-language text is stored here.
package lexicon

import (
	"fmt"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/language"
)

type Class string

const (
	Noun         Class = "noun"
	Verb         Class = "verb"
	Adjective    Class = "adjective"
	Adverb       Class = "adverb"
	Pronoun      Class = "pronoun"
	Numeral      Class = "numeral"
	Preposition  Class = "preposition"
	Conjunction  Class = "conjunction"
	Particle     Class = "particle"
	Interjection Class = "interjection"
	Other        Class = "other"
)

// Classes is the dictionary order, with unclassified words last.
func Classes() []Class {
	return []Class{Noun, Verb, Adjective, Adverb, Pronoun, Numeral, Preposition, Conjunction, Particle, Interjection, Other}
}

type Gender string

const (
	Masc Gender = "masc"
	Fem  Gender = "fem"
	Neut Gender = "neut"
)

// Entry is one lemma. Tables use ui keys for captions, columns, and row labels.
type Entry struct {
	Lang     string
	Class    Class
	Headword string
	Gender   Gender
	Note     string
	Tables   []Table
}

type Table struct {
	Caption string
	Columns []string
	Rows    []Row
}

type Row struct {
	Label string
	Cells []string
}

var byForm = map[string]Entry{}

func init() {
	register(ruNoun("вода", Fem,
		[6]string{"вода", "воды", "воде", "воду", "водой", "воде"},
		[6]string{"воды", "вод", "водам", "воды", "водами", "водах"},
	))
	register(ruNoun("книга", Fem,
		[6]string{"книга", "книги", "книге", "книгу", "книгой", "книге"},
		[6]string{"книги", "книг", "книгам", "книги", "книгами", "книгах"},
	))
	register(ruNoun("дом", Masc,
		[6]string{"дом", "дома", "дому", "дом", "домом", "доме"},
		[6]string{"дома", "домов", "домам", "дома", "домами", "домах"},
	))
	register(ruNoun("друг", Masc,
		[6]string{"друг", "друга", "другу", "друга", "другом", "друге"},
		[6]string{"друзья", "друзей", "друзьям", "друзей", "друзьями", "друзьях"},
	))
	register(ruNoun("город", Masc,
		[6]string{"город", "города", "городу", "город", "городом", "городе"},
		[6]string{"города", "городов", "городам", "города", "городами", "городах"},
	))
	register(ruNoun("хлеб", Masc,
		[6]string{"хлеб", "хлеба", "хлебу", "хлеб", "хлебом", "хлебе"},
		[6]string{"хлебы", "хлебов", "хлебам", "хлебы", "хлебами", "хлебах"},
	))
	register(ruNoun("окно", Neut,
		[6]string{"окно", "окна", "окну", "окно", "окном", "окне"},
		[6]string{"окна", "окон", "окнам", "окна", "окнами", "окнах"},
	))
	register(ruNoun("зонт", Masc,
		[6]string{"зонт", "зонта", "зонту", "зонт", "зонтом", "зонте"},
		[6]string{"зонты", "зонтов", "зонтам", "зонты", "зонтами", "зонтах"},
	))
	register(ruNoun("ёж", Masc,
		[6]string{"ёж", "ежа", "ежу", "ежа", "ежом", "еже"},
		[6]string{"ежи", "ежей", "ежам", "ежей", "ежами", "ежах"},
	))
	register(ruNoun("любопытство", Neut,
		[6]string{"любопытство", "любопытства", "любопытству", "любопытство", "любопытством", "любопытстве"},
		[6]string{"любопытства", "любопытств", "любопытствам", "любопытства", "любопытствами", "любопытствах"},
	))
	register(ruNoun("тишина", Fem,
		[6]string{"тишина", "тишины", "тишине", "тишину", "тишиной", "тишине"},
		[6]string{"тишины", "тишин", "тишинам", "тишины", "тишинами", "тишинах"},
	))

	register(enNoun("book", "books"))
	register(enNoun("house", "houses"))
	register(enNoun("friend", "friends"))
	register(enNoun("city", "cities"))
	register(enNoun("window", "windows"))
	register(enNoun("umbrella", "umbrellas"))
	register(enNoun("hedgehog", "hedgehogs"))
	register(enNoun("curiosity", "curiosities"))
	register(enMass("water"))
	register(enMass("bread"))
	register(enMass("silence"))

	register(ruAdjective("новый",
		[6]string{"новый", "нового", "новому", "новый", "новым", "новом"},
		[6]string{"новая", "новой", "новой", "новую", "новой", "новой"},
		[6]string{"новое", "нового", "новому", "новое", "новым", "новом"},
		[6]string{"новые", "новых", "новым", "новые", "новыми", "новых"},
	))
	register(closed(language.English.Code, Adjective, "new"))

	register(closed(language.English.Code, Particle, "yes"))
	register(closed(language.English.Code, Particle, "no"))
	register(closed(language.Russian.Code, Particle, "да"))
	register(closed(language.Russian.Code, Particle, "нет"))

	register(closed(language.English.Code, Interjection, "hello"))
	register(closed(language.English.Code, Interjection, "thanks"))
	register(closed(language.Russian.Code, Interjection, "привет"))
	register(closed(language.Russian.Code, Interjection, "спасибо"))
	register(closed(language.Russian.Code, Interjection, "здравствуй"))
}

// Lookup finds the lemma that owns a normalized surface, including an inflected form.
func Lookup(lang, normalized string) (Entry, bool) {
	entry, ok := byForm[lang+"\x00"+normalized]
	return entry, ok
}

func register(entry Entry) {
	prof, ok := language.ByCode(entry.Lang)
	if !ok {
		panic("lexicon language " + entry.Lang)
	}
	forms := []string{entry.Headword}
	for _, table := range entry.Tables {
		for _, row := range table.Rows {
			forms = append(forms, row.Cells...)
		}
	}
	for _, form := range forms {
		norm := prof.Normalize(form)
		if norm == "" {
			continue
		}
		key := entry.Lang + "\x00" + norm
		if prev, exists := byForm[key]; exists && prev.Headword != entry.Headword {
			panic(fmt.Sprintf("lexicon clash %s %q (%s vs %s)", entry.Lang, norm, prev.Headword, entry.Headword))
		}
		byForm[key] = entry
	}
}

func ruNoun(head string, gender Gender, sg, pl [6]string) Entry {
	cases := []string{"dict.case.nom", "dict.case.gen", "dict.case.dat", "dict.case.acc", "dict.case.ins", "dict.case.prep"}
	rows := make([]Row, len(cases))
	for i, label := range cases {
		rows[i] = Row{Label: label, Cells: []string{sg[i], pl[i]}}
	}
	return Entry{
		Lang:     language.Russian.Code,
		Class:    Noun,
		Headword: head,
		Gender:   gender,
		Tables: []Table{{
			Columns: []string{"dict.col.case", "dict.col.sg", "dict.col.pl"},
			Rows:    rows,
		}},
	}
}

func enNoun(sg, pl string) Entry {
	return Entry{
		Lang:     language.English.Code,
		Class:    Noun,
		Headword: sg,
		Tables: []Table{{
			Columns: []string{"dict.col.number", "dict.col.form"},
			Rows: []Row{
				{Label: "dict.number.sg", Cells: []string{sg}},
				{Label: "dict.number.pl", Cells: []string{pl}},
			},
		}},
	}
}

func ruAdjective(head string, masc, fem, neut, pl [6]string) Entry {
	cases := []string{"dict.case.nom", "dict.case.gen", "dict.case.dat", "dict.case.acc", "dict.case.ins", "dict.case.prep"}
	rows := make([]Row, len(cases))
	for i, label := range cases {
		rows[i] = Row{Label: label, Cells: []string{masc[i], fem[i], neut[i], pl[i]}}
	}
	return Entry{
		Lang:     language.Russian.Code,
		Class:    Adjective,
		Headword: head,
		Tables: []Table{{
			Columns: []string{"dict.col.case", "dict.col.masc", "dict.col.fem", "dict.col.neut", "dict.col.pl"},
			Rows:    rows,
		}},
	}
}

func enMass(head string) Entry {
	return Entry{Lang: language.English.Code, Class: Noun, Headword: head, Note: "uncountable"}
}

func closed(lang string, class Class, head string) Entry {
	return Entry{Lang: lang, Class: class, Headword: head, Note: "invariant"}
}

func addVerb(base, third, inf, s1, s2, s3, p1, p2, p3 string) {
	register(verb(language.English.Code, base, [6]string{base, base, third, base, base, base}))
	register(verb(language.Russian.Code, inf, [6]string{s1, s2, s3, p1, p2, p3}))
}

func verb(lang, head string, forms [6]string) Entry {
	return Entry{
		Lang:     lang,
		Class:    Verb,
		Headword: head,
		Tables: []Table{{
			Caption: "dict.tense.present",
			Columns: []string{"dict.col.person", "dict.col.sg", "dict.col.pl"},
			Rows: []Row{
				{Label: "dict.person.1", Cells: []string{forms[0], forms[3]}},
				{Label: "dict.person.2", Cells: []string{forms[1], forms[4]}},
				{Label: "dict.person.3", Cells: []string{forms[2], forms[5]}},
			},
		}},
	}
}
