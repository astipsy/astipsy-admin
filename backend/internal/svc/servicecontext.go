package svc

import (
	"backend/internal/config"
	"backend/internal/middleware"
	"log"
	"os"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ServiceContext struct {
	Config      config.Config
	DB          *gorm.DB
	AdminAccess rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {

	db, err := gorm.Open(mysql.Open(c.DataSource), &gorm.Config{
		Logger: logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
			logger.Config{
				SlowThreshold:             time.Second, // 慢 SQL 阈值
				LogLevel:                  logger.Info, // 日志级别
				IgnoreRecordNotFoundError: false,       // 忽略ErrRecordNotFound错误
				Colorful:                  true,        // 禁用彩色打印
			},
		),
	})
	if err != nil {
		logx.Info("connection mysql failed:", err)
		panic("connection mysql failed:")
	}

	logx.Info("connection mysql success")

	return &ServiceContext{
		Config:      c,
		DB:          db,
		AdminAccess: middleware.NewAdminAccessMiddleware(db).Handle,
	}
}
