# ALA — AI Language Adaptor

<p align="center">
  🇺🇸 <a href="../../README.md">English</a> | 🇺🇦 <a href="README.uk.md">Українська</a> | 🇷🇺 <a href="README.ru.md">Русский</a> | 🇪🇸 <a href="README.es.md">Español</a> | 🇵🇹 <a href="README.pt.md">Português</a> | 🇯🇵 <a href="README.ja.md">日本語</a> | 🇩🇪 <a href="README.de.md">Deutsch</a> | 🇫🇷 <a href="README.fr.md">Français</a> | 🇨🇳 <a href="README.zh.md">简体中文</a> | 🇮🇳 <a href="README.hi.md">हिन्दी</a> | <a href="README.hinglish.md">Hinglish</a> | 🇮🇩 <a href="README.id.md">Bahasa Indonesia</a>
</p>

Untuk Claude Code, bahasa Inggris biasanya paling cocok untuk prompt teknis. Jika Anda menulis dalam bahasa Indonesia, sebagian token terpakai untuk terjemahan. Jika Anda lebih nyaman menyusun pikiran dalam bahasa Indonesia, ALA membantu Anda tidak kehilangan kecepatan.
Ketik di CLI Claude Code `/ala prompt dalam bahasa ibu Anda`, dan Claude Code akan menerima prompt yang diterjemahkan ke bahasa Inggris dan terstruktur.
ALA memakai Ollama lokal untuk terjemahan dan optimasi.

```text
/ala Perbaiki timeout login di Redis, tetapi jangan ubah public API.
```

## Instalasi

Kebutuhan:

- [Ollama](https://ollama.com) terpasang dan berjalan secara lokal
- Go 1.24+

```bash
go install github.com/IhorShulha8/ala/cmd/ala@latest
ollama pull qwen2.5:7b
ala config init
ala doctor
ala install
```

Jika bekerja dari `git clone`:

```bash
make build
make install
make update
make logs
```

## Penggunaan

```text
/ala prompt dalam bahasa Anda        # optimalkan prompt dan jalankan tugas
```

**Jangan apit prompt `/ala` Anda dengan tanda kutip** — skill sudah melakukannya untuk Anda, dan tanda kutip Anda sendiri dapat merusak prompt yang berisi apostrof atau karakter khusus.

CLI yang berguna:

```text
ala optimize "raw prompt"
echo "raw prompt" | ala optimize
ala optimize --file prompt.txt
ala tr "English text"
ala tr lang id
ala tr on
ala tr off
ala tr hook install
```

Prompt bahasa Inggris hanya keluar ke **stdout**. Metrik, peringatan, dan diagnostik keluar ke **stderr** atau file log.

## Terjemahan respons (eksperimental)

ALA dapat menambahkan terjemahan jawaban akhir Claude melalui Claude Code Stop hook. Fitur ini mati secara default dan hanya untuk tampilan; ini bukan pengurangan token. Fitur ini eksperimental dan tidak diaktifkan oleh `ala install`: aktifkan dengan `ala tr hook install`. Bahasa default untuk terjemahan respons adalah `zh`; ubah dengan `ala tr lang id`.

`response_translation_language` mendukung `uk`/`ua`, `ru`, `de`, `fr`, `es`, `ro`, `pl`, `pt`, `ja`, `zh`, `hi`, `hinglish`, `id`.

## Keamanan

Gunakan `/ala` untuk prompt sederhana yang Anda tulis sendiri. Jika prompt berisi perintah shell atau karakter seperti `$`, backtick, atau `$(...)`, gunakan CLI:

```bash
ala optimize "prompt Anda dengan $(command) dan teks lain"
```

Jangan gunakan `/ala` dengan `--dangerously-skip-permissions` untuk teks yang tidak tepercaya.

## Pengembangan

```bash
make build
make test
make test-integration
ALA_OLLAMA_QUALITY_TESTS=1 make test-integration
```

Sebelum PR, pastikan `gofmt -l .` tidak mencetak apa pun, serta `go vet ./...` dan `go test ./...` lulus.

## Lisensi

[MIT](../../LICENSE) © 2026 Ihor Shulha
