package config

import (
	"errors"
	"log/slog"
	"os"
	"strings"
	"sync"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

//

//

const APP_NAME string = "awata"

//region Validators

func validateAvatarConfig(conf *AvatarConfig) error {
	//TODO: Validate avatarConfig.Default

	if conf.DefaultSize < 1 {
		return errors.New("avatar default size cannot be less than 1")
	}

	//

	/*
		if !slices.Contains(conf.PresetSizes, conf.DefaultSize) {
			conf.PresetSizes = append(conf.PresetSizes, conf.DefaultSize)
		}
	*/

	return nil
}

//
//
//

func validateConfig(conf *Config) error {
	if strings.TrimSpace(conf.Secret) == "" {
		return errors.New("secret can not be empty")
	}

	//

	if err := validateAvatarConfig(&conf.Avatar); err != nil {
		return err
	}

	//

	if err := validateStorageConfig(&conf.Storage); err != nil {
		return err
	}

	//

	if err := validateDatabaseConfig(&conf.Database); err != nil {
		return err
	}

	//

	return nil
}

//endregion Validators

//
//
//

var once sync.Once
var conf Config
var confErr error

func GetLoadError() error {
	return confErr
}

func GetConf() *Config {
	once.Do(func() {
		confErr = godotenv.Load()
		if confErr != nil {
			return
		}

		confErr = envconfig.Process(APP_NAME, &conf)
		if confErr != nil {
			return
		}

		//

		if confErr = validateConfig(&conf); confErr != nil {
			return
		}
	})

	//

	return &conf
}

func PrintUsage() {
	if err := envconfig.Usagef(APP_NAME, &conf, os.Stdout, envconfig.DefaultListFormat); err != nil {
		panic(err)
	}
}

// Misc

func GetLoggerLevel() slog.Level {
	switch strings.ToLower(conf.LogLevel) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
