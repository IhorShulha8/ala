# ALA — AI Language Adaptor

<p align="center">
  🇺🇸 <a href="../../README.md">English</a> | 🇺🇦 <a href="README.uk.md">Українська</a> | 🇷🇺 <a href="README.ru.md">Русский</a> | 🇪🇸 <a href="README.es.md">Español</a> | 🇵🇹 <a href="README.pt.md">Português</a> | 🇯🇵 <a href="README.ja.md">日本語</a> | 🇩🇪 <a href="README.de.md">Deutsch</a> | 🇫🇷 <a href="README.fr.md">Français</a> | 🇨🇳 <a href="README.zh.md">简体中文</a> | 🇮🇳 <a href="README.hi.md">हिन्दी</a> | <a href="README.hinglish.md">Hinglish</a> | 🇮🇩 <a href="README.id.md">Bahasa Indonesia</a>
</p>

在 Claude Code 中，技术 prompt 通常用英文最合适。如果你用中文书写，一部分 token 会花在翻译上。如果你更习惯用中文组织思路，ALA 能帮你不损失速度。
在 Claude Code CLI 中输入 `/ala 用你的母语写的 prompt`，Claude Code 就会收到翻译成英文并结构化的 prompt。
ALA 使用本地运行的 Ollama 进行翻译和优化。

```text
/ala 修复 Redis 中的 login timeout，但不要更改 public API。
```

## 安装

要求:

- 本地安装并运行 [Ollama](https://ollama.com)
- Go 1.24+

```bash
go install github.com/IhorShulha8/ala/cmd/ala@latest
ollama pull qwen2.5:7b
ala config init
ala doctor
ala install
```

如果从 `git clone` 工作:

```bash
make build
make install
make update
make logs
```

## 使用

```text
/ala 用你的语言写的 prompt          # 优化 prompt 并运行任务
```

**不要给 `/ala` 的提示词加引号** — skill 会自动为你加引号，自己再加引号可能会破坏包含撇号或特殊字符的提示词。

常用 CLI:

```text
ala optimize "raw prompt"
echo "raw prompt" | ala optimize
ala optimize --file prompt.txt
ala tr "English text"
ala tr lang zh
ala tr on
ala tr off
ala tr hook install
```

英文 prompt 只输出到 **stdout**。指标、警告和诊断信息输出到 **stderr** 或日志文件。

## 响应翻译（实验性）

ALA 可以通过 Claude Code Stop hook 为 Claude 的最终回答追加翻译。该功能默认关闭，只用于显示，不用于减少 token。该功能为实验性，`ala install` 不会启用它：用 `ala tr hook install` 开启。响应翻译默认语言是 `zh`，可用 `ala tr lang zh` 修改。

`response_translation_language` 支持 `uk`/`ua`, `ru`, `de`, `fr`, `es`, `ro`, `pl`, `pt`, `ja`, `zh`, `hi`, `hinglish`, `id`。

## 安全

`/ala` 适合你自己写的简单 prompt。如果 prompt 包含 shell 命令或 `$`、反引号、`$(...)` 等字符，请使用 CLI:

```bash
ala optimize "包含 $(command) 的 prompt 和更多文字"
```

不要对不可信文本同时使用 `/ala` 和 `--dangerously-skip-permissions`。

## 开发

```bash
make build
make test
make test-integration
ALA_OLLAMA_QUALITY_TESTS=1 make test-integration
```

提交 PR 前，请确认 `gofmt -l .` 没有输出，并且 `go vet ./...` 和 `go test ./...` 通过。

## 许可证

[MIT](../../LICENSE) © 2026 Ihor Shulha
