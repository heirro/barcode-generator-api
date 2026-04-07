package barcode_test

import (
	"image"
	"testing"

	gen "barcode-api/barcode"
)

func TestGenerateCode128WithSize(t *testing.T) {
	img, err := gen.Generate("code128", "Hello123", 300, 100)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 300 || bounds.Dy() != 100 {
		t.Errorf("expected 300x100, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestGenerateCode39WithSize(t *testing.T) {
	img, err := gen.Generate("code39", "HELLO", 300, 100)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 300 || bounds.Dy() != 100 {
		t.Errorf("expected 300x100, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestGenerateAutoSize(t *testing.T) {
	img, err := gen.Generate("code128", "Hello123", 0, 0)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		t.Errorf("expected natural size > 0, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestGenerateAutoWidth(t *testing.T) {
	img, err := gen.Generate("code128", "Hello123", 0, 50)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if img.Bounds().Dy() != 50 {
		t.Errorf("expected height 50, got %d", img.Bounds().Dy())
	}
}

func TestGenerateAutoHeight(t *testing.T) {
	img, err := gen.Generate("code128", "Hello123", 200, 0)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if img.Bounds().Dx() != 200 {
		t.Errorf("expected width 200, got %d", img.Bounds().Dx())
	}
}

func TestGenerateUnknownMethod(t *testing.T) {
	_, err := gen.Generate("qrcode", "test", 0, 0)
	if err == nil {
		t.Fatal("expected error for unknown method, got nil")
	}
	if err.Error() != "method must be one of: code128, code39" {
		t.Errorf("unexpected error message: %q", err.Error())
	}
}

func TestGenerateEmptyData(t *testing.T) {
	_, err := gen.Generate("code128", "", 0, 0)
	if err == nil {
		t.Fatal("expected error for empty data, got nil")
	}
	if err.Error() != "data must not be empty" {
		t.Errorf("unexpected error message: %q", err.Error())
	}
}

func TestGenerateNegativeDimensions(t *testing.T) {
	_, err := gen.Generate("code128", "Hello", -1, 0)
	if err == nil {
		t.Fatal("expected error for negative width, got nil")
	}
	if err.Error() != "width and height must be greater than zero" {
		t.Errorf("unexpected error message: %q", err.Error())
	}

	_, err = gen.Generate("code128", "Hello", 0, -1)
	if err == nil {
		t.Fatal("expected error for negative height, got nil")
	}
}

var _ image.Image = (image.Image)(nil) // ensure image package is used
