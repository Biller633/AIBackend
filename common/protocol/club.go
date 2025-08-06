package protocol

import (
	"aibackend/pb"
	"fmt"
	"google.golang.org/protobuf/proto"
)

// BuildClubLoginPacket 构造俱乐部登录数据包
func BuildClubLoginPacket(userID uint32, clubID uint32) ([]byte, error) {
	// 创建俱乐部登录请求对象
	clubLogonReq := &pb.ClubSLogOnReq{
		NUserId: func() *int32 { v := int32(userID); return &v }(),
		NClubId: func() *int32 { v := int32(clubID); return &v }(),
	}

	// 序列化俱乐部登录请求对象
	clubLogonData, err := proto.Marshal(clubLogonReq)
	if err != nil {
		return nil, fmt.Errorf("marshal club logon request failed: %v", err)
	}

	return BuildPacket(CLUB_MAIN, ClubSLogOnReq_CMD, clubLogonData), nil
}

// ParseClubLoginPacket 解析俱乐部登录数据包
func ParseClubLoginPacket(data []byte) (*pb.ClubSLogOnResp, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析俱乐部登录数据
	clubLogonRep := &pb.ClubSLogOnResp{}
	err = proto.Unmarshal(body, clubLogonRep)
	if err != nil {
		return nil, fmt.Errorf("unmarshal club logon response failed: %v", err)
	}

	return clubLogonRep, nil
}

// BuildOpenTablePacket 构造开桌请求数据包
func BuildOpenTablePacket(userID uint32, clubID uint32, gameID uint32, str string) ([]byte, error) {
	// 创建开桌请求对象
	openTableReq := &pb.ClubSOpenTableReq{
		NClubId: func() *int32 { v := int32(clubID); return &v }(),
		NGameId: func() *int32 { v := int32(gameID); return &v }(),
		SConfig: &str,
	}

	// 序列化开桌请求对象
	openTableData, err := proto.Marshal(openTableReq)
	if err != nil {
		return nil, fmt.Errorf("marshal open table request failed: %v", err)
	}

	return BuildPacket(CLUB_MAIN, ClubSOpenTableReq_CMD, openTableData), nil
}

// ParseOpenTablePacket 解析开桌响应数据包
func ParseOpenTablePacket(data []byte) (*pb.ClubSOpenTableResp, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析开桌响应数据
	openTableRep := &pb.ClubSOpenTableResp{}
	err = proto.Unmarshal(body, openTableRep)
	if err != nil {
		return nil, fmt.Errorf("unmarshal open table response failed: %v", err)
	}

	return openTableRep, nil
}

// BuildGetTableListPacket 构造获取桌子列表请求数据包
func BuildGetTableListPacket(userID uint32, clubID uint32) ([]byte, error) {
	// 创建获取桌子列表请求对象
	getTableListReq := &pb.ClubSGetTableListReq{
		NClubId:     func() *int32 { v := int32(clubID); return &v }(),
		NCnt:        func() *int32 { v := int32(10); return &v }(), // 默认获取10条记录
		NTableIndex: func() *int32 { v := int32(0); return &v }(),  // 第一次查询从0开始
	}

	// 序列化获取桌子列表请求对象
	getTableListData, err := proto.Marshal(getTableListReq)
	if err != nil {
		return nil, fmt.Errorf("marshal get table list request failed: %v", err)
	}

	return BuildPacket(CLUB_MAIN, ClubSGetTableListReq_CMD, getTableListData), nil
}

// ParseGetTableListPacket 解析获取桌子列表响应数据包
func ParseGetTableListPacket(data []byte) (*pb.ClubSGetTableListResp, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析获取桌子列表响应数据
	getTableListRep := &pb.ClubSGetTableListResp{}
	err = proto.Unmarshal(body, getTableListRep)
	if err != nil {
		return nil, fmt.Errorf("unmarshal get table list response failed: %v", err)
	}

	return getTableListRep, nil
}

// BuildDeZhouLoginPacket 构造德州扑克游戏登录数据包
func BuildDeZhouLoginPacket(userID uint32, tableID string) ([]byte, error) {
	// 创建德州扑克登录请求对象
	deZhouLogonReq := &pb.ClubDeZhouLogOnReq{
		NUserId:  func() *int32 { v := int32(userID); return &v }(),
		STableId: &tableID,
	}

	// 序列化德州扑克登录请求对象
	deZhouLogonData, err := proto.Marshal(deZhouLogonReq)
	if err != nil {
		return nil, fmt.Errorf("marshal dezhou logon request failed: %v", err)
	}

	return BuildPacket(DEZHOU_MAIN, ClubDeZhouLogOnReq_CMD, deZhouLogonData), nil
}

