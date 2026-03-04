package handlers

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"log/slog"
	"net/http"
	"strings"

	"github.com/atomxzr/awata/internal/consts"
	"github.com/atomxzr/awata/internal/database"
	"github.com/atomxzr/awata/internal/imgp"
	"github.com/atomxzr/awata/internal/response"
	"github.com/atomxzr/awata/internal/storage"
	"gorm.io/gorm"
)

//

func setAvatarUtilsCreateHashString(hasher hash.Hash, data []byte) string {
	hasher.Write(data)
	return hex.EncodeToString(hasher.Sum(nil))
}

func avatarUtilsGetEmail(r *http.Request) string {
	email := r.FormValue("email")
	email = strings.TrimSpace(email)
	email = strings.ToLower(email)

	//

	return email
}

//

func setAvatar(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(consts.ParseMultipartFormMaxMemory); err != nil {
		response.WriteErrorResponse(w, http.StatusBadRequest, "server_error", "Error parsing form")
		return
	}

	//

	email := avatarUtilsGetEmail(r)
	if email == "" || len(email) > 320 {
		//TODO: Error
		response.WriteErrorResponse(w, http.StatusBadRequest, "server_error", "Error parsing form")
		return
	}

	file, header, err := r.FormFile("avatar")
	if err != nil {
		//TODO: Error
		response.WriteErrorResponse(w, http.StatusBadRequest, "server_error", "Error parsing form")
		return
	}

	defer file.Close()

	//

	fileMime, err := imgp.CheckMime(header.Header.Get("Content-Type"))
	if err != nil {
		response.WriteErrorResponse(w, http.StatusBadRequest, "server_error", "Invalid or unsupported image format.")
		return
	}

	//

	db := database.GetConnection()
	store := storage.GetStorage()

	//

	var avatar database.Avatar

	avatar, err = gorm.G[database.Avatar](db).Where(&database.Avatar{Email: email}).First(r.Context())
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			slog.Error("Database query error", "err", err)
			//TODO: Error
			response.WriteErrorResponse(w, http.StatusInternalServerError, "server_error", "Database Error")
			return
		}

		//

		slog.Debug("email not exist, creating one uwu")

		//

		emailBytes := []byte(email)

		//

		avatar = database.Avatar{
			Email: email,

			EmailMD5:    setAvatarUtilsCreateHashString(md5.New(), emailBytes),
			EmailSHA256: setAvatarUtilsCreateHashString(sha256.New(), emailBytes),
		}

		err := gorm.G[database.Avatar](db).Create(r.Context(), &avatar)
		if err != nil {
			slog.Error("Database create avatar error", "err", err)
			//TODO: Error
			response.WriteErrorResponse(w, http.StatusInternalServerError, "server_error", "Error parsing form")
			return
		}
	}

	slog.Debug("updating pic :3")

	//

	storeKey := fmt.Sprintf(consts.AvatarPathFormat, avatar.ID)
	err = store.Put(r.Context(), storeKey, file, header.Size, storage.PutOptions{
		ContentType: fileMime,
	})
	if err != nil {
		//TODO: Error
		response.WriteErrorResponse(w, http.StatusBadRequest, "server_error", "Error parsing form")
		return
	}

	//

	response.WriteSuccessResponse(w, http.StatusOK)
}
