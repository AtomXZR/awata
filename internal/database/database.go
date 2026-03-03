package database

import (
	"sync"

	"github.com/atomxzr/awata/internal/config"
	"github.com/atomxzr/awata/internal/database/adapters"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

//

var once sync.Once
var connx *gorm.DB
var connxError error

func GetConnection() *gorm.DB {
	once.Do(func() {
		conf := config.GetConf()

		var dialector gorm.Dialector
		dialector, connxError = adapters.Open(&conf.Database)
		if connxError != nil {
			return
		}

		//

		var gormLogLevel gormlogger.LogLevel

		if conf.LogLevel == "debug" {
			gormLogLevel = gormlogger.Info
		} else {
			gormLogLevel = gormlogger.Silent
		}

		//

		connx, connxError = gorm.Open(dialector, &gorm.Config{
			Logger: gormlogger.Default.LogMode(gormLogLevel),
		})
		if connxError != nil {
			return
		}

		//

		if connxError = migrate(connx); connxError != nil {
			return
		}
	})

	return connx
}

func GetConnectionError() error {
	return connxError
}
