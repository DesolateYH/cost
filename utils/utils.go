package utils

import (
	"time"
)

func ConvertInt32ToInt(val *int32) *int {
	if val == nil {
		return nil
	}
	intVal := int(*val)
	return &intVal
}

func ConvertStringToTime(dateString *string) (*time.Time, error) {
	if dateString == nil {
		return nil, nil
	}
	// 尝试解析为日期时间格式，如果传入的是包含时间的字符串
	t, err := time.Parse("2006-01-02 15:04:05", *dateString)
	if err == nil {
		return &t, nil
	}

	// 尝试解析为日期格式，如果传入的是不包含时间的字符串
	t, err = time.Parse("2006-01-02", *dateString)
	if err != nil {
		return nil, err
	}

	//将 time.Time 类型的时间设置为 UTC 时间
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return &t, nil
}
