# ALA — AI Language Adaptor

<p align="center">
  🇺🇸 <a href="../../README.md">English</a> | 🇺🇦 <a href="README.uk.md">Українська</a> | 🇷🇺 <a href="README.ru.md">Русский</a> | 🇪🇸 <a href="README.es.md">Español</a> | 🇵🇹 <a href="README.pt.md">Português</a> | 🇯🇵 <a href="README.ja.md">日本語</a> | 🇩🇪 <a href="README.de.md">Deutsch</a> | 🇫🇷 <a href="README.fr.md">Français</a> | 🇨🇳 <a href="README.zh.md">简体中文</a> | 🇮🇳 <a href="README.hi.md">हिन्दी</a> | <a href="README.hinglish.md">Hinglish</a> | 🇮🇩 <a href="README.id.md">Bahasa Indonesia</a>
</p>

Pour Claude Code, l'anglais est généralement la meilleure option pour les invites techniques. Si vous écrivez en français, une partie des jetons est consacrée à la traduction. Si vous préférez formuler vos idées en français, ALA vous aide à ne pas perdre en rapidité.
Saisissez dans la CLI de Claude Code `/ala prompt dans votre langue maternelle`, et Claude Code obtiendra un prompt traduit en anglais et structuré.
ALA utilise Ollama localement pour la traduction et l'optimisation.

```text
/ala Corrige le timeout de login dans Redis. Ne modifie pas la public API.
```

## Installation

Prérequis:

- [Ollama](https://ollama.com) installé et lancé localement
- Go 1.24+

```bash
go install github.com/IhorShulha8/ala/cmd/ala@latest
ollama pull qwen2.5:7b
ala config init
ala doctor
ala install
```

Si vous travaillez depuis un `git clone`:

```bash
make build
make install
make update
make logs
```

## Utilisation

```text
/ala prompt dans votre langue        # optimise le prompt et exécute la tâche
```

**N'entourez pas votre prompt `/ala` de guillemets** — le skill s'en charge déjà pour vous, et vos propres guillemets peuvent casser les prompts contenant des apostrophes ou des caractères spéciaux.

Commandes CLI utiles:

```text
ala optimize "raw prompt"
echo "raw prompt" | ala optimize
ala optimize --file prompt.txt
ala tr "English text"
ala tr lang fr
ala tr on
ala tr off
ala tr hook install
```

Le prompt anglais est écrit uniquement sur **stdout**. Les métriques, avertissements et diagnostics vont sur **stderr** ou dans le fichier de logs.

## Traduction des réponses (expérimental)

ALA peut ajouter une traduction de la réponse finale de Claude via un Stop hook Claude Code. La fonctionnalité est désactivée par défaut et sert seulement à l'affichage; elle ne réduit pas les tokens. Elle est expérimentale et n'est pas activée par `ala install` : activez-la avec `ala tr hook install`. La langue par défaut pour la traduction des réponses est `zh`; changez-la avec `ala tr lang fr`.

`response_translation_language` prend en charge `uk`/`ua`, `ru`, `de`, `fr`, `es`, `ro`, `pl`, `pt`, `ja`, `zh`, `hi`, `hinglish`, `id`.

## Sécurité

Utilisez `/ala` pour des prompts simples que vous avez écrits vous-même. Si le prompt contient des commandes shell ou des caractères comme `$`, des backticks ou `$(...)`, utilisez la CLI:

```bash
ala optimize "votre prompt avec $(command) et la suite du texte"
```

N'utilisez pas `/ala` avec `--dangerously-skip-permissions` pour du texte non fiable.

## Développement

```bash
make build
make test
make test-integration
ALA_OLLAMA_QUALITY_TESTS=1 make test-integration
```

Avant une PR, vérifiez que `gofmt -l .` n'affiche rien et que `go vet ./...` et `go test ./...` passent.

## Licence

[MIT](../../LICENSE) © 2026 Ihor Shulha
