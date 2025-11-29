package event

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"l4.3/internal/api/handlers"
	"l4.3/internal/model"
)

func (h *EventHandler) DeleteEvent(c *gin.Context) {
	var req model.EventInDelete

	err := c.BindJSON(&req)
	if err != nil {
		handlers.NewErrorResponse(c, handlers.BadRequestError())
		return
	}

	err = h.serv.DeleteEvent(c.Request.Context(), &req)
	if err != nil {
		handlers.NewErrorResponse(c, mappingServiceError(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": "event delete",
	})

}
