package robots

import (
	"aibackend/models"
	"github.com/gin-gonic/gin"
	"net/http"
)

// AiRobotRun 启动AI机器人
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
func AiRobotRun(c *gin.Context) {
	var res models.RespData
	var query models.AiRobotStartReq
	if err := c.ShouldBindJSON(&query); err != nil {
		id, err := models.AiRobotStartOne(query.TableNum)
		if err != nil {
			res.Code = models.ErrCodeInternal
			res.Msg = err.Error()
			c.JSON(http.StatusOK, &res)
			return
		}

		res.Code = models.ErrCodeSuccess
		res.Data = id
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

	err := models.AiRobotStart(query.ID, query.TableNum)
	if err != nil {
		res.Code = models.ErrCodeInternal
		res.Msg = err.Error()
		c.JSON(http.StatusOK, &res)
		return
	}
	res.Code = 200
	c.JSON(http.StatusOK, &res)
	return
}
