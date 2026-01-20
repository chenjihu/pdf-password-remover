# PDF Password Remover

Language: English | [简体中文](README.zh-CN.md)

Batch remove passwords from all PDFs in a folder (recursively).

## Features

- Recursively scan all PDFs in a directory
- Remove passwords and output to a new folder
- Preserve original relative path structure

## Requirements

- Go 1.21+
- [pdfcpu](https://github.com/pdfcpu/pdfcpu)

## Quick Start

```bash
go mod tidy
```

```bash
go run . -dir /path/to/pdfs -password "your-password"
```

Default output folder: `<dir>/decrypted`.

## Parameters

| Flag | Description | Required |
| --- | --- | --- |
| `-dir` | Target directory containing PDFs | Yes |
| `-password` | PDF user or owner password | Yes |
| `-out` | Output directory (default `<dir>/decrypted`) | No |
| `-ignore-structure` | Mark structural errors as skipped | No |
| `-repair-with-qpdf` | Use qpdf to repair/decrypt structural errors (requires qpdf) | No |

## Examples

```bash
go run . -dir ./samples -password "123456" -out ./output
```

Repair structural issues with qpdf:

```bash
go run . -dir ./samples -password "123456" -repair-with-qpdf
```

## Install qpdf

macOS:

```bash
brew install qpdf
```

Windows (Chocolatey):

```powershell
choco install qpdf
```

Windows (Scoop):

```powershell
scoop install qpdf
```

Windows manual install:

- Download: https://github.com/qpdf/qpdf/releases
- Add the `bin` directory to your system PATH

## Notes

- Only files with `.pdf` extension are processed (case-insensitive).
- Output directories are created automatically.
- Errors are printed in the console.
- If `-repair-with-qpdf` is not enabled and structural errors are detected, the tool will suggest using this flag.
- On Windows, use PowerShell and quote paths: `-dir "C:\\path\\to\\pdfs"`.
- If using CMD, avoid single quotes: `-dir "C:\\path\\to\\pdfs" -password "123456"`.
- You can build an exe: `go build -o pdf-password-remover.exe` then run `pdf-password-remover.exe -dir "C:\\path\\to\\pdfs" -password "123456"`.
