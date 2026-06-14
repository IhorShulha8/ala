# ALA — AI Language Adaptor

<p align="center">
  🇺🇸 <a href="README.md">English</a> | 🇺🇦 <a href="docs/translations/README.uk.md">Українська</a> | 🇷🇺 <a href="docs/translations/README.ru.md">Русский</a> | 🇪🇸 <a href="docs/translations/README.es.md">Español</a> | 🇵🇹 <a href="docs/translations/README.pt.md">Português</a> | 🇯🇵 <a href="docs/translations/README.ja.md">日本語</a> | 🇩🇪 <a href="docs/translations/README.de.md">Deutsch</a> | 🇫🇷 <a href="docs/translations/README.fr.md">Français</a> | 🇨🇳 <a href="docs/translations/README.zh.md">简体中文</a> | 🇮🇳 <a href="docs/translations/README.hi.md">हिन्दी</a> | <a href="docs/translations/README.hinglish.md">Hinglish</a> | 🇮🇩 <a href="docs/translations/README.id.md">Bahasa Indonesia</a>
</p>

For Claude Code CLI, English is usually best for technical prompts. If you write in your native language, some tokens are spent on translation. If you are more comfortable forming your thoughts in your own language, ALA helps you keep your speed.

Type `/ala a prompt in your native language` in the Claude Code CLI, and Claude Code CLI receives a prompt translated into English and structured.

A locally installed Ollama is required for translation and optimization.

```text
/ala Блін, після додавання Keycloak в Spring Security падає JwtDecoder bean.
Не генеруй весь security config, поясни мінімальну причину і точковий fix.
```

```text
in   Блін, після додавання Keycloak в Spring Security падає JwtDecoder bean.
     Не генеруй весь security config, поясни мінімальну причину і точковий fix.

out  Analyze a Spring Security issue after adding Keycloak. The JwtDecoder bean
     fails to initialize. Do not regenerate the full security configuration.
     Explain the minimal root cause and provide a targeted fix.
```

## Installation

Requires:

