package protocol

import (
	"aibackend/pb"
	"fmt"

	"google.golang.org/protobuf/proto"
)

// BuildRegisterPacket 构造注册请求数据包
func BuildRegisterPacket(accounts, password string) ([]byte, error) {
	// 创建注册请求对象
	registerReq := &pb.Ruq_Regist{
		Accounts:   &accounts,
		Password:   &password,
		NickName:   func() *string { v := accounts; return &v }(), // 使用账号作为昵称
		Sex:        func() *int32 { v := int32(0); return &v }(),  // 默认性别为男
		SysVersion: func() *string { v := "chrome"; return &v }(),
		Models:     func() *string { v := `{"nType":1,"sValue":"0000"}`; return &v }(),
		Channel:    func() *string { v := "10000000002"; return &v }(),
		IP:         func() *string { v := "127.0.0.1"; return &v }(),
		PhoneType:  func() *string { v := "PC"; return &v }(),
		SPlatform:  func() *string { v := "clubWeb"; return &v }(),
		SVersions:  func() *string { v := "1.0.25.0102030405"; return &v }(),
		Location:   func() *string { v := "Beijing"; return &v }(),
	}

	// 序列化注册请求对象
	registerData, err := proto.Marshal(registerReq)
	if err != nil {
		return nil, fmt.Errorf("marshal register request failed: %v", err)
	}

	return BuildPacket(LOGON_MAIN, SUB_REQ_REGISTER, registerData), nil
}

// ParseRegisterPacket 解析注册响应数据包
func ParseRegisterPacket(data []byte) (*pb.Rup_Regist, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}

	// 解析注册响应数据
	registerRep := &pb.Rup_Regist{}
	err = proto.Unmarshal(body, registerRep)
	if err != nil {
		return nil, fmt.Errorf("unmarshal register response failed: %v", err)
	}

	return registerRep, nil
}
