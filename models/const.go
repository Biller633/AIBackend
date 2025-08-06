package models

const RobotTopic = "RobotTopic"
const RobotChan = "RobotChan"
const RobotRunKey = "RobotRun:"
const RotbotCommand = "RobotCommand"

// 错误码
const (
	ErrCodeSuccess    = iota + 200 //success
	ErrCodeBindGoogle              //绑定google
	ErrCodeInternal                //内部错误
	ErrCodeParam                   //请求参数出错
)
const ErrCodeForbidden = 403 //权限错误

const (
	ErrMsgUserNotExit    = "用户不存在"
	ErrMsgPassword       = "密码错误"
	TipsMsgGetSuccess    = "获取数据成功"
	ErrMsgGetData        = "获取数据错误"
	TipsMsgCreateSuccess = "创建数据成功"
	ErrMsgCreateData     = "创建数据错误"
	ErrMsgSetData        = "设置数据错误"
	TipsMsgSetSuccess    = "设置数据成功"
	ErrMsgDelData        = "删除数据错误"
	TipsMsgDelSuccess    = "删除数据成功"
	ErrInnerMsg          = "服务开小差,稍后重试"
)
const (
	ClaimUserName  = "userName"
	ClaimUserID    = "userID"
	ClaimUserRoles = "userRoles"
)
const (
	LockProject = "LockProject@"
	LockCoupons = "LockCoupons@"
	LockMem     = "LockMem@"
	LockPhase   = "LockPhase@"
)

type AIRobotStatus string

const (
	StatusIdle           AIRobotStatus = "idle"
	StatusRunning        AIRobotStatus = "running"
	StatusError          AIRobotStatus = "error"
	StatusDisabled       AIRobotStatus = "disabled"
	StatusLostConnection AIRobotStatus = "lostConnection"
)

type GameType int8

const (
	GameTypeDezhou GameType = iota + 1 //dezhou
	GameTypeTexas                      //texas
	GameTypeOmaha                      //omaha
)

type GameStrategy int8

const (
	GameStrategyDefault    GameStrategy = iota + 1 //权重最大
	GameStrategyAggressive                         //权重随机
)

const (
	LockAiRobot = "AiRobot@"
)
