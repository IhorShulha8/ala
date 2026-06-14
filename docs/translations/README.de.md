# ALA — AI Language Adaptor

<p align="center">
  🇺🇸 <a href="../../README.md">English</a> | 🇺🇦 <a href="README.uk.md">Українська</a> | 🇷🇺 <a href="README.ru.md">Русский</a> | 🇪🇸 <a href="README.es.md">Español</a> | 🇵🇹 <a href="README.pt.md">Português</a> | 🇯🇵 <a href="README.ja.md">日本語</a> | 🇩🇪 <a href="README.de.md">Deutsch</a> | 🇫🇷 <a href="README.fr.md">Français</a> | 🇨🇳 <a href="README.zh.md">简体中文</a> | 🇮🇳 <a href="README.hi.md">हिन्दी</a> | <a href="README.hinglish.md">Hinglish</a> | 🇮🇩 <a href="README.id.md">Bahasa Indonesia</a>
</p>

Für Claude Code eignet sich Englisch in der Regel am besten für technische Eingabeaufforderungen. Wenn Sie auf Deutsch schreiben, wird ein Teil der Token für die Übersetzung verbraucht. Wenn es Ihnen leichter fällt, Ihre Gedanken auf Deutsch zu formulieren, hilft Ihnen ALA dabei, nicht an Geschwindigkeit einzubüßen.
Geben Sie in der Claude Code CLI `/ala Prompt in Ihrer Muttersprache` ein, und Claude Code erhält einen ins Englische übersetzten und strukturierten Prompt.
ALA verwendet lokal laufendes Ollama für Übersetzung und Optimierung.

```text
/ala Behebe den Login-Timeout in Redis. Aendere die public API nicht.
```

## Installation

Voraussetzungen:

- [Ollama](https://ollama.com) lokal installiert und gestartet
- Go 1.24+

```bash
go install github.com/IhorShulha8/ala/cmd/ala@latest
ollama pull qwen2.5:7b
ala config init
ala doctor
ala install
```

Wenn du aus einem `git clone` arbeitest:

```bash
make build
make install
make update
make logs
```

## Nutzung

```text
/ala Prompt in deiner Sprache        # Prompt optimieren und Aufgabe ausführen
```

**Setze deinen `/ala`-Prompt nicht in Anführungszeichen** — der Skill setzt sie bereits für dich, und eigene Anführungszeichen können Prompts mit Apostrophen oder Sonderzeichen zerstören.

Nützliche CLI-Befehle:

```text
ala optimize "raw prompt"
echo "raw prompt" | ala optimize
ala optimize --file prompt.txt
ala tr "English text"
ala tr lang de
ala tr on
ala tr off
ala tr hook install
```

Der englische Prompt geht nur nach **stdout**. Metriken, Warnungen und Diagnosen gehen nach **stderr** oder in die Logdatei.

## Antwortübersetzung (experimentell)

ALA kann über einen Claude Code Stop hook eine Übersetzung der finalen Claude-Antwort anhängen. Die Funktion ist standardmäßig deaktiviert und nur für die Anzeige gedacht; sie reduziert keine Tokens. Sie ist experimentell und wird von `ala install` nicht aktiviert: schalte sie mit `ala tr hook install` ein. Die Standardsprache für Antwortübersetzung ist `zh`; ändere sie mit `ala tr lang de`.

`response_translation_language` unterstützt `uk`/`ua`, `ru`, `de`, `fr`, `es`, `ro`, `pl`, `pt`, `ja`, `zh`, `hi`, `hinglish`, `id`.

## Sicherheit

Nutze `/ala` für einfache Prompts, die du selbst geschrieben hast. Wenn der Prompt Shell-Befehle oder Zeichen wie `$`, Backticks oder `$(...)` enthält, nutze die CLI:

```bash
ala optimize "dein Prompt mit $(command) und weiterem Text"
```

Nutze `/ala` mit `--dangerously-skip-permissions` nicht für nicht vertrauenswürdigen Text.

## Entwicklung

```bash
make build
make test
make test-integration
ALA_OLLAMA_QUALITY_TESTS=1 make test-integration
```

Vor einem PR sollten `gofmt -l .` nichts ausgeben und `go vet ./...` sowie `go test ./...` erfolgreich sein.

## Lizenz

[MIT](../../LICENSE) © 2026 Ihor Shulha
