package adapters

import (
	"fmt"
	"time"

	"github.com/atomxzr/awata/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

//

func OpenPostgres(conf config.PostgresDatabaseConfig) gorm.Dialector {
	tz := time.Now().Location().String()

	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s", conf.Host, conf.Port, conf.Username, conf.Password, conf.Name, conf.SSLMode, tz)

	return postgres.Open(dsn)
}
