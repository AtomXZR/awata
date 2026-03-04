package adapters

import (
	"fmt"
	"net/url"

	"github.com/atomxzr/awata/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

//

func OpenMySQL(conf config.MySQLDatabaseConfig) gorm.Dialector {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", conf.Username, conf.Password, conf.Host, conf.Port, url.PathEscape(conf.Name))

	return mysql.Open(dsn)
}
