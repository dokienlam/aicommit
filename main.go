package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

var version = "0.1.0"

func main() {
	if err := run(); err != nil {
		PrintError(err)
		os.Exit(1)
	}
}

func run() error {
	var (
		provider = flag.String("provider", "", "LLM provider: anthropic, openai, gemini, ollama")
		model    = flag.String("model", "", "model name (provider-specific)")
		style    = flag.String("style", "", "commit style: conventional, simple, gitmoji")
		language = flag.String("lang", "", "language for the message (en, vi, fr, ...)")
		count    = flag.Int("n", 0, "number of suggestions to generate")
		all      = flag.Bool("all", false, "auto-stage all changes (`git add -A`) before diffing")
		amend    = flag.Bool("amend", false, "amend the previous commit instead of creating a new one")
		auto     = flag.Bool("auto", false, "non-interactive: pick the first suggestion and commit")
		dryRun   = flag.Bool("dry-run", false, "show suggestions but don't commit")
		body     = flag.Bool("body", false, "allow a multi-line body after the subject")
		extra    = flag.String("hint", "", "extra guidance for the model (e.g., 'mention the JIRA ticket TASK-123')")
		baseURL  = flag.String("base-url", "", "override base URL (for OpenAI-compatible endpoints, or Ollama)")
		showCfg  = flag.Bool("config", false, "print the resolved config and exit")
		showVer  = flag.Bool("version", false, "print version and exit")
	)
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "aicommit — AI-powered git commit messages")
		fmt.Fprintln(flag.CommandLine.Output())
		fmt.Fprintln(flag.CommandLine.Output(), "Usage:")
		fmt.Fprintln(flag.CommandLine.Output(), "  aicommit [flags]")
		fmt.Fprintln(flag.CommandLine.Output())
		fmt.Fprintln(flag.CommandLine.Output(), "Flags:")
		flag.PrintDefaults()
		fmt.Fprintln(flag.CommandLine.Output())
		fmt.Fprintln(flag.CommandLine.Output(), "Environment:")
		fmt.Fprintln(flag.CommandLine.Output(), "  ANTHROPIC_API_KEY, OPENAI_API_KEY, GEMINI_API_KEY")
		fmt.Fprintln(flag.CommandLine.Output())
		fmt.Fprintln(flag.CommandLine.Output(), "Examples:")
		fmt.Fprintln(flag.CommandLine.Output(), "  aicommit                                    # interactive, default provider")
		fmt.Fprintln(flag.CommandLine.Output(), "  aicommit --auto                             # non-interactive, accept first")
		fmt.Fprintln(flag.CommandLine.Output(), "  aicommit --provider openai --model gpt-4o   # specific provider/model")
		fmt.Fprintln(flag.CommandLine.Output(), "  aicommit --lang vi                          # commit message in Vietnamese")
		fmt.Fprintln(flag.CommandLine.Output(), "  aicommit --provider ollama --model llama3.2 # local, no API key")
		fmt.Fprintln(flag.CommandLine.Output(), "  aicommit --all --amend                      # stage everything and amend")
	}
	flag.Parse()

	if *showVer {
		fmt.Println("aicommit", version)
		return nil
	}

	cfg, err := LoadConfig()
	if err != nil {
		PrintError(fmt.Errorf("config: %w", err))
	}
	mergeFlags(cfg, *provider, *model, *style, *language, *count, *baseURL, *body)

	if *showCfg {
		printConfig(cfg)
		return nil
	}

	if !IsGitRepo() {
		return ErrNotAGitRepo
	}

	if *all {
		if err := StageAll(); err != nil {
			return err
		}
	}

	diff, err := GitDiff(true)
	if err != nil {
		return err
	}
	if strings.TrimSpace(diff) == "" {
		return ErrNoStagedChanges
	}
	diff = TruncateDiff(diff, cfg.MaxDiffKB*1024)

	files, _ := ChangedFiles(true)
	recent, _ := RecentCommits(8)

	prov, err := NewProvider(cfg)
	if err != nil {
		return err
	}

	PrintHeader(prov.Name(), cfg.Model, cfg.Style, cfg.Language)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() { <-sigCh; cancel() }()

	for {
		PrintSpinnerLine(fmt.Sprintf("generating %d suggestions...", cfg.Count))

		suggestions, err := prov.Generate(ctx, BuildPrompt(PromptOpts{
			Diff:          diff,
			RecentCommits: recent,
			ChangedFiles:  files,
			Count:         cfg.Count,
			Style:         cfg.Style,
			Language:      cfg.Language,
			IncludeBody:   cfg.IncludeBody,
			ExtraGuidance: *extra,
		}))
		if err != nil {
			return err
		}
		if len(suggestions) == 0 {
			return fmt.Errorf("model returned no suggestions")
		}

		if *auto {
			msg := suggestions[0]
			if *dryRun {
				fmt.Println(msg)
				return nil
			}
			if err := Commit(msg, *amend); err != nil {
				return err
			}
			PrintSuccess("committed: " + msg)
			return nil
		}

		choice, err := PickMessage(suggestions, os.Stdin, os.Stdout)
		if err != nil {
			return err
		}
		switch choice.Action {
		case ActionCancel:
			fmt.Println("cancelled — nothing committed")
			return nil
		case ActionRegen:
			continue
		case ActionPick, ActionEdit:
			if *dryRun {
				fmt.Println(choice.Message)
				return nil
			}
			if err := Commit(choice.Message, *amend); err != nil {
				return err
			}
			PrintSuccess("committed: " + choice.Message)
			return nil
		}
		return nil
	}
}

func mergeFlags(cfg *Config, provider, model, style, lang string, count int, baseURL string, body bool) {
	if provider != "" {
		cfg.Provider = provider
	}
	if model != "" {
		cfg.Model = model
	}
	if style != "" {
		cfg.Style = style
	}
	if lang != "" {
		cfg.Language = lang
	}
	if count > 0 {
		cfg.Count = count
	}
	if baseURL != "" {
		cfg.BaseURL = baseURL
	}
	if body {
		cfg.IncludeBody = true
	}
	if cfg.Count <= 0 {
		cfg.Count = 3
	}
}

func printConfig(cfg *Config) {
	fmt.Println("provider:    ", cfg.Provider)
	fmt.Println("model:       ", cfg.Model)
	fmt.Println("style:       ", cfg.Style)
	fmt.Println("language:    ", cfg.Language)
	fmt.Println("count:       ", cfg.Count)
	fmt.Println("include_body:", cfg.IncludeBody)
	fmt.Println("max_diff_kb: ", cfg.MaxDiffKB)
	if path, err := ConfigPath(); err == nil {
		fmt.Println("config_path: ", path)
	}
}
