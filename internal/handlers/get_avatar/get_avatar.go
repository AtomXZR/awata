package get_avatar

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/atomxzr/awata/internal/config"
	"github.com/atomxzr/awata/internal/consts"
	"github.com/atomxzr/awata/internal/database"
	"github.com/atomxzr/awata/internal/imgp"
	imgpt "github.com/atomxzr/awata/internal/imgp/types"
	"github.com/atomxzr/awata/internal/storage"
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

//

func getQuery(r *http.Request, key string) (value string, isEmpty bool) {
	value = r.URL.Query().Get(key)
	value = strings.TrimSpace(value)

	return value, value == ""
}

//

func getAvatarGetSize(r *http.Request) int {
	defaultSize := config.GetConf().Avatar.DefaultSize
	val, empty := getQuery(r, "s")
	if empty {
		val, empty = getQuery(r, "size")
	}

	if empty {
		return defaultSize
	}

	size, err := strconv.Atoi(val)
	if err != nil || size > 2048 || size < 1 {
		return defaultSize
	}

	return size
}

func getAvatarGetDefault(r *http.Request) string {
	def := config.GetConf().Avatar.Default

	val, empty := getQuery(r, "d")
	if empty {
		val, empty = getQuery(r, "default")
	}

	if empty {
		return def
	}

	return val
}

func getAvatarGetForceDefault(r *http.Request) bool {
	val, empty := getQuery(r, "f")
	if empty {
		val, empty = getQuery(r, "force")
	}

	if empty {
		return false
	}

	return val == "y"
}

//

func getAvatarRecord(ctx context.Context, identType string, ident string) *database.Avatar {
	db := database.GetConnection()

	//

	var q *database.Avatar
	switch identType {
	case "md5":
		q = &database.Avatar{EmailMD5: ident}
	case "sha256":
		q = &database.Avatar{EmailSHA256: ident}
	default:
		return nil
	}

	avatar, err := gorm.G[database.Avatar](db).Where(q).First(ctx)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			slog.Error("database error", "err", err)
		}

		return nil
	}

	return &avatar
}

func getAvatarImage(ctx context.Context, size int, avatar database.Avatar) (fimg *imgpt.FinalImage, etag string, err error) {
	store := storage.GetStorage()

	storeKey := fmt.Sprintf(consts.AvatarPathFormat, avatar.ID)
	file, err := store.Get(ctx, storeKey)
	if err != nil {
		return nil, "", err
	}

	defer func() {
		if err := file.Reader.Close(); err != nil {
			panic(err)
		}
	}()

	//

	img, err := imgp.Open(file.Reader)
	if err != nil {
		return nil, "", err
	}

	if err := img.ResizeCrop(size, size); err != nil {
		return nil, "", err
	}

	//

	fimg, err = img.Finalize(imgp.GetDefaultOutputFormat())
	etag = file.Info.ETag

	return fimg, etag, err
}

//

func GetAvatar(w http.ResponseWriter, r *http.Request, identType string) {
	ident := strings.TrimSpace(chi.URLParam(r, "ident"))
	size := getAvatarGetSize(r)
	def := getAvatarGetDefault(r)
	forceDef := getAvatarGetForceDefault(r)

	//

	slog.Info("Request Info", "ident", ident, "size", size, "default", def, "forceDefault", forceDef)

	//

	if forceDef || ident == "" || identType == "" {
		Serve(def, ident, size, w, r)
		return
	}

	//

	avatar := getAvatarRecord(r.Context(), identType, ident)
	if avatar == nil {
		slog.Error("avatar not found for", "ident", ident, "type", identType)
		Serve(def, ident, size, w, r)
		return
	}

	fimg, etag, err := getAvatarImage(r.Context(), size, *avatar)

	if err != nil {
		slog.Error("get avatar error, serving default", "err", err)
		Serve(def, ident, size, w, r)
		return
	}

	//

	w.Header().Set("ETag", etag)
	w.Header().Set("Content-Type", fimg.MIME())
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(fimg.Bytes()); err != nil {
		panic(err)
	}
}
