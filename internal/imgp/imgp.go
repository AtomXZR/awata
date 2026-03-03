//go:build !vips
// +build !vips

package imgp

import (
	"fmt"
	"io"
	"strings"

	"github.com/atomxzr/awata/internal/imgp/adapters"
	"github.com/atomxzr/awata/internal/imgp/types"
)

const Adapter = "imaging"

//

func Open(r io.Reader) (types.Image, error) {
	return adapters.ImagingOpen(r)
}

//

func checkMimeAdditionals(mime string) error {
	return fmt.Errorf("unknow or unsupported mime: %s", mime)
}

//

func CheckMime(mime string) (string, error) {
	mime = strings.TrimSpace(mime)
	mime = strings.ToLower(mime)

	//

	if mime == "image/png" {
		return mime, nil
	}

	if mime == "image/jpeg" {
		return mime, nil
	}

	if err := checkMimeAdditionals(mime); err != nil {
		return mime, err
	}

	//

	return mime, fmt.Errorf("unknow or unsupported mime: %s", mime)
}
