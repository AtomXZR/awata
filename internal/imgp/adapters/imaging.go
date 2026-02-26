package adapters

import (
	"bytes"
	"image"
	"io"

	"github.com/atomxzr/awata/internal/imgp/types"
	"github.com/disintegration/imaging"
)

//
//
//

type ImagingImage struct {
	img image.Image
}

//

func imageFormatToEncodeImaging(format types.ImageFormat, img *ImagingImage, w io.Writer) error {
	switch format {
	case types.ImageFormatJpeg:
		return imaging.Encode(w, img.img, imaging.JPEG)
	case types.ImageFormatPng:
		return imaging.Encode(w, img.img, imaging.PNG)
	case types.ImageFormatWebp:
		return imaging.Encode(w, img.img, imaging.PNG) // No webp support
	default:
		return imaging.Encode(w, img.img, imaging.PNG)
	}
}

//

func (img *ImagingImage) Size() (width int, height int) {
	bounds := img.img.Bounds()
	return bounds.Dx(), bounds.Dy()
}

func (img *ImagingImage) Resolution() (mp float64) {
	width, height := img.Size()
	return (float64(width) * float64(height)) / 1000000
}

//

func (img *ImagingImage) Resize(width, height int) error {
	img.img = imaging.Resize(img.img, width, height, imaging.Lanczos)
	return nil
}

func (img *ImagingImage) ResizeCrop(width, height int) error {
	img.img = imaging.Fill(
		img.img,
		width,
		height,
		imaging.Center,
		imaging.Lanczos,
	)
	return nil
}

//

func (img *ImagingImage) Finalize(format types.ImageFormat) (*types.FinalImage, error) {
	format = types.NormFormat(format)
	if format == types.ImageFormatWebp {
		format = types.ImageFormatPng
	}

	var buf bytes.Buffer
	if err := imageFormatToEncodeImaging(format, img, &buf); err != nil {
		return nil, err
	}

	mime := types.MimeFromFormat(format)

	return types.CreateFinalImage(buf.Bytes(), mime), nil
}

//
//
//

func ImagingOpen(r io.Reader) (*ImagingImage, error) {
	img, err := imaging.Decode(r, imaging.AutoOrientation(true))
	if err != nil {
		return nil, err
	}

	return &ImagingImage{
		img: img,
	}, nil
}
