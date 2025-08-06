package ds

import (
	"fmt"
	"time"

	"aibackend/common/config"
	"aibackend/common/logger"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jinzhu/gorm"
)

var (
	DB     *gorm.DB // master数据库
	ReadDB *gorm.DB // 数据库只读实例
)

// NewDS 创建新的数据库访问对象
func NewDS(dataSource config.DataSource) (db *gorm.DB, err error) {
	db, err = gorm.Open(dataSource.Dialect, dataSource.URL)
	if err != nil {
		fmt.Printf("Pg connect error %v", err)
		return
	}
	if db.Error != nil {
		err = db.Error
		fmt.Printf("Database error %v", err)
		return
	}
	db.BlockGlobalUpdate(true)
	if dataSource.Debug {
		db = db.LogMode(true)
		db.SetLogger(ormLogger{Logger: logger.StdLogger()})
	}
	db.DB().SetMaxIdleConns(dataSource.MaxIdle)
	db.DB().SetConnMaxLifetime(dataSource.MaxLifetime * time.Minute)
	db.DB().SetMaxOpenConns(dataSource.MaxConns)
	return
}

// InitDS 初始化数据库连接
func InitDS(cfg config.Config) {
	var err error
	DB, err = NewDS(cfg.DataSource)
	if err != nil {
		panic(err)
	}

	if cfg.Readonly.URL != "" {
		var e error
		ReadDB, e = NewDS(cfg.Readonly)
		if e != nil {
			panic(e)
		}
	}
}

// CloseDB 关闭数据库连接
func CloseDB(db *gorm.DB) {
	if db != nil {
		e := db.Close()
		if e != nil {
			fmt.Printf("pg close error %v", e)
		}
	}
}

type ormLogger struct {
	logger.Logger
}

func (o ormLogger) Print(v ...interface{}) {
	o.Info(gorm.LogFormatter(v...)...)
}
