package server

import (
	"encoding/base64"
	"html/template"
	"strconv"

	"label-printer/internal/config"
	"label-printer/internal/labels"
)

// labelView — этикетка в representations для шаблона печати.
type labelView struct {
	Material string
	Date     string
	Serial   string
	QR       template.URL
}

// printView — данные страницы печати.
type printView struct {
	Width        string
	Height       string
	QRSize       string
	MaterialFont string
	DateFont     string
	SerialFont   string
	Count        int
	FirstPayload string
	Labels       []labelView
}

// newPrintView вычисляет размеры этикеток и собирает данные страницы печати.
func newPrintView(cfg config.Config, built []labels.Label) printView {
	// Размер QR и шрифтов привязан к высоте этикетки.
	qrSize := cfg.Height - 0.8 // 0,4 мм внутреннего поля с каждой стороны.
	if maxQRSize := cfg.Width * 0.40; qrSize > maxQRSize {
		qrSize = maxQRSize
	}

	view := printView{
		Width:        cssMM(cfg.Width),
		Height:       cssMM(cfg.Height),
		QRSize:       cssMM(qrSize),
		MaterialFont: cssMM(cfg.Height * 0.20),
		DateFont:     cssMM(cfg.Height * 0.18),
		SerialFont:   cssMM(cfg.Height * 0.20),
		Count:        cfg.Quantity,
		Labels:       make([]labelView, 0, len(built)),
	}

	if len(built) > 0 {
		view.FirstPayload = built[0].Payload
	}

	for _, label := range built {
		view.Labels = append(view.Labels, labelView{
			Material: label.Material,
			Date:     label.Date,
			Serial:   label.Serial,
			QR: template.URL(
				"data:image/png;base64," +
					base64.StdEncoding.EncodeToString(label.QR),
			),
		})
	}

	return view
}

func cssMM(value float64) string {
	return strconv.FormatFloat(value, 'f', 2, 64)
}
