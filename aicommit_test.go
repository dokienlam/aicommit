package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExtractJSONArrayDirect(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"object", `{"suggestions":["a","b","c"]}`, []string{"a", "b", "c"}},
		{"array", `["x","y"]`, []string{"x", "y"}},
		{"fenced", "```json\n{\"suggestions\":[\"feat: add x\"]}\n```", []string{"feat: add x"}},
		{"prefixed", "Sure! Here you go:\n{\"suggestions\":[\"chore: bump deps\"]}", []string{"chore: bump deps"}},
		{"with body text around array", "blah blah [\"one\",\"two\"] trailing", []string{"one", "two"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := extractJSONArray(tc.in)
			if err != nil {
				t.Fatalf("err: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("len mismatch: got %v want %v", got, tc.want)
			}
			for i, w := range tc.want {
				if got[i] != w {
					t.Fatalf("[%d] got %q want %q", i, got[i], w)
				}
			}
		})
	}
}

func TestExtractJSONArrayInvalid(t *testing.T) {
	_, err := extractJSONArray("absolutely not json at all")
	if err == nil {
		t.Fatal("expected error for non-JSON")
	}
}

func TestBuildPromptConventional(t *testing.T) {
	p := BuildPrompt(PromptOpts{
		Diff:          "diff --git a/file b/file\n+hello\n",
		RecentCommits: []string{"feat: add foo", "fix: bar"},
		ChangedFiles:  []string{"file"},
		Count:         3,
		Style:         "conventional",
		Language:      "en",
	})
	for _, must := range []string{"Conventional Commits", "feat, fix, docs", "Recent commits", "feat: add foo", "Files changed", "diff --git", "exactly 3 distinct"} {
		if !strings.Contains(p, must) {
			t.Errorf("prompt missing %q\n---\n%s", must, p)
		}
	}
}

func TestBuildPromptVietnamese(t *testing.T) {
	p := BuildPrompt(PromptOpts{
		Diff:     "x",
		Count:    2,
		Style:    "conventional",
		Language: "vi",
	})
	if !strings.Contains(p, "Vietnamese") || !strings.Contains(p, "tiếng Việt") {
		t.Fatalf("expected Vietnamese hint in prompt, got:\n%s", p)
	}
}

func TestBuildPromptGitmoji(t *testing.T) {
	p := BuildPrompt(PromptOpts{Diff: "x", Count: 1, Style: "gitmoji"})
	if !strings.Contains(p, "gitmoji") {
		t.Fatalf("expected gitmoji guidance, got:\n%s", p)
	}
}

func TestTruncateDiff(t *testing.T) {
	long := strings.Repeat("a\n", 1000)
	out := TruncateDiff(long, 100)
	if len(out) > len(long) {
		t.Fatal("truncated should be shorter than original")
	}
	if !strings.Contains(out, "diff truncated") {
		t.Fatal("expected truncation marker")
	}
	if !strings.HasSuffix(out, "...]") {
		t.Fatal("expected truncation marker at end")
	}
	short := "abc\n"
	if got := TruncateDiff(short, 100); got != short {
		t.Fatalf("short diff should pass through, got %q", got)
	}
}

func TestPickMessageDefaultFirst(t *testing.T) {
	in := bytes.NewBufferString("\n")
	out := &bytes.Buffer{}
	choice, err := PickMessage([]string{"feat: a", "fix: b"}, in, out)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if choice.Action != ActionPick {
		t.Fatalf("expected pick, got %v", choice.Action)
	}
	if choice.Message != "feat: a" {
		t.Fatalf("expected first suggestion, got %q", choice.Message)
	}
}

func TestPickMessageNumberedChoice(t *testing.T) {
	in := bytes.NewBufferString("2\n")
	out := &bytes.Buffer{}
	choice, err := PickMessage([]string{"feat: a", "fix: b", "chore: c"}, in, out)
	if err != nil {
		t.Fatal(err)
	}
	if choice.Message != "fix: b" {
		t.Fatalf("expected fix: b, got %q", choice.Message)
	}
}

func TestPickMessageCancel(t *testing.T) {
	in := bytes.NewBufferString("q\n")
	out := &bytes.Buffer{}
	choice, err := PickMessage([]string{"a"}, in, out)
	if err != nil {
		t.Fatal(err)
	}
	if choice.Action != ActionCancel {
		t.Fatalf("expected cancel, got %v", choice.Action)
	}
}

func TestPickMessageRegen(t *testing.T) {
	in := bytes.NewBufferString("r\n")
	out := &bytes.Buffer{}
	choice, err := PickMessage([]string{"a"}, in, out)
	if err != nil {
		t.Fatal(err)
	}
	if choice.Action != ActionRegen {
		t.Fatalf("expected regen, got %v", choice.Action)
	}
}

func TestNewProviderUnknown(t *testing.T) {
	_, err := NewProvider(&Config{Provider: "fakemodel"})
	if err == nil {
		t.Fatal("expected error for unknown provider")
	}
}

func TestNewProviderDefaults(t *testing.T) {
	cfg := &Config{Provider: "anthropic"}
	p, err := NewProvider(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name() != "anthropic" {
		t.Fatalf("expected anthropic, got %s", p.Name())
	}
}

func TestDefaultConfig(t *testing.T) {
	c := DefaultConfig()
	if c.Style != "conventional" || c.Count != 3 || c.Language != "en" {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestMergeFlags(t *testing.T) {
	c := DefaultConfig()
	mergeFlags(c, "openai", "gpt-4", "simple", "vi", 5, "http://localhost", true)
	if c.Provider != "openai" || c.Model != "gpt-4" || c.Style != "simple" || c.Language != "vi" || c.Count != 5 || !c.IncludeBody {
		t.Fatalf("merge didn't apply: %+v", c)
	}
}

func TestMergeFlagsEmptyDoesNotOverwrite(t *testing.T) {
	c := DefaultConfig()
	c.Provider = "anthropic"
	mergeFlags(c, "", "", "", "", 0, "", false)
	if c.Provider != "anthropic" {
		t.Fatalf("empty flag should not overwrite, got %q", c.Provider)
	}
}
