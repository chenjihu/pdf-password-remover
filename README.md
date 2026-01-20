# PDF Password Remover

批量移除指定目录内 PDF 的密码，支持递归子目录。

## 功能

- 递归扫描目录内所有 PDF 文件
- 移除密码并输出到新目录
- 保留原始相对路径结构

## 依赖

- Go 1.21+
- [pdfcpu](https://github.com/pdfcpu/pdfcpu)

## 快速开始

```bash
go mod tidy
```

```bash
go run . -dir /path/to/pdfs -password "你的密码"
```

默认输出到：`<dir>/decrypted`。

## 参数说明

| 参数 | 说明 | 必填 |
| --- | --- | --- |
| `-dir` | 需要处理的目录 | 是 |
| `-password` | PDF 用户或所有者密码 | 是 |
| `-out` | 输出目录（默认 `<dir>/decrypted`） | 否 |
| `-ignore-structure` | 遇到结构树错误时标记为跳过 | 否 |
| `-repair-with-qpdf` | 结构树错误时用 qpdf 修复解密（需安装 qpdf，未安装会提示） | 否 |

## 示例

```bash
go run . -dir ./samples -password "123456" -out ./output
```

结构异常 PDF 兼容修复（需要 qpdf）：

```bash
go run . -dir ./samples -password "123456" -repair-with-qpdf
```

安装 qpdf（macOS）：

```bash
brew install qpdf
```

## 注意事项

- 仅处理 `.pdf` 后缀文件（大小写不敏感）。
- 输出目录会自动创建。
- 遇到失败文件会在控制台打印错误。
- 未开启 `-repair-with-qpdf` 时，如果检测到结构异常，会提示使用该参数进行修复解密。
