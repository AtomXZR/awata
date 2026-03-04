package adapters

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/atomxzr/awata/internal/config"
	"github.com/atomxzr/awata/internal/storage/types"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

//

func s3ErrorToFSError(err error) error {
	if err == nil {
		return nil
	}

	resp := minio.ToErrorResponse(err)

	switch resp.Code {
	case "NoSuchKey":
		return fs.ErrNotExist
	case "AccessDenied":
		return fs.ErrPermission
	case "InvalidBucketName":
		return fs.ErrInvalid
	default:
		return err
	}
}

func s3GetUserMetadata(headers http.Header) types.UserMetadata {
	out := make(types.UserMetadata)

	for k, hv := range headers {
		nk := types.NormalizeUserMetadataKey(k)

		if !strings.HasPrefix(nk, "x-amz-meta-") {
			continue
		}

		//

		if len(hv) == 0 {
			continue
		}

		//

		key := strings.TrimPrefix(nk, "x-amz-meta-")
		out[key] = hv[0]
	}

	return out
}

//

type S3Storage struct {
	client *minio.Client

	bucket string
}

//

func (storage *S3Storage) Get(ctx context.Context, key string) (*types.GetResult, error) {
	reader, err := storage.client.GetObject(ctx, storage.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, s3ErrorToFSError(err)
	}

	stat, err := reader.Stat()
	if err != nil {
		return nil, s3ErrorToFSError(err)
	}

	return &types.GetResult{
		Reader: reader,
		Info: types.FileInfo{
			ETag:        stat.ETag,
			ContentType: stat.ContentType,
			Size:        stat.Size,

			UserMetadata: s3GetUserMetadata(stat.Metadata),
		},
	}, nil
}

func (storage *S3Storage) Put(ctx context.Context, key string, reader io.Reader, size int64, opts types.PutOptions) error {
	_, err := storage.client.PutObject(ctx, storage.bucket, key, reader, size, minio.PutObjectOptions{
		UserMetadata: types.NormalizeUserMetadata(opts.UserMetadata),
		ContentType:  opts.ContentType,
	})

	return s3ErrorToFSError(err)
}

func (storage *S3Storage) Delete(ctx context.Context, key string) error {
	return storage.client.RemoveObject(ctx, storage.bucket, key, minio.RemoveObjectOptions{})
}

func (storage *S3Storage) Stat(ctx context.Context, key string) (*types.FileInfo, error) {
	objInfo, err := storage.client.StatObject(ctx, storage.bucket, key, minio.StatObjectOptions{})
	if err != nil {
		return nil, s3ErrorToFSError(err)
	}

	//

	return &types.FileInfo{
		ContentType: objInfo.ContentType,
		Size:        objInfo.Size,

		UserMetadata: s3GetUserMetadata(objInfo.Metadata),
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
		return nil, s3ErrorToFSError(err)
	}

	//

	ctx := context.Background()

	//

	timeoutCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	bucketExist, err := client.BucketExists(timeoutCtx, conf.Bucket)
	cancel()
	if err != nil {
		return nil, s3ErrorToFSError(err)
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
