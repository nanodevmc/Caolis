package profileqr

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"strings"

	"github.com/makiuchi-d/gozxing"
	qrreader "github.com/makiuchi-d/gozxing/qrcode"
	qrcode "github.com/skip2/go-qrcode"
)

// QR images contain only the encrypted payload. The transfer code is shared
// separately and is required by profile.DecryptQR on the receiving device.
func Write(w io.Writer, payload string) error {
	code, err := qrcode.New(payload, qrcode.Medium)
	if err != nil {
		return err
	}
	// An integer scale keeps module edges and the quiet zone consistent.
	return png.Encode(w, code.Image(-8))
}

func Read(r io.Reader) (string, error) {
	const maxImageBytes = 20 << 20
	data, err := io.ReadAll(io.LimitReader(r, maxImageBytes+1))
	if err != nil || len(data) > maxImageBytes {
		return "", errors.New("QR image could not be read or is too large")
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Height < 1 || config.Width > 4096 || config.Height > 4096 {
		return "", errors.New("unsupported QR image dimensions or format")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	bitmap, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", err
	}
	result, err := qrreader.NewQRCodeReader().Decode(bitmap, nil)
	if err != nil {
		// Saved profile codes are axis-aligned. The pure decoder can recover
		// them when dense codes confuse the finder-pattern detector.
		bitmap, bitmapErr := gozxing.NewBinaryBitmapFromImage(img)
		if bitmapErr != nil {
			return "", bitmapErr
		}
		result, err = qrreader.NewQRCodeReader().Decode(bitmap, map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_PURE_BARCODE: true})
		if err != nil {
			return "", err
		}
	}
	payload := strings.TrimSpace(result.GetText())
	if IsFrame(payload) {
		if _, err := parseFrame(payload); err != nil {
			return "", err
		}
		return payload, nil
	}
	if len(payload) > 12000 || !(strings.HasPrefix(payload, "caolis-profile:v3:") || strings.HasPrefix(payload, "caolis-profile:v2:")) {
		return "", errors.New("unsupported profile QR")
	}
	return payload, nil
}
