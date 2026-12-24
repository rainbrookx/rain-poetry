package utildocx

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"text/template"

	docx "github.com/mmonterroca/docxgo/v2"
	"github.com/mmonterroca/docxgo/v2/domain"
	"github.com/rainbrookx/rain-poetry/internal/model"
)

const (
	twipsPerInch = 1440.0
	cmPerInch    = 2.54
)

type DocxConfig struct {
	// 上边距，单位厘米
	MarginTop float64

	// 下边距，单位厘米
	MarginBottom float64

	// 左边距，单位厘米
	MarginLeft float64

	// 右边距，单位厘米
	MarginRight float64

	// 文档分栏数量
	ColumnCount int

	// 生成的 DOCX 文件名
	DocxFilename string

	// 是否添加页码（1 = 添加，非1 = 不添加）默认零值时不添加页码
	EnablePageNumber int
}

// GenPoetryDocx 生成诗词的 docx 文档，margin 单位厘米
func GenPoetryDocx(poetryList *[]model.Poetry, docxConfig *DocxConfig, w http.ResponseWriter) error {
	var err error

	// 合并默认值
	mergeDocxConfig(docxConfig)

	// 新建文档
	doc := docx.NewDocument()

	// 获取默认节，设置：分栏、页边距、页码
	section, err := doc.DefaultSection()
	if err != nil {
		return err
	}

	// 1. 设置分栏
	if err = section.SetColumns(docxConfig.ColumnCount); err != nil {
		return err
	}

	// 2. 设置上下左右页边距（单位：twips）
	// 1 英寸 = 1440 twips，1 厘米 大约 567 twips
	margins := domain.Margins{
		Top:    cmToTwipInt(docxConfig.MarginTop),
		Bottom: cmToTwipInt(docxConfig.MarginBottom),
		Left:   cmToTwipInt(docxConfig.MarginLeft),
		Right:  cmToTwipInt(docxConfig.MarginRight),
	}
	if err = section.SetMargins(margins); err != nil {
		return err
	}

	// 3. 设置页码
	if docxConfig.EnablePageNumber == 1 {
		if err = addToDocxFooter(section); err != nil {
			return err
		}
	}

	// -------------------------------------

	// 4. 添加诗词到 docx
	if poetryList != nil && len(*poetryList) > 0 {
		if err = addToDocxPoetryList(doc, poetryList, docxConfig); err != nil {
			return err
		}
	}

	// 在系统临时目录创建一个名为 "docx-<随机>.tmp" 的文件
	tmpFile, err := os.CreateTemp("", "rain-poetry-*.tmp.docx")
	if err != nil {
		return err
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
		return err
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

	if err = enableColumnSeparators(src, fi.Size(), docxConfig.DocxFilename, w); err != nil {
		return err
	}

	return nil
}

// mergeDocxConfig 合并默认值
func mergeDocxConfig(cfg *DocxConfig) {
	def := defaultDocxConfig()

	marginMin := 1.0
	marginMax := 5.0

	if cfg.MarginTop < marginMin || cfg.MarginTop > marginMax {
		cfg.MarginTop = def.MarginTop
	}

	if cfg.MarginBottom < marginMin || cfg.MarginBottom > marginMax {
		cfg.MarginBottom = def.MarginBottom
	}

	if cfg.MarginLeft < marginMin || cfg.MarginLeft > marginMax {
		cfg.MarginLeft = def.MarginLeft
	}

	if cfg.MarginRight < marginMin || cfg.MarginRight > marginMax {
		cfg.MarginRight = def.MarginRight
	}

	if cfg.ColumnCount <= 0 || cfg.ColumnCount >= 4 {
		cfg.ColumnCount = def.ColumnCount
	}

	if strings.TrimSpace(cfg.DocxFilename) == "" {
		cfg.DocxFilename = def.DocxFilename
	}

	if cfg.EnablePageNumber != 1 {
		cfg.EnablePageNumber = def.EnablePageNumber
	}
}

// defaultDocxConfig 默认值 {
func defaultDocxConfig() DocxConfig {
	return DocxConfig{
		MarginTop:        1.0,
		MarginBottom:     1.0,
		MarginLeft:       1.0,
		MarginRight:      1.0,
		ColumnCount:      2,
		DocxFilename:     "rain-poetry.docx",
		EnablePageNumber: 0,
	}
}

// cmToTwip 厘米转 Twip（浮点）
func cmToTwip(cm float64) float64 {
	return cm * twipsPerInch / cmPerInch
}

// cmToTwipInt 厘米转 Twip（整数，四舍五入）
func cmToTwipInt(cm float64) int {
	return int(math.Round(cmToTwip(cm)))
}

// addToDocxFooter 添加 footer 页码：格式："第 X 页 共 Y 页"
func addToDocxFooter(section domain.Section) error {
	footer, err := section.Footer(domain.FooterDefault)
	if err != nil {
		return err
	}

	para, _ := footer.AddParagraph()
	_ = para.SetAlignment(domain.AlignmentCenter)

	// "第 X 页 共 Y 页"
	// "第 "
	r1, _ := para.AddRun()
	_ = r1.AddText("第 ")

	// 当前页码：PAGE
	r2, _ := para.AddRun()
	_ = r2.AddField(docx.NewPageNumberField())

	// " 页 共 "
	r3, _ := para.AddRun()
	_ = r3.AddText(" 页 共 ")

	// 总页数：NUM PAGES
	r4, _ := para.AddRun()
	_ = r4.AddField(docx.NewPageCountField())

	// " 页"
	r5, _ := para.AddRun()
	_ = r5.AddText(" 页")

	return nil
}

// addToDocxPoetryList 添加诗词到 docx
func addToDocxPoetryList(doc domain.Document, poetryList *[]model.Poetry, docxConfig *DocxConfig) error {
	if poetryList == nil {
		return errors.New("poetryList == nil")
	}

	cnt := 0
	for _, poetry := range *poetryList {
		cnt++
		text, err := renderPoetryTemplate(poetry)
		if err != nil {
			return err
		}
		// 添加段落
		para1, _ := doc.AddParagraph()
		run1, _ := para1.AddRun()

		myFont := domain.Font{
			Name:     "新宋体",
			EastAsia: "新宋体",
			CS:       "新宋体",
		}

		_ = run1.SetFont(myFont)
		_ = run1.SetText(text)

		// 添加空段落
		para2, _ := doc.AddParagraph()
		run2, _ := para2.AddRun()
		_ = run2.SetFont(myFont)
		_ = run2.SetText("　")
	}

	if len(*poetryList) != cnt {
		return errors.New("len(*poetryList) != cnt")
	}

	return nil
}

// renderPoetryTemplate 渲染模板
func renderPoetryTemplate(poetry model.Poetry) (string, error) {
	var err error
	// 定义模板
	tpl := "{{.PoetryID}}、\n{{.Content}}\n——{{.Dynasty}}·{{.Author}}《{{.Title}}》"

	// 解析模板
	t, err := template.New("template-poetry").Parse(tpl)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	// 执行输出
	err = t.Execute(&buf, poetry)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}

// enableColumnSeparators 从 r 读取源 docx，处理后写入HTTP响应
// r/size 可以是任意实现了 io.ReaderAt 的来源（文件、bytes.Reader 等）
func enableColumnSeparators(r io.ReaderAt, size int64, filename string, w http.ResponseWriter) error {
	var err error

	// 1. 从内存/源读取 zip
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return err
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
		return err
	}

	// 5. 设置响应头（先 header 后 body）
	w.Header().Set("Content-Type",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	w.Header().Set("Content-Disposition",
		fmt.Sprintf(`attachment; filename="%s"`, url.PathEscape(filename)))
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))

	// 6. 写出（首次 Write 会提交 200 状态码）
	if _, err = w.Write(buf.Bytes()); err != nil {
		return err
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
