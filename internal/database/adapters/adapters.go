package adapters

import (
	"fmt"

	"github.com/atomxzr/awata/internal/config"
	"gorm.io/gorm"
)

//

func Open(conf *config.DatabaseConfig) (gorm.Dialector, error) {
	switch conf.Type {
	case config.DatabaseTypeSqlite:
		return OpenSqlite(conf.Sqlite), nil
	case config.DatabaseTypePostgres:
		return OpenPostgres(conf.Postgres), nil
	case config.DatabaseTypeMySQL:
		return OpenMySQL(conf.MySQL), nil
	default:
		return nil, fmt.Errorf("unsupported database type: %s", conf.Type)
	}
}
