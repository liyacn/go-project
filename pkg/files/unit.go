package files

import (
	"strconv"
)

const (
	B int64 = 1 << (10 * iota)
	KB
	MB
	GB
	TB
	PB
)

var unitString = []struct {
	b int64
	s string
}{
	{PB, "PB"},
	{TB, "TB"},
	{GB, "GB"},
	{MB, "MB"},
	{KB, "KB"},
	{B, "B"},
}

// FormatByte 使用最大的可整除单位表示
func FormatByte(b int64) string {
	if b == 0 {
		return "0B"
	}
	for _, u := range unitString {
		if b%u.b == 0 {
			return strconv.FormatInt(b/u.b, 10) + u.s
		}
	}
	return "" // 不可达
}
