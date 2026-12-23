package util

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"regexp"
	"strconv"

	docx "github.com/mmonterroca/docxgo/v2"
	"github.com/mmonterroca/docxgo/v2/domain"
	"github.com/rainbrookx/rain-poetry/internal/model"
)

const (
	twipsPerInch = 1440.0
	cmPerInch    = 2.54
)

// GenPoetryDocx 生成诗词的 docx 文档，margin 单位厘米
func GenPoetryDocx(poetryList *[]model.Poetry, marginTop, marginBottom, marginLeft, marginRight float64, columnCount int, docxFilename string, w http.ResponseWriter) error {
	var err error
	// 新建文档
	doc := docx.NewDocument()

	// 获取默认节，设置：分栏、页边距
	section, err := doc.DefaultSection()
	if err != nil {
		return err
	}

	// 设置分栏
	if err = section.SetColumns(columnCount); err != nil {
		return err
	}

	// 设置上下左右页边距（单位：twips）
	// 1 英寸 = 1440 twips，1 厘米 大约 567 twips
	margins := domain.Margins{
		Top:    cmToTwipInt(marginTop),
		Bottom: cmToTwipInt(marginBottom),
		Left:   cmToTwipInt(marginLeft),
		Right:  cmToTwipInt(marginRight),
	}
	if err = section.SetMargins(margins); err != nil {
		return err
	}

	// 添加段落
	para, err := doc.AddParagraph()
	if err != nil {
		return err
	}

	// 添加文本 run
	run, err := para.AddRun()
	if err != nil {
		return err
	}

	text := "你好，\nhello world"

	if err = run.SetText(text); err != nil {
		return err
	}

	// 在系统临时目录创建一个名为 "docx-<随机>.tmp" 的文件
	tmpFile, err := os.CreateTemp("", "rain-poetry-*.tmp.docx")
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %w", err)
	}
	tmpPath := tmpFile.Name()
	log.Println("临时文件路径:", tmpPath)

	// 无论成功失败都清理
	defer func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath) // os.CreateTemp 失败时已经 return 了，所以这个tmpPath是安全的
	}()

	// 先写到临时文件
	if err = doc.SaveAs(tmpPath); err != nil {
		return fmt.Errorf("保存临时 docx 失败: %w", err)
	}

	// 读取临时文件，添加分栏线
	src, err := os.Open(tmpPath)
	if err != nil {
		return err
	}
	defer func(src *os.File) {
		_ = src.Close()
	}(src)

	fi, err := src.Stat()
	if err != nil {
		return err
	}

	if err = enableColumnSeparators(src, fi.Size(), docxFilename, w); err != nil {
		return err
	}

	return nil
}

// 厘米转 Twip（浮点）
func cmToTwip(cm float64) float64 {
	return cm * twipsPerInch / cmPerInch
}

// 厘米转 Twip（整数，四舍五入）
func cmToTwipInt(cm float64) int {
	return int(math.Round(cmToTwip(cm)))
}

// enableColumnSeparators 从 r 读取源 docx，处理后写入HTTP响应
// r/size 可以是任意实现了 io.ReaderAt 的来源（文件、bytes.Reader 等）
func enableColumnSeparators(r io.ReaderAt, size int64, filename string, w http.ResponseWriter) error {
	var err error

	// 1. 从内存/源读取 zip
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return fmt.Errorf("打开源 zip 失败: %w", err)
	}

	// 2. 写入内存 buffer
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	// 3. 遍历 zip 内所有文件
	for _, f := range zr.File {
		if err = copyZipEntry(zw, f); err != nil {
			err = zw.Close()
			return err
		}
	}

	// 4. 显式 Close，确保 zip 中央目录写入文件
	if err = zw.Close(); err != nil {
		return fmt.Errorf("写入目标 zip 失败: %w", err)
	}

	// 5. 设置响应头（先 header 后 body）
	w.Header().Set("Content-Type",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	w.Header().Set("Content-Disposition",
		fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))

	// 6. 写出（首次 Write 会提交 200 状态码）
	if _, err = w.Write(buf.Bytes()); err != nil {
		return fmt.Errorf("写出响应失败: %w", err)
	}

	return nil
}

func copyZipEntry(w *zip.Writer, f *zip.File) error {
	var err error

	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer func(rc io.ReadCloser) {
		_ = rc.Close()
	}(rc)

	// 如果是 document.xml，进行 XML 后处理
	if f.Name == "word/document.xml" {
		content, err2 := io.ReadAll(rc)
		if err2 != nil {
			return err2
		}

		modified := enableSepInDocumentXML(content)

		// 写入修改后的内容
		fw, err2 := w.CreateHeader(&f.FileHeader)
		if err2 != nil {
			return err2
		}
		_, err2 = fw.Write(modified)
		return err2
	}

	// 其他文件原样复制
	fw, err := w.CreateHeader(&f.FileHeader)
	if err != nil {
		return err
	}
	_, err = io.Copy(fw, rc)
	return err
}

// enableSepInDocumentXML 在 <w:cols> 标签中添加或覆盖 w:sep="1" 属性。
func enableSepInDocumentXML(data []byte) []byte {
	// 匹配 <w:cols ...> 开始标签（包括自闭合标签）
	// 注意：w:cols 通常为自闭合，但也可能存在子元素，这里统一处理开始标签。
	re := regexp.MustCompile(`<w:cols\b[^>]*>`)
	return re.ReplaceAllFunc(data, func(match []byte) []byte {
		tag := string(match)

		// 先移除可能已存在的 w:sep 属性（值为 0/false/off）
		sepRe := regexp.MustCompile(`\s+w:sep="[^"]*"`)
		tag = sepRe.ReplaceAllString(tag, "")

		// 在标签闭合（> 或 />）前插入 w:sep="1"
		// 处理两种情况：普通开始标签 <w:cols ...> 和自闭合标签 <w:cols ... />
		if bytes.HasSuffix([]byte(tag), []byte("/>")) {
			tag = tag[:len(tag)-2] + ` w:sep="1"/>`
		} else {
			tag = tag[:len(tag)-1] + ` w:sep="1">`
		}

		return []byte(tag)
	})
}
