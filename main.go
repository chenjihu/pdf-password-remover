package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type result struct {
	file   string
	err    error
	status string
}

func main() {
	var (
		dir             = flag.String("dir", "", "目录路径，包含待处理PDF文件")
		outDir          = flag.String("out", "", "输出目录(默认: <dir>/decrypted)")
		password        = flag.String("password", "", "PDF密码(用户或所有者密码)")
		ignoreStructure = flag.Bool("ignore-structure", false, "忽略结构树错误并标记为跳过")
		repairWithQPDF  = flag.Bool("repair-with-qpdf", false, "结构树错误时尝试使用qpdf修复解密(需已安装qpdf)")
	)
	flag.Parse()

	if *dir == "" {
		log.Fatal("请提供 -dir 参数")
	}
	if *password == "" {
		log.Fatal("请提供 -password 参数")
	}
	if *repairWithQPDF {
		if _, err := exec.LookPath("qpdf"); err != nil {
			log.Fatal("未检测到 qpdf，请先安装 (macOS: brew install qpdf)")
		}
	}

	absDir, err := filepath.Abs(*dir)
	if err != nil {
		log.Fatalf("解析目录失败: %v", err)
	}

	out := *outDir
	if out == "" {
		out = filepath.Join(absDir, "decrypted")
	}

	if err := os.MkdirAll(out, 0o755); err != nil {
		log.Fatalf("创建输出目录失败: %v", err)
	}

	cfg := model.NewAESConfiguration(*password, "", 256)
	cfg.ValidationMode = model.ValidationRelaxed

	results := processDirectory(absDir, out, cfg, *password, *ignoreStructure, *repairWithQPDF)
	printSummary(results, out, *repairWithQPDF)
}

func processDirectory(root, out string, cfg *model.Configuration, password string, ignoreStructure bool, repairWithQPDF bool) []result {
	var results []result

	outAbs, err := filepath.Abs(out)
	if err != nil {
		results = append(results, result{file: out, err: err, status: "failed"})
		return results
	}

	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			results = append(results, result{file: path, err: walkErr, status: "failed"})
			return nil
		}
		if entry.IsDir() {
			if isSameOrParent(outAbs, path) {
				return filepath.SkipDir
			}
			return nil
		}
		name := entry.Name()
		if !strings.HasSuffix(strings.ToLower(name), ".pdf") {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			results = append(results, result{file: path, err: err, status: "failed"})
			return nil
		}

		outPath := filepath.Join(out, rel)
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			results = append(results, result{file: path, err: err, status: "failed"})
			return nil
		}

		err = decryptWithFallback(path, outPath, cfg, password, repairWithQPDF)
		results = append(results, classifyResult(rel, err, ignoreStructure))
		return nil
	})

	if err != nil {
		results = append(results, result{file: root, err: err, status: "failed"})
	}

	return results
}

func classifyResult(file string, err error, ignoreStructure bool) result {
	if err == nil {
		return result{file: file, status: "success"}
	}
	msg := err.Error()
	if strings.Contains(msg, "not encrypted") {
		return result{file: file, err: err, status: "skipped"}
	}
	if isStructureError(msg) {
		if ignoreStructure {
			return result{file: file, err: err, status: "skipped"}
		}
		return result{file: file, err: err, status: "structural"}
	}
	return result{file: file, err: err, status: "failed"}
}

func decryptWithFallback(inPath, outPath string, cfg *model.Configuration, password string, repairWithQPDF bool) error {
	err := api.DecryptFile(inPath, outPath, cfg)
	if err == nil {
		return nil
	}
	if repairWithQPDF && isStructureError(err.Error()) {
		return decryptWithQPDF(inPath, outPath, password)
	}
	return err
}

func decryptWithQPDF(inPath, outPath, password string) error {
	cmd := exec.Command("qpdf", "--password="+password, "--decrypt", inPath, outPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("qpdf failed: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func isStructureError(msg string) bool {
	return strings.Contains(msg, "processStructElementDictPgEntry") ||
		strings.Contains(msg, "no pageDict") ||
		strings.Contains(msg, "corrupt dict")
}

func isSameOrParent(parent, path string) bool {
	parent = filepath.Clean(parent)
	path = filepath.Clean(path)
	if parent == path {
		return true
	}
	rel, err := filepath.Rel(parent, path)
	if err != nil {
		return false
	}
	return !strings.HasPrefix(rel, "..")
}

func printSummary(results []result, outDir string, repairWithQPDF bool) {
	var success, failed, skipped, structural int
	for _, r := range results {
		switch r.status {
		case "success":
			success++
			continue
		case "skipped":
			skipped++
			fmt.Printf("⚠️  %s: %v\n", r.file, r.err)
			continue
		case "structural":
			structural++
			fmt.Printf("❌ %s: %v\n", r.file, r.err)
			continue
		}
		failed++
		fmt.Printf("❌ %s: %v\n", r.file, r.err)
	}

	fmt.Printf("\n完成: 成功 %d, 失败 %d, 跳过 %d\n", success, failed+structural, skipped)
	if structural > 0 && !repairWithQPDF {
		fmt.Println("提示: 发现结构异常PDF，可使用 -repair-with-qpdf 参数尝试修复解密。")
	}
	if success > 0 {
		fmt.Printf("输出目录: %s\n", outDir)
	}
}
