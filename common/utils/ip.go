// Package utils provides ...
package utils

import (
	"fmt"
	"math/rand"
	"time"
)

func GenerateIP() string {
	rand.Seed(time.Now().UnixNano())
	// 厦门地区的 IP 地址范围
	ipRanges := [][2]int{
		{455385088, 455386111}, // 27.44.0.0-27.44.3.255
		{455786496, 455787519}, // 27.44.176.0-27.44.179.255
	}

	randRangeIndex := rand.Intn(len(ipRanges)) // 随机选择一个 IP 地址范围
	ipRange := ipRanges[randRangeIndex]

	randIP := rand.Intn(ipRange[1]-ipRange[0]) + ipRange[0] // 在选定的范围内生成随机 IP 地址
	ip := fmt.Sprintf("%d.%d.%d.%d",
		(randIP>>24)&0xFF, (randIP>>16)&0xFF, (randIP>>8)&0xFF, randIP&0xFF)

	return ip
}
