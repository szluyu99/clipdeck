package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestARowShowsWhereItMatched covers a long copy found by a word far from its
// start: the row shows the line the word is on, after an ellipsis, rather than
// the first two lines, which do not say why the copy is there.
func TestARowShowsWhereItMatched(t *testing.T) {
	var b strings.Builder
	b.WriteString("# 文档标题\n第一段说别的事\n")
	for i := 0; i < 50; i++ {
		b.WriteString("无关的一行\n")
	}
	b.WriteString("这里讲校准器怎么取数\n下一行接着说\n")
	x := Snippet{Body: b.String()}

	shape := shapeFor(x, "校准器", false, defaultRowLines)
	if !strings.HasPrefix(shape.text, "…这里讲校准器怎么取数") {
		t.Errorf("the row shows %q, want the line that matched", shape.text)
	}
	if shape.lines != 2 || !strings.HasSuffix(shape.text, "\n下一行接着说") {
		t.Errorf("a copy of several lines shows %q in %d lines, want the match and the line after it", shape.text, shape.lines)
	}
	if len(shape.marks) != 1 || shape.text[shape.marks[0][0]:shape.marks[0][1]] != "校准器" {
		t.Errorf("the marks are %v in %q", shape.marks, shape.text)
	}

	// A match in the lines a row shows anyway keeps them as they are.
	shape = shapeFor(x, "文档", false, defaultRowLines)
	if !strings.HasPrefix(shape.text, "# 文档标题") || len(shape.marks) != 1 {
		t.Errorf("a match in the first line moved the row: %q %v", shape.text, shape.marks)
	}
	// No query, no marks, and the row is what it always was.
	if got := shapeFor(x, "", false, defaultRowLines); got.text != shapeOf(x, defaultRowLines).text || got.marks != nil {
		t.Errorf("without a query the row is %q %v", got.text, got.marks)
	}
}

// TestALongLineStartsNearItsMatch covers a single line matched far along: the
// row starts a little before the match, so that it is drawn rather than cut off.
func TestALongLineStartsNearItsMatch(t *testing.T) {
	line := strings.Repeat("前面的话", 15) + "关键词" + "后面"
	shape := shapeFor(Snippet{Body: line}, "关键词", false, defaultRowLines)
	if !strings.HasPrefix(shape.text, "…") || !strings.Contains(shape.text, "关键词后面") {
		t.Errorf("the row shows %q", shape.text)
	}
	if n := len([]rune(shape.text[:strings.Index(shape.text, "关键词")])); n > matchLead+1 {
		t.Errorf("the match is %d characters in, want at most %d", n, matchLead+1)
	}
	// Near the start it stays where it is.
	if got := shapeFor(Snippet{Body: "一个关键词"}, "关键词", false, defaultRowLines); got.text != "一个关键词" {
		t.Errorf("a near match moved the row: %q", got.text)
	}
}

// TestMarksIgnoreCase covers marking a query in text of either case, every time
// it is there.
func TestMarksIgnoreCase(t *testing.T) {
	m := marks("Git push, then git PUSH", "push")
	if len(m) != 2 {
		t.Fatalf("marks %v, want two", m)
	}
	s := "Git push, then git PUSH"
	if s[m[0][0]:m[0][1]] != "push" || s[m[1][0]:m[1][1]] != "PUSH" {
		t.Errorf("marked %q and %q", s[m[0][0]:m[0][1]], s[m[1][0]:m[1][1]])
	}
	// A letter whose lower case is another length is drawn unmarked rather
	// than marked in the wrong place.
	if m := marks("İstanbul push", "push"); m != nil && "İstanbul push"[m[0][0]:m[0][1]] != "push" {
		t.Errorf("marked %v", m)
	}
}

// TestTheSearchedPanelDrawsTheMatch covers the panel: a search for a word deep in
// a long copy draws the line it is on.
func TestTheSearchedPanelDrawsTheMatch(t *testing.T) {
	a := testApp(t)
	a.store.History = append(a.store.History, Snippet{ID: "doc",
		Body: "开头\n" + strings.Repeat("填充\n", 30) + "深处的目标词在这里\n结尾", Updated: time.Now()})
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Type("目标词")
	tt.Frame()
	if len(a.rows) != 1 {
		t.Fatalf("%d rows found", len(a.rows))
	}
	if !tt.HasText("…深处的目标词在这里\n结尾") {
		t.Errorf("the panel does not draw the match: %q", tt.Texts())
	}
	// Clearing the search draws the copy as it was.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("…深处的目标词在这里\n结尾") {
		t.Error("the match is still drawn without a query")
	}
}

// TestAMatchFarIntoADeepLineHasOneEllipsis covers a match deep in a copy and far
// along its line: the row says it starts past the copy's start once, not twice.
func TestAMatchFarIntoADeepLineHasOneEllipsis(t *testing.T) {
	body := "第一行\n第二行\n├── mock_engine.py          # Mock Engine（sglang 兼容，v2 batch scheduler）\n├── mock_im.py"
	shape := shapeFor(Snippet{Body: body}, "sglang", false, defaultRowLines)
	if strings.HasPrefix(shape.text, "……") {
		t.Errorf("two ellipses: %q", shape.text)
	}
	if !strings.HasPrefix(shape.text, "…") || !strings.Contains(shape.text, "sglang 兼容") {
		t.Errorf("the row shows %q", shape.text)
	}
}

// TestOneSpace covers the line a copy is searched and drawn as: its words
// with one plain space between them, the text already so returned as it is.
func TestOneSpace(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"a b c", "a b c"},
		{" a b", "a b"},
		{"a b ", "a b"},
		{"a  b", "a b"},
		{"a\tb\nc", "a b c"},
		{"中文　全角", "中文 全角"},
		{"a b", "a b"},
		{"   ", ""},
	} {
		if got := oneSpace(c.in); got != c.want {
			t.Errorf("oneSpace(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
