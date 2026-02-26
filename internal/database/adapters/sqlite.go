package adapters

import (
	"github.com/atomxzr/awata/internal/config"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

//

func OpenSqlite(conf config.SqliteDatabaseConfig) gorm.Dialector {
	return sqlite.Open(conf.File)
}
