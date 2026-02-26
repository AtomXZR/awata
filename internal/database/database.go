package database

import (
	"sync"

	"github.com/atomxzr/awata/internal/config"
	"github.com/atomxzr/awata/internal/database/adapters"
	"gorm.io/gorm"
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

		connx, connxError = gorm.Open(dialector, &gorm.Config{})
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
