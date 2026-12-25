# crwl

**Crawl** is a modern terminal wordlist generator for websites. It uses a
headless Chromium browser to render JavaScript-heavy pages, extracts the
visible text, and writes a sorted list of unique words for password auditing
and fuzzing workflows.

Unlike a simple HTTP scraper, `crwl` executes page JavaScript before collecting
content, making it suitable for React, Vue, and other single-page applications.

## Before you start

- Only crawl websites you own or have explicit permission to test. Respect site
  terms, access controls, rate limits, and applicable laws.
- A page can contain names, email addresses, or other personal details, and
  those words end up in the output file. Review it before sharing it, keep it out
  of Git, and delete it when the work is finished.

## Requirements

- Go 1.22 or newer for building from source
- Chromium, Google Chrome, or another Chrome-compatible browser available on
  the system for `chromedp` to launch

## Install

Linux and macOS:

```sh
curl -fsSL https://get.eshayat.com/crwl/scripts/install.sh | sh
```

Windows PowerShell:

```powershell
irm https://get.eshayat.com/crwl/scripts/install.ps1 | iex
```

The binary is installed to `~/.local/bin/crwl` on Linux and macOS, or
`$HOME\.local\bin\crwl.exe` on Windows.

If the command is not found after installation, add `~/.local/bin` to your
`PATH` and restart your terminal.

## Usage

```sh
crwl -u example.com
```

The URL automatically receives an `https://` prefix when one is not provided.
The generated wordlist is written to `wordlist.txt` by default.

### Options

```text
-u string
    URL to crawl (required)
-o string
    output wordlist path (default "wordlist.txt")
-m int
    minimum word length (default 5)
```

Examples:

```sh
# Write to a custom file
crwl -u https://example.com -o example-words.txt

# Include shorter words
crwl -u example.com -m 4 -o words.txt
```

While running, `crwl` displays a spinner while Chromium renders the page and
executes its JavaScript. The output contains one lowercase word per line,
deduplicated and sorted alphabetically.

## Uninstall

Linux and macOS:

```sh
curl -fsSL https://get.eshayat.com/crwl/scripts/uninstall.sh | sh
```

Windows PowerShell:

```powershell
irm https://get.eshayat.com/crwl/scripts/uninstall.ps1 | iex
```

## Build From Source

```sh
git clone https://get.eshayat.com/crwl.git
cd crwl
go build -o crwl .
./crwl -u example.com
```

Run the test suite with:

```sh
go test ./...
```
