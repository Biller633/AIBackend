package config

import (
	"aibackend/common/logger"
	"strings"
	"time"
)

type AirobotRpc struct {
	Server string `yaml:"server" json:"server"` // AI机器人RPC服务地址
}

type GameRpc struct {
	Server string `yaml:"server" json:"server"` // 游戏RPC服务地址
}

// Config 全局的配置
type Config struct {
	DataSource DataSource    `yaml:"data_source" json:"data_source"`
	Readonly   DataSource    `yaml:"readonly" json:"readonly"`
	Server     Server        `yaml:"server" json:"server"`
	Redis      Redis         `yaml:"redis" json:"redis"`
	Jwt        Jwt           `yaml:"jwt" json:"jwt"`
	Nsq        Nsq           `yaml:"nsq" json:"nsq"`
	Es         Es            `yaml:"es" json:"es"`
	Casbin     Casbin        `yaml:"casbin" json:"casbin"`
	Logging    logger.Config `yaml:"logging" json:"logging"`
	AirobotRpc AirobotRpc    `yaml:"airobot_rpc" json:"airobot_rpc"` // AI机器人RPC服务地址
	GameRpc    GameRpc       `yaml:"game_rpc" json:"game_rpc"`       // 游戏RPC服务地址
}

type Casbin struct {
	Dir string `yaml:"dir" json:"dir"`
}

// Server 内部服务配置
type Server struct {
	Mode    string `yaml:"mode" json:"mode"`       // 模式："debug"、"release"
	Network string `yaml:"network" json:"network"` // 网络类型，tcp、unix
	Bind    string `yaml:"bind" json:"bind"`       // 监听地址
}

func (s *Server) IsDebug() bool {
	return strings.ToLower(s.Mode) == "debug"
}

// Endpoint 配置外部服务地址
type Endpoint struct {
	// 网络类型，tcp、unix
	Network string `yaml:"network" json:"network"`
	Addr    string `yaml:"addr" json:"addr"`
}

// DataSource 数据源配置
type DataSource struct {
	Name        string
	Username    string        `yaml:"username" json:"username"`
	Password    string        `yaml:"password" json:"password"`
	URL         string        `yaml:"url" json:"url"`
	Dialect     string        `yaml:"dialect" json:"dialect"`
	MaxIdle     int           `yaml:"max-idle" json:"max_idle"`
	MaxConns    int           `yaml:"max-conns" json:"max_conns"`
	MaxLifetime time.Duration `yaml:"max-lifetime" json:"max_lifetime"`
	Debug       bool          `yaml:"debug" json:"debug"`
}

// Redis redis配置
type Redis struct {
	Enable          bool          `yaml:"enable" json:"enable"`
	Password        string        `yaml:"password" json:"password"`
	MaxActive       int           `yaml:"max_active" json:"max_active"`
	MaxIdle         int           `yaml:"max_idle" json:"max_idle"`
	IdleTimeout     time.Duration `yaml:"idle_timeout" json:"idle_timeout"`
	MaxConnLifetime time.Duration `yaml:"max_conn_lifetime" json:"max_conn_lifetime"`
	Server          string        `yaml:"server" json:"server"`
	Db              int           `yaml:"db" json:"db"`
	Sentinel        Sentinel      `yaml:"sentinel" json:"sentinel"`
}

// Sentinel redis哨兵模式配置
type Sentinel struct {
	Addrs      []string `yaml:"addrs" json:"addrs"`
	MasterName string   `yaml:"master_name" json:"master_name"`
}

// Jwt jwt认证配置
type Jwt struct {
	AuthKey    string        `yaml:"auth-key" json:"auth_key"`
	Timeout    time.Duration `yaml:"timeout" json:"timeout"`
	MaxRefresh time.Duration `yaml:"max_refresh" json:"max_refresh"`
}

// Nsq 配置
type Nsq struct {
	NsqdTcpAddr         string   `yaml:"nsqd_tcp_addr" json:"nsqd_tcp_addr"`                 // nsqd 地址
	NsqLookUpAddrs      []string `yaml:"nsq_look_up_addrs" json:"nsq_look_up_addrs"`         // nsq lookup 地址
	LookupdPollInterval int      `yaml:"look_up_poll_interval" json:"look_up_poll_interval"` // Lookupd重连间隔时间 秒
	NsqLogLevel         int      `yaml:"nsq_log_level" json:"nsq_log_level"`                 // nsq 日志级别
}

// Es elasticsearch 配置
type Es struct {
	Addrs []string `yaml:"addrs" json:"addrs"` // es 地址
}
