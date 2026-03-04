//go:build !vips
// +build !vips

package imgp

import (
	"fmt"
	"io"

	"github.com/atomxzr/awata/internal/imgp/adapters"
	"github.com/atomxzr/awata/internal/imgp/types"
)

//

const Adapter = "imaging"

//

func Open(r io.Reader) (types.Image, error) {
	return adapters.ImagingOpen(r)
}

//

func checkMimeAdditionals(mime string) error {
	return fmt.Errorf("unknow or unsupported mime: %s", mime)
}
