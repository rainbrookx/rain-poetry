package utilreq

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/rainbrookx/rain-poetry/internal/dto"
	"github.com/rainbrookx/rain-poetry/internal/util/utildocx"
)

func ParsePositiveInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid positive int: %s", s)
	}
	return n, nil
}

func ParseNonNegativeInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid non-negative int: %s", s)
	}
	return n, nil
}

func ParseGenBySelected(r *http.Request) (dto.GenBySelectedDto, utildocx.DocxConfig, error) {
	q := r.URL.Query()
	var req dto.GenBySelectedDto
	var cfg utildocx.DocxConfig
	var err error

	cfg, err = parseDocxConfig(q)
	if err != nil {
		return req, cfg, err
	}

	if req.IDList, err = parseInt64Slice(q, "idList"); err != nil {
		return req, cfg, err
	}

	return req, cfg, nil
}

func ParseGenQuick(r *http.Request) (dto.GenQuickDto, utildocx.DocxConfig, error) {
	q := r.URL.Query()
	var req dto.GenQuickDto
	var cfg utildocx.DocxConfig
	var err error

	cfg, err = parseDocxConfig(q)
	if err != nil {
		return req, cfg, err
	}

	if req.MinID, err = parseInt64(q, "minID"); err != nil {
		return req, cfg, err
	}

	if req.Limit, err = parseInt64(q, "limit"); err != nil {
		return req, cfg, err
	}

	return req, cfg, nil
}

func parseDocxConfig(q url.Values) (utildocx.DocxConfig, error) {
	var err error

	var cfg utildocx.DocxConfig
	if cfg.MarginTop, err = parseFloat(q, "mt"); err != nil {
		return cfg, err
	}
	if cfg.MarginBottom, err = parseFloat(q, "mb"); err != nil {
		return cfg, err
	}
	if cfg.MarginLeft, err = parseFloat(q, "ml"); err != nil {
		return cfg, err
	}
	if cfg.MarginRight, err = parseFloat(q, "mr"); err != nil {
		return cfg, err
	}
	if cfg.ColumnCount, err = parseInt(q, "col"); err != nil {
		return cfg, err
	}
	cfg.DocxFilename = q.Get("filename")
	if cfg.EnablePageNumber, err = parseInt(q, "enablePage"); err != nil {
		return cfg, err
	}

	return cfg, nil
}

func parseFloat(q url.Values, key string) (float64, error) {
	s := q.Get(key)
	if s == "" {
		return 0, nil // 未传时用零值，是否报错由业务决定
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return v, nil
}

func parseInt(q url.Values, key string) (int, error) {
	s := q.Get(key)
	if s == "" {
		return 0, nil
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return v, nil
}

func parseInt64(q url.Values, key string) (int64, error) {
	s := q.Get(key)
	if s == "" {
		return 0, nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return v, nil
}

// 支持两种编码：idList=1,2,3 或 idList=1&idList=2&idList=3
func parseInt64Slice(q url.Values, key string) ([]int64, error) {
	raw := q[key] // 注意：q.Get 只取第一个，这里用 q[key] 取全部
	if len(raw) == 0 {
		return nil, nil
	}
	var parts []string
	for _, v := range raw {
		// 如果每个值内部还有逗号，也拆开
		for p := range strings.SplitSeq(v, ",") {
			p = strings.TrimSpace(p)
			if p != "" {
				parts = append(parts, p)
			}
		}
	}
	ids := make([]int64, 0, len(parts))
	for _, p := range parts {
		id, err := strconv.ParseInt(p, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid idList item %q: %w", p, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}