- [Ollama](https://ollama.com) installed and running locally
- Go 1.24+

Install `ala`:

```bash
go install github.com/IhorShulha8/ala/cmd/ala@latest  # install the ala CLI
```

Pull the model, create a config, and check your setup:

```bash
ollama pull qwen2.5:7b  # pull the model
ala config init         # create the config
ala doctor              # check the setup
```

Install the `/ala` skill for Claude Code CLI:

```bash
ala install            # install the /ala skill globally for Claude Code CLI
ala install --project  # install the /ala skill for the current project only
```

If you work from a `git clone`:

```bash
git clone https://github.com/IhorShulha8/ala.git  # clone the repository
cd ala                                            # enter the project directory
make build                                        # build the binary
make install                                      # install the CLI and the global /ala skill
make install-project                              # install the CLI and the project-local /ala skill
make uninstall-project                            # remove the project-local /ala skill and Stop hook
make update                                       # update the checkout, CLI, and installed skills
make logs                                         # show the latest log entries
```

## Update

If you already have the `ala update` command:

```bash
ala update  # update the CLI and already installed /ala skills
```

`ala update` installs a fresh `ala` via `go install github.com/IhorShulha8/ala/cmd/ala@latest`, refreshes the already installed global and project `/ala` skills, and keeps your config and logs.

If you work from a `git clone`, update from the checkout:

```bash
git pull     # fetch the latest changes
make update  # rebuild the CLI and update already installed /ala skills
```

`make update` also keeps your logs in place:

```text
~/.local/state/ala/ala.log
```

If an older installed version does not know `ala update` yet, use `make update` from a `git clone` checkout, or reinstall the CLI via `go install`.

On Windows, replacing the running `.exe` may fail. In that case, open a new shell and retry `ala update`, or reinstall the CLI via `go install`.

## Usage

The primary workflow in Claude Code CLI:

```text
/ala prompt in your language         # optimize the prompt and run the task
```

`/ala` first runs the local optimizer, and then Claude Code CLI works only with the optimized English prompt.

`/ala` forwards everything you type after it as prompt text, so flags such as `--intent` are not parsed there. To force a task type, use the standalone `ala optimize --intent NAME "raw prompt"` command shown below.

Useful CLI commands:

```text
ala install             # install the /ala skill globally
ala install --project   # install the /ala skill for the current project only
ala uninstall           # remove the global /ala skill
ala uninstall --project # remove the project-local /ala skill
ala update              # update the CLI and already installed /ala skills
ala logs                # show the latest log entries
ala logs --lines 50     # show the latest 50 log entries
ala tr "English text"   # translate English text to response_translation_language
ala tr lang zh       # set the response translation language
ala tr on            # enable response translation
ala tr off           # disable response translation
ala tr hook install  # install the response-translation Stop hook (opt-in)
ala config init         # create the config
ala config validate     # validate the config
ala doctor              # check config, Ollama, model, and logs
ala models test         # check that the model responds
ala version             # show the version
```

`ala optimize` is also available as a standalone CLI command, but it is a manual or fallback path:

```text
ala optimize "raw prompt"                  # optimize a prompt from an argument
echo "raw prompt" | ala optimize           # optimize a prompt from stdin
ala optimize --file prompt.txt             # optimize a prompt from a file
ala optimize --intent bugfix "raw prompt"  # set the task type explicitly
```

The English prompt goes only to **stdout**. If it is shorter, ALA marks it as optimized. If it is not shorter but valid, ALA still returns the English translation as translated. A short summary and warnings go to **stderr**, so the result can be safely piped into other tools.

## Claude Code

After `ala install`, you can use the slash command in Claude Code CLI:

```text
/ala prompt in your language
```

The flow is:

```text
raw prompt -> ala -> optimized English prompt -> Claude Code
```

The raw text is used only locally as input for `ala`. Only the optimized prompt is passed into Claude Code's context.

If Claude Code is already open, start a new conversation so the skill loads.

### Optional response translation (experimental)

ALA can optionally append a translated copy of Claude's final answer via a Claude Code CLI Stop hook. This feature is disabled by default. It works today, but it is still experimental: the translation is display-only, may be imperfect, and the original English answer is left unchanged.

`ala install` only installs the `/ala` skill. It does not install or enable response translation. To turn on experimental response translation, install the Stop hook explicitly:

```bash
ala tr hook install   # ensure the Stop hook is present and enable translation (zh by default)
ala tr hook install --project   # same, but for the current project's .claude/settings.json
```

This writes a `.claude/hooks/ala-stop.sh` script, registers it in Claude Code CLI settings, and enables response translation. The default response translation language is `zh`. Change it with `ala tr lang`, and turn the feature on or off with `ala tr on` / `ala tr off`:

```bash
ala tr lang es
ala tr on
ala tr off
echo "Final answer in English." | ala tr
```

You can also set the fields directly in `~/.config/ala/config.json`:

```json
{
  "response_translation": true,
  "response_translation_language": "zh"
}
```

`response_translation_language` currently supports `uk`/`ua`, `ru`, `de`, `fr`, `es`, `ro`, `pl`, `pt`, `ja`, `zh`, `hi`, `hinglish`, `id`. Remove the hook with `ala tr hook uninstall`. Claude Code's current behavior shows a `Stop hook` service message when the translation is appended; this is expected.

## Metrics and logs

In `/ala` mode, Claude Code CLI receives only the optimized prompt. The short summary and warnings stay as service information on stderr.

```text
/ala text of prompt  # show the optimized prompt and a short summary
```

Logs are enabled by default and written here:

```text
~/.local/state/ala/ala.log
```

The logs show the original request, the request to Ollama, Ollama's response, the final result, the fallback reason, the model, the intent, the input and output token counts, and the execution time.
You can check the estimated token savings in the `reduction_percent` (percentage) and `reduction` (token count) fields.

```bash
ala logs   # show the latest log entries from the configured log_file
make logs  # the same for a git clone checkout
```

## Intents

`ala` detects the intent deterministically, without the model. If needed, you can set it explicitly with the `--intent` flag on the standalone `ala optimize` command.

| Intent | When it fires | Optional headings for longer prompts |
|--------|---------------|---------------------------------------|
| `bugfix` | errors, exceptions, crashes, "не працює" | Problem · Error/Logs · Context · Expected Help |
| `feature` | "implement", "create", endpoints, "реалізуй" | Goal · Requirements · Constraints · Expected Output |
| `architecture_review` | "architecture", "trade-offs", "як краще" | Context · Current Design · Questions / Concerns · Review Focus |
| `refactoring` | "refactor", "cleanup", "спрости" | Current State · Goal · Constraints · Expected Output |
| `testing` | "unit test", "mock", "тести" | Scope · Test Type · Constraints · Test Cases |
| `documentation` | "README", "docs", "документація" | Goal · Audience · Sections · Style |
| `generic` | an ambiguous or mixed request | none by default |

### **IMPORTANT**
### Using `/ala` in Claude Code CLI — supported input types

`/ala` works with **simple, everyday requests** — ordinary sentences in your language, including file paths. In such cases your original text stays private (only the optimized English text reaches Claude), and you save tokens.

**Don't wrap your `/ala` prompt in quotes** — the skill quotes it for you, and your own quotes can break prompts that contain apostrophes (e.g. *об'єкт*) or special characters.

