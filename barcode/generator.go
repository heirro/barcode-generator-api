package barcode

import (
	"errors"
	"image"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/codabar"
	"github.com/boombuler/barcode/code128"
	"github.com/boombuler/barcode/code39"
)

// Generate creates a barcode image for the given method and data, scaled to width x height pixels.
// Supported methods: "code128", "code39", "codabar"
func Generate(method, data string, width, height int) (image.Image, error) {
	if data == "" {
		return nil, errors.New("data must not be empty")
	}
	if width <= 0 || height <= 0 {
		return nil, errors.New("width and height must be greater than zero")
	}

	var bc barcode.Barcode
	var err error

	switch method {
	case "code128":
		bc, err = code128.Encode(data)
	case "code39":
		bc, err = code39.Encode(data, false, false)
	case "codabar":
		bc, err = codabar.Encode(data)
	default:
		return nil, errors.New("method must be one of: codabar, code128, code39")
	}

	if err != nil {
		return nil, err
	}

	return barcode.Scale(bc, width, height)
}
