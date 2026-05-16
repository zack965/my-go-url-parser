# urlparser

A CLI tool that parses a URL and prints its components: scheme, host, port, path, and query parameters.

## Installation

```bash
go build -o urlparser
sudo mv urlparser /usr/local/bin/
```

**Cross-compile:**

| Platform | Command |
|----------|---------|
| Linux    | `GOOS=linux GOARCH=amd64 go build -o urlparser` |
| macOS    | `GOOS=darwin GOARCH=amd64 go build -o urlparser` |
| Windows  | `GOOS=windows GOARCH=amd64 go build -o urlparser.exe` |

## Usage

```bash
urlparser "<URL>"
```

**Example:**

```bash
urlparser "https://example.com/search?q=hello&lang=en"
```

```
Scheme: https
Host: example.com
Port: 443
Path: /search
Query Params:
  q = hello
  lang = en
```

## Run without installing

```bash
go run main.go "<URL>"
```