It does **NOT** work for requests that contain shell commands or special characters such as `$`, backticks, or `$(...)`. Claude Code CLI substitutes the prompt as a shell command before running ala, so it blocks (returns an error) or mishandles these characters. For such requests, run ala in your terminal like this:

```bash
ala optimize "your prompt with $(command) and more of the prompt"
```

The terminal command handles such calls and special characters correctly — they are kept as protected spans that are never executed.

> **Security:** do not use `/ala` with `--dangerously-skip-permissions`, and do not use it for prompts you did not write yourself (for example, pasted from an issue, from a teammate, or from another tool). With permission checks disabled, special characters in the prompt may execute as shell commands. The standalone `ala optimize` command has no such risk — prefer it for anything untrusted.
### **IMPORTANT**

## What you get

**Token reduction** — the whole point. On typical conversational prompts ala removes 40–80% of the estimated tokens. The counts are local estimates (`tiktoken`, `cl100k_base`) printed after every run; they are a guide, not exact provider tokens.

**Protected spans** — code blocks, inline code, stack traces, URLs, environment variables, annotations, and dotted FQNs are extracted before the model runs and restored verbatim afterward with strict validation. In `/ala` mode, ordinary file paths stay visible to the model and are validated afterward so they are not lost; standalone `ala optimize` still protects file paths with placeholders.

**Structure by intent** — deterministic intent detection on word boundaries that works for both Latin and Cyrillic. The model never picks the intent. For short prompts, ala uses only a compact intent hint; for longer or structurally complex non-`generic` prompts it may pass optional section headings. Ambiguous input falls back to `generic` without forced headings.

**Safe fallback** — if Ollama is unavailable, a timeout occurs, or the model corrupts a protected span, ala returns your input unchanged. If the English result is valid but not shorter, ala still returns the English translation and marks it as `translated`. It never emits a corrupted or partial result.

**Clean output channel** — stdout carries only the optimized prompt. Metrics, warnings, and diagnostics go to stderr and the log file, so it embeds safely into the `/ala` skill for Claude Code CLI.

## How it works

```text
load config
  -> detect the intent
  -> protect code and technical spans; keep /ala file paths visible with validation
  -> send normalized text to Ollama
  -> restore protected spans
  -> validate the result
  -> print the optimized prompt to stdout
```

Stateless, a single static binary, no daemon, no database, no telemetry. The only third-party dependency is the tokenizer; everything else is the Go standard library plus Ollama's local HTTP API.

## Diagrams

The PlantUML diagrams in [`docs/diagrams`](docs/diagrams/) show the main flows in a visual form. Suggested reading order:

1. [`01-ala-skill-optimize.puml`](docs/diagrams/01-ala-skill-optimize.puml) — `/ala` inside Claude Code CLI.
2. [`02-core-optimize-pipeline.puml`](docs/diagrams/02-core-optimize-pipeline.puml) — standalone `ala optimize`.
3. [`05-install-skill.puml`](docs/diagrams/05-install-skill.puml) — installing the `/ala` skill.
4. [`06-enable-translation-hook.puml`](docs/diagrams/06-enable-translation-hook.puml) — enabling optional response translation.
5. [`03-response-translation-stop-hook.puml`](docs/diagrams/03-response-translation-stop-hook.puml) — how the experimental Stop hook translates answers.
6. [`04-manual-translation.puml`](docs/diagrams/04-manual-translation.puml) — manual `ala tr` translation.
7. [`09-doctor.puml`](docs/diagrams/09-doctor.puml) and [`10-models-test.puml`](docs/diagrams/10-models-test.puml) — setup diagnostics.
8. [`08-update.puml`](docs/diagrams/08-update.puml), [`07-uninstall.puml`](docs/diagrams/07-uninstall.puml), and [`11-config-init.puml`](docs/diagrams/11-config-init.puml) — maintenance commands.

| Profile | Model | Best for |
|---------|-------|----------|
| `fast` | `qwen2.5:3b` | fast optimization on low-end machines |
| `balanced` *(default)* | `qwen2.5:7b` | general multilingual rewriting |
| `code_heavy` | `qwen2.5-coder:7b` | code, stack traces, APIs |
| `experimental_agentic` | `qwen3-coder-next` | experimental; not for typical use |

The config lives at `~/.config/ala/config.json`. Full example: [`config.example.json`](config.example.json).

## Development

```bash
make build             # build the binary
make test              # run the fast unit tests (no Ollama required)
make test-integration  # run the integration tests against a local Ollama
ALA_OLLAMA_QUALITY_TESTS=1 make test-integration  # also run multilingual quality checks
```

Before a PR, make sure `gofmt -l .` prints nothing and that `go vet ./...` and `go test ./...` pass.

## License

[MIT](LICENSE) © 2026 Ihor Shulha
