package storage

import (
	"sync"

	"github.com/atomxzr/awata/internal/config"
	"github.com/atomxzr/awata/internal/storage/adapters"
	"github.com/atomxzr/awata/internal/storage/types"
)

//

type PutOptions = types.PutOptions

//

var once sync.Once
var storageInst types.StorageAccess
var storageErr error

//

func GetStorage() types.StorageAccess {
	once.Do(func() {
		conf := config.GetConf()

		storageInst, storageErr = adapters.Open(&conf.Storage)
	})

	return storageInst
}

//

func GetStorageError() error {
	return storageErr
}
