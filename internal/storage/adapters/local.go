package adapters

import (
	"encoding/binary"
	"encoding/hex"
	"path"
	"path/filepath"
	"strings"

	"github.com/cespare/xxhash/v2"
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

type LocalStorage struct {
	root string
}
