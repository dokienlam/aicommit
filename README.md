<div align="center">

# ✨ aicommit

**Stop writing commit messages.** A fast, multi-provider AI commit message generator. Stage your changes, run `aicommit`, pick a suggestion. Done.

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.22%2B-00ADD8.svg)](https://go.dev)

</div>

```
$ git add .
$ aicommit
✦ aicommit anthropic claude-sonnet-4-5 · conventional/en
⠋ generating 3 suggestions...

? Pick a commit message:
  1) feat(auth): add OAuth2 login flow with Google provider
  2) feat: integrate Google sign-in via OAuth2
  3) feat(auth)!: replace cookie auth with OAuth2 callback flow
  e) edit one manually
  r) regenerate
  q) cancel
> 1
✓ committed: feat(auth): add OAuth2 login flow with Google provider
```

## Why aicommit?

- **One binary, four providers.** Anthropic Claude, OpenAI, Google Gemini, and local Ollama — pick whichever you have keys for, switch with one flag.
- **Zero config to start.** Set one env var (`ANTHROPIC_API_KEY` / `OPENAI_API_KEY` / etc.) and you're done.
- **Real Vietnamese support.** `--lang vi` gives you Vietnamese-localized messages with conventional-commit prefixes preserved (`feat(auth): thêm luồng đăng nhập Google`). No clumsy machine-translated junk.
- **Stays out of your way.** Press Enter to accept the first suggestion. Press `e` to edit before committing. Press `r` to regenerate. That's the entire UI.
- **Single static binary.** ~7 MB, no runtime, no Python, no Node, no dependencies. Drop it in `~/bin` and forget it.

## Install

### From source (Go 1.22+)

```bash
go install github.com/dokienlam/aicommit@latest
```

### Prebuilt binary

```bash
# Linux x86_64
curl -L https://github.com/dokienlam/aicommit/releases/latest/download/aicommit_linux_amd64 -o ~/.local/bin/aicommit
chmod +x ~/.local/bin/aicommit
```

(macOS / Windows / arm64 binaries available on the [releases page](https://github.com/dokienlam/aicommit/releases).)

## Setup

Set the API key for whichever provider you want to use:

```bash
export ANTHROPIC_API_KEY="sk-ant-..."   # default
# or
export OPENAI_API_KEY="sk-..."
# or
export GEMINI_API_KEY="AIza..."
# or — no key needed if you're running Ollama locally:
ollama pull llama3.2
```

## Usage

```bash
git add .
aicommit                        # interactive, default provider
aicommit --auto                 # non-interactive, accept first suggestion
aicommit --provider openai      # switch provider per-call
aicommit --model gpt-4o
aicommit --lang vi              # commit message in Vietnamese
aicommit --style gitmoji        # 🐛 fix the off-by-one in pager
aicommit --provider ollama --model llama3.2  # 100% local, no API key
aicommit --all                  # auto `git add -A` before diffing
aicommit --amend                # amend the last commit
aicommit --hint "mention TICKET-123"  # extra guidance for the model
aicommit --dry-run              # print suggestions, don't commit
aicommit -n 5                   # generate 5 suggestions instead of 3
```

## Commit styles

| Flag                | Example output                                               |
|---------------------|--------------------------------------------------------------|
| `--style conventional` (default) | `feat(api): add /healthz endpoint`               |
| `--style simple`    | `Add /healthz endpoint to API server`                        |
| `--style gitmoji`   | `✨ Add /healthz endpoint`                                   |

## Languages

| Flag           | Example                                                          |
|----------------|------------------------------------------------------------------|
| `--lang en` (default) | `feat(auth): add OAuth2 login flow with Google provider` |
| `--lang vi`    | `feat(auth): thêm luồng đăng nhập OAuth2 qua Google`             |
| `--lang fr`    | `feat(auth): ajouter le flux de connexion OAuth2 via Google`     |
| `--lang ja`    | `feat(auth): Google OAuth2 ログインフローを追加`                  |

The conventional-commit type prefix (`feat:`, `fix:`, etc.) stays in English by convention so your tooling (semantic-release, changelogs, etc.) keeps working.

## Configuration

Override defaults in `~/.config/aicommit/config.json`:

```json
{
  "provider": "anthropic",
  "model": "claude-sonnet-4-5",
  "style": "conventional",
  "language": "vi",
  "count": 3,
  "include_body": false,
  "max_diff_kb": 16
}
```

CLI flags always win over config; config wins over defaults.

Run `aicommit --config` to print the resolved config and the file path.

## Comparison

|                         | aicommit | aicommits | gptcommit | git-aicommit | OpenCommit |
|-------------------------|:--:|:--:|:--:|:--:|:--:|
| Single static binary    | ✅ | ❌ (Node) | ✅ (Rust) | ❌ (Python) | ❌ (Node) |
| Anthropic Claude support| ✅ | ❌ | ✅ | ❌ | ❌ |
| Local Ollama support    | ✅ | ❌ | ❌ | ❌ | ✅ |
| Multi-provider          | ✅ | ❌ | ❌ | ❌ | partial |
| Native Vietnamese       | ✅ | ❌ | ❌ | ❌ | ❌ |
| Inline edit + regenerate| ✅ | partial | ❌ | ❌ | ✅ |
| Open source             | ✅ | ✅ | ✅ | ✅ | ✅ |

## Tips

- **Use it as a `prepare-commit-msg` hook**: drop `aicommit --auto > "$1"` (with appropriate stdin piping) into `.git/hooks/prepare-commit-msg`, or just train your fingers to run `aicommit` instead of `git commit`.
- **Speed up Anthropic calls**: use `claude-haiku-4-5` for ~2x faster generation at slightly lower quality.
- **Match repo style**: `aicommit` reads your last 8 commits and includes them in the prompt, so it picks up your team's conventions automatically.
- **Combine with `--hint`** for tickets: `aicommit --hint "mention JIRA-123"` is the cleanest way to wire issue tracking.

## Architecture

Roughly 800 lines of Go in 6 files:

```
main.go      flag parsing, orchestration, exit codes
git.go       diff/log/stage/commit via os/exec
llm.go       provider interface + anthropic/openai/gemini/ollama clients
prompt.go    prompt construction (conventional/simple/gitmoji × en/vi/...)
config.go    ~/.config/aicommit/config.json round-trip
ui.go        terminal colors, picker, $EDITOR escape hatch
```

No frameworks, no codegen, no plugins. If you can read Go, you can ship a PR.

## Roadmap

- [ ] `aicommit init` — interactive first-run setup wizard
- [ ] Streaming output (show partial suggestions as they arrive)
- [ ] `--squash` to summarize multiple commits into one message
- [ ] Per-repo config (`.aicommit.json` in repo root)
- [ ] Pre-commit hook installer (`aicommit install-hook`)
- [ ] More languages: Japanese, Chinese, Korean, Spanish (test coverage)

## Contributing

PRs welcome. Especially:

- New providers (Cohere, Mistral, Together, Groq, …)
- Better prompts that produce sharper commit messages
- Bug reports with a minimal repro

```bash
git clone https://github.com/dokienlam/aicommit && cd aicommit
go test ./...
go build .
./aicommit --help
```

## License

MIT — see [LICENSE](LICENSE).

---

<div align="center">
If aicommit saved you typing today, a ⭐ on GitHub really helps.
</div>
