package protocol

import (
	"aibackend/pb"
	"fmt"

	"google.golang.org/protobuf/proto"
)

// BuildLoginPacket 构造登录数据包
func BuildLoginPacket(accounts, password string) ([]byte, error) {
	// 创建登录请求对象
	logonReq := &pb.Ruq_Logon{
		Accounts:     &accounts,
		Password:     &password,
		Type:         func() *int32 { v := int32(1); return &v }(),
		SysVersion:   func() *string { v := "1.0.0"; return &v }(),
		Models:       func() *string { v := "iPhone"; return &v }(),
		Channel:      func() *string { v := "official"; return &v }(),
		SPlatform:    func() *string { v := "ios"; return &v }(),
		SVersions:    func() *string { v := "1.0.0"; return &v }(),
		Location:     func() *string { v := "Beijing"; return &v }(),
		SGps:         func() *string { v := "116.404,39.915"; return &v }(),
		SDeviceModel: func() *string { v := "iPhone 12"; return &v }(),
	}

	// 序列化登录请求对象
	logonData, err := proto.Marshal(logonReq)
	if err != nil {
		return nil, fmt.Errorf("marshal logon request failed: %v", err)
	}

	return BuildPacket(LOGON_MAIN, SUB_REQ_LOGON, logonData), nil
}

// ParseLoginPacket 解析登录数据包
func ParseLoginPacket(data []byte) (*pb.Rup_Logon, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析登录数据
	logonRep := &pb.Rup_Logon{}
	err = proto.Unmarshal(body, logonRep)
	if err != nil {
		return nil, fmt.Errorf("unmarshal logon request failed: %v", err)
	}

	return logonRep, nil
}

func BuildHeatBeatData() []byte {
	return BuildPacket(0, 0, nil)
}
