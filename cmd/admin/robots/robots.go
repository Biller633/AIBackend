package robots

import (
	"aibackend/models"
	"github.com/gin-gonic/gin"
	"net/http"
)

// AiRobotList 获取AI机器人列表
// @Summary 获取AI机器人列表
// @Description 根据查询参数获取AI机器人列表
// @Tags AI机器人管理
// @Accept json
// @Produce json
// @Param query query models.AiRobotListReq true "查询参数"
// @Success 200 {object} models.RespData "成功返回AI机器人列表"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/ai/robotList [get]
func AiRobotList(c *gin.Context) {
	var res models.RespData
	var query models.AiRobotListReq
	if err := c.ShouldBindQuery(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	data, count, err := models.AiRobotList(query)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Code = models.ErrCodeSuccess
	res.Data = data
	res.Total = count
	c.JSON(http.StatusOK, &res)
}

// AiRobotCreate 创建AI机器人
// @Summary 创建AI机器人
// @Description 根据请求参数创建一个新的AI机器人
// @Tags AI机器人管理
// @Accept json
// @Produce json
// @Param query body models.RobotCreateReq true "创建机器人请求参数"
// @Success 200 {object} models.RespData "成功返回创建结果"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/ai/robotCreate [post]
func AiRobotCreate(c *gin.Context) {
	var res models.RespData
	var query models.RobotCreateReq
	if err := c.ShouldBindJSON(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	err := models.AiRobotCreate(&query)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Code = 200
	c.JSON(http.StatusOK, &res)
}

// AiRobotUpdate 更新AI机器人信息
// @Summary 更新AI机器人信息
// @Description 根据请求参数更新AI机器人信息
// @Tags AI机器人管理
// @Accept json
// @Produce json
// @Param query body models.RobotUpdateReq true "更新机器人请求参数"
// @Success 200 {object} models.RespData "成功返回更新结果"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/ai/robotUpdate [put]
func AiRobotUpdate(c *gin.Context) {
	var res models.RespData
	var query models.RobotUpdateReq
	if err := c.ShouldBindJSON(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	err := models.AiRobotUpdate(&query)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Code = 200
	c.JSON(http.StatusOK, &res)
}

// AiRobotDelete 删除AI机器人
// @Summary 删除AI机器人
// @Description 根据请求参数删除指定的AI机器人
// @Tags AI机器人管理
// @Accept json
// @Produce json
// @Param query body models.IdReq true "删除机器人请求参数"
// @Success 200 {object} models.RespData "成功返回删除结果"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/ai/robotDelete [delete]
func AiRobotDelete(c *gin.Context) {
	var res models.RespData
	var query models.IdReq
	if err := c.ShouldBindJSON(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	err := models.AiRobotDel(query.ID)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Code = 200
	c.JSON(http.StatusOK, &res)
}

// AiRobotGet 获取指定ID的AI机器人
// @Summary 获取指定ID的AI机器人
// @Description 根据机器人ID获取机器人信息
// @Tags AI机器人管理
// @Accept json
// @Produce json
// @Param query body models.IdReq true "机器人ID请求参数"
// @Success 200 {object} models.RespData "成功返回机器人信息"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/ai/robotGet [post]
func AiRobotGet(c *gin.Context) {
	var res models.RespData
	var query models.IdReq
	if err := c.ShouldBindJSON(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	data, err := models.AiRobotGet(query.ID)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Data = data
	c.JSON(http.StatusOK, &res)
}

// AiRobotGetByName 获取指定名称的AI机器人
// @Summary 获取指定名称的AI机器人
// @Description 根据机器人名称获取机器人信息
// @Tags AI机器人管理
// @Accept json
// @Produce json
// @Param query body models.AiRobotListReq true "机器人名称请求参数"
// @Success 200 {object} models.RespData "成功返回机器人信息"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/ai/robotGetByName [post]
func AiRobotGetByName(c *gin.Context) {
	var res models.RespData
	var query models.AiRobotListReq
	if err := c.ShouldBindJSON(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	data, err := models.AiRobotGetByName(query.Name)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Data = data
	c.JSON(http.StatusOK, &res)
}

// AiRobotStop 停止AI机器人
// @Summary 停止AI机器人
// @Description 根据机器人ID停止运行中的机器人
// @Tags AI机器人管理
// @Accept json
// @Produce json
// @Param query body models.IdReq true "机器人ID请求参数"
// @Success 200 {object} models.RespData "成功返回停止结果"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/ai/robotStop [post]
func AiRobotStop(c *gin.Context) {
	var res models.RespData
	var query models.IdReq
	if err := c.ShouldBindJSON(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	err := models.AiRobotStop(query.ID)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Code = 200
	c.JSON(http.StatusOK, &res)
}

// AiRobotStart 启动AI机器人
// @Summary 启动AI机器人
// @Description 根据机器人ID启动机器人
// @Tags AI机器人管理
// @Accept json
// @Produce json
// @Param query body models.IdReq true "机器人ID请求参数"
// @Success 200 {object} models.RespData "成功返回启动结果"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/ai/robotStart [post]
func AiRobotStart(c *gin.Context) {
	var res models.RespData
	var query models.AiRobotStartReq
	if err := c.ShouldBindJSON(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	if query.ID == 0 {
		res.Code = models.ErrCodeParam
		res.Msg = "机器人ID不能为空"
		c.JSON(http.StatusOK, &res)
		return
	}

	if query.TableNum == "" {
		res.Code = models.ErrCodeParam
		res.Msg = "桌号不能为空"
		c.JSON(http.StatusOK, &res)
		return
	}
	err := models.AiRobotStartTable(query.ID, query.TableNum)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Code = 200
	c.JSON(http.StatusOK, &res)
}

// AiRobotDisable 禁用AI机器人
// @Summary 禁用AI机器人
// @Description 根据机器人ID禁用机器人
// @Tags AI机器人管理
// @Accept json
// @Produce json
// @Param query body models.IdReq true "机器人ID请求参数"
// @Success 200 {object} models.RespData "成功返回禁用结果"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/ai/robotDisable [post]
func AiRobotDisable(c *gin.Context) {
	var res models.RespData
	var query models.IdReq
	if err := c.ShouldBindJSON(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	err := models.AiRobotDisable(query.ID)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Code = 200
	c.JSON(http.StatusOK, &res)
}

// AiRobotEnable 启用AI机器人
// @Summary 启用AI机器人
// @Description 根据机器人ID启用机器人
// @Tags AI机器人管理
// @Accept json
// @Produce json
// @Param query body models.IdReq true "机器人ID请求参数"
// @Success 200 {object} models.RespData "成功返回启用结果"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/ai/robotEnable [post]
func AiRobotEnable(c *gin.Context) {
	var res models.RespData
	var query models.IdReq
	if err := c.ShouldBindJSON(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	err := models.AiRobotEnable(query.ID)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Code = 200
	c.JSON(http.StatusOK, &res)
}

// AiRobotDashboard 获取AI机器人仪表盘数据
// @Summary 获取AI机器人仪表盘数据
// @Description 获取AI机器人仪表盘数据
// @Tags AI机器人管理
// @Accept json
// @Produce json
// @Success 200 {object} models.RespData "成功返回仪表盘数据"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/ai/robotDashboard [get]
func AiRobotDashboard(c *gin.Context) {
	var res models.RespData
	data, err := models.AiRobotDashboard()
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Code = models.ErrCodeSuccess
	res.Data = data
	c.JSON(http.StatusOK, &res)
}

// AiRobotBalance 获取AI机器人余额
// @Summary 获取AI机器人余额
// @Description 获取AI机器人余额
// @Tags AI机器人管理
// @Accept json
// @Produce json
// @Success 200 {object} models.RespData "成功返回AI机器人余额"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/ai/robotBalance [get]
func AiRobotBalance(c *gin.Context) {
	var res models.RespData
	var query models.IdReq
	if err := c.ShouldBindQuery(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	data, err := models.AiRobotBalance(query.ID)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Code = models.ErrCodeSuccess
	res.Data = data
	c.JSON(http.StatusOK, &res)
}

// AiRobotOnline 设置机器人上线
// @Summary 设置机器人上线
// @Description 设置机器人上线状态
// @Tags AI机器人管理
// @Accept json
// @Produce json
// @Param query body models.IdReq true "机器人ID请求参数"
// @Success 200 {object} models.RespData "成功返回上线结果"
// @Failure 400 {object} models.RespData "请求参数绑定错误"
// @Failure 500 {object} models.RespData "服务器内部错误"
// @Router /v1/ai/robotOnline [post]
func AiRobotOnline(c *gin.Context) {
	var res models.RespData
	var query models.IdReq
	if err := c.ShouldBindJSON(&query); err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	err := models.AiRobotOnline(query.ID)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Code = 200
	c.JSON(http.StatusOK, &res)
}

// CreateNewAccount

func CreateNewAccount(c *gin.Context) {
	var res models.RespData
	data, err := models.CreateNewAccount()
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Code = 200
	res.Data = data
	c.JSON(http.StatusOK, &res)
	return
}
