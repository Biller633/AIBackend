package users

import (
	"aibackend/models"
	"errors"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"net/http"
)

type LoginReq struct {
	Username string `json:"userName" binding:"required"` //登录账户
	Password string `json:"password" binding:"required"` //登录密码
}

// UserLogin 处理用户登录逻辑
// 接收 JSON 格式的登录请求，验证用户名和密码，并返回用户信息。
// 如果用户没有分配角色且不是超级管理员（ID 为 1），则返回错误。
func UserLogin(c *gin.Context) (*models.SysUser, error) {
	var req LoginReq
	// 绑定并验证请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return nil, err
	}
	// 调用模型层方法验证用户名和密码
	data, err := models.AdminLogin(req.Username, req.Password)
	if err != nil {
		return nil, err
	}
	// 获取用户角色
	roles, err := models.RoleByUid(data.ID)
	if err != nil {
		return nil, errors.New("获取角色失败")
	}
	// 检查用户是否有角色，超级管理员（ID 为 1）除外
	if len(roles) == 0 && data.ID != 1 {
		return nil, errors.New("当前用户没有角色,请联系管理员")
	}
	// 返回用户信息
	return data, nil
}

// UpdateSysUser @Summary 更新系统用户
// @Description 根据用户ID更新系统用户信息
// @Tags 用户管理
// @Accept application/json
// @Produce application/json
// @Param req body models.UpdateUserRequest true "更新用户请求参数"
// @Success 200 {object} models.RespData "操作成功返回的响应数据"
// @Failure 400 {object} models.RespData "参数错误返回的响应数据"
// @Failure 500 {object} models.RespData "更新失败返回的响应数据"
// @Router /user/update [POST]
func UpdateSysUser(c *gin.Context) {
	role, _ := c.Get("role") // 角色检查已由RoleCheckMiddleware完成
	var res models.RespData
	// 解析请求数据
	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	// 准备更新数据
	updates := make(map[string]interface{})
	if req.Username != "" {
		updates["username"] = req.Username
	}
	if req.Password != "" {
		updates["password"] = req.Password
	}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}

	// 转换角色值为整数
	currentRole := 1 // 默认为普通管理员
	if roleStr, ok := role.(string); ok {
		if roleStr == "0" {
			currentRole = 0 // 超级管理员
		}
	}

	// 调用模型层更新用户
	err := models.UpdateAdmin(req.UserID, updates, req.IsDelete, currentRole)
	if err != nil {
		res.Msg = err.Error()
		res.Code = models.ErrCodeInternal
		c.JSON(http.StatusOK, &res)
		return
	}

	// 返回操作成功
	opAction := "更新"
	if req.IsDelete {
		opAction = "删除"
	}
	res.Code = models.ErrCodeSuccess
	res.Data = opAction
	res.Msg = opAction + "用户成功"
	c.JSON(http.StatusOK, &res)
}

// ListSysUser @Summary 获取系统用户列表
// @Description 获取系统用户列表
// @Tags 用户管理
// @Accept application/json
// @Produce application/json
// @Param req query models.ListAdminQuery true "查询参数"
// @Success 200 {object} models.RespData "操作成功返回的响应数据"
// @Failure 400 {object} models.RespData "参数错误返回的响应数据"
// @Failure 500 {object} models.RespData "获取用户列表失败返回的响应数据"
// @Router /user/list [get]
// @Security ApiKeyAuth
func ListSysUser(c *gin.Context) {
	var res models.RespData
	var req models.ListAdminQuery
	// 从上下文中获取用户名
	if err := c.ShouldBindQuery(&req); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	users, total, err := models.ListAdmins(req)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	var respUsers []map[string]interface{}
	for _, u := range users {
		record := map[string]interface{}{
			"id":         u.ID,
			"username":   u.Username,
			"role":       u.Role,
			"nickname":   u.Nickname,
			"status":     u.Status,
			"created_at": u.CreatedAt,
			"updated_at": u.UpdatedAt,
		}
		respUsers = append(respUsers, record)
	}
	res.Code = models.ErrCodeSuccess
	res.Data = respUsers
	res.Total = int(total)
	res.Msg = "success"
	c.JSON(http.StatusOK, &res)
}

func LogOut(c *gin.Context) {
	var resp models.RespData
	resp.Code = models.ErrCodeSuccess
	resp.Msg = "success"
	c.JSON(http.StatusOK, resp)
	return
}

