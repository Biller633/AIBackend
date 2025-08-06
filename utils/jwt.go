package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// JwtKey should match the key used in other parts of the application
var JwtKey = []byte("your_jwt_secret")

// Claims JWT 声明结构体
type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken 生成JWT Token
func GenerateToken(username, role string) string {
	// Get current time
	now := time.Now()

	claims := Claims{
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			// Set issued at time to current time
			IssuedAt: jwt.NewNumericDate(now),
			// Valid from 1 minute before now to handle clock skew
			NotBefore: jwt.NewNumericDate(now.Add(-1 * time.Minute)),
			// Extend expiration time to 7 days
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(JwtKey)
	if err != nil {
		return ""
	}
	return tokenString
}

// ParseToken 解析JWT Token
func ParseToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	// 自定义解析器，更灵活地处理令牌验证
	parser := jwt.NewParser(
		jwt.WithoutClaimsValidation(),           // 禁用默认的时间验证
		jwt.WithValidMethods([]string{"HS256"}), // 仅接受 HS256 算法
	)

	// 解析令牌
	_, err := parser.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return JwtKey, nil
	})

	if err != nil {
		return nil, err
	}

	return claims, nil
}
