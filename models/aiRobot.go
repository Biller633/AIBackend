package models

import (
	"aibackend/cmd/admin/push"
	"aibackend/common/cache"
	"aibackend/common/ds"
	"aibackend/common/logger"
	"aibackend/common/protocol"
	"aibackend/common/queue"
	client "aibackend/common/socket"
	"aibackend/common/utils"
	"aibackend/conf"
	"aibackend/pb"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/nsqio/go-nsq"
	_ "github.com/nsqio/go-nsq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const AiRobotTbl = "ai_robots"

type AiRobot struct {
	ModelHead
	Name               string        `gorm:"unique" json:"name"`
	RobotID            string        `gorm:"not null;comment:'机器人ID'" binding:"required" zh:"机器人ID" json:"robotID"`                                                      //机器人ID
	GameType           GameType      `gorm:"not null;default:1" comment:"机器人类型,默认1, 1德州,2奥马哈,3短牌" json:"gameType"`                                                       //机器人类型
	Strategy           GameStrategy  `gorm:"not null;default:1" comment:"游戏风格,默认1, 1权重最大,2权重随机" json:"strategy"`                                                         //游戏策略
	AggressionFactor   float64       `gorm:"not null;default:1.0" comment:"攻击因子,默认1.0, 1最大攻击,0随机攻击" json:"aggressionFactor"`                                             //攻击因子
	ConservatismFactor float64       `gorm:"not null;default:1.0" comment:"保守因子,默认1.0, 1最大保守,0随机保守" json:"conservatismFactor"`                                           //保守因子
	BluffingFactor     float64       `gorm:"not null;default:0.5" comment:"虚张声势因子,默认0.5, 1最大虚张声势,0随机虚张声势" json:"bluffingFactor"`                                         //虚张声势因子
	Status             AIRobotStatus `gorm:"not null;default:'idle';comment:'机器人状态,默认idle, idle空闲, running运行中, disabled禁用'" binding:"required" zh:"机器人状态" json:"status"` //机器人状态
	InstanceID         string        `gorm:"not null;comment:'分布式部署时机器人运行所在的机器id,'" binding:"required" zh:"机器人实例服务器id" json:"instanceID"`                                //instanceID
	Heartbeat          JSONTime      `gorm:"comment:'心跳时间'" json:"heartbeat"`                                                                                            //心跳时间
	WorkID             string        `gorm:"comment:'机器人运行协程id'" json:"workID"`                                                                                          //工作ID
	UserAccount        string        `gorm:"unique;comment:'机器人账号'" json:"userAccount"`                                                                                  //机器人账号
	Password           string        `gorm:"comment:'机器人密码'" json:"password"`                                                                                            //机器人密码
	Remark             string        `gorm:"comment:'备注'" json:"remark"`                                                                                                 //备注
	Balance            float64       `gorm:"default:0;comment:'离桌余额'" json:"balance"`                                                                                    //离桌余额
	TotalMatches       int64         `gorm:"default:0;comment:'机器人游戏总结次数'" json:"totalMatches"`                                                                          //机器人游戏总结次数
	WinCount           int64         `gorm:"default:0;comment:'机器人游戏总结胜利次数'" json:"winCount"`                                                                            //机器人游戏总结胜利次数
	LossCount          int64         `gorm:"default:0;comment:'机器人游戏总结失败次数'" json:"lossCount"`                                                                           //机器人游戏总结失败次数
	WinRate            float64       `gorm:"default:0;comment:'机器人游戏总结胜率'" json:"winRate"`                                                                               //机器人游戏总结胜率
	DrawCount          int64         `gorm:"default:0;comment:'机器人游戏总结平局次数'" json:"drawCount"`                                                                           //机器人游戏总结平局次数
	UserBalance        float64       `gorm:"default:0;comment:'机器人游戏总结用户余额'" json:"userBalance"`                                                                         //机器人游戏总结用户余额
	TableNum           string        `gorm:"default:'';comment:'机器人所在桌号'" json:"tableNum"`                                                                               //机器人所在桌号
}

type RobotCreateReq struct {
	Name               string       `json:"name" binding:"required"`
	GameType           GameType     `json:"gameType" binding:"required"`
	Strategy           GameStrategy `json:"strategy" binding:"required"`
	AggressionFactor   float64      `json:"aggressionFactor" binding:"required"`   //攻击因子
	ConservatismFactor float64      `json:"conservatismFactor" binding:"required"` //保守因子
	BluffingFactor     float64      `json:"bluffingFactor" binding:"required"`     //虚张声势因子
	UserAccount        string       `json:"userAccount" binding:"required"`
	Password           string       `json:"password" binding:"required"`
	Remark             string       `json:"remark"`
	Balance            float64      `json:"balance"` //离桌余额
}

type TableInfo struct {
	IsGameing       int            `json:"isGameing"`
	NPreAnte        int            `json:"nPreAnte"`
	NUseTime        int            `json:"nUseTime"`
	NClubId         int            `json:"nClubId"`
	IsIPLimit       bool           `json:"isIPLimit"`
	NSmallBlind     int            `json:"nSmallBlind"`
	NInsureMode     int            `json:"nInsureMode"`
	NOpentime       int64          `json:"nOpentime"`
	IsAOF           bool           `json:"isAOF"`
	NBigBlind       int            `json:"nBigBlind"`
	NCapacity       int            `json:"nCapacity"`
	STableId        string         `json:"sTableId"`
	NLiveUserID     int            `json:"nLiveUserID"`
	NSittedList     map[string]any `json:"nSittedList"`
	IsForceBlind    bool           `json:"isForceBlind"`
	IsGPSLimit      bool           `json:"isGPSLimit"`
	NGoldType       int            `json:"nGoldType"`
	NGameId         int            `json:"nGameId"`
	NTableIndex     int            `json:"nTableIndex"`
	IsOnlyPlayByIOS bool           `json:"isOnlyPlayByIOS"`
	NKeepTime       int            `json:"nKeepTime"`
	NTableStatus    int            `json:"nTableStatus"`
	NNowCnt         int            `json:"nNowCnt"`
	STableName      string         `json:"sTableName"`
}

func AiRobotCreate(query *RobotCreateReq) error {
	u := uuid.New()
	robotID := strings.ReplaceAll(u.String(), "-", "")
	tx := ds.DB.Begin()
	var robot AiRobot
	robot.Name = query.Name
	robot.Status = StatusIdle
	robot.InstanceID = ""
	robot.WorkID = ""
	robot.Heartbeat = JSONTime{}
	robot.RobotID = robotID
	if query.GameType < 1 || query.GameType > 3 {
		tx.Rollback()
		return errors.New("游戏类型不合法,只能是1-3")
	}
	robot.GameType = query.GameType
	robot.Strategy = query.Strategy
	robot.AggressionFactor = query.AggressionFactor
	robot.ConservatismFactor = query.ConservatismFactor
	robot.BluffingFactor = query.BluffingFactor

	if query.UserAccount == "" {
		tx.Rollback()
		return errors.New("机器人账号不能为空")
	}
	robot.UserAccount = query.UserAccount
	robot.Password = query.Password
	robot.Balance = query.Balance
	if query.Password == "" {
		tx.Rollback()
		return errors.New("机器人密码不能为空")
	}

	if err := tx.Table(AiRobotTbl).Create(&robot).Error; err != nil {
		logger.Error("创建机器人失败", err)
		tx.Rollback()
		return err
	}

	conn, err := grpc.Dial(conf.GlobalCfg.CommonCfg.AirobotRpc.Server, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer func(conn *grpc.ClientConn) {
		err := conn.Close()
		if err != nil {
			log.Fatalf("关闭连接失败: %v", err)
		} else {
			fmt.Println("连接已关闭")
		}
	}(conn)

	serviceClient := pb.NewAiBotServiceClient(conn)

	// 初始化机器人
	initReq := &pb.AiBotInitializeRequest{
		BotId:            robot.RobotID,
		ActionSampleType: pb.ActionSampleTypeEnum_max,
		NumSimulations:   1000,
		AiBotStyle: &pb.AiBotStyle{
			AggressionFactor:   1.0,
			ConservatismFactor: 1.0,
			BluffingFactor:     0.5,
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	initResp, err := serviceClient.InitializeAiBot(ctx, initReq)
	if err != nil {
		logger.Error("初始化机器人失败", err)
		tx.Rollback()
		return fmt.Errorf("初始化机器人失败: %v", err)
	}
	if initResp.GetBotId() != robot.RobotID {
		logger.Error("初始化机器人失败,返回的机器人ID不匹配", initResp.GetBotId(), robot.RobotID)
		tx.Rollback()
		return errors.New("初始化机器人失败,返回的机器人ID不匹配")
	}

	tx.Commit()
	logger.Info("创建机器人成功:", robot.Name, "ID:", robot.ID)
	txMsg := &queue.TxMsg{}
	txMsg.Uid = robot.ID
	txMsg.TxType = 1
	err = push.PushNsq(txMsg, RobotTopic)
	if err != nil {
		logger.Info(err.Error())
		cache.RedisLock.Del(RobotRunKey + strconv.FormatInt(int64(robot.ID), 10))
		return err
	}
	return nil
}
func AiRobotUpdateStatus(id int64, status AIRobotStatus) error {
	db := ds.DB
	var robot AiRobot
	if err := db.Table(AiRobotTbl).Where("id=?", id).First(&robot).Error; err != nil {
		return err
	}
	robot.Status = status
	if err := db.Table(AiRobotTbl).Save(&robot).Error; err != nil {
		return err
	}
	return nil
}

func AiRobotUpdateHeartbeat(id int64, heartbeat JSONTime) error {
	db := ds.DB
	var robot AiRobot
	if err := db.Table(AiRobotTbl).Where("id=?", id).First(&robot).Error; err != nil {
		return err
	}
	robot.Heartbeat = heartbeat
	if err := db.Table(AiRobotTbl).Save(&robot).Error; err != nil {
		return err
	}
	return nil
}

type RobotUpdateReq struct {
	Name               string       `json:"name"`
	ID                 int64        `json:"id"`
	Status             string       `json:"status"`
	InstanceID         string       `json:"instanceID"`
	WorkID             string       `json:"workID"`
	GameType           GameType     `json:"gameType"`
	Strategy           GameStrategy `json:"strategy"`           //游戏策略
	AggressionFactor   float64      `json:"aggressionFactor"`   //攻击因子
	ConservatismFactor float64      `json:"conservatismFactor"` //保守因子
	BluffingFactor     float64      `json:"bluffingFactor"`     //虚张声势因子
	UserAccount        string       `json:"userAccount" binding:"required"`
	Password           string       `json:"password" binding:"required"`
	Remark             string       `json:"remark"`
	Balance            float64      `json:"balance"` //离桌余额
}

func AiRobotUpdate(data *RobotUpdateReq) error {
	db := ds.DB
	var robot AiRobot
	logger.Info("更新机器人数据:", data.Status)
	if err := db.Table(AiRobotTbl).Where("id=?", data.ID).First(&robot).Error; err != nil {
		return errors.New("机器人不存在")
	}
	//if robot.Status == StatusRunning {
	//	return errors.New("机器人正在运行,无法修改,请先停止再修改")
	//}
	if data.GameType > 1 && data.GameType < 3 {
		robot.GameType = data.GameType
	}

	if data.Strategy > 0 && data.Strategy < 3 {
		robot.Strategy = data.Strategy
	}

	if data.AggressionFactor > 0 {
		robot.AggressionFactor = data.AggressionFactor
	}
	if data.ConservatismFactor > 0 {
		robot.ConservatismFactor = data.ConservatismFactor
	}
	if data.BluffingFactor > 0 {
		robot.BluffingFactor = data.BluffingFactor
	}

	if data.UserAccount != "" {
		//if len(data.UserAccount) < 3 || len(data.UserAccount) > 20 {
		//	return errors.New("机器人账号长度必须在3-20之间")
		//}
		robot.UserAccount = data.UserAccount
	}

	if data.Password != "" {
		robot.Password = data.Password
	}

	if data.Remark != "" {
		robot.Remark = data.Remark
	}

	if data.Balance > 0 {
		robot.Balance = data.Balance
	}

	if data.Name != "" {
		robot.Name = data.Name
	}
	if data.InstanceID != "" {
		robot.InstanceID = data.InstanceID
	}
	if data.WorkID != "" {
		robot.WorkID = data.WorkID
	}
	if data.Status != "" {
		if data.Status != string(StatusIdle) && data.Status != string(StatusRunning) && data.Status != string(StatusDisabled) {
			return errors.New("状态不合法")
		}
		robot.Status = AIRobotStatus(data.Status)
	} else {
		robot.Status = StatusIdle
	}
	logger.Info("更新机器人状态:", robot.Status)
	if err := db.Table(AiRobotTbl).Save(&robot).Error; err != nil {
		return err
	}
	return nil
}

func AiRobotDel(id int64) error {
	db := ds.DB
	var robot AiRobot
	if err := db.Table(AiRobotTbl).Where("id=?", id).First(&robot).Error; err != nil {
		return err
	}
	if robot.Status == StatusRunning {
		return errors.New("机器人正在运行,无法删除,请先停止再删除")
	}
	if err := db.Table(AiRobotTbl).Delete(&robot).Error; err != nil {
		return err
	}
	return nil
}

type AiRobotListReq struct {
	PageQuery
	Name       string `form:"name"`
	Status     string `form:"status"`
	InstanceID string `form:"instanceID"`
}

func AiRobotList(query AiRobotListReq) ([]AiRobot, int, error) {
	offset, limit, err := query.GetOffset()
	if err != nil {
		return nil, 0, err
	}
	db := ds.ReadDB
	count := 0
	var data []AiRobot
	db = db.Table(AiRobotTbl)
	if query.Name != "" {
		db = db.Where("name like ?", "%"+query.Name+"%")
	}
	if query.InstanceID != "" {
		db = db.Where("instance_id like ?", "%"+query.InstanceID+"%")
	}
	if query.Status != "" {
		db = db.Where("status=?", query.Status)
	}
	if err := db.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Offset(offset).Limit(limit).Find(&data).Error; err != nil {
		return nil, 0, err
	}
	return data, count, nil
}

func GetAllRobot() []AiRobot {
	db := ds.ReadDB
	var data []AiRobot
	if err := db.Table(AiRobotTbl).Find(&data).Error; err != nil {
		logger.Error("获取所有机器人失败:", err)
		return nil
	}
	return data

}

func AiRobotGet(id int64) (*AiRobot, error) {
	db := ds.ReadDB
	var data AiRobot
	if err := db.Table(AiRobotTbl).Where("id=?", id).Find(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func AiRobotGetByName(name string) (*AiRobot, error) {
	db := ds.ReadDB
	var data AiRobot
	if err := db.Table(AiRobotTbl).Where("name=?", name).Find(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func AiRobotStop(id int64) error {
	db := ds.DB
	var robot AiRobot
	if err := db.Table(AiRobotTbl).Where("id=?", id).First(&robot).Error; err != nil {
		return err
	}
	if robot.Status == StatusIdle {
		return errors.New("机器人已经停止")
	}

	txMsg := &queue.TxMsg{}
	txMsg.Uid = robot.ID
	txMsg.TxType = 2
	err := push.PushNsq(txMsg, RobotTopic)
	if err != nil {
		return err
	}
	return nil
}

type AiRobotStartReq struct {
	ID       int64  `json:"id" binding:"required"`
	TableNum string `json:"tableNum" binding:"required"` //桌号
}

func AiRobotStartTable(id int64, tableNum string) error {
	// 检查机器人是否存在
	robot, err := AiRobotGet(id)
	if err != nil {
		return fmt.Errorf("获取机器人失败: %v", err)
	}
	if robot == nil {
		return errors.New("机器人不存在")
	}

	// 检查机器人状态
	if robot.Status == StatusRunning {
		return errors.New("机器人已经在在游戏中,如需重新上桌，请先停止机器人")
	}

	if robot.Status != StatusIdle {
		return errors.New("机器人状态不正确,只能在空闲状态下启动")
	}
	txMsg := &queue.TxMsg{}
	txMsg.Uid = robot.ID
	txMsg.TxType = 1
	txMsg.TableNum = tableNum
	err = push.PushNsq(txMsg, RotbotCommand)
	fmt.Printf("推送消息到队列,机器人ID: %d, 桌号: %s, TxType:%d\n", robot.ID, tableNum, txMsg.TxType)
	if err != nil {
		logger.Error("推送消息失败", err)
		return err
	}

	return nil

}

func AiRobotStart(id int64, tableNum string) error {
	db := ds.DB
	var robot AiRobot
	if err := db.Table(AiRobotTbl).Where("id=?", id).First(&robot).Error; err != nil {
		return err
	}

	_, err := cache.RedisLock.Get(RobotRunKey + strconv.FormatInt(id, 10))
	if err == nil {
		return errors.New("机器人已经运行")
	}
	//如果是禁用状态,则不允许再次运行
	if robot.Status == StatusDisabled {
		return errors.New("机器人已经禁用")
	}
	if robot.Status == StatusRunning {
		return errors.New("机器人已经运行")
	}
	cache.RedisLock.Set(RobotRunKey+strconv.FormatInt(id, 10), "1", 10)

	//robot.Status = StatusRunning
	txMsg := &queue.TxMsg{}
	txMsg.Uid = robot.ID
	txMsg.TxType = 1
	txMsg.TableNum = tableNum
	err = push.PushNsq(txMsg, RobotTopic)
	if err != nil {
		logger.Info(err.Error())
		cache.RedisLock.Del(RobotRunKey + strconv.FormatInt(id, 10))
		return err
	}
	//if err := db.Table(AiRobotTbl).Save(&robot).Error; err != nil {
	//	return err
	//}
	return nil
}

func AiRobotStartOne(tableNum string) (int64, error) {
	db := ds.DB
	var data []AiRobot
	db = db.Table(AiRobotTbl)
	db = db.Where("status=?", StatusIdle)
	if err := db.Offset(0).Limit(10).Find(&data).Error; err != nil {
		return 0, err
	}
	for _, item := range data {
		_, err := cache.RedisLock.Get(RobotRunKey + strconv.FormatInt(int64(item.ID), 10))
		if err == nil {
			continue
		} else {
			err := AiRobotStart(int64(item.ID), tableNum)
			if err != nil {
				return 0, err
			} else {
				return int64(item.ID), nil
			}
		}
	}
	return 0, nil
}

func AiRobotDisable(id int64) error {
	db := ds.DB
	var robot AiRobot
	if err := db.Table(AiRobotTbl).Where("id=?", id).First(&robot).Error; err != nil {
		return err
	}
	if robot.Status == StatusDisabled {
		return errors.New("机器人已经禁用")
	}
	robot.Status = StatusDisabled
	if err := db.Table(AiRobotTbl).Save(&robot).Error; err != nil {
		return err
	}
	return nil
}

func AiRobotEnable(id int64) error {
	db := ds.DB
	var robot AiRobot
	if err := db.Table(AiRobotTbl).Where("id=?", id).First(&robot).Error; err != nil {
		return err
	}
	if robot.Status != StatusDisabled {
		return errors.New("机器人已经启用")
	}
	robot.Status = StatusIdle
	if err := db.Table(AiRobotTbl).Save(&robot).Error; err != nil {
		return err
	}
	return nil
}

func RobotFindById(id int64) (*AiRobot, error) {
	db := ds.ReadDB
	var robot AiRobot
	if err := db.Table(AiRobotTbl).Where("id=?", id).First(&robot).Error; err != nil {
		return nil, err
	}
	return &robot, nil

}

var (
	taskWorkers = make(map[string]chan bool) // key 用 work_id
	workMap     = make(map[uint64]string)    // task.ID -> work_id
	lock        = sync.Mutex{}
)

func StartTaskWorker(robot *AiRobot) {
	memLock := LockAiRobot + strconv.FormatInt(int64(robot.ID), 10)
	_, err := cache.RedisLock.TryLock(memLock, fmt.Sprintf("%v", time.Now().UnixNano()))
	if err != nil {
		logger.Info("获取锁失败", err)
		return
	}
	defer func(RedisLock *cache.Lock, key string) {
		err := RedisLock.Unlock(key)
		if err != nil {
			logger.Error("解锁失败", err)
		}
	}(cache.RedisLock, memLock)

	// 👇 使用时间戳作为 work_id
	workID := strconv.FormatInt(time.Now().UnixNano(), 10)
	stopChan := make(chan bool)

	robot.WorkID = workID
	workMap[robot.ID] = workID
	taskWorkers[workID] = stopChan
	var req RobotUpdateReq
	req.ID = int64(robot.ID)
	req.WorkID = workID
	req.InstanceID, _ = os.Hostname()
	err = AiRobotUpdate(&req)
	if err != nil {
		return
	}
	err = AiRobotUpdateStatus(int64(robot.ID), StatusRunning)
	if err != nil {
		return
	}
	go func(task *AiRobot, ch chan bool) {
		fmt.Printf("Start task %d (work_id: %s)\n", task.ID, task.WorkID)
		logger.Info(conf.GlobalCfg.CommonCfg.AirobotRpc.Server)
		conn, err := grpc.Dial(conf.GlobalCfg.CommonCfg.AirobotRpc.Server, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Fatalf("连接失败: %v", err)
		}
		defer func(conn *grpc.ClientConn) {
			err := conn.Close()
			if err != nil {
				logger.Info("关闭连接失败: %v", err)
			} else {
				logger.Info("连接已关闭")
			}
		}(conn)
		serviceClient := pb.NewAiBotServiceClient(conn)
		for {
			select {
			case <-ch:
				logger.Infof("Task %d stopped\n", task.ID)
				fmt.Printf("Stopping task %d...\n", task.ID)
				err := AiRobotUpdateStatus(int64(task.ID), StatusIdle)
				if err != nil {
					logger.Info("Stop task update status err:", err)
				}
				// 停止任务时，尝试更新状态
				logger.Infof("stop done")
				return
			default:
				fmt.Printf("Running task %d...\n", task.ID)
				err = StartRun(task, serviceClient)
				if err != nil {
					cache.RedisLock.Del(RobotRunKey + strconv.FormatInt(int64(task.ID), 10))
					logger.Info(err.Error())
					return
				}
				time.Sleep(5 * time.Second)
			}
		}
	}(robot, stopChan)
}

func StopTaskWorker(robot *AiRobot) error {
	lock.Lock()
	defer lock.Unlock()
	var req RobotUpdateReq
	req.Status = string(StatusIdle)
	req.ID = int64(robot.ID)
	req.WorkID = ""
	req.InstanceID = ""
	workID, ok := workMap[robot.ID]
	if !ok {
		if robot.Status == StatusRunning {
			err := AiRobotUpdate(&req)
			if err != nil {
				logger.Info("停止任务更新状态失败:", err)
			}
		}
		logger.Info("机器人没有正在运行的任务")
		return errors.New("机器人没有正在运行的任务")
	}

	if ch, exists := taskWorkers[workID]; exists {
		close(ch)
		delete(taskWorkers, workID)
		delete(workMap, robot.ID)

		err := AiRobotUpdate(&req)
		if err != nil {
			logger.Info("停止任务更新状态失败:", err)
		}
		return err
	}
	logger.Info("没有找到对应的工作通道")
	return errors.New("没有找到对应的工作通道")
}

func InitTaskWorker(robot *AiRobot) {
	key := fmt.Sprintf("robot:%d", robot.ID)
	_, err := cache.RedisLock.Get(key)
	if err == nil {
		return
	}
	_, err = cache.RedisLock.Get("robot:table:" + strconv.FormatInt(int64(robot.ID), 10))
	if err == nil {
		fmt.Printf("正在牌局中1:%v", robot.ID)
		return
	}
	_, err = cache.RedisLock.Set("robot:"+strconv.FormatInt(int64(robot.ID), 10), strconv.FormatInt(int64(robot.ID), 10), 10)
	memLock := LockAiRobot + strconv.FormatInt(int64(robot.ID), 10)
	_, err = cache.RedisLock.TryLock(memLock, fmt.Sprintf("%v", time.Now().UnixNano()))
	if err != nil {
		logger.Info("获取锁失败", err)
		return
	}
	defer func(RedisLock *cache.Lock, key string) {
		err := RedisLock.Unlock(key)
		if err != nil {
			logger.Error("解锁失败", err)
		}
	}(cache.RedisLock, memLock)

	// 👇 使用时间戳作为 work_id
	workID := strconv.FormatInt(time.Now().UnixNano(), 10)
	stopChan := make(chan bool)

	robot.WorkID = workID
	workMap[robot.ID] = workID
	taskWorkers[workID] = stopChan
	var req RobotUpdateReq
	req.ID = int64(robot.ID)
	req.WorkID = workID
	req.InstanceID, _ = os.Hostname()
	err = AiRobotUpdate(&req)
	if err != nil {
		return
	}
	err = AiRobotUpdateStatus(int64(robot.ID), StatusIdle)
	if err != nil {
		return
	}
	go func(task *AiRobot, ch chan bool) {
		fmt.Printf("Running task %d...\n", task.ID)
		nsqConfig := nsq.NewConfig()
		consumer, err := nsq.NewConsumer(RotbotCommand, "robot_channel_"+robot.RobotID, nsqConfig)
		if err != nil {
			logger.Error("NSQ消费者创建失败:", err)
			return
		}
		msgChan := make(chan *nsq.Message, 100) // 创建一个消息通道
		consumer.AddHandler(nsq.HandlerFunc(func(message *nsq.Message) error {
			msgChan <- message // 传递消息对象
			return nil
		}))
		err = consumer.ConnectToNSQD(conf.GlobalCfg.CommonCfg.Nsq.NsqdTcpAddr)
		if err != nil {
			logger.Error("NSQ连接失败:", err)
			return
		}

		conn, err := grpc.Dial(conf.GlobalCfg.CommonCfg.AirobotRpc.Server, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Fatalf("连接失败: %v", err)
		}
		defer func(conn *grpc.ClientConn) {
			err := conn.Close()
			if err != nil {
				logger.Info("关闭连接失败: %v", err)
			} else {
				logger.Info("连接已关闭")
			}
		}(conn)
		serviceClient := pb.NewAiBotServiceClient(conn)

		wsClient, loginRes, err := AiRobotInitLogin(robot.UserAccount, robot.Password)
		if err != nil {
			logger.Info("AiRobotInitLogin failed:", err)
			_ = AiRobotUpdateStatus(int64(robot.ID), StatusError)
		}

		//defer wsClient.Close()
		for {
			select {
			case <-ch:
				logger.Infof("Task %d stopped\n", task.ID)
				fmt.Printf("Stopping task %d...\n", task.ID)
				err := AiRobotUpdateStatus(int64(task.ID), StatusLostConnection)
				if err != nil {
					logger.Info("Stop task update status err:", err)
				}
				// 停止任务时，尝试更新状态
				logger.Infof("stop done")
				return
			default:
				select {
				case msg := <-msgChan:
					var cmd queue.TxMsg
					if err := json.Unmarshal(msg.Body, &cmd); err != nil {
						logger.Error("NSQ消息解析失败:", err)
						break
					}
					switch cmd.TxType {
					case 1:
						if cmd.Uid == task.ID {
							_, err := cache.RedisLock.Get("robot:table:" + strconv.FormatInt(int64(robot.ID), 10))
							if err == nil {
								fmt.Printf("正确牌局中2。。。。")
								break
							}
							fmt.Printf("task id:%d;cmd uid:%d", task.ID, cmd.Uid)
							wsClient, loginRes, err := AiRobotInitLogin(robot.UserAccount, robot.Password)
							if err != nil {
								fmt.Printf("AiRobotInitLogin failed:%v", err)
								fmt.Printf("Current task id:%v, 登录错误", task.ID)
								fmt.Printf("UserName:%v, Password:%v", robot.UserAccount, task.Password)
								cache.RedisLock.Set("robot:table:"+strconv.FormatInt(int64(robot.ID), 10), strconv.FormatInt(int64(robot.ID), 10), 1)
								_ = AiRobotUpdateStatus(int64(robot.ID), StatusError)
							}
							if wsClient == nil {
								fmt.Printf("请重新登录,task id:%d", task.ID)
								break
							}
							fmt.Printf("收到上桌命令，执行上桌任务 %d\n", task.ID)
							fmt.Printf("机器人账号: %s, task ID: %d\n", robot.UserAccount, task.ID)
							fmt.Printf("登录用户id:%d\n", loginRes.NUserID)
							fmt.Printf("桌子号: %s\n", cmd.TableNum)
							wsClient, list, err := GetTableList(wsClient, uint32(*loginRes.NUserID))
							var tableId string
							for _, table := range list {
								if table.STableName == cmd.TableNum {
									tableId = table.STableId
								}
								fmt.Printf("桌子ID: %s, 桌子名称: %s, 当前人数: %d\n", table.STableId, table.STableName, table.NNowCnt)
							}
							if tableId == "" || err != nil {
								fmt.Println("当前桌子号不存在")
								cache.RedisLock.Set("robot:table:"+strconv.FormatInt(int64(robot.ID), 10), strconv.FormatInt(int64(robot.ID), 10), 1)
								break
							}
							robot, err = AiRobotGet(int64(cmd.Uid))
							err = AiRobotLoginTable(wsClient, uint32(*loginRes.NUserID), tableId, robot, serviceClient)
							if err != nil {
								fmt.Printf("task ID: %v;登录牌局错误:%v\n", task.ID, err)
								cache.RedisLock.Set("robot:table:"+strconv.FormatInt(int64(robot.ID), 10), strconv.FormatInt(int64(robot.ID), 10), 1)
								break
							}
						}
						break
					case 2:
						if task.ID == cmd.Uid {
							fmt.Printf("收到重新登录命令，执行重新登录 %d\n", task.ID)
							//重新获取机器人信息， 机器人信息有可能已经更新了
							robot, err = AiRobotGet(int64(cmd.Uid))
							wsClient, loginRes, err = AiRobotInitLogin(robot.UserAccount, robot.Password)
							if err != nil {
								fmt.Println("AiRobotInitLogin failed:", err)
								_ = AiRobotUpdateStatus(int64(robot.ID), StatusError)
							} else {
								fmt.Println("重新登录成功:", robot.UserAccount)
								err = AiRobotUpdateStatus(int64(robot.ID), StatusIdle)
								if err != nil {
									fmt.Println("重新登录更新状态失败:", err)
								}
							}
							fmt.Printf("重新登录成功,机器人账号: %s, task ID: %d\n", robot.UserAccount, task.ID)
							fmt.Printf("登录用户id:%d\n", loginRes.NUserID)
						}
						break
					default:
						//logger.Infof("收到未知命令: %s\n", cmd.CmdType)
						fmt.Printf("收到未知命令: %s\n", msg.Body)
						fmt.Println("task ID:", task.ID)

					}
				default:
					// 这里继续你的业务逻辑
					_, err = cache.RedisLock.Set("robot:"+strconv.FormatInt(int64(robot.ID), 10), strconv.FormatInt(int64(robot.ID), 10), 100)
					if err != nil {
						logger.Error("设置 Redis 失败:", err)
						fmt.Println("设置 Redis 失败:", err)
					}
					//data := protocol.BuildHeatBeatData()
					if wsClient != nil {
						wsClient.Close()
						//err = wsClient.Send(data)
						//if err != nil {
						//	fmt.Println("发送心跳包错误,error:", err)
						//}
						//resData, err := wsClient.Receive()
						//if err != nil {
						//	fmt.Println("接收心跳包错误,error:", err)
						//}
						//mainCmd, subCmd, parseData, err := protocol.ParsePacket(resData)
						//if err != nil {
						//	fmt.Println("解析心跳包错误,error:", err)
						//}
						//fmt.Println(parseData)
						//fmt.Printf("main cmd:%d, sub cmd: %d", mainCmd, subCmd)

					} else {
						break
					}

					////fmt.Printf("桌子号: %s\n", cmd.TableNum)
					//wsClient, list, err := GetTableList(wsClient, uint32(*loginRes.NUserID))
					//err = wsClient.Connect()
					//if err != nil {
					//	fmt.Printf("连接服务器出错", err)
					//	break
					//}
					//for _, table := range list {
					//	fmt.Printf("桌子ID: %s, 桌子名称: %s, 当前人数: %d\n", table.STableId, table.STableName, table.NNowCnt)
					//}

					//if robot.Status == StatusError || robot.Status == StatusLostConnection {
					//	fmt.Printf("登录错误或者失去连接:%s, robot ID: %d\n", robot.UserAccount, task.ID)
					//	time.Sleep(5 * time.Second)
					//	continue
					//}
					//
					//if wsClient == nil {
					//	fmt.Println("WebSocket客户端或登录结果为空,重新登录:", robot.UserAccount)
					//	time.Sleep(5 * time.Second)
					//	continue
					//}
					//response, err := wsClient.Receive()
					//if err != nil {
					//	return
					//}
					//if response == nil {
					//	fmt.Println("WebSocket响应为空,重新登录:", robot.UserAccount)
					//	time.Sleep(5 * time.Second)
					//	continue
					//}
					//
					//fmt.Println("Login result:", loginRes.NUserID)
					//fmt.Println("机器人已连接到游戏服务器:", robot.UserAccount)
					time.Sleep(10 * time.Second)
				}

			}
		}
	}(robot, stopChan)
}

func StartRun(robot *AiRobot, serviceClient pb.AiBotServiceClient) error {
	// 初始化机器人
	initReq := &pb.AiBotInitializeRequest{
		BotId:            robot.RobotID,
		ActionSampleType: pb.ActionSampleTypeEnum_max,
		NumSimulations:   1000,
		AiBotStyle: &pb.AiBotStyle{
			AggressionFactor:   1.0,
			ConservatismFactor: 1.0,
			BluffingFactor:     0.5,
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	initResp, err := serviceClient.InitializeAiBot(ctx, initReq)
	if err != nil {
		logger.Infof("初始化失败: %v", err)
	}
	logger.Info("初始化返回BotId:", initResp.GetBotId())

	// 获取机器人行动
	actionReq := &pb.AiBotSelectActionRequest{
		SmallBlind:                 0.5,
		BigBlind:                   1.0,
		Chips:                      100.0,
		Position:                   1,
		HandCards:                  []uint32{0x11, 0x21},       // 示例手牌
		CommunityCards:             []uint32{0x31, 0x14, 0x15}, // 示例公共牌
		PotSizeChips:               3.0,
		UserChips:                  100.0,
		NumPlayers:                 6,
		BotId:                      initResp.GetBotId(),
		Street:                     pb.StreetOneHot_PRE_FLOP,
		MaxNumPlayers:              6,
		AllUserChips:               600.0,
		CurrentStreetAllowedAction: []pb.ActionEnum{4}, // 示例当前街允许的行动
		RaiseChoice: &pb.RaiseChoice{
			MinRaise:          2,
			MaxRaise:          10,
			QuickRaiseOptions: []int32{13},
		},
	}
	logger.Info("请求AI决策:", actionReq)
	actionResp, err := serviceClient.GetAiBotSelectAction(ctx, actionReq)
	if err != nil {
		logger.Infof("获取行动失败: %v", err)
	}
	logger.Infof("AI决策: %v, 筹码: %.2f, 概率分布: %v\n", actionResp.GetAction(), actionResp.GetChips(), actionResp.GetActionProbabilities())
	err = AiRobotUpdateHeartbeat(int64(robot.ID), JSONTime{Time: time.Now()})
	if err != nil {
		return err
	}
	return nil
}

func AiRobotDashboard() (map[string]interface{}, error) {
	db := ds.ReadDB
	var count int64
	if err := db.Table(AiRobotTbl).Count(&count).Error; err != nil {
		return nil, err
	}
	var idleCount int64
	if err := db.Table(AiRobotTbl).Where("status=?", StatusIdle).Count(&idleCount).Error; err != nil {
		return nil, err
	}
	var runningCount int64
	if err := db.Table(AiRobotTbl).Where("status=?", StatusRunning).Count(&runningCount).Error; err != nil {
		return nil, err
	}
	var disabledCount int64
	if err := db.Table(AiRobotTbl).Where("status=?", StatusDisabled).Count(&disabledCount).Error; err != nil {
		return nil, err
	}
	var lostCount int64
	if err := db.Table(AiRobotTbl).Where("status=?", StatusLostConnection).Count(&lostCount).Error; err != nil {
		return nil, err
	}
	var errorCount int64
	if err := db.Table(AiRobotTbl).Where("status=?", StatusError).Count(&errorCount).Error; err != nil {
		return nil, err
	}

	data := map[string]interface{}{
		"total":    count,
		"idle":     idleCount,
		"running":  runningCount,
		"disabled": disabledCount,
		"lost":     lostCount,
		"error":    errorCount,
	}
	return data, nil
}

func AiRobotBalance(id int64) (float64, error) {
	db := ds.ReadDB
	var robot AiRobot
	if err := db.Table(AiRobotTbl).Where("id=?", id).First(&robot).Error; err != nil {
		return 0, err
	}
	return robot.UserBalance, nil

}

func AiRobotOnline(id int64) error {
	db := ds.ReadDB
	var robot AiRobot
	if err := db.Table(AiRobotTbl).Where("id=?", id).First(&robot).Error; err != nil {
		return err
	}
	if robot.Status != StatusLostConnection && robot.Status != StatusError {
		return errors.New("机器人状态不合法,只能是lostConnection或error")
	}
	//if err := db.Table(AiRobotTbl).Where("id=?", id).Update("status", StatusIdle).Error; err != nil {
	//	logger.Error("更新机器人状态失败", err)
	//	return err
	//}

	txMsg := &queue.TxMsg{}
	txMsg.Uid = robot.ID
	txMsg.TxType = 2
	err := push.PushNsq(txMsg, RotbotCommand)
	if err != nil {
		logger.Error("推送消息失败", err)
		return err
	}

	return nil
}

// 用户初始化登录
func AiRobotInitLogin(userAccount, password string) (*client.Client, pb.Rup_Logon, error) {
	wsClient := client.NewClient(conf.GlobalCfg.CommonCfg.GameRpc.Server, 10*time.Second)

	// 连接到服务器
	err := wsClient.Connect()
	if err != nil {
		logger.Info("Connect failed: %v\n", err)
		return nil, pb.Rup_Logon{}, err
	}

	// 登录请求
	packet, err := protocol.BuildLoginPacket(userAccount, password)
	if err != nil {
		logger.Info("Build packet failed: %v\n", err)
		return nil, pb.Rup_Logon{}, err
	}

	// 发送登录请求
	err = wsClient.Send(packet)
	if err != nil {
		logger.Info("Send login request failed: %v\n", err)
		return nil, pb.Rup_Logon{}, err
	}

	// 等待服务器响应
	response, err := wsClient.Receive()
	if err != nil {
		logger.Info("Read response failed: %v\n", err)
		return nil, pb.Rup_Logon{}, err
	}

	// 解析响应
	logonRep, err := protocol.ParseLoginPacket(response)
	if err != nil {
		logger.Info("Parse response failed: %v\n", err)
		return nil, pb.Rup_Logon{}, err
	}

	// 大厅登陆请求
	packet, err = protocol.BuildLobbyLoginPacket(*logonRep.NUserID)
	if err != nil {
		fmt.Printf("Build lobby login packet failed: %v\n", err)
		return nil, pb.Rup_Logon{}, err
	}

	// 发送大厅登陆请求
	err = wsClient.Send(packet)
	if err != nil {
		fmt.Printf("Send lobby login request failed: %v\n", err)
		return nil, pb.Rup_Logon{}, err
	}

	// 等待大厅登陆响应
	response, err = wsClient.Receive()
	if err != nil {
		fmt.Printf("Read lobby login response failed: %v, user account: %v\n", err, userAccount)
		return nil, pb.Rup_Logon{}, err
	}

	// 解析大厅登陆响应
	lobbyRep, err := protocol.ParseLobbyLoginPacket(response)
	if err != nil {
		fmt.Printf("Parse lobby login response failed: %v\n", err)
		return nil, pb.Rup_Logon{}, err
	}

	if *lobbyRep.NResult != 0 {
		fmt.Printf("Lobby login failed with result: %d\n", *lobbyRep.NResult)
		return wsClient, pb.Rup_Logon{}, fmt.Errorf("Lobby login failed with result: %d", *lobbyRep.NResult)
	}

	// 打印大厅登陆响应结果
	fmt.Printf("Lobby login response:\n")
	fmt.Printf("Result: %d\n", *lobbyRep.NResult)
	fmt.Printf("UserID: %d\n", *lobbyRep.TUserInfo.NUserID)
	fmt.Printf("NickName: %s\n", *lobbyRep.TUserInfo.SNickName)
	fmt.Printf("FaceID: %s\n", *lobbyRep.TUserInfo.SFaceID)

	// ------------------------------------------------------------

	// 俱乐部登陆请求
	packet, err = protocol.BuildClubLoginPacket(uint32(*logonRep.NUserID), 0)
	if err != nil {
		fmt.Printf("Build club login packet failed: %v\n", err)
		return nil, pb.Rup_Logon{}, err
	}

	// 发送俱乐部登陆请求
	err = wsClient.Send(packet)
	if err != nil {
		fmt.Printf("Send club login request failed: %v\n", err)
		return nil, pb.Rup_Logon{}, err
	}

	// 等待俱乐部登陆响应
	response, err = wsClient.Receive()
	if err != nil {
		fmt.Printf("Read club login response failed: %v\n", err)
		return nil, pb.Rup_Logon{}, err
	}

	// 解析俱乐部登陆响应
	clubRep, err := protocol.ParseClubLoginPacket(response)
	if err != nil {
		fmt.Printf("Parse club login response failed: %v\n", err)
		return nil, pb.Rup_Logon{}, err
	}

	// 打印俱乐部登陆响应结果
	fmt.Printf("Club login response:\n")
	fmt.Printf("Result: %d\n", clubRep.NRlt)
	return wsClient, *logonRep, nil
}

// 获取桌子列表
func GetTableList(wsClient *client.Client, userId uint32) (*client.Client, []TableInfo, error) {
	// 获取桌子列表
	packet, err := protocol.BuildGetTableListPacket(userId, 0)
	if err != nil {
		fmt.Printf("Build get table list packet failed: %v\n", err)
		return wsClient, nil, err
	}

	// 发送获取桌子列表请求
	err = wsClient.Send(packet)
	if err != nil {
		fmt.Printf("Send get table list request failed: %v\n", err)
		return wsClient, nil, err
	}

	fmt.Println("Get table list request sent successfully")

	// 等待获取桌子列表响应
	response, err := wsClient.Receive()
	if err != nil {
		fmt.Printf("Read get table list response failed: %v\n", err)
		return wsClient, nil, err
	}

	// 解析获取桌子列表响应
	getTableListRep, err := protocol.ParseGetTableListPacket(response)
	mainCmd, subCmd, _, err := protocol.ParsePacket(response)
	if err != nil {
		fmt.Println("解析失败")
	}
	//fmt.Printf(string(resData))
	fmt.Printf("mainCmd:%d,subCmd:%d", mainCmd, subCmd)
	if err != nil {
		fmt.Printf("Parse get table list response failed: %v\n", err)
		return wsClient, nil, err
	}

	var tables []TableInfo
	for _, info := range getTableListRep.ArrTableInfo {
		var tableInfo TableInfo
		err = json.Unmarshal([]byte(info), &tableInfo)
		if err != nil {
			fmt.Printf("解析ArrTableInfo失败: %v\n", err)
			continue
		}
		tables = append(tables, tableInfo)
	}

	return wsClient, tables, nil
}

// 登录牌桌
func AiRobotLoginTable(wsClient *client.Client, userId uint32, tableID string, robot *AiRobot, serviceClient pb.AiBotServiceClient) error {
	_, err := cache.RedisLock.Set("robot:table:"+strconv.FormatInt(int64(robot.ID), 10), strconv.FormatInt(int64(robot.ID), 10), 100)
	// 构造德州扑克登录请求
	packet, err := protocol.BuildDeZhouLoginPacket(userId, tableID)
	if err != nil {
		fmt.Printf("Build DeZhou login packet failed: %v\n", err)
		return err
	}

	// 发送德州扑克登录请求
	err = wsClient.Send(packet)
	if err != nil {
		fmt.Printf("Send DeZhou login request failed: %v\n", err)
		return err
	}

	fmt.Println("DeZhou login request sent successfully")

	// 等待德州扑克登录响应
	response, err := wsClient.Receive()
	if err != nil {
		fmt.Printf("Read DeZhou login response failed: %v\n", err)
		return err
	}

	// 解析德州扑克登录响应
	deZhouRep, err := protocol.ParseDeZhouLoginPacket(response)
	if err != nil {
		fmt.Printf("Parse DeZhou login response failed: %v\n", err)
		return err
	}

	// 打印德州扑克登录响应结果
	fmt.Printf("DeZhou login response:\n")
	fmt.Printf("Result: %d\n", *deZhouRep.NRlt)
	if deZhouRep.StrErr != nil {
		fmt.Printf("Error: %s\n", *deZhouRep.StrErr)
	}
	if deZhouRep.STableId != nil {
		fmt.Printf("Table ID: %s\n", *deZhouRep.STableId)
	}

	//// 发送德州扑克牌桌总览请求 (nNoUse = -1 表示总览界面关闭)
	//packet, err = protocol.BuildDeZhouOverViewPacket(-1)
	//if err != nil {
	//	fmt.Printf("Build DeZhou overview packet failed: %v\n", err)
	//	return
	//}
	//
	//// 发送德州扑克牌桌总览请求
	//err = wsClient.Send(packet)
	//if err != nil {
	//	fmt.Printf("Send DeZhou overview request failed: %v\n", err)
	//	return
	//}
	//
	//fmt.Println("DeZhou overview request sent successfully (mainCmd=231, subCmd=44, nNoUse=-1)")

	// 暂时跳过牌桌总览响应处理，直接发送下一个请求

	// 发送俱乐部登录请求到大厅 (mainCmd=263, subCmd=2, nClubId=0, nInviteCode="")
	packet, err = protocol.BuildClubLoginPacket(userId, 0)
	if err != nil {
		fmt.Printf("Build club login to lobby packet failed: %v\n", err)
		return err
	}

	// 发送俱乐部登录到大厅请求
	err = wsClient.Send(packet)
	if err != nil {
		fmt.Printf("Send club login to lobby request failed: %v\n", err)
		return err
	}

	fmt.Println("Club login to lobby request sent successfully (mainCmd=263, subCmd=2, nClubId=0)")

	// 等待俱乐部登录到大厅响应
	response, err = wsClient.Receive()
	if err != nil {
		fmt.Printf("Read club login to lobby response failed: %v\n", err)
		return err
	}

	// 解析俱乐部登录到大厅响应
	clubLobbyRep, err := protocol.ParseClubLoginPacket(response)
	if err != nil {
		fmt.Printf("Parse club login to lobby response failed: %v\n", err)
		return err
	}

	// 打印俱乐部登录到大厅响应结果
	fmt.Printf("Club login to lobby response:\n")
	fmt.Printf("Result: %d\n", *clubLobbyRep.NRlt)

	// 发送德州扑克坐下请求 (mainCmd=231, subCmd=16, nPos=1)
	packet, err = protocol.BuildDeZhouSitDownPacket(0)
	if err != nil {
		fmt.Printf("Build DeZhou sit down packet failed: %v\n", err)
		cache.RedisLock.Set("robot:table:"+strconv.FormatInt(int64(robot.ID), 10), strconv.FormatInt(int64(robot.ID), 10), 1)
		return err
	}

	// 发送德州扑克坐下请求
	err = wsClient.Send(packet)
	if err != nil {
		fmt.Printf("Send DeZhou sit down request failed: %v\n", err)
		return err
	}

	fmt.Println("DeZhou sit down request sent successfully (mainCmd=231, subCmd=16, nPos=1)")

	// 等待坐下响应或通知 (预期收到mainCmd=263, subCmd=86的牌桌信息变化通知)
	response, err = wsClient.Receive()
	if err != nil {
		fmt.Printf("Read DeZhou sit down response failed: %v\n", err)
		cache.RedisLock.Set("robot:table:"+strconv.FormatInt(int64(robot.ID), 10), strconv.FormatInt(int64(robot.ID), 10), 1)
		return err
	}

	// 解析数据包头部来确定类型
	mainCmd, subCmd, _, err := protocol.ParsePacket(response)
	if err != nil {
		fmt.Printf("Parse packet header failed: %v\n", err)
	}
	// 打印收到的响应结果
	fmt.Printf("Received response: mainCmd=%d, subCmd=%d\n", mainCmd, subCmd)
	if mainCmd == 231 && subCmd == 21 {
		clubDeZhouFailNotify, err := protocol.ParseClubDeZhouFailNotifyPacket(response)
		if err != nil {
			fmt.Printf("Parse DeZhou fail notify failed: %v\n", err)
			cache.RedisLock.Set("robot:table:"+strconv.FormatInt(int64(robot.ID), 10), strconv.FormatInt(int64(robot.ID), 10), 1)
		} else {
			fmt.Printf("DeZhou sit down failed: %d\n", clubDeZhouFailNotify.GetNCode())
			fmt.Printf("Error message: %s\n", *clubDeZhouFailNotify.SErr)
			fmt.Printf("Table ID: %s\n", clubDeZhouFailNotify.TRsp.String())
		}
		return err
	}

	// 解析牌桌信息变化通知 (mainCmd=263, subCmd=86)
	tableInfoNotify, err := protocol.ParseTableInfoNotifyPacket(response)
	if err != nil {
		fmt.Printf("Parse table info notify failed: %v\n", err)
		// 如果解析失败，至少打印数据长度
		fmt.Printf("Response data length: %d bytes\n", len(response))
		return err
	}

	// 打印牌桌信息变化通知结果
	fmt.Printf("Table info notify received (mainCmd=263, subCmd=86):\n")
	fmt.Printf("ClubId: %d\n", *tableInfoNotify.NClubId)
	fmt.Printf("TableId: %s\n", *tableInfoNotify.STableId)
	fmt.Printf("TableInfo: %s\n", *tableInfoNotify.STableInfo)

	// 循环接收通知，处理金币变化通知和玩家坐下通知
	goldNotifyReceived := false
	userSitDownNotifyReceived := false
	//var userBalance float32
	var userPosition int32

	for i := 0; i < 10; i++ { // 最多尝试10次
		response, err = wsClient.Receive()
		if err != nil {
			fmt.Printf("Read notify %d failed: %v\n", i+1, err)
			break
		}

		// 解析数据包头部来确定类型
		mainCmd, subCmd, _, err := protocol.ParsePacket(response)
		if err != nil {
			fmt.Printf("Parse packet header failed: %v\n", err)
			continue
		}

		fmt.Printf("Received notify %d: mainCmd=%d, subCmd=%d\n", i+1, mainCmd, subCmd)

		if mainCmd == 231 && subCmd == 34 && !goldNotifyReceived {
			// 打印原始数据包内容用于调试
			_, _, body, _ := protocol.ParsePacket(response)
			fmt.Printf("Raw packet body (hex): %x\n", body)
			fmt.Printf("Raw packet body (length): %d bytes\n", len(body))

			// 解析金币变化通知
			goldNotify, err := protocol.ParseDeZhouGoldNotifyPacket(response)
			if err != nil {
				fmt.Printf("Parse DeZhou gold notify failed: %v\n", err)
				fmt.Printf("Response data length: %d bytes\n", len(response))
			} else {
				fmt.Printf("DeZhou gold notify received (mainCmd=231, subCmd=34):\n")
				fmt.Printf("Gold: %.2f\n", *goldNotify.NGold)
				goldNotifyReceived = true
			}
		} else if mainCmd == 231 && subCmd == 4 && !userSitDownNotifyReceived {
			// 解析玩家坐下通知
			userSitDownNotify, err := protocol.ParseDeZhouUserSitDownNotifyPacket(response)
			if err != nil {
				fmt.Printf("Parse DeZhou user sit down notify failed: %v\n", err)
			} else {
				fmt.Printf("DeZhou user sit down notify received (mainCmd=231, subCmd=4):\n")
				fmt.Printf("User ID: %d\n", *userSitDownNotify.TUser.NUserId)
				fmt.Printf("Seat ID: %d\n", *userSitDownNotify.TUser.NSitId)
				fmt.Printf("Nick Name: %s\n", *userSitDownNotify.TUser.SName)
				fmt.Printf("Balance: %.2f\n", *userSitDownNotify.TUser.NBalance)
				//userBalance = float32(*userSitDownNotify.TUser.NBalance)
				userPosition = *userSitDownNotify.TUser.NSitId
				userSitDownNotifyReceived = true
			}
		} else {
			fmt.Printf("Unexpected notify type, skipping detailed parsing\n")
		}

		// 如果两个关键通知都收到了，退出循环
		if goldNotifyReceived && userSitDownNotifyReceived {
			fmt.Println("Both gold notify and user sit down notify received!")
			break
		}
	}

	fmt.Println("All notifications processed successfully!")
	fmt.Print("mainCmd:", mainCmd, " subCmd:", subCmd)

	fmt.Println("mainCmd:", mainCmd, "subCmd:", subCmd)
	response, err = wsClient.Receive()
	if err != nil {
		fmt.Printf("Read final response failed: %v\n", err)
		return err
	}
	// 解析数据包头部来确定类型
	mainCmd, subCmd, _, err = protocol.ParsePacket(response)
	if err != nil {
		fmt.Printf("Parse packet header failed: %v\n", err)
		return err
	}
	// 打印最终响应结果
	fmt.Printf("Final response: mainCmd=%d, subCmd=%d\n", mainCmd, subCmd)
	if mainCmd == 231 && subCmd == 18 {
		// 解析筹码范围请求响应数据
		takeInRangeRsp, err := protocol.ParseClubDeZhouTakeInRangeRsp(response)
		if err != nil {
			fmt.Printf("Parse DeZhou take in range response failed: %v\n", err)
			return err
		}
		fmt.Printf("DeZhou take in range response:\n")
		fmt.Printf("Gold: %.2f\n", *takeInRangeRsp.NGold)
		fmt.Printf("Min: %.2f\n", *takeInRangeRsp.NMin)
		fmt.Printf("Max: %.2f\n", *takeInRangeRsp.NMax)

		packet, err = protocol.BuildClubDeZhoTakeInReq(int32(*takeInRangeRsp.NMax)) // 假设买入1000
		if err != nil {
			fmt.Printf("Build DeZhou take in packet failed: %v\n", err)
			return err
		}
		// 发送德州扑克买入请求
		err = wsClient.Send(packet)
		if err != nil {
			fmt.Printf("Send DeZhou take in request failed: %v\n", err)
			return err
		}

	}

	initReq := &pb.AiBotInitializeRequest{
		BotId:            robot.RobotID,
		ActionSampleType: pb.ActionSampleTypeEnum_max,
		NumSimulations:   1000,
		AiBotStyle: &pb.AiBotStyle{
			AggressionFactor:   float32(robot.AggressionFactor),
			ConservatismFactor: float32(robot.ConservatismFactor),
			BluffingFactor:     float32(robot.BluffingFactor),
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	initResp, err := serviceClient.InitializeAiBot(ctx, initReq)
	if err != nil {
		logger.Infof("初始化失败: %v", err)
	}
	logger.Info("初始化返回BotId:", initResp.GetBotId())

	// 获取机器人行动
	actionReq := &pb.AiBotSelectActionRequest{
		SmallBlind:                 0.5,
		BigBlind:                   1.0,
		Chips:                      100.0,
		Position:                   1,
		HandCards:                  []uint32{0x11, 0x21},       // 示例手牌
		CommunityCards:             []uint32{0x31, 0x14, 0x15}, // 示例公共牌
		PotSizeChips:               3.0,
		UserChips:                  100.0,
		NumPlayers:                 6,
		BotId:                      initResp.GetBotId(),
		Street:                     pb.StreetOneHot_PRE_FLOP,
		MaxNumPlayers:              6,
		AllUserChips:               600.0,
		CurrentStreetAllowedAction: []pb.ActionEnum{}, // 示例当前街允许的行动
		RaiseChoice: &pb.RaiseChoice{
			MinRaise:          2,
			MaxRaise:          10,
			QuickRaiseOptions: []int32{13},
		},
	}
	actionReq.AllUserChips = 1600.0
	actionReq.Position = uint32(userPosition)
	for {
		response, err = wsClient.Receive()
		if err != nil {
			fmt.Printf("Read response failed 2333: %v\n", err)
			_, err := cache.RedisLock.Set("robot:table:"+strconv.FormatInt(int64(robot.ID), 10), strconv.FormatInt(int64(robot.ID), 10), 1)
			return err
		}
		_, err := cache.RedisLock.Set("robot:table:"+strconv.FormatInt(int64(robot.ID), 10), strconv.FormatInt(int64(robot.ID), 10), 100)
		_, err = cache.RedisLock.Set("robot:"+strconv.FormatInt(int64(robot.ID), 10), strconv.FormatInt(int64(robot.ID), 10), 100)
		err = wsClient.Send(protocol.BuildHeatBeatData())
		if err != nil {
			fmt.Println("发送心跳包失败:", err)
			fmt.Printf("Robot id:%v", robot.ID)
			cache.RedisLock.Set("robot:table:"+strconv.FormatInt(int64(robot.ID), 10), strconv.FormatInt(int64(robot.ID), 10), 1)
			return err
		}
		mainCmd, subCmd, _, err = protocol.ParsePacket(response)
		if mainCmd == 231 && subCmd == 7 {
			// 解析德州扑克获取操作权通知
			opNotify, err := protocol.ParseClubDeZhouOperationNotifyPacket(response)
			if err != nil {
				fmt.Printf("Parse DeZhou operation notify failed: %v\n", err)
				return err
			}
			fmt.Printf("DeZhou operation notify received:\n")
			fmt.Printf("Pos: %d\n", *opNotify.NPos)
			fmt.Printf("OpButton: %+v\n", opNotify.TOperation)

			if opNotify.THandCard != nil {
				fmt.Printf("HandCard: %d\n", opNotify.THandCard.GetNCardType())
			} else {
				fmt.Println("No hand card information available")
			}

			if opNotify.GetTHandCard() != nil {
				fmt.Printf("Hand card type:%v", opNotify.GetTHandCard().NCardType)
				fmt.Printf("Hand card: %v", opNotify.GetTHandCard().GetArrHoleCards())
			}

			if opNotify.TOperation != nil && opNotify.TOperation.TRaiseChoice != nil {
				actionReq.RaiseChoice.MinRaise = *opNotify.TOperation.TRaiseChoice.NMin
				actionReq.RaiseChoice.MaxRaise = *opNotify.TOperation.TRaiseChoice.NMax
				actionReq.RaiseChoice.QuickRaiseOptions = opNotify.TOperation.TRaiseChoice.ArrQuickRaise
				actionReq.UserChips = float32(*opNotify.TOperation.TRaiseChoice.NMax)
			}

			if opNotify.TOperation != nil {
				actionReq.CurrentStreetAllowedAction = []pb.ActionEnum{}
				if int(*opNotify.TOperation.NOpA) == -5 {
					enums := append(actionReq.CurrentStreetAllowedAction, 0)
					actionReq.CurrentStreetAllowedAction = enums
				}

				value := int(*opNotify.TOperation.NOpB)
				switch {
				case value == -1:
					enums := append(actionReq.CurrentStreetAllowedAction, 5)
					actionReq.CurrentStreetAllowedAction = enums
					break
				case value == -2:
					enums := append(actionReq.CurrentStreetAllowedAction, 1)
					actionReq.CurrentStreetAllowedAction = enums
					break
				case value > 0:
					enums := append(actionReq.CurrentStreetAllowedAction, 2)
					actionReq.CurrentStreetAllowedAction = enums
					break
				}
				value = int(*opNotify.TOperation.NOpC)
				switch {
				case value == -1:
					enums := append(actionReq.CurrentStreetAllowedAction, 5)
					actionReq.CurrentStreetAllowedAction = enums
					break

				case value == -3:
					enums := append(actionReq.CurrentStreetAllowedAction, 4)
					actionReq.CurrentStreetAllowedAction = enums
					break

				case value == -4:
					enums := append(actionReq.CurrentStreetAllowedAction, 4)
					actionReq.CurrentStreetAllowedAction = enums
					break
				}

				logger.Info("请求AI决策:", actionReq)
				actionResp, err := serviceClient.GetAiBotSelectAction(ctx, actionReq)
				if err != nil {
					fmt.Printf("获取行动失败: %v", err)
				}
				fmt.Printf("AI决策: %v, 筹码: %.2f, 概率分布: %v\n", actionResp.GetAction(), actionResp.GetChips(), actionResp.GetActionProbabilities())
				action := actionResp.GetAction()
				switch {
				case action == 0:
					packet, err = protocol.BuildClubDeZhouOperationReq(1, float64(actionResp.GetChips()))
					break
				case action == 1:
					packet, err = protocol.BuildClubDeZhouOperationReq(2, float64(actionResp.GetChips()))
					break
				case action == 2:
					packet, err = protocol.BuildClubDeZhouOperationReq(3, float64(actionResp.GetChips()))
					break
				case action == 3:
					packet, err = protocol.BuildClubDeZhouOperationReq(3, float64(actionResp.GetChips()))
					break
				case action == 4:
					packet, err = protocol.BuildClubDeZhouOperationReq(3, float64(actionResp.GetChips()))
					break
				case action == 5:
					packet, err = protocol.BuildClubDeZhouOperationReq(3, float64(actionResp.GetChips()))
					break
				default:
					packet, err = protocol.BuildClubDeZhouOperationReq(2, 1)
					break
				}
				fmt.Printf("AI决策: %v", actionResp.GetAction())

			} else {

				packet, err = protocol.BuildClubDeZhouOperationReq(2, 1)
			}
			time.Sleep(3 * time.Second) // 等待3秒模拟玩家思考时间
			// 构造德州扑克操作请求 (假设玩家选择了按钮1)

			if err != nil {
				fmt.Printf("Build DeZhou operation request packet failed: %v\n", err)
				return err
			}
			// 发送德州扑克操作请求
			err = wsClient.Send(packet)
			if err != nil {
				fmt.Printf("Send DeZhou operation request failed: %v\n", err)
				return err
			}
			fmt.Println("DeZhou operation request sent successfully (mainCmd=231, subCmd=8)")
			continue
		}
	}
}

type NewAccountRes struct {
	Account  string `json:"account"`
	Password string `json:"password"`
}

func CreateNewAccount() (NewAccountRes, error) {
	var res NewAccountRes
	// 创建WebSocket客户端8.217.243.168
	wsClient := client.NewClient(conf.GlobalCfg.CommonCfg.GameRpc.Server, 10*time.Second)
	defer wsClient.Close()

	// 连接到服务器
	err := wsClient.Connect()
	if err != nil {
		fmt.Printf("Connect failed: %v\n", err)
		return res, err
	}

	userName := utils.GenerateRandomString(8)
	password := utils.GenerateRandomString(16)

	// 注册请求
	packet, err := protocol.BuildRegisterPacket(userName, utils.MD5Hex(password))
	if err != nil {
		fmt.Printf("Build register packet failed: %v\n", err)
		return res, err
	}

	// 发送注册请求
	err = wsClient.Send(packet)
	if err != nil {
		fmt.Printf("Send register request failed: %v\n", err)
		return res, err
	}

	fmt.Println("Register request sent successfully")

	// 等待注册响应
	response, err := wsClient.Receive()
	if err != nil {
		fmt.Printf("Read register response failed: %v\n", err)
		return res, err
	}

	// 解析注册响应
	registerRep, err := protocol.ParseRegisterPacket(response)
	if err != nil {
		fmt.Printf("Parse register response failed: %v\n", err)
		return res, err
	}

	fmt.Printf("Register response:\n")
	fmt.Printf("NUserID: %d\n", registerRep.NUserID)
	fmt.Printf("Error: %d\n", registerRep.NError)
	res.Account = userName
	res.Password = password
	return res, nil
}
