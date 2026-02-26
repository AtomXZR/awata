//go:build !vips
// +build !vips

package imgp

import (
	"io"

	"github.com/atomxzr/awata/internal/imgp/adapters"
	"github.com/atomxzr/awata/internal/imgp/types"
)

const Adapter = "imaging"

//

func Open(r io.Reader) (types.Image, error) {
	return adapters.ImagingOpen(r)
}
