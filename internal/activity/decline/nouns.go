package decline

import "github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/language"

// Cases are the rows of a singular paradigm, in table order.
var Cases = []string{Nom, Gen, Dat, Acc, Ins, Pre}

const (
	Nom = "nom"
	Gen = "gen"
	Dat = "dat"
	Acc = "acc"
	Ins = "ins"
	Pre = "pre"
)

// paradigm is one singular declension: nominative through prepositional.
type paradigm struct {
	nom string
	gen string
	dat string
	acc string
	ins string
	pre string
}

func forms(nom, gen, dat, acc, ins, pre string) paradigm {
	return paradigm{nom, gen, dat, acc, ins, pre}
}

// gloss is the English stand-in for a case. English nouns do not mark these
// cases on the word, so the answer is the case meaning: of the, to the,
// the, with the, about the.
func gloss(word string) paradigm {
	return forms(word, "of the "+word, "to the "+word, "the "+word, "with the "+word, "about the "+word)
}

func (f paradigm) get(slot string) string {
	switch slot {
	case Nom:
		return f.nom
	case Gen:
		return f.gen
	case Dat:
		return f.dat
	case Acc:
		return f.acc
	case Ins:
		return f.ins
	case Pre:
		return f.pre
	default:
		return ""
	}
}

// Noun is one lemma with a singular paradigm in English and Russian.
type Noun struct {
	ID   int64
	Band int
	eng  paradigm
	rus  paradigm
}

func (n Noun) Form(lang, slot string) string {
	if lang == language.English.Code {
		return n.eng.get(slot)
	}
	return n.rus.get(slot)
}

func (n Noun) Norm(lang, slot string) string {
	prof, ok := language.ByCode(lang)
	if !ok {
		return ""
	}
	return prof.Normalize(n.Form(lang, slot))
}

// Matching returns every case whose surface, once normalized, equals surface.
func (n Noun) Matching(lang, surface string) []string {
	prof, ok := language.ByCode(lang)
	if !ok {
		return nil
	}
	want := prof.Normalize(surface)
	var out []string
	for _, slot := range Cases {
		if prof.Normalize(n.Form(lang, slot)) == want {
			out = append(out, slot)
		}
	}
	return out
}

func ByID(id int64) (Noun, bool) {
	if id < 1 || int(id) > len(catalog) {
		return Noun{}, false
	}
	return catalog[id-1], true
}

type entry struct {
	band int
	eng  paradigm
	rus  paradigm
}

func init() {
	for i, item := range entries {
		catalog[i] = Noun{ID: int64(i + 1), Band: item.band, eng: item.eng, rus: item.rus}
	}
}

var catalog = make([]Noun, len(entries))

