package adapters

import (
	"fmt"

	"github.com/atomxzr/awata/internal/config"
	"github.com/atomxzr/awata/internal/storage/types"
)

//

func Open(conf *config.StorageConfig) (types.StorageAccess, error) {
	switch conf.Type {
	case config.StorageTypeLocal:
		return LocalStorageAdapter(&conf.Local)
	case config.StorageTypeS3:
		return S3StorageAdapter(&conf.S3)
	default:
		return nil, fmt.Errorf("unsupported storage type: %s", conf.Type)
	}
}
