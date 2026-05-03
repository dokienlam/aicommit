package main

import (
	"fmt"
	"strings"
)

type PromptOpts struct {
	Diff          string
	RecentCommits []string
	ChangedFiles  []string
	Count         int
	Style         string
	Language      string
	IncludeBody   bool
	ExtraGuidance string
}

func BuildPrompt(opts PromptOpts) string {
	var sb strings.Builder

	sb.WriteString("You are an expert software engineer writing a git commit message.\n\n")

	switch strings.ToLower(opts.Style) {
	case "conventional", "conv", "":
		sb.WriteString("Use the Conventional Commits format. Subject line MUST follow this shape:\n")
		sb.WriteString("  <type>(<optional scope>): <short summary>\n")
		sb.WriteString("Where <type> is one of: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert.\n")
		sb.WriteString("Add an optional `!` after the type/scope if the change is breaking, e.g. `feat(api)!: ...`.\n\n")
	case "simple":
		sb.WriteString("Use a simple imperative sentence as the subject line (e.g., \"Add login flow\", \"Fix off-by-one in pager\").\n")
		sb.WriteString("No prefixes. Capitalize the first word. No trailing period.\n\n")
	case "gitmoji":
		sb.WriteString("Use the gitmoji convention: start the subject with a single emoji that describes the change (e.g. ✨, 🐛, ♻️, 📝, ⚡, 🔥, ✅, 🚀).\n")
		sb.WriteString("Then a space, then a short imperative summary.\n\n")
	}

	sb.WriteString("Hard rules:\n")
	sb.WriteString("- Subject line under 72 characters, no trailing period.\n")
	sb.WriteString("- Use imperative mood (\"add\", not \"added\" or \"adds\").\n")
	sb.WriteString("- Be SPECIFIC about what changed. Avoid vague verbs (\"update\", \"improve\", \"enhance\") unless truly nothing else fits.\n")
	sb.WriteString("- Do not invent context that isn't in the diff.\n")
	if opts.IncludeBody {
		sb.WriteString("- After the subject, you may add a blank line and a short body explaining WHY (1-3 lines max). Skip the body if the subject is self-explanatory.\n")
	} else {
		sb.WriteString("- Subject line only — no body, no footer.\n")
	}
	sb.WriteString("\n")

	if strings.HasPrefix(strings.ToLower(opts.Language), "vi") {
		sb.WriteString("Language: write the message in Vietnamese (tiếng Việt). Keep the conventional-commit type prefix in English (feat:, fix:, etc.) but write the description after the colon in Vietnamese. Example:\n")
		sb.WriteString("  feat(auth): thêm luồng đăng nhập OAuth2 qua Google\n\n")
	} else if opts.Language != "" && !strings.HasPrefix(strings.ToLower(opts.Language), "en") {
		sb.WriteString(fmt.Sprintf("Language: write the message in %s.\n\n", opts.Language))
	}

	if len(opts.RecentCommits) > 0 {
		sb.WriteString("Recent commits in this repository (match this style for consistency):\n")
		for _, c := range opts.RecentCommits {
			sb.WriteString("  - ")
			sb.WriteString(c)
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	if len(opts.ChangedFiles) > 0 {
		sb.WriteString("Files changed:\n")
		for _, f := range opts.ChangedFiles {
			sb.WriteString("  - ")
			sb.WriteString(f)
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	if opts.ExtraGuidance != "" {
		sb.WriteString("Additional guidance from the user:\n")
		sb.WriteString(opts.ExtraGuidance)
		sb.WriteString("\n\n")
	}

	sb.WriteString("Diff (unified):\n")
	sb.WriteString("```diff\n")
	sb.WriteString(opts.Diff)
	if !strings.HasSuffix(opts.Diff, "\n") {
		sb.WriteString("\n")
	}
	sb.WriteString("```\n\n")

	count := opts.Count
	if count <= 0 {
		count = 3
	}
	sb.WriteString(fmt.Sprintf("Output ONLY a JSON object with this exact shape (no markdown, no commentary):\n"))
	sb.WriteString(`{"suggestions": ["message 1", "message 2", "message 3"]}`)
	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("Generate exactly %d distinct, high-quality suggestions.\n", count))

	return sb.String()
}
