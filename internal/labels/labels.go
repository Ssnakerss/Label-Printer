// Package labels генерирует этикетки с QR-кодами для печати.
package labels

import (
	"fmt"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
)

const (
	// SerialDigits — количество цифр серийного номера (дополняется нулями слева).
	SerialDigits = 3
	// QRImageSize — сторона PNG-изображения QR-кода в пикселях.
	QRImageSize = 512
)

// Label — одна этикетка для печати.
type Label struct {
	Material string
	Date     string
	Serial   string
	Payload  string // Содержимое QR-кода.
	QR       []byte // PNG-изображение QR-кода.
}

// Build создаёт серию этикеток: материал, количество,
// порядковая нумерация, начинающаяся с start, и дата.
func Build(material string, quantity, start int, now time.Time) ([]Label, error) {
	dateForQR := now.Format("20060102")
	dateForLabel := now.Format("2006-01-02")
	materialForQR := strings.ReplaceAll(material, "-", "")

	built := make([]Label, 0, quantity)

	for i := 0; i < quantity; i++ {
		number := start + i
		serial := fmt.Sprintf("%0*d", SerialDigits, number)

		// Например: BN9413828G + 20261217 + 001.
		payload := materialForQR + dateForQR + serial

		png, err := qrcode.Encode(payload, qrcode.Medium, QRImageSize)
		if err != nil {
			return nil, fmt.Errorf("генерация QR для %q: %w", payload, err)
		}

		built = append(built, Label{
			Material: material,
			Date:     dateForLabel,
			Serial:   serial,
			Payload:  payload,
			QR:       png,
		})
	}

	return built, nil
}
