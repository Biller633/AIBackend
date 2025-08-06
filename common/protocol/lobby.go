package protocol

import (
	"aibackend/pb"
	"fmt"

	"google.golang.org/protobuf/proto"
)

func BuildLobbyLoginPacket(nUserID int32) ([]byte, error) {
	// 创建大厅登录请求对象
	logonReq := &pb.LogonReq{
		NUserID: &nUserID,
	}

	// 序列化请求对象
	data, err := proto.Marshal(logonReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal logon request: %v", err)
	}

	// 构建通用数据包
	packet := BuildPacket(LOBBY_MAIN, LogonReq_CMD, data)
	return packet, nil
}

func ParseLobbyLoginPacket(data []byte) (*pb.LogonRsp, error) {
	_, _, body, err := ParsePacket(data)
	if err != nil {
		return nil, err
	}
	// 解析响应对象
	logonRsp := &pb.LogonRsp{}
	if err := proto.Unmarshal(body, logonRsp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal logon response: %v", err)
	}
	return logonRsp, nil
}
