package barcode_test

import (
	"image"
	"testing"

	gen "barcode-api/barcode"
)

func TestGenerateCode128(t *testing.T) {
	img, err := gen.Generate("code128", "Hello123", 300, 100)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 300 || bounds.Dy() != 100 {
		t.Errorf("expected 300x100, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestGenerateCode39(t *testing.T) {
	img, err := gen.Generate("code39", "HELLO", 300, 100)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 300 || bounds.Dy() != 100 {
		t.Errorf("expected 300x100, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestGenerateCodabar(t *testing.T) {
	img, err := gen.Generate("codabar", "A1234567890B", 300, 100)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 300 || bounds.Dy() != 100 {
		t.Errorf("expected 300x100, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestGenerateUnknownMethod(t *testing.T) {
	_, err := gen.Generate("qrcode", "test", 300, 100)
	if err == nil {
		t.Fatal("expected error for unknown method, got nil")
	}
}

func TestGenerateEmptyData(t *testing.T) {
	_, err := gen.Generate("code128", "", 300, 100)
	if err == nil {
		t.Fatal("expected error for empty data, got nil")
	}
}

var _ image.Image = (image.Image)(nil) // ensure image package is used
