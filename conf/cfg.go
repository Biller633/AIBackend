package conf

import (
	"aibackend/common/config"
)

var GlobalCfg SysConfig

type SysConfig struct {
	CommonCfg config.Config
	AppCfg    AppConfig
}
type AppConfig struct {
	Debug          int
	TelToken       string
	ChatID         int64
	StaticPath     string
	AuthStaticPath string
	StaticAddr     string
	AuthStaticAddr string
}
