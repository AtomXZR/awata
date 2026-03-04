//go:build vips

package imgp

import (
	"fmt"
	"io"

	"github.com/atomxzr/awata/internal/imgp/adapters"
	"github.com/atomxzr/awata/internal/imgp/types"
)

const Adapter = "vips"

//

func Open(r io.Reader) (types.Image, error) {
	return adapters.BimgOpen(r)
}

//

func checkMimeAdditionals(mime string) error {
	if mime == consts.WebpMimeString {
		return nil
	}

	//

	return fmt.Errorf("unknow or unsupported mime: %s", mime)
}
