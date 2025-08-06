package queue

import (
	"encoding/json"

	"github.com/nsqio/go-nsq"
)

var NsqProducer *nsq.Producer

// 推送任务
type TxMsg struct {
	TxType   int
	Uid      uint64
	TableNum string
	ProID    uint64
}

func (c *TxMsg) MarshalBinary() (data []byte, err error) {
	return json.Marshal(c)
}

func (c *TxMsg) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, c)
}

type TelMsg struct {
	Msg string
}

func (t *TelMsg) MarshalBinary() (data []byte, err error) {
	return json.Marshal(t)
}

func (t *TelMsg) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, t)
}
