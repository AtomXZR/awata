package get_avatar

import (
	"bytes"
	_ "embed"
	"image/png"
	"net/http"

	"github.com/MuhammadSaim/goavatar"
	"github.com/atomxzr/awata/internal/consts"
	"github.com/atomxzr/awata/internal/response"
)

//

//go:embed mp.png
var mpImage []byte

//

type DefaultFunc func(ident string, size int, w http.ResponseWriter, r *http.Request)

//
//
//

func serve404(ident string, size int, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("ETag", "\"404\"")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)

	if _, err := w.Write([]byte("404 not found")); err != nil {
		panic(err)
	}
}

func serveMP(ident string, size int, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("ETag", "\"mp\"")

	//

	fimg, err := resizeImage(mpImage, size)
	if err != nil {
		w.Header().Set("Content-Type", consts.PngMimeString)
		w.WriteHeader(http.StatusOK)

		if _, err := w.Write(mpImage); err != nil {
			panic(err)
		}

		return
	}

	serveImage(fimg, w)
}

func serveIdenticon(ident string, size int, w http.ResponseWriter, r *http.Request) {
	img := goavatar.Make(ident, goavatar.WithSize(size))

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		response.WriteErrorResponse(w, http.StatusInternalServerError, "server_error", "Failed to generate avatar")
		return
	}

	//

	w.Header().Set("ETag", "\"identicon\"")

	//

	fimg, err := resizeImage(buf.Bytes(), size)
	if err != nil {
		w.Header().Set("Content-Type", consts.PngMimeString)
		w.WriteHeader(http.StatusOK)

		if _, err := w.Write(buf.Bytes()); err != nil {
			panic(err)
		}

		return
	}

	serveImage(fimg, w)
}

//
//
//

var defaults = map[string]DefaultFunc{
	"404":       serve404,
	"mp":        serveMP,
	"mm":        serveMP,
	"identicon": serveIdenticon,
}

func Serve(name string, ident string, size int, w http.ResponseWriter, r *http.Request) {
	fn, ok := defaults[name]
	if !ok {
		fn = defaults["mp"]
	}
	fn(ident, size, w, r)
}
