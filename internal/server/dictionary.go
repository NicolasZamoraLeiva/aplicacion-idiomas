package server

import (
	"net/http"
	"sort"
	"strings"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/content"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/language"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/lexicon"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/ui"
)

func (a *App) handleDictionary(w http.ResponseWriter, r *http.Request) {
	count, err := a.countItems(r)
	if err != nil {
		a.fail(w, err)
		return
	}
	if count == 0 {
		view := a.emptyView()
		view.Title = ui.T("dict.title")
		view.CurrentActivity = ""
		view.DictionaryActive = true
		a.render(w, view, false)
		return
	}
	items, err := content.Store{DB: a.content}.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	view := a.base()
	view.Kind = "dictionary"
	view.Title = ui.T("dict.title")
	view.DictionaryActive = true
	settings, err := a.translateSettings(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	origin, target := settings["user_lang"], settings["target_lang"]
	view.DictEntries = dictionaryEntries(items, target)
	view.DictFilters = dictionaryFilters()
	view.DictRepos = dictionaryRepos(origin, target)
	a.render(w, view, false)
}

type dictFilterView struct {
	Value string
	Label string
}

type dictRepoView struct {
	Code     string
	Label    string
	Selected bool
}

type dictEntryView struct {
	Headword string
	Class    string
	Lang     string
	Search   string
	Hidden   bool
	BCP47    string
	Meta     string
	Note     string
	Glosses  []string
	Tables   []dictTableView
}

type dictTableView struct {
	Caption string
	Headers []string
	Rows    []dictRowView
}

type dictRowView struct {
	Label string
	Cells []string
}

type gathered struct {
	entry   lexicon.Entry
	glosses map[string]content.Answer
}

func dictionaryFilters() []dictFilterView {
	classes := lexicon.Classes()
	out := make([]dictFilterView, 0, len(classes))
	for _, class := range classes {
		out = append(out, dictFilterView{
			Value: string(class),
			Label: ui.T("dict.class." + string(class)),
		})
	}
	return out
}

func dictionaryRepos(origin, target string) []dictRepoView {
	return []dictRepoView{
		{Code: origin, Label: languageLabel(origin), Selected: false},
		{Code: target, Label: languageLabel(target), Selected: true},
	}
}

func dictionaryEntries(items []content.ListedItem, active string) []dictEntryView {
	grouped := map[string]*gathered{}
	var keys []string
	for _, item := range items {
		entry, ok := lexicon.Lookup(item.Lang, item.Normalized)
		if !ok {
			entry = lexicon.Entry{
				Lang:     item.Lang,
				Class:    lexicon.Other,
				Headword: item.Text,
				Note:     "unknown",
			}
		}
		key := item.Lang + "\x00" + headNorm(entry)
		g, exists := grouped[key]
		if !exists {
			g = &gathered{entry: entry, glosses: map[string]content.Answer{}}
			grouped[key] = g
			keys = append(keys, key)
		}
		for _, ans := range item.Answers {
			if strings.TrimSpace(ans.Text) == "" {
				continue
			}
			g.glosses[ans.Lang+"\x00"+ans.Normalized] = ans
		}
	}
	built := make([]gathered, 0, len(keys))
	for _, key := range keys {
		built = append(built, *grouped[key])
	}
	sort.SliceStable(built, func(i, j int) bool {
		left, right := headNorm(built[i].entry), headNorm(built[j].entry)
		if left != right {
			return left < right
		}
		if built[i].entry.Headword != built[j].entry.Headword {
			return built[i].entry.Headword < built[j].entry.Headword
		}
		return built[i].entry.Lang < built[j].entry.Lang
	})
	out := make([]dictEntryView, 0, len(built))
	for _, g := range built {
		out = append(out, entryView(g, active))
	}
	return out
}

func entryView(g gathered, active string) dictEntryView {
	entry := g.entry
	var glosses []content.Answer
	for _, ans := range g.glosses {
		glosses = append(glosses, ans)
	}
	sort.Slice(glosses, func(i, j int) bool {
		if rank(glosses[i].Lang) != rank(glosses[j].Lang) {
			return rank(glosses[i].Lang) < rank(glosses[j].Lang)
		}
		return glosses[i].Text < glosses[j].Text
	})
	view := dictEntryView{
		Headword: entry.Headword,
		Class:    string(entry.Class),
		Lang:     entry.Lang,
		Search:   searchText(entry, glosses),
		Hidden:   entry.Lang != active,
		BCP47:    bcp(entry.Lang),
		Meta:     entryMeta(entry),
		Note:     entryNote(entry.Note),
	}
	for _, ans := range glosses {
		view.Glosses = append(view.Glosses, languageLabel(ans.Lang)+" · "+ans.Text)
	}
	for _, table := range entry.Tables {
		rendered := dictTableView{Caption: label(table.Caption)}
		for _, col := range table.Columns {
			rendered.Headers = append(rendered.Headers, ui.T(col))
		}
		for _, row := range table.Rows {
			rendered.Rows = append(rendered.Rows, dictRowView{Label: ui.T(row.Label), Cells: row.Cells})
		}
		view.Tables = append(view.Tables, rendered)
	}
	return view
}

func searchText(entry lexicon.Entry, glosses []content.Answer) string {
	seen := map[string]bool{}
	var parts []string
	add := func(lang, text string) {
		prof, ok := language.ByCode(lang)
		if !ok {
			return
		}
		norm := prof.Normalize(text)
		if norm == "" || seen[norm] {
			return
		}
		seen[norm] = true
		parts = append(parts, norm)
	}
	add(entry.Lang, entry.Headword)
	for _, ans := range glosses {
		add(ans.Lang, ans.Text)
	}
	for _, table := range entry.Tables {
		for _, row := range table.Rows {
			for _, cell := range row.Cells {
				add(entry.Lang, cell)
			}
		}
	}
	return strings.Join(parts, " ")
}

func entryMeta(entry lexicon.Entry) string {
	parts := []string{languageLabel(entry.Lang), ui.T("dict.pos." + string(entry.Class))}
	if entry.Gender != "" {
		parts = append(parts, ui.T("dict.gender."+string(entry.Gender)))
	}
	return strings.Join(parts, " · ")
}

func entryNote(note string) string {
	switch note {
	case "invariant":
		return ui.T("dict.invariant")
	case "uncountable":
		return ui.T("dict.uncountable")
	case "unknown":
		return ui.T("dict.unknown")
	default:
		return ""
	}
}

func label(key string) string {
	if key == "" {
		return ""
	}
	return ui.T(key)
}

func languageLabel(code string) string {
	if lang, ok := language.ByCode(code); ok {
		return lang.Name
	}
	if text, ok := ui.Lookup("lang." + code); ok {
		return text
	}
	return code
}

func headNorm(entry lexicon.Entry) string {
	if prof, ok := language.ByCode(entry.Lang); ok {
		if norm := prof.Normalize(entry.Headword); norm != "" {
			return norm
		}
	}
	return entry.Headword
}

func rank(code string) int {
	switch code {
	case language.Russian.Code:
		return 0
	case language.English.Code:
		return 1
	default:
		return 2
	}
}
