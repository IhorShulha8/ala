# ALA — AI Language Adaptor

<p align="center">
  🇺🇸 <a href="../../README.md">English</a> | 🇺🇦 <a href="README.uk.md">Українська</a> | 🇷🇺 <a href="README.ru.md">Русский</a> | 🇪🇸 <a href="README.es.md">Español</a> | 🇵🇹 <a href="README.pt.md">Português</a> | 🇯🇵 <a href="README.ja.md">日本語</a> | 🇩🇪 <a href="README.de.md">Deutsch</a> | 🇫🇷 <a href="README.fr.md">Français</a> | 🇨🇳 <a href="README.zh.md">简体中文</a> | 🇮🇳 <a href="README.hi.md">हिन्दी</a> | <a href="README.hinglish.md">Hinglish</a> | 🇮🇩 <a href="README.id.md">Bahasa Indonesia</a>
</p>

No Claude Code, o inglês costuma ser a melhor opção para prompts técnicos. Se você escreve em português, parte dos tokens é gasta na tradução. Se for mais confortável formular suas ideias em português, ALA ajuda você a não perder velocidade.
Digite na CLI do Claude Code `/ala prompt no seu idioma nativo`, e o Claude Code receberá um prompt traduzido para o inglês e estruturado.
ALA usa Ollama localmente para tradução e otimização.

```text
/ala Corrija o timeout de login no Redis. Nao altere a public API.
```

## Instalação

Requisitos:

- [Ollama](https://ollama.com) instalado e rodando localmente
- Go 1.24+

```bash
go install github.com/IhorShulha8/ala/cmd/ala@latest
ollama pull qwen2.5:7b
ala config init
ala doctor
ala install
```

Se você trabalha a partir de `git clone`:

```bash
make build
make install
make update
make logs
```

## Uso

```text
/ala prompt no seu idioma           # otimiza o prompt e executa a tarefa
```

**Não coloque seu prompt do `/ala` entre aspas** — o skill já faz isso por você, e suas próprias aspas podem quebrar prompts que contenham apóstrofos ou caracteres especiais.

CLI útil:

```text
ala optimize "raw prompt"
echo "raw prompt" | ala optimize
ala optimize --file prompt.txt
ala tr "English text"
ala tr lang pt
ala tr on
ala tr off
ala tr hook install
```

O prompt em inglês vai apenas para **stdout**. Métricas, avisos e diagnósticos vão para **stderr** ou para o arquivo de logs.

## Tradução de respostas (experimental)

ALA pode adicionar uma tradução da resposta final do Claude por meio de um Stop hook do Claude Code. O recurso fica desativado por padrão e é apenas visual; não reduz tokens. É experimental e `ala install` não o ativa: ative-o com `ala tr hook install`. O idioma padrão para tradução de respostas é `zh`; altere com `ala tr lang pt`.

`response_translation_language` aceita `uk`/`ua`, `ru`, `de`, `fr`, `es`, `ro`, `pl`, `pt`, `ja`, `zh`, `hi`, `hinglish`, `id`.

## Segurança

Use `/ala` para prompts simples escritos por você. Se o prompt contém comandos de shell ou caracteres como `$`, crases ou `$(...)`, use a CLI:

```bash
ala optimize "seu prompt com $(command) e mais texto"
```

Não use `/ala` com `--dangerously-skip-permissions` para texto não confiável.

## Desenvolvimento

```bash
make build
make test
make test-integration
ALA_OLLAMA_QUALITY_TESTS=1 make test-integration
```

Antes de um PR, verifique que `gofmt -l .` não imprime nada e que `go vet ./...` e `go test ./...` passam.

## Licença

[MIT](../../LICENSE) © 2026 Ihor Shulha