// ParseDeZhouLoginPacket 解析德州扑克游戏登录数据包
func ParseDeZhouLoginPacket(data []byte) (*pb.ClubDeZhouLogOnRsp, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析德州扑克登录数据
	deZhouLogonRep := &pb.ClubDeZhouLogOnRsp{}
	err = proto.Unmarshal(body, deZhouLogonRep)
	if err != nil {
		return nil, fmt.Errorf("unmarshal dezhou logon response failed: %v", err)
	}

	return deZhouLogonRep, nil
}

// BuildDeZhouOverViewPacket 构造德州扑克牌桌总览请求数据包
func BuildDeZhouOverViewPacket(nNoUse int32) ([]byte, error) {
	// 创建德州扑克牌桌总览请求对象
	overViewReq := &pb.ClubDeZhouOverViewReq{
		NNoUse: &nNoUse,
	}

	// 序列化德州扑克牌桌总览请求对象
	overViewData, err := proto.Marshal(overViewReq)
	if err != nil {
		return nil, fmt.Errorf("marshal dezhou overview request failed: %v", err)
	}

	return BuildPacket(DEZHOU_MAIN, ClubDeZhouOverViewReq_CMD, overViewData), nil
}

// ParseDeZhouOverViewPacket 解析德州扑克牌桌总览响应数据包
func ParseDeZhouOverViewPacket(data []byte) (*pb.ClubDeZhouOverViewRsp, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析德州扑克牌桌总览响应数据
	overViewRep := &pb.ClubDeZhouOverViewRsp{}
	err = proto.Unmarshal(body, overViewRep)
	if err != nil {
		return nil, fmt.Errorf("unmarshal dezhou overview response failed: %v", err)
	}

	return overViewRep, nil
}

// BuildDeZhouSitDownPacket 构造德州扑克坐下请求数据包
func BuildDeZhouSitDownPacket(nPos int32) ([]byte, error) {
	// 创建德州扑克坐下请求对象
	sitDownReq := &pb.ClubDeZhouSitDownReq{
		NPos: &nPos, // >0:坐下的座位号. 0:随机坐下
	}

	// 序列化德州扑克坐下请求对象
	sitDownData, err := proto.Marshal(sitDownReq)
	if err != nil {
		return nil, fmt.Errorf("marshal dezhou sit down request failed: %v", err)
	}

	return BuildPacket(DEZHOU_MAIN, ClubDeZhouSitDownReq_CMD, sitDownData), nil
}

// ParseTableInfoNotifyPacket 解析俱乐部牌桌信息变化通知数据包
func ParseTableInfoNotifyPacket(data []byte) (*pb.ClubSTableInfoNotify, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析牌桌信息变化通知数据
	tableInfoNotify := &pb.ClubSTableInfoNotify{}
	err = proto.Unmarshal(body, tableInfoNotify)
	if err != nil {
		return nil, fmt.Errorf("unmarshal table info notify failed: %v", err)
	}

	return tableInfoNotify, nil
}

// ParseDeZhouGoldNotifyPacket 解析德州扑克金币变化通知数据包
func ParseDeZhouGoldNotifyPacket(data []byte) (*pb.ClubDeZhouGoldNotify, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析金币变化通知数据
	goldNotify := &pb.ClubDeZhouGoldNotify{}
	err = proto.Unmarshal(body, goldNotify)
	if err != nil {
		return nil, fmt.Errorf("unmarshal dezhou gold notify failed: %v", err)
	}

	return goldNotify, nil
}

// ParseDeZhouUserSitDownNotifyPacket 解析德州扑克玩家坐下通知数据包
func ParseDeZhouUserSitDownNotifyPacket(data []byte) (*pb.ClubDeZhouUserSitDownNotify, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析玩家坐下通知数据
	sitDownNotify := &pb.ClubDeZhouUserSitDownNotify{}
	err = proto.Unmarshal(body, sitDownNotify)
	if err != nil {
		return nil, fmt.Errorf("unmarshal dezhou user sit down notify failed: %v", err)
	}

	return sitDownNotify, nil
}

// ParseClubDeZhouTakeInRangeRsp 解析德州扑克筹码范围请求响应数据包
func ParseClubDeZhouTakeInRangeRsp(data []byte) (*pb.ClubDeZhouTakeInRangeRsp, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析筹码范围请求响应数据
	takeInRangeRsp := &pb.ClubDeZhouTakeInRangeRsp{}
	err = proto.Unmarshal(body, takeInRangeRsp)
	if err != nil {
		return nil, fmt.Errorf("unmarshal dezhou take in range response failed: %v", err)
	}

	return takeInRangeRsp, nil
}

