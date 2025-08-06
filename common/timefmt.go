package common

import "time"

// FormatTimeYMDHMS 格式化时间为 Y-m-d H:i:s
func FormatTimeYMDHMS(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

func FormatTokenExpireTime(t *time.Time) string {
	if t == nil {
		return "" // Or "N/A", or however you want to represent NULL for display
	}
	return FormatTimeYMDHMS(*t)
}
