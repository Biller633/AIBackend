package protocol

import (
	"encoding/binary"
	"fmt"
)

// BuildPacket 构造通用数据包
func BuildPacket(mainCmd, subCmd uint16, data []byte) []byte {
	// 构造消息包
	// 消息头：8字节
	// - uint8NetVersion (1字节)
	// - uint8CheckCode (1字节)
	// - uint16PacketSize (2字节)
	// - uint16MainCmd (2字节)
	// - uint16SubCmd (2字节)
	// 消息体：2字节长度 + protobuf数据
	message := make([]byte, 8+2+len(data))

	// 写入消息头
	message[0] = 0                                                    // uint8NetVersion
	message[1] = 0                                                    // uint8CheckCode
	binary.LittleEndian.PutUint16(message[2:4], uint16(len(message))) // uint16PacketSize
	binary.LittleEndian.PutUint16(message[4:6], mainCmd)              // uint16MainCmd
	binary.LittleEndian.PutUint16(message[6:8], subCmd)               // uint16SubCmd

	// 写入消息体长度
	binary.LittleEndian.PutUint16(message[8:10], uint16(len(data)))

	// 写入消息体
	copy(message[10:], data)

	return message
}

// ParsePacket 解析通用数据包
func ParsePacket(data []byte) (uint16, uint16, []byte, error) {
	if len(data) < 10 {
		return 0, 0, nil, fmt.Errorf("invalid packet length")
	}

	// 读取消息头
	_ = data[0]
	_ = data[1]
	_ = binary.LittleEndian.Uint16(data[2:4])
	mainCmd := binary.LittleEndian.Uint16(data[4:6])
	subCmd := binary.LittleEndian.Uint16(data[6:8])
	_ = binary.LittleEndian.Uint16(data[8:10])

	// 返回主命令、子命令和消息体
	return mainCmd, subCmd, data[10:], nil
}
