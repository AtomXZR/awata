package adapters

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/atomxzr/awata/internal/config"
	"github.com/atomxzr/awata/internal/storage/types"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

//

type S3Storage struct {
	client *minio.Client

	bucket string
}

//

func (storage *S3Storage) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	return storage.client.GetObject(ctx, storage.bucket, key, minio.GetObjectOptions{})
}

func (storage *S3Storage) Put(ctx context.Context, key string, reader io.Reader, size int64, opts types.PutOptions) error {
	_, err := storage.client.PutObject(ctx, storage.bucket, key, reader, size, minio.PutObjectOptions{
		UserMetadata: types.NormalizeUserMetadata(opts.UserMetadata),
		ContentType:  opts.ContentType,
	})

	return err
}

func (storage *S3Storage) Delete(ctx context.Context, key string) error {
	return storage.client.RemoveObject(ctx, storage.bucket, key, minio.RemoveObjectOptions{})
}

func (storage *S3Storage) Stat(ctx context.Context, key string) (*types.FileMetadata, error) {
	objInfo, err := storage.client.StatObject(ctx, storage.bucket, key, minio.StatObjectOptions{})
	if err != nil {
		return nil, err
	}

	//

	return &types.FileMetadata{
		ContentType: objInfo.ContentType,
		Size:        objInfo.Size,

		UserMetadata: types.NormalizeUserMetadata(types.UserMetadata(objInfo.UserMetadata)),
	}, nil
}

//
//
//

func S3StorageAdapter(conf *config.S3StorageConfig) (*S3Storage, error) {
	client, err := minio.New(conf.Endpoint, &minio.Options{
		Creds:        credentials.NewStaticV4(conf.AccessKey, conf.SecretKey, ""),
		Secure:       conf.UseSSL,
		BucketLookup: minio.BucketLookupAuto,
		Region:       conf.Region,
	})
	if err != nil {
		return nil, err
	}

	//

	ctx := context.Background()

	//

	timeoutCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	bucketExist, err := client.BucketExists(timeoutCtx, conf.Bucket)
	cancel()
	if err != nil {
		return nil, err
	}

	if !bucketExist {
		return nil, fmt.Errorf("bucket %s does not exist", conf.Bucket)
	}

	//

	return &S3Storage{
		client: client,
		bucket: conf.Bucket,
	}, nil
}