// BuildClubDeZhoTakeInReq 构造德州扑克筹码范围请求数据包
func BuildClubDeZhoTakeInReq(nTakeIn int32) ([]byte, error) {
	// 创建德州扑克筹码范围请求对象
	takeInFloat := float64(nTakeIn)
	takeInReq := &pb.ClubDeZhoTakeInReq{
		NTakeIn:        &takeInFloat,                                 // 筹码范围
		NIsAuto:        func() *int32 { v := int32(0); return &v }(), // 是否自动买入，0:否，1:是
		NIsAutoSitDown: func() *int32 { v := int32(0); return &v }(), // 是否自动坐下，0:否，1:是
	}

	// 序列化德州扑克筹码范围请求对象
	takeInData, err := proto.Marshal(takeInReq)
	if err != nil {
		return nil, fmt.Errorf("marshal dezhou take in request failed: %v", err)
	}

	return BuildPacket(DEZHOU_MAIN, ClubDeZhouTakeInReq_CMD, takeInData), nil
}

// ParseClubDeZhoTakeInRsp 解析德州扑克筹码范围请求响应数据包
func ParseClubDeZhoTakeInRspPacket(data []byte) (*pb.ClubDeZhoTakeInRsp, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析筹码范围请求响应数据
	takeInRsp := &pb.ClubDeZhoTakeInRsp{}
	err = proto.Unmarshal(body, takeInRsp)
	if err != nil {
		return nil, fmt.Errorf("unmarshal dezhou take in response failed: %v", err)
	}

	return takeInRsp, nil
}

// ParseClubDeZhouFailNotifyPacket 解析德州扑克失败通知数据包
func ParseClubDeZhouFailNotifyPacket(data []byte) (*pb.ClubDeZhouFailNotify, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析失败通知数据
	failNotify := &pb.ClubDeZhouFailNotify{}
	err = proto.Unmarshal(body, failNotify)
	if err != nil {
		return nil, fmt.Errorf("unmarshal dezhou fail notify failed: %v", err)
	}

	return failNotify, nil
}

// ParseClubSTableInfoNotifyPacket 解析俱乐部牌桌信息变化通知数据包
func ParseClubSTableInfoNotifyPacket(data []byte) (*pb.ClubSTableInfoNotify, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析牌桌信息变化通知数据
	tableInfoNotify := &pb.ClubSTableInfoNotify{}
	err = proto.Unmarshal(body, tableInfoNotify)
	if err != nil {
		return nil, fmt.Errorf("unmarshal club table info notify failed: %v", err)
	}

	return tableInfoNotify, nil
}

// ParseClubDeZhouToStartNotifyPacket 解析德州扑克开始通知数据包
func ParseClubDeZhouToStartNotifyPacket(data []byte) (*pb.ClubDeZhouToStartNotify, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析开始通知数据
	toStartNotify := &pb.ClubDeZhouToStartNotify{}
	err = proto.Unmarshal(body, toStartNotify)
	if err != nil {
		return nil, fmt.Errorf("unmarshal dezhou to start notify failed: %v", err)
	}

	return toStartNotify, nil
}

// ParseClubDeZhouOperationNotifyPacket 解析德州扑克获取操作权通知数据包
func ParseClubDeZhouOperationNotifyPacket(data []byte) (*pb.ClubDeZhouOperationNotify, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析获取操作权通知数据
	operationNotify := &pb.ClubDeZhouOperationNotify{}
	err = proto.Unmarshal(body, operationNotify)
	if err != nil {
		return nil, fmt.Errorf("unmarshal dezhou operation notify failed: %v", err)
	}

	return operationNotify, nil
}

// BuildClubDeZhouOperationReq 构造德州扑克操作请求数据包
func BuildClubDeZhouOperationReq(nOperation int32, nRaise float64) ([]byte, error) {
	// 创建德州扑克操作请求对象
	operationReq := &pb.ClubDeZhouOpReq{
		// Replace 'NOperation' with the correct field name from your pb.ClubDeZhouOpReq definition.
		// For example, if the correct field is 'NOpType', use:
		// NOpType: &nOperation, // 操作类型
		// Replace 'NParam' if necessary as well.
		NOpButton: &nOperation, // 操作类型
		NRaise:    &nRaise,     // 操作参数
	}

	// 序列化德州扑克操作请求对象
	operationData, err := proto.Marshal(operationReq)
	if err != nil {
		return nil, fmt.Errorf("marshal dezhou operation request failed: %v", err)
	}

	return BuildPacket(DEZHOU_MAIN, ClubDeZhouOpReq_CMD, operationData), nil
}
