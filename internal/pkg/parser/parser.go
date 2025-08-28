package parser

import "strconv"

func ParseLimit(limitStr string, defaultLimit int) int {
	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	if limit <= 0 {
		return defaultLimit
	}
	return int(limit)
}

func ParseOffset(offsetStr string) int {
	offset, _ := strconv.ParseInt(offsetStr, 10, 64)
	return int(offset)
}
