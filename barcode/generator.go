package barcode

import (
	"errors"
	"image"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
	"github.com/boombuler/barcode/code39"
)

// Generate creates a barcode image for the given method and data.
// width and height 0 means auto (natural barcode size).
// If only one dimension is specified, the other uses the natural size.
// Supported methods: "code128", "code39"
func Generate(method, data string, width, height int) (image.Image, error) {
	if data == "" {
		return nil, errors.New("data must not be empty")
	}
	if width < 0 || height < 0 {
		return nil, errors.New("width and height must be greater than zero")
	}

	var bc barcode.Barcode
	var err error

	switch method {
	case "code128":
		bc, err = code128.Encode(data)
	case "code39":
		bc, err = code39.Encode(data, false, false)
	default:
		return nil, errors.New("method must be one of: code128, code39")
	}

	if err != nil {
		return nil, err
	}

	if width == 0 && height == 0 {
		return bc, nil
	}

	bounds := bc.Bounds()
	if width == 0 {
		width = bounds.Dx()
	}
	if height == 0 {
		height = bounds.Dy()
	}

	return barcode.Scale(bc, width, height)
}
