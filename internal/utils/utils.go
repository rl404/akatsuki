package utils

import (
	"strconv"
	"time"
)

// ParseToTimePtr to parse str to time pointer.
func ParseToTimePtr(layout, str string) *time.Time {
	tmp, err := time.Parse(layout, str)
	if err != nil {
		return nil
	}
	return &tmp
}

// ParseToBoolPtr to parse str to bool pointer.
func ParseToBoolPtr(str string) *bool {
	if str == "" {
		return nil
	}
	b, err := strconv.ParseBool(str)
	if err != nil {
		return nil
	}
	return &b
}
