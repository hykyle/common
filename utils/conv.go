package utils

import (
	"strconv"
	"strings"

	"github.com/kyle-hy/zlog"
	"go.uber.org/zap"
)

// StrToInt32 。
func StrToInt32(s string) int32 {
	value, err := strconv.Atoi(s)
	if err != nil {
		zlog.Warn("string to int32 error", zap.Error(err))
		return 0
	}
	return int32(value)
}

// StrToInt .
func StrToInt(s string) int {
	value, err := strconv.Atoi(s)
	if err != nil {
		zlog.Warn("string to int error", zap.Error(err))
		return 0
	}
	return int(value)
}

// StrToInt64 .
func StrToInt64(s string) int64 {
	if s == "" {
		return 0
	}
	value, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		zlog.Warn("string to int64 error", zap.Error(err))
		return 0
	}
	return value
}

// StrToBool .
func StrToBool(s string) bool {
	if value, err := strconv.Atoi(s); err == nil {
		return value > 0
	}
	return strings.ToLower(s) == "true" || strings.ToLower(s) == "t"
}

// ArrayIntToInt64 .
func ArrayIntToInt64(values []int) []int64 {
	result := make([]int64, 0, len(values))
	for _, value := range values {
		result = append(result, int64(value))
	}

	return result
}

// ArrayStrToInt32 .
func ArrayStrToInt32(values []string) []int32 {
	result := make([]int32, 0, len(values))
	for _, value := range values {
		result = append(result, StrToInt32(value))
	}
	return result
}

// ArrayStrToInt64 .
func ArrayStrToInt64(values []string) []int64 {
	result := make([]int64, 0, len(values))
	for _, value := range values {
		result = append(result, StrToInt64(value))
	}
	return result
}

// ArrayStrToInt .
func ArrayStrToInt(values []string) []int {
	result := make([]int, 0, len(values))
	for _, value := range values {
		result = append(result, StrToInt(value))
	}
	return result
}

// ArrayIntToInterface .
func ArrayIntToInterface(values []int) []interface{} {
	result := make([]interface{}, 0, len(values))
	for _, value := range values {
		result = append(result, value)
	}
	return result
}

// ArrayInt64ToInterface .
func ArrayInt64ToInterface(values []int64) []interface{} {
	result := make([]interface{}, 0, len(values))
	for _, value := range values {
		result = append(result, value)
	}
	return result
}

// ArrayStringToInterface .
func ArrayStringToInterface(values []string) []interface{} {
	result := make([]interface{}, 0, len(values))
	for _, value := range values {
		result = append(result, value)
	}
	return result
}

// ArrayInt64ToUint .
func ArrayInt64ToUint(values []int64) []uint {
	result := make([]uint, 0, len(values))
	for _, value := range values {
		result = append(result, uint(value))
	}
	return result
}

// ArrayInt32ToUint .
func ArrayInt32ToUint(values []int32) []uint {
	result := make([]uint, 0, len(values))
	for _, value := range values {
		result = append(result, uint(value))
	}
	return result
}

// ArrayIntToUint .
func ArrayIntToUint(values []int) []uint {
	result := make([]uint, 0, len(values))
	for _, value := range values {
		result = append(result, uint(value))
	}
	return result
}
