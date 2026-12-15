package conjugate

import "github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/language"

// Slots are the rows of a present-tense paradigm, in table order.
var Slots = []string{"inf", "s1", "s2", "s3", "p1", "p2", "p3"}

// paradigm is infinitive plus the three persons of the singular and the plural.
// English infinitives are stored without "to".
type paradigm struct {
	inf string
	s1  string
	s2  string
	s3  string
	p1  string
	p2  string
	p3  string
}

func p(inf, s1, s2, s3, p1, p2, p3 string) paradigm {
	return paradigm{inf, s1, s2, s3, p1, p2, p3}
}

// en is an English present paradigm. Only the third person singular changes.
func en(base, third string) paradigm {
	return p(base, base, base, third, base, base, base)
}

func (f paradigm) get(slot string) string {
	switch slot {
	case "inf":
		return f.inf
	case "s1":
		return f.s1
	case "s2":
		return f.s2
	case "s3":
		return f.s3
	case "p1":
		return f.p1
	case "p2":
		return f.p2
	case "p3":
		return f.p3
	default:
		return ""
	}
}

// Verb is one lemma with a present paradigm in English and Russian.
type Verb struct {
	ID   int64
	Band int
	eng  paradigm
	rus  paradigm
}

func (v Verb) Form(lang, slot string) string {
	if lang == language.English.Code {
		return v.eng.get(slot)
	}
	return v.rus.get(slot)
}

func (v Verb) Norm(lang, slot string) string {
	prof, ok := language.ByCode(lang)
	if !ok {
		return ""
	}
	return prof.Normalize(v.Form(lang, slot))
}

// Matching returns every slot whose surface, once normalized, equals surface.
func (v Verb) Matching(lang, surface string) []string {
	prof, ok := language.ByCode(lang)
	if !ok {
		return nil
	}
	want := prof.Normalize(surface)
	var out []string
	for _, slot := range Slots {
		if prof.Normalize(v.Form(lang, slot)) == want {
			out = append(out, slot)
		}
	}
	return out
}

func ByID(id int64) (Verb, bool) {
	if id < 1 || int(id) > len(catalog) {
		return Verb{}, false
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
		catalog[i] = Verb{ID: int64(i + 1), Band: item.band, eng: item.eng, rus: item.rus}
	}
}

var catalog = make([]Verb, len(entries))

// entries are imperfective Russian verbs, which are the ones with a real present.
var entries = []entry{
	{1, en("have", "has"), p("иметь", "имею", "имеешь", "имеет", "имеем", "имеете", "имеют")},
	{1, en("do", "does"), p("делать", "делаю", "делаешь", "делает", "делаем", "делаете", "делают")},
	{1, en("go", "goes"), p("идти", "иду", "идёшь", "идёт", "идём", "идёте", "идут")},
	{1, en("know", "knows"), p("знать", "знаю", "знаешь", "знает", "знаем", "знаете", "знают")},
	{1, en("see", "sees"), p("видеть", "вижу", "видишь", "видит", "видим", "видите", "видят")},
	{1, en("want", "wants"), p("хотеть", "хочу", "хочешь", "хочет", "хотим", "хотите", "хотят")},
	{1, en("think", "thinks"), p("думать", "думаю", "думаешь", "думает", "думаем", "думаете", "думают")},

	{2, en("come", "comes"), p("приходить", "прихожу", "приходишь", "приходит", "приходим", "приходите", "приходят")},
	{2, en("speak", "speaks"), p("говорить", "говорю", "говоришь", "говорит", "говорим", "говорите", "говорят")},
	{2, en("eat", "eats"), p("есть", "ем", "ешь", "ест", "едим", "едите", "едят")},
	{2, en("drink", "drinks"), p("пить", "пью", "пьёшь", "пьёт", "пьём", "пьёте", "пьют")},
	{2, en("live", "lives"), p("жить", "живу", "живёшь", "живёт", "живём", "живёте", "живут")},
	{2, en("work", "works"), p("работать", "работаю", "работаешь", "работает", "работаем", "работаете", "работают")},
	{2, en("give", "gives"), p("давать", "даю", "даёшь", "даёт", "даём", "даёте", "дают")},

	{3, en("take", "takes"), p("брать", "беру", "берёшь", "берёт", "берём", "берёте", "берут")},
	{3, en("read", "reads"), p("читать", "читаю", "читаешь", "читает", "читаем", "читаете", "читают")},
	{3, en("write", "writes"), p("писать", "пишу", "пишешь", "пишет", "пишем", "пишете", "пишут")},
	{3, en("love", "loves"), p("любить", "люблю", "любишь", "любит", "любим", "любите", "любят")},
	{3, en("understand", "understands"), p("понимать", "понимаю", "понимаешь", "понимает", "понимаем", "понимаете", "понимают")},
	{3, en("study", "studies"), p("изучать", "изучаю", "изучаешь", "изучает", "изучаем", "изучаете", "изучают")},
	{3, en("play", "plays"), p("играть", "играю", "играешь", "играет", "играем", "играете", "играют")},

	{4, en("listen", "listens"), p("слушать", "слушаю", "слушаешь", "слушает", "слушаем", "слушаете", "слушают")},
	{4, en("help", "helps"), p("помогать", "помогаю", "помогаешь", "помогает", "помогаем", "помогаете", "помогают")},
	{4, en("start", "starts"), p("начинать", "начинаю", "начинаешь", "начинает", "начинаем", "начинаете", "начинают")},
	{4, en("watch", "watches"), p("смотреть", "смотрю", "смотришь", "смотрит", "смотрим", "смотрите", "смотрят")},
	{4, en("open", "opens"), p("открывать", "открываю", "открываешь", "открывает", "открываем", "открываете", "открывают")},
	{4, en("buy", "buys"), p("покупать", "покупаю", "покупаешь", "покупает", "покупаем", "покупаете", "покупают")},
	{4, en("wait", "waits"), p("ждать", "жду", "ждёшь", "ждёт", "ждём", "ждёте", "ждут")},

	{5, en("ask", "asks"), p("спрашивать", "спрашиваю", "спрашиваешь", "спрашивает", "спрашиваем", "спрашиваете", "спрашивают")},
	{5, en("answer", "answers"), p("отвечать", "отвечаю", "отвечаешь", "отвечает", "отвечаем", "отвечаете", "отвечают")},
	{5, en("search", "searches"), p("искать", "ищу", "ищешь", "ищет", "ищем", "ищете", "ищут")},
	{5, en("sleep", "sleeps"), p("спать", "сплю", "спишь", "спит", "спим", "спите", "спят")},
	{5, en("remember", "remembers"), p("помнить", "помню", "помнишь", "помнит", "помним", "помните", "помнят")},
	{5, en("believe", "believes"), p("верить", "верю", "веришь", "верит", "верим", "верите", "верят")},
	{5, en("find", "finds"), p("находить", "нахожу", "находишь", "находит", "находим", "находите", "находят")},
	{5, en("use", "uses"), p("использовать", "использую", "используешь", "использует", "используем", "используете", "используют")},
}
