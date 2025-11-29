package event

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"l4.3/internal/api/handlers"
	"l4.3/internal/model"
)

func (h *EventHandler) CreateEvent(c *gin.Context) {
	var req model.EventInCreate

	err := c.BindJSON(&req)
	if err != nil {
		fmt.Println(err)
		handlers.NewErrorResponse(c, handlers.BadRequestError())
		return
	}

	err = h.serv.CreateEvent(c.Request.Context(), &req)
	if err != nil {
		handlers.NewErrorResponse(c, mappingServiceError(err))
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"result": "event create",
	})
}
