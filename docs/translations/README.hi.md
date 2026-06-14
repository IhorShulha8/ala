# ALA — AI Language Adaptor

<p align="center">
  🇺🇸 <a href="../../README.md">English</a> | 🇺🇦 <a href="README.uk.md">Українська</a> | 🇷🇺 <a href="README.ru.md">Русский</a> | 🇪🇸 <a href="README.es.md">Español</a> | 🇵🇹 <a href="README.pt.md">Português</a> | 🇯🇵 <a href="README.ja.md">日本語</a> | 🇩🇪 <a href="README.de.md">Deutsch</a> | 🇫🇷 <a href="README.fr.md">Français</a> | 🇨🇳 <a href="README.zh.md">简体中文</a> | 🇮🇳 <a href="README.hi.md">हिन्दी</a> | <a href="README.hinglish.md">Hinglish</a> | 🇮🇩 <a href="README.id.md">Bahasa Indonesia</a>
</p>

Claude Code के लिए technical prompts में आमतौर पर English सबसे अच्छा काम करता है। अगर आप हिंदी में लिखते हैं, तो कुछ tokens translation में खर्च होते हैं। अगर आपको अपनी बात हिंदी में रखना आसान लगता है, तो ALA आपकी speed बनाए रखने में मदद करता है।
Claude Code CLI में `/ala अपनी भाषा में prompt` लिखें, और Claude Code को English में translated और structured prompt मिलेगा।
ALA translation और optimization के लिए locally चल रहे Ollama का इस्तेमाल करता है।

```text
/ala Redis me login timeout theek karo, lekin public API mat badlo.
```

## Installation

Requirements:

- [Ollama](https://ollama.com) local machine पर installed और running
- Go 1.24+

```bash
go install github.com/IhorShulha8/ala/cmd/ala@latest
ollama pull qwen2.5:7b
ala config init
ala doctor
ala install
```

अगर आप `git clone` से काम कर रहे हैं:

```bash
make build
make install
make update
make logs
```

## Usage

```text
/ala aapki language me prompt        # prompt optimize kare aur task run kare
```

**apne `/ala` prompt ko quotes me na lapeto** — skill khud hi use quote kar deta hai, aur aapke khud ke quotes apostrophe ya special characters wale prompts ko tod sakte hain.

Useful CLI:

```text
ala optimize "raw prompt"
echo "raw prompt" | ala optimize
ala optimize --file prompt.txt
ala tr "English text"
ala tr lang hi
ala tr on
ala tr off
ala tr hook install
```

English prompt sirf **stdout** par jata hai. Metrics, warnings aur diagnostics **stderr** ya log file me jate hain.

## Response translation (experimental)

ALA Claude Code Stop hook ke through Claude ke final answer ka translation add kar sakta hai. Ye feature default me off hota hai aur sirf display ke liye hai; ye token reduction nahi karta. Ye experimental hai aur `ala install` ise enable nahi karta: ise `ala tr hook install` se on kare. Response translation ka default language `zh` hai; ise `ala tr lang hi` se badal sakte hain.

`response_translation_language` supports `uk`/`ua`, `ru`, `de`, `fr`, `es`, `ro`, `pl`, `pt`, `ja`, `zh`, `hi`, `hinglish`, `id`.

## Security

`/ala` ko simple prompts ke liye use kare jo aapne khud likhe hain. Agar prompt me shell commands ya `$`, backticks, `$(...)` jaise characters hain, CLI use kare:

```bash
ala optimize "aapka prompt with $(command) and more text"
```

Untrusted text ke liye `/ala` ko `--dangerously-skip-permissions` ke saath use na kare.

## Development

```bash
make build
make test
make test-integration
ALA_OLLAMA_QUALITY_TESTS=1 make test-integration
```

PR se pehle check kare ki `gofmt -l .` kuch print na kare, aur `go vet ./...` plus `go test ./...` pass ho.

## License

[MIT](../../LICENSE) © 2026 Ihor Shulha
