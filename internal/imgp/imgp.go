package imgp

import (
	"strings"

	"github.com/atomxzr/awata/internal/config"
	"github.com/atomxzr/awata/internal/consts"
	"github.com/atomxzr/awata/internal/imgp/types"
)

//

func CheckMime(mime string) (string, error) {
	mime = strings.TrimSpace(mime)
	mime = strings.ToLower(mime)

	//

	if mime == consts.PngMimeString {
		return mime, nil
	}

	if mime == consts.JpegMimeString {
		return mime, nil
	}

	//

	return mime, checkMimeAdditionals(mime)
}

//

func GetDefaultOutputFormat() types.ImageFormat {
	switch strings.ToLower(config.GetConf().Avatar.DefaultFormat) {
	case "jpeg", "jpg":
		return types.ImageFormatJpeg
	case "webp":
		return types.ImageFormatWebp
	default:
		return types.ImageFormatPng
	}
}
