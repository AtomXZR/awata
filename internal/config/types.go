package config

//

type AvatarConfig struct {
	Default       string `default:"mp"`
	DefaultSize   int    `split_words:"true" default:"256"`
	DefaultFormat string `default:"png"`
	// PresetSizes []int  `split_words:"true" default:""`
}

//region StorageConfig

type StorageType string

const (
	StorageTypeLocal StorageType = "local"
	StorageTypeS3    StorageType = "s3"
)

type LocalStorageConfig struct {
	Root string `default:"./data"`
}

type S3StorageConfig struct {
	Endpoint  string
	Bucket    string
	AccessKey string `split_words:"true"`
	SecretKey string `split_words:"true"`
	UseSSL    bool   `split_words:"true" default:"true"`
	Region    string `default:""`
}

type StorageConfig struct {
	Type StorageType `default:"local"`

	Local LocalStorageConfig
	S3    S3StorageConfig
}

//endregion StorageConfig

//region DatabaseConfig

type DatabaseType string

const (
	DatabaseTypeSqlite   DatabaseType = "sqlite"
	DatabaseTypePostgres DatabaseType = "postgres"
	DatabaseTypeMySQL    DatabaseType = "mysql"
)

type DatabaseCredentials struct {
	Host     string
	Username string
	Password string
	Name     string
}

type SqliteDatabaseConfig struct {
	File string `default:"./db.sqlite"`
}

type PostgresDatabaseConfig struct {
	DatabaseCredentials

	Port    int    `default:"5432"`
	SSLMode string `split_words:"true" default:"disable"`
}

type MySQLDatabaseConfig struct {
	DatabaseCredentials

	Port int `default:"3306"`
}

type DatabaseConfig struct {
	Type DatabaseType `default:"sqlite"`

	Sqlite   SqliteDatabaseConfig
	Postgres PostgresDatabaseConfig
	MySQL    MySQLDatabaseConfig
}

//endregion DatabaseConfig

type Config struct {
	Secret string `required:"true"`
	Port   int    `default:"3666"` // DOOM! uwu

	Avatar   AvatarConfig
	Storage  StorageConfig
	Database DatabaseConfig

	// Misc

	LogLevel string `split_words:"true" default:"info"`
}
