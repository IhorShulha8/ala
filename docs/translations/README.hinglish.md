# ALA — AI Language Adaptor

<p align="center">
  🇺🇸 <a href="../../README.md">English</a> | 🇺🇦 <a href="README.uk.md">Українська</a> | 🇷🇺 <a href="README.ru.md">Русский</a> | 🇪🇸 <a href="README.es.md">Español</a> | 🇵🇹 <a href="README.pt.md">Português</a> | 🇯🇵 <a href="README.ja.md">日本語</a> | 🇩🇪 <a href="README.de.md">Deutsch</a> | 🇫🇷 <a href="README.fr.md">Français</a> | 🇨🇳 <a href="README.zh.md">简体中文</a> | 🇮🇳 <a href="README.hi.md">हिन्दी</a> | <a href="README.hinglish.md">Hinglish</a> | 🇮🇩 <a href="README.id.md">Bahasa Indonesia</a>
</p>

Claude Code ke liye technical prompts me aam taur par English hi best hoti hai. Agar aap Hinglish me likhte ho, to kuch tokens translation me kharch ho jate hain. Agar aapko apni baat Hinglish me rakhna zyada comfortable lagta hai, to ALA aapki speed banaye rakhne me help karta hai.
Claude Code CLI me `/ala apni language me prompt` type karo, aur Claude Code ko English me translated aur structured prompt milega.
ALA translation aur optimization ke liye locally chal raha Ollama use karta hai.

```text
/ala Redis me login timeout fix karo, public API ko bilkul mat badalna.
```

## Install

Requirements:

- [Ollama](https://ollama.com) local machine par installed aur running
- Go 1.24+

```bash
go install github.com/IhorShulha8/ala/cmd/ala@latest
ollama pull qwen2.5:7b
ala config init
ala doctor
ala install
```

`git clone` se kaam kar rahe ho to:

```bash
make build
make install
make update
make logs
```

## Usage

```text
/ala apni language me prompt         # prompt optimize kare aur task run kare
```

**`/ala` ka prompt quotes me mat daalo** — skill khud use quote kar deta hai, aur aapke apne quotes apostrophe ya special characters wale prompts ko break kar sakte hain.

Useful CLI:

```text
ala optimize "raw prompt"
echo "raw prompt" | ala optimize
ala optimize --file prompt.txt
ala tr "English text"
ala tr lang hinglish
ala tr on
ala tr off
ala tr hook install
```

English prompt sirf **stdout** me jata hai. Metrics, warnings, diagnostics **stderr** ya log file me jate hain.

## Response translation (experimental)

ALA Claude Code Stop hook ke through Claude ke final answer ka translated version add kar sakta hai. Ye default me off hota hai aur sirf display ke liye hai; token reduction ke liye nahi. Ye experimental hai aur `ala install` ise enable nahi karta: `ala tr hook install` se on karo. Response translation ka default language `zh` hai; ise `ala tr lang hinglish` se badal sakte ho.

`response_translation_language` supports `uk`/`ua`, `ru`, `de`, `fr`, `es`, `ro`, `pl`, `pt`, `ja`, `zh`, `hi`, `hinglish`, `id`.

## Safety

`/ala` simple prompts ke liye use karo jo tumne khud likhe hain. Agar prompt me shell command ya `$`, backticks, `$(...)` ho, CLI use karo:

```bash
ala optimize "prompt with $(command) and more text"
```

Untrusted text ke saath `/ala --dangerously-skip-permissions` use mat karo.

## Development

```bash
make build
make test
make test-integration
ALA_OLLAMA_QUALITY_TESTS=1 make test-integration
```

PR se pehle `gofmt -l .`, `go vet ./...`, aur `go test ./...` check karo.

## License

[MIT](../../LICENSE) © 2026 Ihor Shulha
