// Package config разбирает и валидирует параметры формы печати этикеток.
package config

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// MaxQuantity — максимальное количество этикеток за один запрос.
const MaxQuantity = 2000

// Values — необработанные значения полей формы в виде строк.
type Values struct {
	Width    string
	Height   string
	Material string
	Quantity string
	Start    string
}

// Config — проверенные параметры печати.
type Config struct {
	Width    float64
	Height   float64
	Material string
	Quantity int
	Start    int
}

// Defaults — значения формы по умолчанию.
func Defaults() Values {
	return Values{
		Width:    "45",
		Height:   "15",
		Material: "BN94-13828G",
		Quantity: "20",
		Start:    "1",
	}
}

// Parse читает форму запроса и валидирует параметры печати.
// В случае ошибки возвращается сообщение для показа в форме.
func Parse(r *http.Request) (Config, Values, error) {
	values := Values{
		Width:    strings.TrimSpace(r.FormValue("width")),
		Height:   strings.TrimSpace(r.FormValue("height")),
		Material: strings.TrimSpace(r.FormValue("material")),
		Quantity: strings.TrimSpace(r.FormValue("quantity")),
		Start:    strings.TrimSpace(r.FormValue("start")),
	}

	cfg := Config{Material: values.Material}

	width, err := strconv.ParseFloat(
		strings.ReplaceAll(values.Width, ",", "."),
		64,
	)
	if err != nil || !(width >= 20 && width <= 200) {
		return cfg, values, errors.New("Ширина должна быть числом от 20 до 200 мм.")
	}
	cfg.Width = width

	height, err := strconv.ParseFloat(
		strings.ReplaceAll(values.Height, ",", "."),
		64,
	)
	if err != nil || !(height >= 8 && height <= 100) {
		return cfg, values, errors.New("Высота должна быть числом от 8 до 100 мм.")
	}
	cfg.Height = height

	if values.Material == "" || len(values.Material) > 100 {
		return cfg, values, errors.New("Укажите номер материала длиной не более 100 символов.")
	}

	if strings.ReplaceAll(values.Material, "-", "") == "" {
		return cfg, values, errors.New("Номер материала не должен состоять только из дефисов.")
	}

	quantity, err := strconv.Atoi(values.Quantity)
	if err != nil || quantity < 1 || quantity > MaxQuantity {
		return cfg, values, fmt.Errorf(
			"Количество должно быть целым числом от 1 до %d.",
			MaxQuantity,
		)
	}
	cfg.Quantity = quantity

	start, err := strconv.Atoi(values.Start)
	if err != nil || start < 0 || start > 999999999 {
		return cfg, values, errors.New("Стартовый номер должен быть целым числом от 0 до 999999999.")
	}

	if start+quantity-1 > 999999999 {
		return cfg, values, errors.New("Слишком большой диапазон порядковых номеров.")
	}
	cfg.Start = start

	return cfg, values, nil
}
