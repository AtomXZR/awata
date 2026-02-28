package adapters

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/atomxzr/awata/internal/config"
	"github.com/atomxzr/awata/internal/storage/types"
	"github.com/cespare/xxhash/v2"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

//

func localStorageNormalizePath(p string) string {
	if p == "" {
		return "/"
	}

	// unix separators only uwu
	p = strings.ReplaceAll(p, "\\", "/")

	// strip drive letter
	if len(p) >= 2 && p[1] == ':' {
		p = p[2:]
	}

	p = path.Clean("/" + p)

	return p
}

func localStorageHashPath(p string) string {
	if p == "" {
		return ""
	}

	hash := xxhash.Sum64String(p)

	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], hash)

	return hex.EncodeToString(buf[:])
}

func localStorageHashToBaseDir(root string, h string) (basedir string) {
	seg1 := h[0:2]
	seg2 := h[2:4]
	rest := h[4:]

	//

	basedir = filepath.Join(root, seg1, seg2, rest)

	//

	return
}

func localStorageBaseDirWithFile(baseDir string) (file string, metafile string) {
	file = filepath.Join(baseDir, "data.bin")
	metafile = filepath.Join(baseDir, "meta.json")

	return
}

func localStorageKeyToPath(root string, key string) (basedir string, file string, metafile string) {
	normkey := localStorageNormalizePath(key)
	hash := localStorageHashPath(normkey)

	//

	basedir = localStorageHashToBaseDir(root, hash)
	file, metafile = localStorageBaseDirWithFile(basedir)

	//

	return
}

//

func localStorageGetUserMetadata(gj gjson.Result) types.UserMetadata {
	out := make(types.UserMetadata)

	for k, v := range gj.Map() {
		nk := types.NormalizeUserMetadataKey(k)
		out[nk] = v.String()
	}

	return out
}

func localStorageGetFileInfo(metafile string) (*types.FileInfo, error) {
	metajson, err := os.ReadFile(metafile)
	if err != nil {
		return nil, err
	}

	meta := gjson.ParseBytes(metajson)

	//

	return &types.FileInfo{
		ContentType: meta.Get("content-type").String(),
		Size:        meta.Get("size").Int(),

		UserMetadata: localStorageGetUserMetadata(meta.Get("user-metadata")),
	}, nil
}

//

type LocalStorage struct {
	root string
}

//

func (storage *LocalStorage) Get(ctx context.Context, key string) (*types.GetResult, error) {
	_, file, metafile := localStorageKeyToPath(storage.root, key)
	fp, err := os.Open(file)
	if err != nil {
		return nil, err
	}

	//

	filei, err := localStorageGetFileInfo(metafile)
	if err != nil {
		return nil, err
	}

	//

	return &types.GetResult{
		Reader: fp,
		Info:   *filei,
	}, nil
}

func (storage *LocalStorage) Put(ctx context.Context, key string, reader io.Reader, size int64, opts types.PutOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	basedir, filepath, metafilepath := localStorageKeyToPath(storage.root, key)

	if err := os.MkdirAll(basedir, 0755); err != nil {
		return err
	}

	//

	dataTmp := filepath + ".tmp"
	metaTmp := metafilepath + ".tmp"

	//

	file, err := os.OpenFile(dataTmp, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	//

	if _, err := io.CopyN(file, reader, size); err != nil {
		return err
	}

	if err := file.Sync(); err != nil {
		return err
	}

	//

	metastring, _ := sjson.Set("", "content-type", opts.ContentType)
	metastring, _ = sjson.Set(metastring, "size", size)
	metastring, _ = sjson.Set(metastring, "user-metadata", opts.UserMetadata)

	//

	metafile, err := os.OpenFile(metaTmp, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer metafile.Close()

	//

	if _, err := metafile.WriteString(metastring); err != nil {
		return err
	}

	if err := metafile.Sync(); err != nil {
		return err
	}

	//

	if err := os.Rename(dataTmp, filepath); err != nil {
		return err
	}
	if err := os.Rename(metaTmp, metafilepath); err != nil {
		return err
	}

	//

	return nil
}

func (storage *LocalStorage) Delete(ctx context.Context, key string) error {
	basedir, _, _ := localStorageKeyToPath(storage.root, key)

	if _, err := os.Stat(basedir); err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		return err
	}

	//

	return os.RemoveAll(basedir)
}

func (storage *LocalStorage) Stat(ctx context.Context, key string) (*types.FileInfo, error) {
	_, _, metafile := localStorageKeyToPath(storage.root, key)

	filei, err := localStorageGetFileInfo(metafile)
	if err != nil {
		return nil, err
	}

	//

	return filei, nil
}

//
//
//

func LocalStorageAdapter(conf *config.LocalStorageConfig) (*LocalStorage, error) {
	if !filepath.IsAbs(conf.Root) {
		abs, err := filepath.Abs(conf.Root)
		if err != nil {
			return nil, err
		}

		conf.Root = abs
	}

	//

	return &LocalStorage{
		root: conf.Root,
	}, nil
}
