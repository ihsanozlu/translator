# translator

A tiny **Go CLI** for translating text between **English (en)** and **Turkish (tr)**, built with **Cobra**.

## Features

- Translate **en ⇄ tr** directly from the terminal
- Simple and lightweight CLI
- Uses Google Translate’s unofficial API endpoint

## Installation

### Option 1 — Install with Go

```bash
go install github.com/ihsanozlu/translator@latest
```

Make sure `$GOBIN` or `~/go/bin` is in your `PATH`.

### Option 2 — Build locally

```bash
git clone https://github.com/ihsanozlu/translator.git
cd translator
go build -o translator .
```

## Usage

Translate English to Turkish (default):

```bash
translator translate "hello world"
translator translate hello world
```

Translate Turkish to English:

```bash
translator translate "merhaba dünya" --to en
translator translate merhaba dünya --to en
```

### Commands

- `translator translate [text]`
  - `--to, -t` → target language (`en` or `tr`, default: `tr`)

## Notes

- Currently supports only **English** and **Turkish**
- Requires an active internet connection

## Development

```bash
go test ./...
go run . translate "test" --to tr
```

## License

See the [LICENSE](LICENSE) file.
