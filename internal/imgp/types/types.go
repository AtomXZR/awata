package types

import (
	"strings"

	"github.com/atomxzr/awata/internal/consts"
)

//
//
//

type ImageFormat string

const (
	ImageFormatPng  = "png"
	ImageFormatJpeg = "jpeg"
	ImageFormatWebp = "webp"
)

func NormFormat(format ImageFormat) ImageFormat {
	switch format {
	case ImageFormatPng:
	case ImageFormatJpeg:
	case ImageFormatWebp:
	default:
		return ImageFormatPng
	}

	return format
}

func MimeFromFormat(format ImageFormat) string {
	switch format {
	case ImageFormatPng:
		return consts.PngMimeString
	case ImageFormatJpeg:
		return consts.JpegMimeString
	case ImageFormatWebp:
		return consts.WebpMimeString
	default:
		return consts.PngMimeString
	}
}

func FormatFromMime(mime string) ImageFormat {
	mime = strings.TrimSpace(mime)
	mime = strings.ToLower(mime)

	//

	if mime == consts.PngMimeString {
		return ImageFormatPng
	}

	if mime == consts.JpegMimeString {
		return ImageFormatJpeg
	}

	if mime == consts.WebpMimeString {
		return ImageFormatWebp
	}

	//

	return ImageFormatPng
}

//
//
//

type FinalImage struct {
	buf  []byte
	mime string
}

func (final *FinalImage) Bytes() []byte {
	return final.buf
}

func (final *FinalImage) MIME() string {
	return final.mime
}

//

func CreateFinalImage(buf []byte, mime string) *FinalImage {
	return &FinalImage{
		buf:  buf,
		mime: mime,
	}
}

//
//
//

type Image interface {
	Size() (width int, height int)
	Resolution() float64

	//

	Resize(width, height int) error
	ResizeCrop(width, height int) error

	//

	Finalize(format ImageFormat) (*FinalImage, error)
}
