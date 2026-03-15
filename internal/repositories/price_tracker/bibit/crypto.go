package bibit

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"fmt"
)

// decryptPayload decrypts Bibit's encrypted data payload into JSON bytes.
func decryptPayload(payload string) ([]byte, error) {
	if len(payload) < 64 {
		return nil, fmt.Errorf("payload too short")
	}

	ivHex := payload[:32]
	secret := payload[len(payload)-32:]
	encryptedHex := payload[32 : len(payload)-32]

	iv, err := hex.DecodeString(ivHex)
	if err != nil {
		return nil, fmt.Errorf("invalid iv hex: %w", err)
	}
	if len(iv) != aes.BlockSize {
		return nil, fmt.Errorf("invalid iv size")
	}

	key := []byte(secret)
	if len(key) != 32 {
		return nil, fmt.Errorf("invalid key size")
	}

	encrypted, err := hex.DecodeString(encryptedHex)
	if err != nil {
		return nil, fmt.Errorf("invalid encrypted hex: %w", err)
	}
	if len(encrypted)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("invalid encrypted length")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	dst := make([]byte, len(encrypted))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(dst, encrypted)

	dst, err = pkcs7Unpad(dst, aes.BlockSize)
	if err != nil {
		return nil, err
	}

	return dst, nil
}

func pkcs7Unpad(b []byte, blockSize int) ([]byte, error) {
	if len(b) == 0 || len(b)%blockSize != 0 {
		return nil, fmt.Errorf("invalid pkcs7 length")
	}

	pad := int(b[len(b)-1])
	if pad == 0 || pad > blockSize {
		return nil, fmt.Errorf("invalid pkcs7 padding")
	}

	if len(b) < pad {
		return nil, fmt.Errorf("invalid pkcs7 padding size")
	}

	padding := bytes.Repeat([]byte{byte(pad)}, pad)
	if !bytes.Equal(b[len(b)-pad:], padding) {
		return nil, fmt.Errorf("invalid pkcs7 padding bytes")
	}

	return b[:len(b)-pad], nil
}
