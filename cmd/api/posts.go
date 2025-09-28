package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/agorq/social/internal/models"
	store "github.com/agorq/social/internal/repositories"
	"github.com/go-chi/chi/v5"
)

type CreatePostPayload struct {
	Title   string   `json:"title" validate:"required,max=100"`
	Content string   `json:"content" validate:"required,max=1000"`
	Tags    []string `json:"tags"`
}

func (app *application) createPostHandler(writer http.ResponseWriter, request *http.Request) {
	var payload CreatePostPayload
	err := readJSON(writer, request, &payload)
	if err != nil {
		app.badRequestError(writer, request, err)
		return
	}

	err = Validate.Struct(payload)
	if err != nil {
		app.badRequestError(writer, request, err)
		return
	}

	if payload.Content == "" {
		app.badRequestError(writer, request, errors.New("content is required"))
		return
	}

	post := &models.Post{
		Title:   payload.Title,
		Content: payload.Content,
		Tags:    payload.Tags,
		UserID:  1,
	}

	ctx := request.Context()

	err = app.store.Posts.Create(ctx, post)
	if err != nil {
		app.internalServerError(writer, request, err)
		return
	}

	err = writeJSON(writer, http.StatusCreated, post)
	if err != nil {
		app.internalServerError(writer, request, err)
		return
	}
}

func (app *application) getPostHandler(writer http.ResponseWriter, request *http.Request) {
	idParam := chi.URLParam(request, "postID")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		app.internalServerError(writer, request, err)
		return
	}

	ctx := request.Context()

	post, err := app.store.Posts.GetByID(ctx, id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			app.notFoundError(writer, request, err)
		default:
			app.internalServerError(writer, request, err)
		}
		return
	}

	err = writeJSON(writer, http.StatusOK, post)
	if err != nil {
		app.internalServerError(writer, request, err)
		return
	}
}
