package utils

import (
	"crypto/md5"
	"encoding/hex"
)

// MD5Hex 计算字符串的MD5哈希值并返回十六进制字符串
func MD5Hex(text string) string {
	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}
