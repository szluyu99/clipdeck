package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestSpaceCJK covers where a space goes: between Chinese and a Latin word or
// number touching it, and nowhere else, so that a text already spaced, code
// and quoted strings come out as they went in.
func TestSpaceCJK(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"用Go写的3个工具", "用 Go 写的 3 个工具"},
		{"用 Go 写的 3 个工具", "用 Go 写的 3 个工具"},
		{"增长50%的用户", "增长 50% 的用户"},
		{"版本v1.2发布", "版本 v1.2 发布"},
		{"关注@zhangsan和#话题", "关注 @zhangsan 和 #话题"},
		{"第1行\n第2行", "第 1 行\n第 2 行"},
		{"日本語とEnglish", "日本語と English"},
		{"한국어abc", "한국어 abc"},
		{`print("你好")`, `print("你好")`},
		{"好的，OK。", "好的，OK。"},
		{"（GPT）模型", "（GPT）模型"},
		{"plain ASCII only", "plain ASCII only"},
		{"", ""},
	} {
		if got := spaceCJK(c.in); got != c.want {
			t.Errorf("spaceCJK(%q) = %q, want %q", c.in, got, c.want)
		}
		if needsSpacing(c.in) != (c.in != c.want) {
			t.Errorf("needsSpacing(%q) = %v", c.in, needsSpacing(c.in))
		}
	}
}

// spacingApp is a history whose newest copy is a text with Chinese and Latin
// unspaced, chosen, in a panel that stays open.
func spacingApp(t *testing.T, texts ...string) (*app, *ui.Tester) {
	a := filesApp(t)
	a.store.History = nil
	for i := len(texts) - 1; i >= 0; i-- {
		a.takeCopy(texts[i], nil)
	}
	a.store.KeepOpen = true
	a.selected = 0
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	return a, tt
}

// TestOptionEnterCopiesATextSpaced covers the spacing as the settings leave
// it, off: ⏎ copies the text as written, ⌥⏎ and the row's button spaced, and
// the spaced copy heard back from the clipboard is the row copied again, not
// a row of its own.
func TestOptionEnterCopiesATextSpaced(t *testing.T) {
	a, tt := spacingApp(t, "用Go写的3个工具", "older")
	if !tt.HasText("加空格后复制（⌥⏎）") {
		t.Fatalf("a text to space has no button for it: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.copied != "用Go写的3个工具" {
		t.Fatalf("⏎ copied %q", a.copied)
	}
	tt.Key(ui.Alt, ui.KeyEnter)
	tt.Frame()
	if a.copied != "用 Go 写的 3 个工具" {
		t.Fatalf("⌥⏎ copied %q", a.copied)
	}
	id := a.store.History[0].ID
	a.takeCopy(a.copied, nil)
	if len(a.store.History) != 2 || a.store.History[0].ID != id {
		t.Fatalf("the spaced copy heard back made a row: %d rows, the top %q", len(a.store.History), a.store.History[0].Body)
	}
	// A copy made elsewhere later is a copy.
	a.copiedAt = a.copiedAt.Add(-copyEcho)
	a.takeCopy("用 Go 写的 3 个工具", nil)
	if len(a.store.History) != 3 {
		t.Fatalf("the same text copied elsewhere was not recorded: %d rows", len(a.store.History))
	}
}

// TestAutoSpaceSpacesTextsAndNothingElse covers the setting on: ⏎ copies a
// text spaced and ⌥⏎ as written, a merge spaces its texts, and JSON, which is
// data, is copied as it is.
func TestAutoSpaceSpacesTextsAndNothingElse(t *testing.T) {
	a, tt := spacingApp(t, "共3项", `{"名字":"张三abc"}`, "第2条")
	a.store.AutoSpace = true
	tt.Frame()
	if !tt.HasText("复制原文（⌥⏎）") {
		t.Fatalf("the button does not offer the text as written: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.copied != "共 3 项" {
		t.Fatalf("⏎ with the spacing on copied %q", a.copied)
	}
	a.copiedAt = a.copiedAt.Add(-copyEcho)
	tt.Key(ui.Alt, ui.KeyEnter)
	tt.Frame()
	if a.copied != "共3项" {
		t.Fatalf("⌥⏎ with the spacing on copied %q", a.copied)
	}
	a.copiedAt = a.copiedAt.Add(-copyEcho)
	a.selected = 1
	a.refresh()
	tt.Frame()
	if tt.HasText("复制原文（⌥⏎）") {
		t.Fatal("JSON offers to be spaced")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.copied != `{"名字":"张三abc"}` {
		t.Fatalf("JSON was changed: %q", a.copied)
	}
	a.merge = []string{a.rows[0].ID, a.rows[1].ID, a.rows[2].ID}
	if got := a.mergedText(); got != "共 3 项\n"+`{"名字":"张三abc"}`+"\n第 2 条" {
		t.Fatalf("the merge is %q", got)
	}
}

// TestATextWithNothingToSpaceHasNoButton covers a text of English alone, or
// one spaced already: the button would copy the same text, and is not there.
func TestATextWithNothingToSpaceHasNoButton(t *testing.T) {
	for _, s := range []string{"plain English", "用 Go 写的"} {
		_, tt := spacingApp(t, s)
		if tt.HasText("加空格后复制（⌥⏎）") {
			t.Fatalf("%q offers to be spaced", s)
		}
	}
}
