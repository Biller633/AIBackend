package models

import (
	"database/sql/driver"
	"fmt"
	"time"

	"github.com/rs/xid"
)

type IdReq struct {
	ID int64 `binding:"required" json:"id" form:"id"` //id
}

type TokenData struct {
	Code   int    `json:"code"` //错误码,200执行成功;其他码执行错误,错误信息参考msg
	Expire string `json:"expire"`
	Token  string `json:"token"`
}

type RespData struct {
	Code  int         `json:"code"`            //错误码,200执行成功;其他码执行错误,错误信息参考msg
	Msg   interface{} `json:"msg,omitempty"`   //返回描述
	Data  interface{} `json:"data,omitempty"`  //数据
	Total int         `json:"total,omitempty"` //数据总量
	Sum   interface{} `json:"sum,omitempty"`   //补充数据
	Extra interface{} `json:"extra,omitempty"` //补充数据

}

const (
	YYYYMMDDHHMISS = "2006-01-02 15:04:05" //常规类型
)

type JSONTime struct {
	time.Time
}

// MarshalJSON on JSONTime format Time field with %Y-%m-%d %H:%M:%S
func (t JSONTime) MarshalJSON() ([]byte, error) {
	formatted := fmt.Sprintf("\"%s\"", t.Format(YYYYMMDDHHMISS))
	//formatted := fmt.Sprintf("%s", t.Format(YYYYMMDDHHMISS))
	return []byte(formatted), nil
}

// Value insert timestamp into mysql need this function.
func (t JSONTime) Value() (driver.Value, error) {
	var zeroTime time.Time
	if t.Time.UnixNano() == zeroTime.UnixNano() {
		return nil, nil
	}
	return t.Time, nil
}

// Scan valueof time.Time
func (t *JSONTime) Scan(v interface{}) error {
	value, ok := v.(time.Time)
	if ok {
		*t = JSONTime{Time: value}
		return nil
	}
	return fmt.Errorf("can not convert %v to timestamp", v)
}
func (t *JSONTime) UnmarshalJSON(data []byte) error {
	// Ignore null, like in the main JSON package.
	if string(data) == "null" {
		return nil
	}
	// Fractional seconds are handled implicitly by Parse.
	var err error
	(*t).Time, err = time.ParseInLocation(YYYYMMDDHHMISS, string(data), time.Local)
	return err
}
func GenOrderID() string {
	return xid.New().String()
}
