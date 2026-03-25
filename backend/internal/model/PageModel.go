package model

import "gorm.io/gorm"

type PageResult[T any] struct {
	List     []T   `json:"list"`      // 数据列表
	Total    int64 `json:"total"`     // 总数
	Current  int   `json:"current"`   // 当前页码
	PageSize int   `json:"page_size"` // 每页条数
}

func Paginate[T any](db *gorm.DB, current int, pageSize int) (PageResult[T], error) {
	var result PageResult[T]
	var list []T
	var total int64

	// 设置默认值
	if current <= 0 {
		current = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	// 查询总数
	err := db.Model(new(T)).Count(&total).Error
	if err != nil {
		return result, err
	}

	// 查询分页数据
	err = db.Limit(pageSize).Offset((current - 1) * pageSize).Find(&list).Error
	if err != nil {
		return result, err
	}

	result = PageResult[T]{
		List:     list,
		Total:    total,
		Current:  current,
		PageSize: pageSize,
	}
	return result, nil
}
