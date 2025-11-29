package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Err string `json:"error"`
}

type Error struct {
	Message string `json:"message"`
	Status  int    `json:"-"`
}

func NewErrorResponse(c *gin.Context, err Error) {
	c.AbortWithStatusJSON(err.Status, ErrorResponse{Err: err.Message})
}

func BadRequestError() Error {
	return Error{
		Message: "invalid data",
		Status:  http.StatusBadRequest,
	}
}
