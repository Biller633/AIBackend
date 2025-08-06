package protocol

// 登录模块
const (
	LOGON_MAIN = 1 // 登录模块
)

// 消息ID
const (
	SUB_REQ_LOGON        = 100 // 登录请求
	SUB_REP_LOGON_RESULT = 100 // 登录返回

	SUB_REQ_REGISTER        = 2   // 注册请求
	SUB_REP_REGISTER_RESULT = 101 // 注册返回
)

//---------------------

// 大厅模块
const (
	LOBBY_MAIN = 101 // 大厅模块
)

// 大厅消息ID
const (
	LogonReq_CMD = 1 // 大厅登陆请求
	LogonRsp_CMD = 2 // 大厅登陆返回
)

// ----------------------------

// 俱乐部模块
const (
	CLUB_MAIN = 263 // 俱乐部模块
)

// 俱乐部消息ID
const (
	ClubSLogOnReq_CMD  = 2 // 俱乐部登录请求
	ClubSLogOnResp_CMD = 3 // 俱乐部登录返回

	ClubSOpenTableReq_CMD  = 78 // 俱乐部开桌请求
	ClubSOpenTableResp_CMD = 79 // 俱乐部开桌返回

	ClubSGetTableListReq_CMD  = 84 // 俱乐部获取桌子列表请求
	ClubSGetTableListResp_CMD = 85 // 俱乐部获取桌子列表返回
	ClubSTableInfoNotify_CMD  = 86 // 俱乐部牌桌信息变化通知
)

// ----------------------------

// 德州扑克游戏模块
const (
	DEZHOU_MAIN = 231 // 德州扑克游戏模块
)

// 德州扑克消息ID
const (
	ClubDeZhouLogOnReq_CMD          = 2  // 德州扑克登录请求
	ClubDeZhouLogOnRsp_CMD          = 3  // 德州扑克登录返回
	ClubDeZhouUserSitDownNotify_CMD = 4  // 有玩家坐下通知
	ClubDeZhouSitDownReq_CMD        = 16 // 德州扑克坐下请求
	ClubDeZhouGoldNotify_CMD        = 34 // 金币变化通知
	ClubDeZhouOverViewReq_CMD       = 44 // 德州扑克牌桌总览请求
	ClubDeZhouOverViewRsp_CMD       = 45 // 德州扑克牌桌总览返回
	ClubDeZhouTakeInReq_CMD         = 19 // 德州扑克买入请求
	ClubDeZhoTakeInRsp_CMD          = 20 // 德州扑克买入返回
	ClubDeZhouOperationNotify_CMD   = 7  // 德州扑克获取操作权
	ClubDeZhouOperationRsp_CMD      = 9  // 德州扑克操作返回
	ClubDeZhouGameStartNotify_CMD   = 6  // 德州扑克游戏开始
	ClubDeZhouOpReq_CMD             = 8  // 德州扑克操作请求
)
