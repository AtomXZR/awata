package get_avatar

import (
	"bytes"
	"net/http"

	"github.com/atomxzr/awata/internal/imgp"
	imgpt "github.com/atomxzr/awata/internal/imgp/types"
)

//

func resizeImage(data []byte, size int) (*imgpt.FinalImage, error) {
	img, err := imgp.Open(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	if err := img.ResizeCrop(size, size); err != nil {
		return nil, err
	}

	return img.Finalize(imgp.GetDefaultOutputFormat())
}

//

func serveImage(fimg *imgpt.FinalImage, w http.ResponseWriter) {
	w.Header().Set("Content-Type", fimg.MIME())
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(fimg.Bytes()); err != nil {
		panic(err)
	}
}