var entries = []entry{
	{1, gloss("house"), forms("дом", "дома", "дому", "дом", "домом", "доме")},
	{1, gloss("book"), forms("книга", "книги", "книге", "книгу", "книгой", "книге")},
	{1, gloss("table"), forms("стол", "стола", "столу", "стол", "столом", "столе")},
	{1, gloss("water"), forms("вода", "воды", "воде", "воду", "водой", "воде")},
	{1, gloss("day"), forms("день", "дня", "дню", "день", "днём", "дне")},
	{1, gloss("city"), forms("город", "города", "городу", "город", "городом", "городе")},
	{1, gloss("person"), forms("человек", "человека", "человеку", "человека", "человеком", "человеке")},
	{1, gloss("time"), forms("время", "времени", "времени", "время", "временем", "времени")},
	{1, gloss("hand"), forms("рука", "руки", "руке", "руку", "рукой", "руке")},
	{1, gloss("language"), forms("язык", "языка", "языку", "язык", "языком", "языке")},

	{2, gloss("school"), forms("школа", "школы", "школе", "школу", "школой", "школе")},
	{2, gloss("work"), forms("работа", "работы", "работе", "работу", "работой", "работе")},
	{2, gloss("friend"), forms("друг", "друга", "другу", "друга", "другом", "друге")},
	{2, gloss("brother"), forms("брат", "брата", "брату", "брата", "братом", "брате")},
	{2, gloss("sister"), forms("сестра", "сестры", "сестре", "сестру", "сестрой", "сестре")},
	{2, gloss("mother"), forms("мать", "матери", "матери", "мать", "матерью", "матери")},
	{2, gloss("name"), forms("имя", "имени", "имени", "имя", "именем", "имени")},
	{2, gloss("window"), forms("окно", "окна", "окну", "окно", "окном", "окне")},
	{2, gloss("night"), forms("ночь", "ночи", "ночи", "ночь", "ночью", "ночи")},
	{2, gloss("country"), forms("страна", "страны", "стране", "страну", "страной", "стране")},

	{3, gloss("student"), forms("студент", "студента", "студенту", "студента", "студентом", "студенте")},
	{3, gloss("teacher"), forms("учитель", "учителя", "учителю", "учителя", "учителем", "учителе")},
	{3, gloss("room"), forms("комната", "комнаты", "комнате", "комнату", "комнатой", "комнате")},
	{3, gloss("street"), forms("улица", "улицы", "улице", "улицу", "улицей", "улице")},
	{3, gloss("letter"), forms("письмо", "письма", "письму", "письмо", "письмом", "письме")},
	{3, gloss("place"), forms("место", "места", "месту", "место", "местом", "месте")},
	{3, gloss("door"), forms("дверь", "двери", "двери", "дверь", "дверью", "двери")},
	{3, gloss("family"), forms("семья", "семьи", "семье", "семью", "семьёй", "семье")},
	{3, gloss("sea"), forms("море", "моря", "морю", "море", "морем", "море")},
	{3, gloss("father"), forms("отец", "отца", "отцу", "отца", "отцом", "отце")},

	{4, gloss("museum"), forms("музей", "музея", "музею", "музей", "музеем", "музее")},
	{4, gloss("station"), forms("станция", "станции", "станции", "станцию", "станцией", "станции")},
	{4, gloss("dictionary"), forms("словарь", "словаря", "словарю", "словарь", "словарём", "словаре")},
	{4, gloss("lesson"), forms("урок", "урока", "уроку", "урок", "уроком", "уроке")},
	{4, gloss("car"), forms("машина", "машины", "машине", "машину", "машиной", "машине")},
	{4, gloss("tree"), forms("дерево", "дерева", "дереву", "дерево", "деревом", "дереве")},
	{4, gloss("field"), forms("поле", "поля", "полю", "поле", "полем", "поле")},
	{4, gloss("square"), forms("площадь", "площади", "площади", "площадь", "площадью", "площади")},
	{4, gloss("daughter"), forms("дочь", "дочери", "дочери", "дочь", "дочерью", "дочери")},
	{4, gloss("doctor"), forms("врач", "врача", "врачу", "врача", "врачом", "враче")},

	{5, gloss("building"), forms("здание", "здания", "зданию", "здание", "зданием", "здании")},
	{5, gloss("hero"), forms("герой", "героя", "герою", "героя", "героем", "герое")},
	{5, gloss("end"), forms("конец", "конца", "концу", "конец", "концом", "конце")},
	{5, gloss("exercise"), forms("упражнение", "упражнения", "упражнению", "упражнение", "упражнением", "упражнении")},
	{5, gloss("story"), forms("история", "истории", "истории", "историю", "историей", "истории")},
	{5, gloss("idea"), forms("идея", "идеи", "идее", "идею", "идеей", "идее")},
	{5, gloss("child"), forms("ребёнок", "ребёнка", "ребёнку", "ребёнка", "ребёнком", "ребёнке")},
	{5, gloss("path"), forms("путь", "пути", "пути", "путь", "путём", "пути")},
	{5, gloss("week"), forms("неделя", "недели", "неделе", "неделю", "неделей", "неделе")},
	{5, gloss("task"), forms("задача", "задачи", "задаче", "задачу", "задачей", "задаче")},
}
