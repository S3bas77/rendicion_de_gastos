package authx

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
)

var (
	aesKey     []byte
	aesKeyOnce sync.Once
	aesKeyErr  error
)

func getAESKey() ([]byte, error) {
	aesKeyOnce.Do(func() {
		raw := os.Getenv("AES_SECRET")
		if raw == "" {
			aesKeyErr = errors.New("missing AES_SECRET")
			return
		}
		switch {
		case strings.HasPrefix(raw, "base64:"):
			b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(raw, "base64:"))
			if err != nil {
				aesKeyErr = err
				return
			}
			aesKey = b
		case strings.HasPrefix(raw, "hex:"):
			b, err := hex.DecodeString(strings.TrimPrefix(raw, "hex:"))
			if err != nil {
				aesKeyErr = err
				return
			}
			aesKey = b
		default:
			aesKey = []byte(raw)
		}
		if l := len(aesKey); l != 16 && l != 24 && l != 32 {
			aesKeyErr = errors.New("AES_SECRET must be 16/24/32 bytes (AES-128/192/256)")
			return
		}
	})
	return aesKey, aesKeyErr
}

// formateo: enc:v1:<base64(nonce)>:<base64(cipher)>
const encPrefix = "enc:v1:"

func isEncrypted(s string) bool {
	return strings.HasPrefix(s, encPrefix)
}

func EncryptBytes(plain []byte) (string, error) {
	key, err := getAESKey()
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nil, nonce, plain, nil)

	return encPrefix + base64.StdEncoding.EncodeToString(nonce) + ":" +
		base64.StdEncoding.EncodeToString(ciphertext), nil
}

func DecryptString(s string) ([]byte, error) {
	if !isEncrypted(s) {
		// por compatibilidad, si no está cifrado lo devolvemos en claro
		return []byte(s), nil
	}
	key, err := getAESKey()
	if err != nil {
		return nil, err
	}

	rest := strings.TrimPrefix(s, encPrefix)
	parts := strings.SplitN(rest, ":", 2)
	if len(parts) != 2 {
		return nil, errors.New("bad ciphertext format")
	}
	nonce, err := base64.StdEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, err
	}
	ciph, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, nonce, ciph, nil)
	if err != nil {
		return nil, err
	}
	return plain, nil
}
