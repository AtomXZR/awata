package imgp_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/atomxzr/awata/internal/imgp"
	imgpt "github.com/atomxzr/awata/internal/imgp/types"
)

//

func outfileN(file string) string {
	return fmt.Sprintf(file, imgp.Adapter)
}

//

func TestImgp(t *testing.T) {
	t.Logf("Using Adapter: %s", imgp.Adapter)
	t.Run("TestResize", func(t *testing.T) {
		imgf, err := os.Open("./testdata/original.jpg")
		if err != nil {
			t.Fatal(err)
			return
		}

		img, err := imgp.Open(imgf)
		if err != nil {
			t.Fatal(err)
			return
		}

		//

		if err := img.Resize(500, 250); err != nil {
			t.Fatal(err)
			return
		}

		//

		final, err := img.Finalize(imgpt.ImageFormatPng)
		if err != nil {
			t.Fatal(err)
			return
		}

		//

		imgfResized, err := os.OpenFile(outfileN("./testdata/resized_%s.png"), os.O_CREATE|os.O_RDWR, 0644)
		if err != nil {
			t.Fatal(err)
			return
		}

		if _, err := imgfResized.Write(final.Bytes()); err != nil {
			t.Fatal(err)
			return
		}

		t.Log(final.MIME())
	})

	//

	t.Run("TestResizeCrop", func(t *testing.T) {
		imgf, err := os.Open("./testdata/original.jpg")
		if err != nil {
			t.Fatal(err)
			return
		}

		img, err := imgp.Open(imgf)
		if err != nil {
			t.Fatal(err)
			return
		}

		//

		if err := img.ResizeCrop(500, 250); err != nil {
			t.Fatal(err)
			return
		}

		//

		final, err := img.Finalize(imgpt.ImageFormatPng)
		if err != nil {
			t.Fatal(err)
			return
		}

		//

		imgfResized, err := os.OpenFile(outfileN("./testdata/resized-crop_%s.png"), os.O_CREATE|os.O_RDWR, 0644)
		if err != nil {
			t.Fatal(err)
			return
		}

		if _, err := imgfResized.Write(final.Bytes()); err != nil {
			t.Fatal(err)
			return
		}

		t.Log(final.MIME())
	})
}
