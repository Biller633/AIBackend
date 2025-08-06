package users

import (
	"aibackend/models"
	"github.com/gin-gonic/gin"
	"net/http"
)

// RoleList 处理获取角色列表的请求
// @Summary 获取角色列表
// @Description 根据查询参数获取角色列表
// @Tags 角色管理
// @Accept json
// @Produce json
// @Param query query models.RoleListQuery true "查询参数"
// @Success 200 {object} models.RespData "成功返回角色列表"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/user/roleList [get]
func RoleList(c *gin.Context) {
	var query models.RoleListQuery
	var res models.RespData
	if err := c.ShouldBindQuery(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusBadRequest, &res)
		return
	}
	data, count, err := models.RoleList(&query)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusInternalServerError, &res)
		return
	}
	res.Data = data
	res.Total = count
	c.JSON(http.StatusOK, &res)
}

// RoleAdd 处理添加角色的请求
// @Summary 添加角色
// @Description 添加一个新的角色
// @Tags 角色管理
// @Accept json
// @Produce json
// @Param body body models.Role true "角色信息"
// @Success 200 {object} models.RespData "成功添加角色"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/user/roleAdd [POST]
func RoleAdd(c *gin.Context) {
	var role models.Role
	var res models.RespData
	if err := c.ShouldBindJSON(&role); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusBadRequest, &res)
		return
	}
	if err := models.RoleCreate(&role, 0); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusInternalServerError, &res)
		return
	}
	res.Code = models.ErrCodeSuccess
	res.Msg = "角色添加成功"
	c.JSON(http.StatusOK, &res)
}

// RoleDelete 处理删除角色的请求
// @Summary 删除角色
// @Description 根据角色ID删除角色
// @Tags 角色管理
// @Accept json
// @Produce json
// @Param body body models.RoleDelReq true "角色删除请求参数"
// @Success 200 {object} models.RespData "成功删除角色"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/user/roleDelete [POST]
func RoleDelete(c *gin.Context) {
	var res models.RespData
	var role models.RoleDelReq
	if err := c.ShouldBindJSON(&role); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusBadRequest, &res)
		return
	}
	if err := models.RoleDel(int64(role.ID)); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusInternalServerError, &res)
		return
	}
	res.Code = models.ErrCodeSuccess
	res.Msg = "角色删除成功"
	c.JSON(http.StatusOK, &res)
}

// RoleUpdate 处理更新角色的请求
// @Summary 更新角色
// @Description 根据角色ID更新角色信息
// @Tags 角色管理
// @Accept json
// @Produce json
// @Param body body models.Role true "角色信息"
// @Success 200 {object} models.RespData "成功更新角色"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/user/roleUpdate [POST]
func RoleUpdate(c *gin.Context) {
	var res models.RespData
	var role models.Role
	if err := c.ShouldBindJSON(&role); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusBadRequest, &res)
		return
	}
	if err := models.RoleUpdate(&role); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusInternalServerError, &res)
		return
	}
	res.Code = models.ErrCodeSuccess
	res.Msg = "角色更新成功"
	c.JSON(http.StatusOK, &res)
}

// RoleUidDel 处理删除用户角色的请求
// @Summary 删除用户角色
// @Description 根据用户ID和角色删除用户角色绑定
// @Tags 用户角色管理
// @Accept json
// @Produce json
// @Param body body models.RoleUidDelReq true "用户角色删除请求参数"
// @Success 200 {object} models.RespData "成功删除用户角色"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/user/roleUidDel [POST]
func RoleUidDel(c *gin.Context) {
	var res models.RespData
	var role models.RoleUidDelReq
	if err := c.ShouldBindJSON(&role); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusBadRequest, &res)
		return
	}
	if err := models.RoleUidDel(role.Uid, role.Role); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusInternalServerError, &res)
		return
	}
	res.Code = models.ErrCodeSuccess
	res.Msg = "角色删除成功"
	c.JSON(http.StatusOK, &res)
}
