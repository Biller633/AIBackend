package utils

import (
	"aibackend/common/logger"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"regexp"
	"strings"

	"github.com/shopspring/decimal"
)

func GenerateRandomString(length int64) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		random, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "abcdhgyuiqqqssss45hyYYhq2"
		}
		result[i] = charset[random.Int64()]
	}
	return string(result)
}

func RandomString(length int) (string, error) {
	chars := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	result := make([]rune, length)
	for i := range result {
		index, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			return "", err
		}
		result[i] = chars[index.Uint64()]
	}
	return string(result), nil
}

func MyTrimSpace(s string) string {
	re := regexp.MustCompile(`\s+`)
	result := re.ReplaceAllString(s, "")
	return result

}
func FormatSeconds(seconds int) string {
	if seconds < 60 {
		return fmt.Sprintf("%d秒", seconds)
	} else if seconds < 3600 {
		minutes := seconds / 60
		seconds = seconds % 60
		return fmt.Sprintf("%d分%d秒", minutes, seconds)
	} else {
		hours := seconds / 3600
		minutes := (seconds % 3600) / 60
		seconds = seconds % 60
		return fmt.Sprintf("%d小时%d分%d秒", hours, minutes, seconds)
	}
}

func ClientIp(r *http.Request) string {
	xForwardedFor := r.Header.Get("X-Forwarded-For")
	logger.Infof("xForwardedFor: %v", xForwardedFor)
	xffs := strings.Split(xForwardedFor, ",")
	ip := strings.TrimSpace(xffs[0])
	if ip != "" {
		return ip
	}
	ip = strings.TrimSpace(r.Header.Get("X-Real-Ip"))
	if ip != "" {
		return ip
	}
	ip, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil {
		return ip
	}

	return ""
}

func RandomInt(start int, end int) int {
	mm := big.NewInt(int64(end - start))
	random, _ := rand.Int(rand.Reader, mm)
	random1 := start + int(random.Int64())
	return random1
}
func CalcMd5(text string) string {
	bytes := md5.Sum([]byte(text))
	return hex.EncodeToString(bytes[:])
}
func RandIP() string {
	b1, _ := rand.Int(rand.Reader, big.NewInt(255))
	b2, _ := rand.Int(rand.Reader, big.NewInt(255))
	b3, _ := rand.Int(rand.Reader, big.NewInt(255))
	b4, _ := rand.Int(rand.Reader, big.NewInt(255))
	return fmt.Sprintf("%d.%d.%d.%d", b1, b2, b3, b4)
}

func MaskPhoneNumber(phoneNumber string) string {
	if len(phoneNumber) < 7 {
		return phoneNumber
	}
	masked := phoneNumber[:3] + strings.Repeat("*", len(phoneNumber)-7) + phoneNumber[len(phoneNumber)-4:]
	return masked
}
func MaskBank(s string) string {
	if len(s) <= 4 {
		return s
	}
	masked := "****" + s[len(s)-4:]
	return masked
}
func FormatDecimalWithOriginalDecimalPlaces(d decimal.Decimal) string {
	exponent := d.Exponent()
	decimalPlaces := int32(0)

	if exponent < 0 {
		decimalPlaces = int32(-exponent)
	}

	return d.StringFixed(decimalPlaces)
}
func ClientIpAbs(r *http.Request) string {
	xForwardedFor := r.Header.Get("X-Forwarded-For")
	logger.Infof("xForwardedFor: %v", xForwardedFor)
	ips := strings.Split(xForwardedFor, ",")
	if len(ips) > 1 {
		clientIP := strings.TrimSpace(ips[len(ips)-2])
		return clientIP
	}
	return ClientIp(r)
}
func ConvertToWan(decimalValue decimal.Decimal) string {
	// 定义一个万的单位
	wanUnit := decimal.NewFromInt(10000)

	// 将输入的值除以万单位
	convertedValue := decimalValue.Div(wanUnit)

	// 使用 fmt.Sprintf 格式化字符串，保留两位小数
	return fmt.Sprintf("%s万", convertedValue)
}
