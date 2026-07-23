# ink

E-reader CLI toolkit. Parse highlights, generate screensavers, convert formats, and maintain your Kindle — all from the terminal.

[![CI](https://github.com/gamepunk/ink-cli/actions/workflows/ci.yaml/badge.svg)](https://github.com/gamepunk/ink-cli/actions/workflows/ci.yaml)

```sh
ink stats "My Clippings.txt"
ink screensaver "Currently Reading" dark
ink convert cbz-to-epub comic.cbz comic.epub
```

## Install

### Homebrew
```sh
brew install gamepunk/ink-cli/ink
```

### Go
```sh
go install github.com/gamepunk/ink-cli/cmd/ink@latest
```

### Binary
Pick your platform from [Releases](https://github.com/gamepunk/ink-cli/releases).

| Platform | Architectures |
|----------|--------------|
| macOS | amd64 (Intel), arm64 (Apple Silicon) |
| Linux | amd64, arm64, 386, armv6, armv7 |
| Windows | amd64, 386 |

## Commands

### Device
```sh
ink device                        # Show connected e-reader info (model, firmware, storage)
```

### Clippings
```sh
ink parse <file>                  # Parse → markdown
ink stats <file>                  # Reading statistics
ink export <file> -f csv          # Export as CSV
```

### Kindle Tools
```sh
ink screensaver <text> [style]    # dark | light | warm
ink ss install <file>             # Copy screensaver to Kindle
ink clean [path]                  # Remove orphaned SDR folders (auto-detects Kindle)
```

### Firmware
```sh
ink firmware list                 # List all Kindle models & latest firmware
ink firmware check                # Check if update available for connected device
ink firmware history              # Show all firmware versions for connected device
ink firmware download             # Open firmware download page in browser
ink firmware download --version 5.18.4  # Download a specific version
```

### Conversion
```sh
ink convert epub-to-kepub <in> <out>
ink convert cbz-to-epub <in> <out>
ink cover extract <epub> [out]
ink cover replace <epub> <img> [out]
ink unpack <file>                 # Unpack AZW3/MOBI/KFX
```

### Web
```sh
ink fetch <url> [out.epub]        # Webpage → EPUB
ink download <id>                 # Download from Project Gutenberg
```

### Aliases
`parse` = `highlights`  ·  `cv` = `convert`  ·  `ss` = `screensaver`  ·  `dl` = `download`

## Development

```sh
make build       # Build locally
make test        # Run tests
make vet         # Static analysis
make release     # Cross-compile all platforms → dist/
```

### Release

```sh
git tag v0.1.0
git push origin v0.1.0
```

Pushing a `v*` tag triggers [GoReleaser](https://goreleaser.com) via GitHub Actions to build all platforms, create a GitHub Release, and update the Homebrew tap — fully automated.

## Architecture

```
cmd/ink/main.go          # Entry point (3 lines)
internal/
├── cli/                  # Cobra commands (args parsing, output formatting)
├── kindle/               # Kindle logic + kindle.yaml (firmware & model DB)
├── ebook/                # Ebook operations (EPUB, CBZ, MOBI, AZW3)
├── gutenberg/            # Project Gutenberg client
├── ereader/              # Multi-brand device abstraction (Kindle, Kobo, ...)
└── platform/             # Cross-platform paths & fonts
```

## Why ink?

- **Single binary** — ~5 MB, zero runtime dependencies
- **Cross-platform** — macOS, Linux, Windows (amd64, arm64, 386, arm)
- **Scriptable** — pipe output, use in automation
- **Privacy-first** — everything runs locally
- **Cobra-powered** — `--help` on every command, shell completions, clear subcommands
- **Multi-brand** — Kindlereader abstraction supports Kindle, Kobo (more coming)

## License

MIT
