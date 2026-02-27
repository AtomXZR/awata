package types

import (
	"context"
	"io"
	"strings"
)

//

type UserMetadata map[string]string

func NormalizeUserMetadataKey(key string) string {
	return strings.ToLower(key)
}

func NormalizeUserMetadata(umetadata UserMetadata) UserMetadata {
	if umetadata == nil {
		return nil
	}

	//

	out := make(UserMetadata, len(umetadata))
	for k, v := range umetadata {
		nk := NormalizeUserMetadataKey(k)
		out[nk] = v
	}

	//

	return out
}

//

type FileMetadata struct {
	ContentType string
	Size        int64

	UserMetadata UserMetadata
}

type PutOptions struct {
	UserMetadata UserMetadata
	ContentType  string
}

type StorageAccess interface {
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Put(ctx context.Context, key string, reader io.Reader, size int64, opts PutOptions) error
	// PutRWS(ctx context.Context, key string, rws ReaderWithSize) error
	Delete(ctx context.Context, key string) error
	Stat(ctx context.Context, key string) (*FileMetadata, error)
}

//

/*
type ReaderWithSize struct {
	Reader io.Reader
	Size   int64
}

func CreateReaderWithSize(reader io.Reader, size int64) *ReaderWithSize {
	return &ReaderWithSize{
		Reader: reader,
		Size:   size,
	}
}
*/
