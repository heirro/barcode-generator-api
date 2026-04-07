package handler

import (
	"bytes"
	"image/png"
	"strconv"

	"github.com/gofiber/fiber/v2"

	gen "barcode-api/barcode"
)

// Barcode handles GET /barcode and returns a PNG barcode image.
func Barcode(c *fiber.Ctx) error {
	method := c.Query("method")
	if method == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "parameter 'method' is required",
		})
	}

	validMethods := map[string]bool{"codabar": true, "code128": true, "code39": true}
	if !validMethods[method] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "method must be one of: codabar, code128, code39",
		})
	}

	data := c.Query("data")
	if data == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "parameter 'data' is required",
		})
	}

	width := 300
	if w := c.Query("width"); w != "" {
		parsed, err := strconv.Atoi(w)
		if err != nil || parsed <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "width must be a positive integer",
			})
		}
		width = parsed
	}

	height := 100
	if h := c.Query("height"); h != "" {
		parsed, err := strconv.Atoi(h)
		if err != nil || parsed <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "height must be a positive integer",
			})
		}
		height = parsed
	}

	img, err := gen.Generate(method, data, width, height)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid data for method " + method + ": " + err.Error(),
		})
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to generate barcode",
		})
	}

	c.Set("Content-Type", "image/png")
	return c.Send(buf.Bytes())
}
