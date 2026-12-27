package profile

import (
	"bytes"
	"compress/zlib"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"strings"
)

const (
	plainPrefix           = "caolis-profile:v1:"
	encryptedPrefix       = "caolis-profile:v3:"
	legacyEncryptedPrefix = "caolis-profile:v2:"
	transferCodeDigits    = 16
	kdfIterations         = 600_000
	maxQRLength           = 12_000
	// Maximum byte-mode capacity of a version 40 QR at medium correction.
	maxQRBytes     = 2331
	maxBundleBytes = 1 << 20
)

var ErrQRTooLarge = errors.New("profile is too large for a QR code")

type EncryptedQR struct {
	Payload string `json:"payload"`
	Code    string `json:"code"`
}

// EncryptQR accepts either normalized JSON or the v1 base64 profile form.
// A random content key encrypts the compressed profile and the one-time code
// derives a separate wrapping key, matching the desktop and Android clients.
func EncryptQR(value string) (EncryptedQR, error) {
	return encryptQR(value, maxQRBytes)
}

// EncryptPortableQR retains the same authenticated v3 envelope while allowing
// the Windows client to distribute it across several small QR symbols.
func EncryptPortableQR(value string) (EncryptedQR, error) {
	return encryptQR(value, maxQRLength)
}

func encryptQR(value string, limit int) (EncryptedQR, error) {
	plain, err := decodePlainProfile(value)
	if err != nil {
		return EncryptedQR{}, err
	}
	bundle, err := normalizeBundle(string(plain))
	if err != nil {
		return EncryptedQR{}, err
	}
	normalized, err := bundle.Marshal()
	if err != nil {
		return EncryptedQR{}, err
	}
	compressed, err := compress([]byte(normalized))
	if err != nil {
		return EncryptedQR{}, err
	}
	codeNumber, err := rand.Int(rand.Reader, big.NewInt(10_000_000_000_000_000))
	if err != nil {
		return EncryptedQR{}, err
	}
	code := fmt.Sprintf("%0*d", transferCodeDigits, codeNumber.Int64())
	salt, wrapNonce, dataNonce := make([]byte, 16), make([]byte, 12), make([]byte, 12)
	dataKey := make([]byte, 32)
	for _, target := range [][]byte{salt, wrapNonce, dataNonce, dataKey} {
		if _, err := rand.Read(target); err != nil {
			return EncryptedQR{}, err
		}
	}
	defer clear(dataKey)
	wrappingKey, err := pbkdf2.Key(sha256.New, code, salt, kdfIterations, 32)
	if err != nil {
		return EncryptedQR{}, err
	}
	defer clear(wrappingKey)
	wrappedKey, err := seal(wrappingKey, wrapNonce, dataKey)
	if err != nil {
		return EncryptedQR{}, err
	}
	encrypted, err := seal(dataKey, dataNonce, compressed)
	if err != nil {
		return EncryptedQR{}, err
	}
	packed := make([]byte, 0, len(salt)+len(wrapNonce)+len(dataNonce)+len(wrappedKey)+len(encrypted))
	packed = append(packed, salt...)
	packed = append(packed, wrapNonce...)
	packed = append(packed, dataNonce...)
	packed = append(packed, wrappedKey...)
	packed = append(packed, encrypted...)
	encoded := encryptedPrefix + base64.RawURLEncoding.EncodeToString(packed)
	if len(encoded) > limit {
		return EncryptedQR{}, ErrQRTooLarge
	}
	return EncryptedQR{Payload: encoded, Code: code}, nil
}

// DecryptQR accepts encrypted v3 and legacy v2 transfers with their paired code.
// Unencrypted profile data is never accepted for a device transfer.
func DecryptQR(payload, code string) (string, error) {
	prefix, digits := encryptedPrefix, transferCodeDigits
	if strings.HasPrefix(payload, legacyEncryptedPrefix) {
		prefix, digits = legacyEncryptedPrefix, 8
	}
	if len(payload) > maxQRLength || !strings.HasPrefix(payload, prefix) {
		return "", errors.New("unsupported or oversized profile QR")
	}
	if len(code) != digits {
		return "", fmt.Errorf("profile transfer code must contain %d digits", digits)
	}
	for _, digit := range code {
		if digit < '0' || digit > '9' {
			return "", fmt.Errorf("profile transfer code must contain %d digits", digits)
		}
	}
	packed, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(payload, prefix))
	if err != nil || len(packed) <= 88 {
		return "", errors.New("invalid encrypted profile QR")
	}
	salt, wrapNonce, dataNonce := packed[:16], packed[16:28], packed[28:40]
	wrappedKey, encrypted := packed[40:88], packed[88:]
	wrappingKey, err := pbkdf2.Key(sha256.New, code, salt, kdfIterations, 32)
	if err != nil {
		return "", err
	}
	defer clear(wrappingKey)
	dataKey, err := open(wrappingKey, wrapNonce, wrappedKey)
	if err != nil || len(dataKey) != 32 {
		return "", errors.New("profile transfer code is incorrect")
	}
	defer clear(dataKey)
	compressed, err := open(dataKey, dataNonce, encrypted)
	if err != nil {
		return "", errors.New("profile QR authentication failed")
	}
	reader, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return "", errors.New("invalid compressed profile")
	}
	plain, err := io.ReadAll(io.LimitReader(reader, maxBundleBytes+1))
	closeErr := reader.Close()
	if err != nil || closeErr != nil || len(plain) > maxBundleBytes {
		return "", errors.New("profile payload is invalid or too large")
	}
	bundle, err := normalizeBundle(string(plain))
	if err != nil {
		return "", err
	}
	return bundle.Marshal()
}

func NormalizeJSON(value string) (string, error) {
	bundle, err := normalizeBundle(value)
	if err != nil {
		return "", err
	}
	return bundle.Marshal()
}

func decodePlainProfile(value string) ([]byte, error) {
	if strings.HasPrefix(value, plainPrefix) {
		if len(value)-len(plainPrefix) > base64.RawURLEncoding.EncodedLen(maxBundleBytes) {
			return nil, errors.New("profile bundle is too large")
		}
		decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(value, plainPrefix))
		if err != nil {
			return nil, errors.New("invalid profile bundle")
		}
		return decoded, nil
	}
	if len(value) > maxBundleBytes {
		return nil, errors.New("profile bundle is too large")
	}
	return []byte(value), nil
}

func normalizeBundle(value string) (Bundle, error) {
	if len(value) > maxBundleBytes {
		return Bundle{}, errors.New("profile bundle is too large")
	}
	var bundle Bundle
	if err := json.Unmarshal([]byte(value), &bundle); err != nil {
		return Bundle{}, errors.New("invalid profile bundle")
	}
	if bundle.Schema != "" && bundle.Schema != Schema {
		return Bundle{}, errors.New("unsupported profile bundle version")
	}
	if _, err := bundle.Marshal(); err != nil {
		return Bundle{}, err
	}
	return bundle, nil
}

func compress(plain []byte) ([]byte, error) {
	var buffer bytes.Buffer
	writer := zlib.NewWriter(&buffer)
	if _, err := writer.Write(plain); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func seal(key, nonce, plain []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return gcm.Seal(nil, nonce, plain, nil), nil
}

func open(key, nonce, encrypted []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return gcm.Open(nil, nonce, encrypted, nil)
}
