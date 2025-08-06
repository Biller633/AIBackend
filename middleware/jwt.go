package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"aibackend/utils"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

// JwtKey should match the key used in other parts of the application
var JwtKey = utils.JwtKey

// AdminUser 管理员用户结构体
type AdminUser struct {
	Username string
	Role     string

	// 可以添加其他必要的字段
}

// 实现权限检查接口
func (u *AdminUser) IsSuper() bool {
	return u.Role == "0" // 假设角色 "0" 是超级管理员
}

// 获取用户权限列表
func (u *AdminUser) GetRolePermissions() []string {
	// TODO: 根据实际需求实现权限获取逻辑
	return []string{}
}

// 使用utils包中的Claims结构体
type Claims = utils.Claims

// GenerateToken 已移至utils包，这里不再需要

// JWT认证中间件
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			fmt.Println("错误：未提供 Authorization 头")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		fmt.Printf("收到的 Authorization 头: %s\n", authHeader)

		// 处理 Authorization 头，处理各种可能的格式错误
		// 删除所有空白字符
		authHeader = strings.TrimSpace(authHeader)

		// 尝试不同的解析方式
		var tokenString string
		if strings.HasPrefix(authHeader, "Bearer ") {
			// 标准格式："Bearer [token]"
			tokenString = strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		} else if strings.HasPrefix(authHeader, "Bearer") {
			// 处理缺少空格的情况
			tokenString = strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer"))
		} else {
			// 不是 Bearer 头，拒绝访问
			fmt.Printf("错误：Authorization 头格式不正确，实际值为: %s\n", authHeader)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header must start with Bearer"})
			c.Abort()
			return
		}

		// 确保令牌字符串不为空
		if tokenString == "" {
			fmt.Println("错误：令牌字符串为空")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Parse and validate token
		claims := &Claims{}

		// 自定义解析器，更灵活地处理令牌验证
		parser := jwt.NewParser(
			jwt.WithoutClaimsValidation(),           // 禁用默认的时间验证
			jwt.WithValidMethods([]string{"HS256"}), // 仅接受 HS256 算法
		)

		// 解析令牌
		token, err := parser.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			// 调试：打印令牌头部信息
			fmt.Printf("令牌头部信息: %v\n", token.Header)

			// 严格验证签名算法
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
			}
			return JwtKey, nil
		})

		// 调试：打印解析后的声明
		fmt.Printf("解析后的声明: %+v\n", claims)

		// 处理令牌验证错误
		if err != nil {
			fmt.Printf("令牌验证错误详情：%v\n", err)
			switch ve := err.(type) {
			case *jwt.ValidationError:
				switch {
				case ve.Errors&jwt.ValidationErrorSignatureInvalid != 0:
					c.JSON(http.StatusUnauthorized, gin.H{"error": "令牌签名无效"})
				case ve.Errors&jwt.ValidationErrorMalformed != 0:
					c.JSON(http.StatusUnauthorized, gin.H{"error": "令牌格式错误"})
				case ve.Errors&(jwt.ValidationErrorExpired|jwt.ValidationErrorNotValidYet) != 0:
					c.JSON(http.StatusUnauthorized, gin.H{"error": "令牌已过期或尚未生效"})
				default:
					c.JSON(http.StatusUnauthorized, gin.H{"error": "令牌验证失败：" + ve.Error()})
				}
			default:
				c.JSON(http.StatusUnauthorized, gin.H{"error": "未知的令牌验证错误：" + err.Error()})
			}
			c.Abort()
			return
		}

		// 额外的令牌有效性验证
		if !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "令牌无效"})
			c.Abort()
			return
		}

		// 创建管理员用户对象
		adminUser := &AdminUser{
			Username: claims.Username,
			Role:     claims.Role,
		}

		// 将管理员用户信息存储到上下文中
		c.Set("admin_user", adminUser)

		// 打印调试信息
		fmt.Printf("JWT 中间件：用户 %s 已设置到上下文\n", claims.Username)

		// 继续处理请求
		c.Next()
	}
}
