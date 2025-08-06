package models

import (
	"errors"
	"strconv"
)

type PageQuery struct {
	Page     string `form:"page"`     //页码,默认第一页
	PageSize string `form:"pageSize"` //每页数量,默认20
	Export   string `form:"export"`   //为1是导出全部
}

const (
	ExportAmount = 10000
)

func (pq PageQuery) GetOffset() (int, int, error) {
	if pq.Export == "1" {
		return 0, ExportAmount, nil

	}
	if pq.Page == "" {
		pq.Page = "1"
	}
	if pq.PageSize == "" {
		pq.PageSize = "20"
	}
	page, err := strconv.Atoi(pq.Page)
	if err != nil {
		return 0, 0, errors.New("页参数出错")
	}
	if page <= 0 {
		return 0, 0, errors.New("页参数必须大于0")
	}
	size, err := strconv.Atoi(pq.PageSize)
	if err != nil {
		return 0, 0, errors.New("页大小参数出错")
	}
	if size <= 0 {
		return 0, 0, errors.New("页大小必须须大于0")
	}
	offset := (page - 1) * size
	return offset, size, nil
}
