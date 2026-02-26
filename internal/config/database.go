package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

//
//
//

func validateSqliteDatabaseConfig(conf *SqliteDatabaseConfig) error {
	absPath, err := filepath.Abs(conf.File)
	if err != nil {
		return err
	}

	dir, _ := filepath.Split(absPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.OpenFile(absPath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}

	//

	conf.File = absPath
	return file.Close()
}

//

func validateDatabaseCredentials(conf *DatabaseCredentials, dbType DatabaseType) error {
	if strings.TrimSpace(conf.Host) == "" {
		return fmt.Errorf("%s database host can not be empty", dbType)
	}

	if strings.TrimSpace(conf.Username) == "" {
		return fmt.Errorf("%s database username can not be empty", dbType)
	}

	if strings.TrimSpace(conf.Password) == "" {
		return fmt.Errorf("%s database password can not be empty", dbType)
	}

	if strings.TrimSpace(conf.Name) == "" {
		return fmt.Errorf("%s database name can not be empty", dbType)
	}

	//

	return nil
}

func validatePostgresDatabaseConfig(conf *PostgresDatabaseConfig) error {
	if err := validateDatabaseCredentials(&conf.DatabaseCredentials, DatabaseTypePostgres); err != nil {
		return err
	}

	if !slices.Contains([]string{"disable", "allow", "prefer", "require", "verify-ca", "verify-full"}, conf.SSLMode) {
		return fmt.Errorf("invalid %s database sslmode", DatabaseTypePostgres)
	}

	return nil
}

func validateMySQLDatabaseConfig(conf *MySQLDatabaseConfig) error {
	return validateDatabaseCredentials(&conf.DatabaseCredentials, DatabaseTypePostgres)
}

//
//
//

func validateDatabaseConfig(conf *DatabaseConfig) error {
	switch conf.Type {
	case DatabaseTypeSqlite:
		return validateSqliteDatabaseConfig(&conf.Sqlite)
	case DatabaseTypePostgres:
		return validatePostgresDatabaseConfig(&conf.Postgres)
	case DatabaseTypeMySQL:
		return validateMySQLDatabaseConfig(&conf.MySQL)
	default:
		return errors.New("invalid database type")
	}
}
