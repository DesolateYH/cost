package utils

import "time"

func ConvertInt32ToInt(val *int32) *int {
	if val == nil {
		return nil
	}
	intVal := int(*val)
	return &intVal
}

func ConvertStringToTime(val *string) *time.Time {
	if val == nil {
		return nil
	}
	t, err := time.Parse(time.RFC3339, *val)
	if err != nil {
		return nil
	}
	return &t
}
