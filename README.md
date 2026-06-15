# slicehost

Minimal single-file HTTP server. Point it at a file, get a download link.

```bash
slicehost report.pdf
# serving report.pdf on http://localhost:8080/report.pdf
```

## Install

```bash
go install github.com/pejantanandalan-lang/slicehost@latest
```

## Usage

```bash
slicehost <file> [port]
```
