package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func validateLocalStorageConfig(localStorageConfig *LocalStorageConfig) error {
	absPath, err := filepath.Abs(localStorageConfig.Root)
	if err != nil {
		return err
	}

	//

	info, err := os.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return os.MkdirAll(absPath, 0755)
		}

		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("local storage root exists but is not a directory: %s", absPath)
	}

	//

	localStorageConfig.Root = absPath
	return nil
}

//

func validateS3StorageConfig(s3StorageConfig *S3StorageConfig) error {
	if strings.TrimSpace(s3StorageConfig.Endpoint) == "" {
		return errors.New("s3 endpoint cannot be empty")
	}

	if strings.TrimSpace(s3StorageConfig.Bucket) == "" {
		return errors.New("s3 bucket cannot be empty")
	}

	if strings.TrimSpace(s3StorageConfig.AccessKey) == "" {
		return errors.New("s3 access key cannot be empty")
	}

	if strings.TrimSpace(s3StorageConfig.SecretKey) == "" {
		return errors.New("s3 secret key cannot be empty")
	}

	//

	return nil
}

//
//
//

func validateStorageConfig(storageConfig *StorageConfig) error {
	switch storageConfig.Type {
	case StorageTypeLocal:
		return validateLocalStorageConfig(&storageConfig.Local)
	case StorageTypeS3:
		return validateS3StorageConfig(&storageConfig.S3)
	default:
		return errors.New("invalid storage type")
	}
}
