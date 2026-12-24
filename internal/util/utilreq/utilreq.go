package utilreq

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/rainbrookx/rain-poetry/internal/dto"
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

func ParseGenBySelected(r *http.Request) (dto.GenBySelectedDto, error) {
	q := r.URL.Query()
	var req dto.GenBySelectedDto

	var err error
	if req.MT, err = parseFloat(q, "mt"); err != nil {
		return req, err
	}
	if req.MB, err = parseFloat(q, "mb"); err != nil {
		return req, err
	}
	if req.ML, err = parseFloat(q, "ml"); err != nil {
		return req, err
	}
	if req.MR, err = parseFloat(q, "mr"); err != nil {
		return req, err
	}
	if req.Col, err = parseInt(q, "col"); err != nil {
		return req, err
	}
	req.Filename = q.Get("filename")
	if req.PT, err = parseInt(q, "pt"); err != nil {
		return req, err
	}
	if req.EnablePage, err = parseInt(q, "enablePage"); err != nil {
		return req, err
	}
	if req.IDList, err = parseInt64Slice(q, "idList"); err != nil {
		return req, err
	}
	return req, nil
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
