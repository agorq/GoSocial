package main

import (
	"net/http"
)

func (app *application) healthCheckHandler(writer http.ResponseWriter, request *http.Request) {

	data := map[string]string{
		"status":  "ok",
		"env":     app.config.env,
		"version": version,
	}

	err := writeJSON(writer, http.StatusOK, data)
	if err != nil {
		app.internalServerError(writer, request, err)
	}
}
