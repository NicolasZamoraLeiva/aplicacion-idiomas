package ui

import "testing"

func TestCatalogsMatch(t *testing.T) {
	es := text[Spanish]
	en := text[English]
	ru := text[Russian]
	if len(es) == 0 || len(es) != len(en) || len(es) != len(ru) {
		t.Fatalf("catalog sizes es=%d en=%d ru=%d", len(es), len(en), len(ru))
	}
	for key := range es {
		if _, ok := en[key]; !ok {
			t.Errorf("missing English key %s", key)
		}
		if _, ok := ru[key]; !ok {
			t.Errorf("missing Russian key %s", key)
		}
	}
}

func TestNormalize(t *testing.T) {
	if Normalize("") != Spanish || Normalize("es-AR") != Spanish || Normalize("nope") != Spanish {
		t.Fatal("expected Spanish fallback")
	}
	if Normalize("en") != English || Normalize("EN-US") != English {
		t.Fatal("expected English")
	}
	if Normalize("ru") != Russian || Normalize("ru-RU") != Russian {
		t.Fatal("expected Russian")
	}
}
