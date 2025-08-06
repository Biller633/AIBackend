package middleware

import (
	"aibackend/common/logger"
	"aibackend/common/utils"
	"aibackend/models"
	"bytes"
	"github.com/didip/tollbooth/v6"
	"io/ioutil"
	"net/http"
	"strings"

	jwt "github.com/appleboy/gin-jwt"
	"github.com/casbin/casbin"
	"github.com/didip/tollbooth/v6/limiter"
	"github.com/gin-gonic/gin"
	"github.com/microcosm-cc/bluemonday"
)

// NewAuthorizer ...
func NewAuthorizer(e *casbin.Enforcer) gin.HandlerFunc {
	return func(c *gin.Context) {
		a := &JwtAuthorizer{enforcer: e}

		if !a.CheckPermission(c) {
			a.RequirePermission(c)
		}
	}
}

// JwtAuthorizer stores the casbin handler
type JwtAuthorizer struct{ enforcer *casbin.Enforcer }

// GetUserRole gets the user name from the request.
// Currently, only HTTP basic authentication is supported
func (a *JwtAuthorizer) GetUserRole(c *gin.Context) interface{} {
	claims := jwt.ExtractClaims(c)
	if len(claims) != 0 {
		logger.Info("role:", claims[models.ClaimUserRoles])
		return claims[models.ClaimUserRoles]
	}
	return nil
}

// CheckPermission checks the user/method/path combination from the request.
// Returns true (permission granted) or false (permission forbidden)
func (a *JwtAuthorizer) CheckPermission(c *gin.Context) bool {
	roles := a.GetUserRole(c)
	method := c.Request.Method
	path := c.Request.URL.Path
	if roles == nil {
		return false
	}
	return a.enforcer.Enforce(roles, path, method)
}

// RequirePermission returns the 403 Forbidden to the client
func (a *JwtAuthorizer) RequirePermission(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "msg": "没有操作权限"})
}

func SysBanAuth() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		//检查IP是否禁用
		ip := utils.ClientIp(c.Request)
		_, err := models.BlackIpGet(ip)
		if err == nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 402, "msg": "已禁用"})
			return
		}
		//判断用户是否已禁用
		claims := jwt.ExtractClaims(c)
		acct, ok := claims[models.ClaimUserName].(string)
		if !ok {
			//logger.Infof("会员：%v,不存在1", acct)
			c.Next()
			return
		}

		//func AccountFindAcct(acct string) (*SysAccount, error) {
		mem, err := models.AccountFindAcct(acct)
		if err != nil {
			logger.Infof("会员：%v,不存在", mem.Username)
			c.Next()
			return
		}
		if mem.Status != 1 {
			logger.Infof("会员：%v,已禁用", mem.Username)
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 402, "msg": "您的帐号被锁定，请联系客服"})
			return
		}
		//c.Request.Body = ioutil.NopCloser(bytes.NewReader(bs))
		c.Next()
	})
}

// 自己实现一个type gin.ResponseWriter interface
type responseWriter struct {
	gin.ResponseWriter
	b *bytes.Buffer
}

// 重写Write([]byte) (int, error)
func (w *responseWriter) Write(b []byte) (int, error) {
	//向一个bytes.buffer中再写一份数据
	return w.b.Write(b)
	//完成gin.Context.Writer.Write()原有功能
	//return w.ResponseWriter.Write(b)
}
func (w *responseWriter) WriteString(s string) (int, error) {
	return w.b.WriteString(s)
}

func ContentWriteFilter() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		p := bluemonday.UGCPolicy()
		// 只允许保留指定的 HTML 标签和属性
		/*
			p.AllowAttrs("href").OnElements("a")
			p.AllowAttrs("src").OnElements("img")
			p.AllowElements("p", "br", "a", "img", "style")
			p.AllowImages()
		*/
		oldWriter := c.Writer
		blw := &responseWriter{b: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw
		// 走流程
		c.Next()
		///获取返回数据
		responseByte := blw.b.Bytes()
		//fmt.Println("response:v", string(responseByte))
		sanitizedBody := p.SanitizeBytes(responseByte)
		sb := strings.ReplaceAll(string(sanitizedBody), "&#34;", `"`)
		//fmt.Println("sb:", sb)
		//日志
		c.Writer = oldWriter
		c.Writer.WriteString(sb)
		//c.Next()
	})

}

func ContentReadFilter() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		p := bluemonday.UGCPolicy()
		// 只允许保留指定的 HTML 标签和属性
		p.AllowAttrs("href").OnElements("a")
		p.AllowAttrs("src").OnElements("img")
		p.AllowElements("p", "br", "a", "img")
		// 获取请求参数中的 body 或 query 参数
		body, err := c.GetRawData()
		if err == nil {
			// 过滤请求参数中的特殊字符
			sanitizedBody := p.SanitizeBytes(body)
			// 将过滤后的结果重新设置到请求参数中
			c.Request.Body = ioutil.NopCloser(bytes.NewReader(sanitizedBody))
		}
		c.Next()
	})

}

/*
<meta http-equiv="Content-Security-Policy" content="default-src 'self'; script-src 'self' style-src 'self' img-src 'self' data:;">
*/
func Csp() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		//c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self' ; style-src 'self' ; img-src 'self' data:")
		c.Next()
	})
}
func IPAuth() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// 先判断IP地址 请求是否合法
		ip := utils.ClientIpAbs(c.Request)
		if ip == "" {
			c.String(http.StatusForbidden, "invalid request")
			c.Abort()
			return
		}
		_, err := models.WhiteIpExit(ip)
		if err != nil {
			logger.Infof("ip:%v,不合法", ip)
			c.String(http.StatusForbidden, "invalid request")
			c.Abort()
			return
		}
		c.Next()
	})
}

//func JwtCheck() gin.HandlerFunc {
//	return func(c *gin.Context) {
//		key := c.GetHeader("Authorization")
//		if key == "" {
//			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "msg": "没有操作权限"})
//			return
//		}
//		//exit, _ := cache.RedisLock.Exists(utils.MyTrimSpace(key))
//		//if exit {
//		//	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 401, "msg": "重新登陆"})
//		//	return
//		//}
//		//检查当前token是否是自己的
//		claims := jwt.ExtractClaims(c)
//		acct, ok := claims[models.ClaimUserID].(float64)
//		if !ok {
//			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 401, "msg": "重新登陆"})
//			return
//		}
//		mem, err := models.MinerFindByIdAb(int64(acct))
//		if err != nil {
//			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 401, "msg": "重新登陆"})
//			return
//		}
//
//		if mem.Token != utils.MyTrimSpace(key) {
//			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 401, "msg": "重新登陆"})
//			return
//		}
//		c.Next()
//	}
//}

func RateLimitMiddleware(maxRequestsPerSecond float64) gin.HandlerFunc {
	limiter := tollbooth.NewLimiter(maxRequestsPerSecond, &limiter.ExpirableOptions{DefaultExpirationTTL: 0})

	return func(c *gin.Context) {
		if c.Request.Method == "POST" {
			httpError := tollbooth.LimitByRequest(limiter, c.Writer, c.Request)
			if httpError != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "请不要频繁点击"})
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

const ApiKeyHeader = "X-API-Key" // 自定义请求头
var allowedApiKeys = map[string]bool{
	"1234567890abcdef": true,
	"test-api-key":     true,
}

// API Key 鉴权中间件
func ApiKeyAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader(ApiKeyHeader)

		if _, ok := allowedApiKeys[apiKey]; !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized - invalid or missing API key",
			})
			return
		}
		// 鉴权成功，继续处理请求
		c.Next()
	}
}
