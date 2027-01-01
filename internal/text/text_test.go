package text

import (
	"reflect"
	"regexp"
	"slices"
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/riichi/yaku"
)

// visit calls f with the name of the field and the value of every text.
func visit(t *testing.T, name string, v reflect.Value, f func(name, text string)) {
	t.Helper()
	switch v.Kind() {
	case reflect.String:
		f(name, v.String())
	case reflect.Struct:
		for field, value := range v.Fields() {
			visit(t, name+"."+field.Name, value, f)
		}
	case reflect.Array, reflect.Slice:
		for _, value := range v.Seq2() {
			visit(t, name, value, f)
		}
	case reflect.Bool, reflect.Map: // CardNames, YakuNames, and YakuRules
	default:
		t.Fatalf("the test does not know a %s, the type of %s", v.Kind(), name)
	}
}

var verb = regexp.MustCompile(`%[^a-zA-Z]*[a-zA-Z]`)

func TestEveryLanguageHasEveryText(t *testing.T) {
	want := map[string][]string{} // the verbs of each field
	visit(t, "", reflect.ValueOf(English), func(name, text string) {
		want[name] = verb.FindAllString(text, -1)
	})
	for _, language := range Languages {
		t.Run(language.Code, func(t *testing.T) {
			visit(t, "", reflect.ValueOf(*language), func(name, text string) {
				if text == "" {
					t.Errorf("%s is empty", name)
				}
				if got := verb.FindAllString(text, -1); !slices.Equal(got, want[name]) {
					t.Errorf("%s has the verbs %q, want %q: %s", name, got, want[name], text)
				}
			})
			if len(language.ShortStatus) == 0 {
				t.Error("ShortStatus has no form")
			}
			if ByCode(language.Code) != language {
				t.Errorf("ByCode does not find %q", language.Code)
			}
		})
	}
	if got := ByCode("xx"); got != nil {
		t.Errorf("ByCode finds %s for an unknown code", got.Name)
	}
}

func TestEveryYakuHasATranslation(t *testing.T) {
	for _, language := range Languages {
		if language == &English {
			continue
		}
		t.Run(language.Code, func(t *testing.T) {
			used := map[string]string{}
			for _, name := range yaku.Names {
				translated := language.YakuNames[name]
				if translated == "" {
					t.Errorf("%q has no translation", name)
				} else if other, ok := used[translated]; ok {
					t.Errorf("%q and %q are both %s", name, other, translated)
				}
				used[translated] = name
			}
			for name := range language.YakuNames {
				if !slices.Contains(yaku.Names, name) {
					t.Errorf("there is no yaku %q to translate", name)
				}
			}
		})
	}
}

func TestEveryYakuHasARule(t *testing.T) {
	for _, language := range Languages {
		t.Run(language.Code, func(t *testing.T) {
			used := map[string]string{}
			for _, name := range yaku.Names {
				rule := language.YakuRules[name]
				if rule == "" {
					t.Errorf("%q has no rule", name)
				} else if other, ok := used[rule]; ok {
					t.Errorf("%q and %q have the same rule: %s", name, other, rule)
				}
				used[rule] = name
			}
			for name := range language.YakuRules {
				if !slices.Contains(yaku.Names, name) {
					t.Errorf("there is no yaku %q to explain", name)
				}
			}
		})
	}
}
