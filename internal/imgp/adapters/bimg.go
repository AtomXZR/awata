//go:build vips
// +build vips

package adapters

import (
	"io"

	"github.com/atomxzr/awata/internal/imgp/types"
	"github.com/h2non/bimg"
)

//
//
//

type BimgImage struct {
	img *bimg.Image
}

//

func imageFormatToBimg(format types.ImageFormat) bimg.ImageType {
	switch format {
	case types.ImageFormatJpeg:
		return bimg.JPEG
	case types.ImageFormatPng:
		return bimg.PNG
	case types.ImageFormatWebp:
		return bimg.WEBP
	default:
		return bimg.PNG // default uwu
	}
}

//

func (img *BimgImage) Size() (int, int) {
	size, _ := img.img.Size()
	return size.Width, size.Height
}

func (img *BimgImage) Resolution() (mp float64) {
	width, height := img.Size()
	return (float64(width) * float64(height)) / 1000000
}

//

func (img *BimgImage) Resize(width, height int) error {
	originalWidth, originalHeight := img.Size()

	var (
		newImg []byte
		err    error
	)

	if width > originalWidth || height > originalHeight {
		newImg, err = img.img.Process(bimg.Options{
			Width:        width,
			Height:       height,
			Interpolator: bimg.Nohalo,
			Enlarge:      true,
			Embed:        true,
		})
	} else {
		newImg, err = img.img.Resize(width, height)
	}

	//

	if err != nil {
		return err
	}

	img.img = bimg.NewImage(newImg)
	return nil
}

func (img *BimgImage) ResizeCrop(width, height int) error {
	buf, err := img.img.Process(bimg.Options{
		Width:   width,
		Height:  height,
		Crop:    true,
		Gravity: bimg.GravityCentre,
	})
	if err != nil {
		return err
	}

	//

	img.img = bimg.NewImage(buf)
	return nil
}

//

func (img *BimgImage) Finalize(format types.ImageFormat) (*types.FinalImage, error) {
	format = types.NormFormat(format)
	bimgFormat := imageFormatToBimg(format)

	buf, err := img.img.Process(bimg.Options{
		Type:          bimgFormat,
		NoAutoRotate:  false,
		StripMetadata: true,
	})
	if err != nil {
		return nil, err
	}

	mime := types.MimeFromFormat(format)

	return types.CreateFinalImage(buf, mime), nil
}

//
//
//

func BimgOpen(r io.Reader) (*BimgImage, error) {
	buf, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	img := bimg.NewImage(buf)

	return &BimgImage{
		img: img,
	}, nil
}
