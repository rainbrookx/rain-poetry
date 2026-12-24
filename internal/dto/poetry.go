package dto

type DocxConfigDto struct {
	// 上边距，单位厘米
	MT float64 `json:"mt"`

	// 下边距，单位厘米
	MB float64 `json:"mb"`

	// 左边距，单位厘米
	ML float64 `json:"ml"`

	// 右边距，单位厘米
	MR float64 `json:"mr"`

	// 文档分栏数量
	Col int `json:"col"`

	// 生成的 DOCX 文件名
	Filename string `json:"filename"`

	// 是否添加页码（1 = 添加，非1 = 不添加）默认零值时不添加页码
	EnablePage int `json:"enablePage"`
}

type GenBySelectedDto struct {
	DocxConfigDto
	IDList []int64 `json:"idList"`
}

type GenQuickDto struct {
	DocxConfigDto
	MinID int64 `json:"minID"`
	Limit int64 `json:"limit"`
}
