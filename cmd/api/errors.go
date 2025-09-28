package main

import (
	"log"
	"net/http"
)

func (app *application) internalServerError(writer http.ResponseWriter, request *http.Request, err error) {
	log.Printf("internal server error at: %v path: %v error: %v", &request.Method, &request.URL.Path, err)

	writeJSONError(writer, http.StatusInternalServerError, "the server encountered a problem and could not process your request")

}

func (app *application) badRequestError(writer http.ResponseWriter, request *http.Request, err error) {
	log.Printf("bad request error at: %v path: %v error: %v", &request.Method, &request.URL.Path, err)

	writeJSONError(writer, http.StatusBadRequest, err.Error())

}

func (app *application) notFoundError(writer http.ResponseWriter, request *http.Request, err error) {
	log.Printf("not found error at: %v path: %v error: %v", &request.Method, &request.URL.Path, err)

	writeJSONError(writer, http.StatusNotFound, "the requested resource could not be found")

}
