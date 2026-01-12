package core

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"os"
)

func FileToDecrypt(path string, outpath string) error {
	ciphertext, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	key := []byte("12345678901234567890123456789012")

	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return errors.New("ciphertext terlalu pendek, ini file apaan?")
	}

	nonce := ciphertext[:nonceSize]
	encryptedData := ciphertext[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, encryptedData, nil)
	if err != nil {
		return err
	}

	return os.WriteFile(outpath, plaintext, 0644)
}
