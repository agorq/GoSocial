package main

import (
	"encoding/json"
	"net/http"

	"github.com/go-playground/validator/v10"
)

var Validate *validator.Validate

func init() {
	Validate = validator.New(validator.WithRequiredStructEnabled())
}

func writeJSON(writer http.ResponseWriter, status int, data any) error {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	return json.NewEncoder(writer).Encode(data)
}

func readJSON(writer http.ResponseWriter, reader *http.Request, data any) error {
	maxBytes := 1_048_576 // 1mb
	reader.Body = http.MaxBytesReader(writer, reader.Body, int64(maxBytes))

	decoder := json.NewDecoder(reader.Body)
	decoder.DisallowUnknownFields()

	return decoder.Decode(data)
}

func writeJSONError(writer http.ResponseWriter, status int, message string) error {
	type envelope struct {
		Error string `json:"error"`
	}

	return writeJSON(writer, status, &envelope{
		Error: message,
	})
}
