package cep

import "testing"

func TestNormalizeDigits(t *testing.T) {
	t.Parallel()
	if got := NormalizeDigits("01310-100"); got != "01310100" {
		t.Fatalf("got %q want 01310100", got)
	}
	if got := NormalizeDigits("01310100"); got != "01310100" {
		t.Fatalf("got %q", got)
	}
}

func TestValidateNormalized(t *testing.T) {
	t.Parallel()
	if err := ValidateNormalized("01310100"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateNormalized("01310"); err != ErrInvalidZipcode {
		t.Fatalf("got %v want ErrInvalidZipcode", err)
	}
}

func TestValidateRaw(t *testing.T) {
	t.Parallel()
	d, err := ValidateRaw("01310-100")
	if err != nil || d != "01310100" {
		t.Fatalf("got %q %v", d, err)
	}
	if _, err := ValidateRaw("0131010x"); err != ErrInvalidZipcode {
		t.Fatalf("got %v want ErrInvalidZipcode", err)
	}
	if _, err := ValidateRaw(""); err != ErrInvalidZipcode {
		t.Fatalf("got %v want ErrInvalidZipcode", err)
	}
}
