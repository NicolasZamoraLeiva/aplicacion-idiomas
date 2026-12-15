package prefix

import "fmt"

// A form is one row of a prefix table. The Russian side always splits as
// prefix+base with no stem change. The English side splits the same way when
// the gloss is a real prefixed word; a phrase is only a translation.
type side struct {
	prefix string
	text   string
}

type pair struct {
	rus side
	eng side
}

func w(rusPrefix, rus, engPrefix, eng string) pair {
	return pair{rus: side{rusPrefix, rus}, eng: side{engPrefix, eng}}
}

type entry struct {
	band    int
	rusBase string
	engBase string
	forms   []pair
}

func init() {
	catalog = make([]Family, len(entries))
	for i, item := range entries {
		fam := Family{
			ID:      int64(i + 1),
			Band:    item.band,
			rusBase: item.rusBase,
			engBase: item.engBase,
			forms:   item.forms,
		}
		if err := fam.valid(); err != nil {
			panic(err)
		}
		catalog[i] = fam
	}
}

func (f Family) valid() error {
	if len(f.forms) < 3 {
		return fmt.Errorf("prefix: %s needs at least three forms", f.rusBase)
	}
	seen := map[string]bool{}
	lemma := false
	for _, form := range f.forms {
		if form.rus.prefix+f.rusBase != form.rus.text {
			return fmt.Errorf("prefix: %q+%q != %q", form.rus.prefix, f.rusBase, form.rus.text)
		}
		if form.rus.text == "" || seen[form.rus.text] {
			return fmt.Errorf("prefix: duplicate or empty form %q", form.rus.text)
		}
		seen[form.rus.text] = true
		if form.rus.prefix == "" {
			lemma = true
		}
		if form.eng.text == "" {
			return fmt.Errorf("prefix: %s is missing an English gloss", form.rus.text)
		}
		if form.eng.prefix != "" && form.eng.prefix+f.engBase != form.eng.text {
			return fmt.Errorf("prefix: english %q+%q != %q", form.eng.prefix, f.engBase, form.eng.text)
		}
	}
	if !lemma {
		return fmt.Errorf("prefix: %s has no bare verb", f.rusBase)
	}
	return nil
}

// entries are imperfective bases plus prefixes that attach without changing
// the infinitive. The bare verb is always the first row.
var entries = []entry{
	{1, "читать", "read", []pair{
		w("", "читать", "", "read"),
		w("пере", "перечитать", "re", "reread"),
		w("про", "прочитать", "", "read through"),
		w("до", "дочитать", "", "finish reading"),
		w("по", "почитать", "", "read for a while"),
	}},
	{1, "делать", "do", []pair{
		w("", "делать", "", "do"),
		w("пере", "переделать", "re", "redo"),
		w("до", "доделать", "", "finish doing"),
		w("по", "поделать", "", "do for a while"),
	}},
	{1, "знать", "know", []pair{
		w("", "знать", "", "know"),
		w("у", "узнать", "", "find out"),
		w("при", "признать", "", "admit"),
		w("по", "познать", "", "come to know"),
	}},
	{2, "писать", "write", []pair{
		w("", "писать", "", "write"),
		w("пере", "переписать", "re", "rewrite"),
		w("до", "дописать", "", "finish writing"),
		w("за", "записать", "", "write down"),
		w("вы", "выписать", "", "write out"),
		w("под", "подписать", "", "sign"),
	}},
	{2, "говорить", "speak", []pair{
		w("", "говорить", "", "speak"),
		w("пере", "переговорить", "", "talk over"),
		w("до", "договорить", "", "finish speaking"),
		w("за", "заговорить", "", "start speaking"),
		w("по", "поговорить", "", "have a talk"),
		w("вы", "выговорить", "", "pronounce"),
	}},
	{2, "просить", "ask", []pair{
		w("", "просить", "", "ask"),
		w("с", "спросить", "", "ask a question"),
		w("по", "попросить", "", "request"),
		w("пере", "перепросить", "", "ask again"),
		w("до", "допросить", "", "interrogate"),
		w("за", "запросить", "", "inquire"),
	}},
	{3, "думать", "think", []pair{
		w("", "думать", "", "think"),
		w("пере", "передумать", "re", "rethink"),
		w("до", "додумать", "", "think through"),
		w("об", "обдумать", "", "think over"),
		w("про", "продумать", "", "think out"),
	}},
	{3, "смотреть", "watch", []pair{
		w("", "смотреть", "", "watch"),
		w("пере", "пересмотреть", "re", "rewatch"),
		w("до", "досмотреть", "", "finish watching"),
		w("по", "посмотреть", "", "take a look"),
		w("про", "просмотреть", "", "look through"),
		w("о", "осмотреть", "", "examine"),
	}},
	{3, "слушать", "listen", []pair{
		w("", "слушать", "", "listen"),
		w("пере", "переслушать", "", "listen again"),
		w("до", "дослушать", "", "finish listening"),
		w("по", "послушать", "", "listen for a while"),
		w("про", "прослушать", "", "listen through"),
	}},
	{4, "играть", "play", []pair{
		w("", "играть", "", "play"),
		w("пере", "переиграть", "re", "replay"),
		w("до", "доиграть", "", "finish playing"),
		w("по", "поиграть", "", "play for a while"),
		w("вы", "выиграть", "", "win"),
		w("про", "проиграть", "", "lose"),
	}},
	{4, "работать", "work", []pair{
		w("", "работать", "", "work"),
		w("пере", "переработать", "re", "rework"),
		w("до", "доработать", "", "finish working"),
		w("за", "заработать", "", "earn"),
		w("по", "поработать", "", "work for a while"),
		w("вы", "выработать", "", "produce"),
	}},
	{5, "жить", "live", []pair{
		w("", "жить", "", "live"),
		w("пере", "пережить", "out", "outlive"),
		w("вы", "выжить", "", "survive"),
		w("до", "дожить", "", "live until"),
		w("по", "пожить", "", "live for a while"),
	}},
	{5, "любить", "love", []pair{
		w("", "любить", "", "love"),
		w("по", "полюбить", "", "come to love"),
		w("раз", "разлюбить", "", "stop loving"),
	}},
}
