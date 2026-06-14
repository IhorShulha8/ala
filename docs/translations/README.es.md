# ALA — AI Language Adaptor

<p align="center">
  🇺🇸 <a href="../../README.md">English</a> | 🇺🇦 <a href="README.uk.md">Українська</a> | 🇷🇺 <a href="README.ru.md">Русский</a> | 🇪🇸 <a href="README.es.md">Español</a> | 🇵🇹 <a href="README.pt.md">Português</a> | 🇯🇵 <a href="README.ja.md">日本語</a> | 🇩🇪 <a href="README.de.md">Deutsch</a> | 🇫🇷 <a href="README.fr.md">Français</a> | 🇨🇳 <a href="README.zh.md">简体中文</a> | 🇮🇳 <a href="README.hi.md">हिन्दी</a> | <a href="README.hinglish.md">Hinglish</a> | 🇮🇩 <a href="README.id.md">Bahasa Indonesia</a>
</p>

En Claude Code, el inglés suele ser la mejor opción para las indicaciones técnicas. Si escribes en español, parte de los tokens se gastan en la traducción. Si te resulta más cómodo expresar tus ideas en español, ALA te ayuda a no perder velocidad.
Introduce en la CLI de Claude Code `/ala prompt en tu idioma nativo`, y Claude Code obtendrá un prompt traducido al inglés y estructurado.
ALA usa Ollama localmente para la traducción y la optimización.

```text
/ala Arregla el timeout de login en Redis. No cambies la public API.
```

## Instalación

Requisitos:

- [Ollama](https://ollama.com) instalado y ejecutándose localmente
- Go 1.24+

```bash
go install github.com/IhorShulha8/ala/cmd/ala@latest
ollama pull qwen2.5:7b
ala config init
ala doctor
ala install
```

Si trabajas desde `git clone`:

```bash
make build
make install
make update
make logs
```

## Uso

```text
/ala prompt en tu idioma            # optimiza el prompt y ejecuta la tarea
```

**No pongas tu prompt de `/ala` entre comillas** — el skill ya lo entrecomilla por ti, y tus propias comillas pueden romper prompts que contengan apóstrofos o caracteres especiales.

CLI útil:

```text
ala optimize "raw prompt"
echo "raw prompt" | ala optimize
ala optimize --file prompt.txt
ala tr "English text"
ala tr lang es
ala tr on
ala tr off
ala tr hook install
```

El prompt en inglés se escribe solo en **stdout**. Métricas, advertencias y diagnósticos van a **stderr** o al archivo de logs.

## Traducción de respuestas (experimental)

ALA puede añadir una traducción de la respuesta final de Claude mediante un Stop hook de Claude Code. Está desactivado por defecto y solo sirve para visualización; no reduce tokens. Es experimental y `ala install` no la activa: actívala con `ala tr hook install`. El idioma por defecto para la traducción de respuestas es `zh`; cámbialo con `ala tr lang es`.

`response_translation_language` admite `uk`/`ua`, `ru`, `de`, `fr`, `es`, `ro`, `pl`, `pt`, `ja`, `zh`, `hi`, `hinglish`, `id`.

## Seguridad

Usa `/ala` para prompts simples escritos por ti. Si el prompt contiene comandos de shell o caracteres como `$`, backticks o `$(...)`, usa la CLI:

```bash
ala optimize "tu prompt con $(command) y más texto"
```

No uses `/ala` con `--dangerously-skip-permissions` para texto no confiable.

## Desarrollo

```bash
make build
make test
make test-integration
ALA_OLLAMA_QUALITY_TESTS=1 make test-integration
```

Antes de un PR, comprueba que `gofmt -l .` no imprima nada y que `go vet ./...` y `go test ./...` pasen.

## Licencia

[MIT](../../LICENSE) © 2026 Ihor Shulha