// BindUserRole 绑定用户角色
// @Summary 绑定用户角色
// @Description 根据用户ID和角色绑定用户角色
// @Tags 用户管理
// @Accept application/json
// @Produce application/json
// @Param req body models.BindUserRoleReq true "绑定用户角色请求参数"
// @Success 200 {object} models.RespData "操作成功返回的响应数据"
// @Failure 400 {object} models.RespData "参数错误或绑定失败返回的响应数据"
// @Router /user/bind-role [post]
func BindUserRole(c *gin.Context) {
	var req models.BindUserRoleReq
	var res models.RespData
	if err := c.ShouldBindJSON(&req); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusBadRequest, &res)
		return
	}
	if err := models.BindRoleUser(req); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusBadRequest, &res)
		return
	}
	res.Code = models.ErrCodeSuccess
	res.Msg = "success"
	c.JSON(http.StatusOK, &res)
	return
}

// GetUserRole 获取用户角色
// @Summary 获取用户角色
// @Description 根据用户ID获取用户的角色信息
// @Tags 用户管理
// @Accept application/json
// @Produce application/json
// @Param req body models.IdReq true "用户ID请求参数"
// @Success 200 {object} models.RespData "操作成功返回的响应数据"
// @Failure 400 {object} models.RespData "参数错误返回的响应数据"
// @Failure 500 {object} models.RespData "获取角色失败返回的响应数据"
// @Router /user/roles [get]
func GetUserRole(c *gin.Context) {
	var res models.RespData
	var query models.IdReq
	if err := c.ShouldBind(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusBadRequest, &res)
		return
	}
	// 查询用户角色
	roles, err := models.RoleByUid(uint64(query.ID))
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = "获取角色失败"
		c.JSON(http.StatusInternalServerError, &res)
		return
	}
	res.Code = models.ErrCodeSuccess
	res.Data = roles
	c.JSON(http.StatusOK, &res)
}

// GetUserInfo 获取用户信息
// @Summary 获取用户信息
// @Description 根据用户ID获取用户详细信息
// @Tags 用户管理
// @Accept application/json
// @Produce application/json
// @Param req body models.IdReq true "用户ID请求参数"
// @Success 200 {object} models.RespData "操作成功返回的响应数据"
// @Failure 400 {object} models.RespData "参数错误返回的响应数据"
// @Failure 500 {object} models.RespData "获取用户信息失败返回的响应数据"
// @Router /user/info [get]
func GetUserInfo(c *gin.Context) {
	var res models.RespData
	var query models.IdReq
	if err := c.ShouldBind(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusBadRequest, &res)
		return
	}
	user, err := models.AcctInfoByID(uint64(query.ID))
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = "获取用户信息失败"
		c.JSON(http.StatusInternalServerError, &res)
		return
	}
	res.Code = models.ErrCodeSuccess
	res.Data = user
	c.JSON(http.StatusOK, &res)
}

// AddUser 添加用户
// @Summary 添加用户
// @Description 添加一个新的用户
// @Tags 用户管理
// @Accept application/json
// @Produce application/json
// @Param req body models.SysUser true "用户信息"
// @Success 200 {object} models.RespData "操作成功返回的响应数据"
// @Failure 400 {object} models.RespData "参数错误或添加失败返回的响应数据"
// @Router /user/add [post]
func AddUser(c *gin.Context) {
	var res models.RespData
	var data models.SysUser
	var req models.CreateSysAcctReq
	if err := c.ShouldBindJSON(&req); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusBadRequest, &res)
		return
	}
	if req.Username == "" {
		res.Code = models.ErrCodeInternal
		res.Msg = "用户名不能为空"
		c.JSON(http.StatusBadRequest, &res)
		return
	}

	if req.Nickname == "" {
		res.Code = models.ErrCodeInternal
		res.Msg = "昵称不能为空"
		c.JSON(http.StatusBadRequest, &res)
		return
	}

	if req.Password == "" {
		res.Code = models.ErrCodeInternal
		res.Msg = "密码不能为空"
		c.JSON(http.StatusBadRequest, &res)
		return
	}

	// 处理密码更新
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = "密码加密失败"
		c.JSON(http.StatusBadRequest, &res)
		return
	}
	req.Password = string(hashedPassword)

	if req.Status != 0 && req.Status != 1 {
		req.Status = 1
	}

	req.Role = 1 // 默认角色为普通管理员
	data.Password = req.Password
	data.Status = req.Status
	data.Role = req.Role
	data.Nickname = req.Nickname
	data.Username = req.Username
	data.Roles = req.Roles
	if err := models.SysAcctCreate(&data); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusBadRequest, &res)
		return
	}
	res.Code = models.ErrCodeSuccess
	res.Msg = "success"
	c.JSON(http.StatusOK, &res)
	return
}
