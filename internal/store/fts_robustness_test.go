package store

// Regression tests for issues #1 and #2 (elderly-ASR-shaped queries).
//
// #1: raw punctuation in the query produced FTS5 syntax errors -- real voice
//     transcripts are full of it ("Что такое, глюкофаз?!").
// #2: long queries were capped mid-stream in a way that could cut an operator
//     and produce invalid FTS5 syntax; and 30+-word run-ons (punctuation-less
//     ASR output) must still retrieve the right document.

import (
	"strings"
	"testing"
)

func seed(t *testing.T, s *SQLiteStore, content string) {
	t.Helper()
	if err := s.Add(&Document{Content: content, Workspace: "default", Source: "test"}); err != nil {
		t.Fatalf("seed: %v", err)
	}
}

// Issue #1: no input string may produce an FTS5 syntax error.
func TestSearchPunctuationNeverErrors(t *testing.T) {
	s := tempDB(t)
	seed(t, s, "во вторник записана к зубному врачу утром")

	adversarial := []string{
		"Что такое, глюкофаз?!",
		"стоп... подожди - хватит!",
		"зубному - врачу",
		"\"в кавычках\" (скобки) [и: прочее] {ещё}",
		"AND OR NOT NEAR",
		"NEAR(зубному врачу)",
		"?!.,;:-",
		"-",
		"--",
		". . .",
		"а?! б?! в?!",
		"video-call завтра в 10:30",
		"c++ и c# и .net",
		"почта: dima@example.com",
		"50% скидка + бонус",
		"путь\\к\\файлу и путь/к/файлу",
		"строка с\nпереносом\r\nи табом\t",
		"«ёлочки» и „лапки“ и — тире …",
		"^~@#$%&*|<>=",
		"незакрытая \"кавычка",
		"незакрытая (скобка",
	}
	for _, q := range adversarial {
		if _, err := s.Search(q, "default", 5); err != nil {
			t.Errorf("Search(%q) returned error: %v", q, err)
		}
	}
}

// Issue #1 (retrieval side): a punctuation-heavy query must still find the doc.
func TestSearchPunctuatedQueryStillRetrieves(t *testing.T) {
	s := tempDB(t)
	seed(t, s, "во вторник записана к зубному врачу утром")

	res, err := s.Search("к зубному, врачу?! во вторник...", "default", 5)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(res) == 0 {
		t.Fatal("punctuated query found nothing; expected the seeded document")
	}
}

// Issue #2: a 30+-word run-on (no punctuation, elderly ASR shape) must not
// error AND must retrieve the seeded fact buried mid-sentence.
func TestSearchLongRunOnRetrieves(t *testing.T) {
	s := tempDB(t)
	seed(t, s, "во вторник записана к зубному врачу утром")
	seed(t, s, "внучка приезжает в субботу вечером с тортом")

	q := "ну я не помню точно но кажется мне говорили что у меня на этой неделе " +
		"что-то было назначено может быть к зубному врачу или куда-то ещё надо " +
		"было сходить напомни мне пожалуйста что там у меня записано"
	if len(strings.Fields(q)) < 30 {
		t.Fatalf("test query must be 30+ words, got %d", len(strings.Fields(q)))
	}
	res, err := s.Search(q, "default", 5)
	if err != nil {
		t.Fatalf("long run-on search: %v", err)
	}
	if len(res) == 0 {
		t.Fatal("long run-on query found nothing; expected the dentist document")
	}
	if !strings.Contains(res[0].Document.Content, "зубному") {
		t.Errorf("top result is not the dentist doc: %q", res[0].Document.Content)
	}
}

// Issue #2 (syntax side): term capping must happen at token boundaries --
// a 100+-word query with operators sprinkled in must never error.
func TestSearchVeryLongQueryNeverErrors(t *testing.T) {
	s := tempDB(t)
	seed(t, s, "во вторник записана к зубному врачу утром")

	words := make([]string, 0, 120)
	for i := 0; i < 40; i++ {
		words = append(words, "слово", "AND", "ещё-дефис")
	}
	q := strings.Join(words, " ")
	if _, err := s.Search(q, "default", 5); err != nil {
		t.Errorf("120-word operator-sprinkled query errored: %v", err)
	}
}
