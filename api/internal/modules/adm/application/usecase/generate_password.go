package usecase

import (
	"crypto/rand"
	"errors"
	"math/big"
)

const (
	upper   = "ABCDEFGHJKLMNPQRSTUVWXYZ" // sin I,O
	lower   = "abcdefghijkmnpqrstuvwxyz" // sin l
	digits  = "23456789"                 // sin 0,1
	symbols = "!@$%*-_=."
)

var all = upper + lower + digits + symbols

// SecurePassword genera una contraseña segura de longitud n (mínimo 12),
// garantizando al menos un carácter de cada grupo.
func SecurePassword(n int) (string, error) {
	if n < 12 {
		n = 12
	}
	if n < 4 {
		return "", errors.New("longitud mínima 4")
	}

	buf := make([]byte, n)
	var err error

	// 1) al menos uno de cada grupo
	if buf[0], err = randFrom(upper); err != nil {
		return "", err
	}
	if buf[1], err = randFrom(lower); err != nil {
		return "", err
	}
	if buf[2], err = randFrom(digits); err != nil {
		return "", err
	}
	if buf[3], err = randFrom(symbols); err != nil {
		return "", err
	}

	// 2) completa el resto con todo el alfabeto
	for i := 4; i < n; i++ {
		if buf[i], err = randFrom(all); err != nil {
			return "", err
		}
	}

	// 3) baraja
	if err := shuffle(buf); err != nil {
		return "", err
	}
	return string(buf), nil
}

func randFrom(chars string) (byte, error) {
	max := big.NewInt(int64(len(chars)))
	i, err := rand.Int(rand.Reader, max)
	if err != nil {
		return 0, err
	}
	return chars[i.Int64()], nil
}

func shuffle(b []byte) error {
	for i := len(b) - 1; i > 0; i-- {
		jBig, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return err
		}
		j := int(jBig.Int64())
		b[i], b[j] = b[j], b[i]
	}
	return nil
}
