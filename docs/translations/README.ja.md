# ALA — AI Language Adaptor

<p align="center">
  🇺🇸 <a href="../../README.md">English</a> | 🇺🇦 <a href="README.uk.md">Українська</a> | 🇷🇺 <a href="README.ru.md">Русский</a> | 🇪🇸 <a href="README.es.md">Español</a> | 🇵🇹 <a href="README.pt.md">Português</a> | 🇯🇵 <a href="README.ja.md">日本語</a> | 🇩🇪 <a href="README.de.md">Deutsch</a> | 🇫🇷 <a href="README.fr.md">Français</a> | 🇨🇳 <a href="README.zh.md">简体中文</a> | 🇮🇳 <a href="README.hi.md">हिन्दी</a> | <a href="README.hinglish.md">Hinglish</a> | 🇮🇩 <a href="README.id.md">Bahasa Indonesia</a>
</p>

Claude Code では、技術的なプロンプトには通常、英語が最適です。日本語で書くと、トークンの一部が翻訳に使われます。日本語で考えをまとめるほうが楽なら、ALA が速度を落とさずに済むよう手助けします。
Claude Code CLI で `/ala 母語のプロンプト` と入力すると、Claude Code には英語に翻訳・構造化されたプロンプトが渡されます。
ALA は翻訳と最適化にローカルの Ollama を使います。

```text
/ala Redis の login timeout を修正してください。public API は変更しないでください。
```

## インストール

必要なもの:

- ローカルで起動している [Ollama](https://ollama.com)
- Go 1.24+

```bash
go install github.com/IhorShulha8/ala/cmd/ala@latest
ollama pull qwen2.5:7b
ala config init
ala doctor
ala install
```

`git clone` から作業する場合:

```bash
make build
make install
make update
make logs
```

## 使い方

```text
/ala あなたの言語で書いたプロンプト   # プロンプトを最適化してタスクを実行
```

**`/ala` のプロンプトを引用符で囲まないでください** — skill が自動で引用符を付けるため、自分で付けるとアポストロフィや特殊文字を含むプロンプトが壊れることがあります。

便利な CLI:

```text
ala optimize "raw prompt"
echo "raw prompt" | ala optimize
ala optimize --file prompt.txt
ala tr "English text"
ala tr lang ja
ala tr on
ala tr off
ala tr hook install
```

英語プロンプトは **stdout** だけに出力されます。メトリクス、警告、診断情報は **stderr** またはログファイルに出力されます。

## 応答の翻訳（実験的）

ALA は Claude Code の Stop hook を使って、Claude の最終回答に翻訳を追加できます。この機能はデフォルトでは無効で、表示用です。トークン削減ではありません。これは実験的機能で、`ala install` では有効になりません。`ala tr hook install` で有効化してください。応答翻訳のデフォルト言語は `zh` です。`ala tr lang ja` で変更できます。

`response_translation_language` は `uk`/`ua`, `ru`, `de`, `fr`, `es`, `ro`, `pl`, `pt`, `ja`, `zh`, `hi`, `hinglish`, `id` をサポートします。

## セキュリティ

`/ala` は、自分で書いたシンプルなプロンプトに使ってください。プロンプトに shell コマンドや `$`、バッククォート、`$(...)` が含まれる場合は CLI を使います。

```bash
ala optimize "$(command) を含むプロンプト"
```

信頼できない入力に対して `/ala` と `--dangerously-skip-permissions` を一緒に使わないでください。

## 開発

```bash
make build
make test
make test-integration
ALA_OLLAMA_QUALITY_TESTS=1 make test-integration
```

PR の前に、`gofmt -l .` が何も出力しないこと、`go vet ./...` と `go test ./...` が通ることを確認してください。

## ライセンス

[MIT](../../LICENSE) © 2026 Ihor Shulha
