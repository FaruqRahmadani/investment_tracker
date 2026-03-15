package bibit

import "testing"

// TestPKCS7Unpad_InvalidPaddingBytes verifies pkcs7Unpad rejects invalid padding bytes.
func TestPKCS7Unpad_InvalidPaddingBytes(t *testing.T) {
	in := []byte{
		'H', 'e', 'l', 'l', 'o', 4, 4, 3,
	}
	_, err := pkcs7Unpad(in, 8)
	if err == nil {
		t.Fatal("expected error")
	}
}
