package types

import (
	"strings"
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
		return "image/png"
	case ImageFormatJpeg:
		return "image/jpeg"
	case ImageFormatWebp:
		return "image/webp"
	default:
		return "image/png"
	}
}

func FormatFromMime(mime string) ImageFormat {
	mime = strings.TrimSpace(mime)
	mime = strings.ToLower(mime)

	//

	if mime == "image/png" {
		return ImageFormatPng
	}

	if mime == "image/jpeg" {
		return ImageFormatJpeg
	}

	if mime == "image/webp" {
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
