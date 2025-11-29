package event

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"l4.3/internal/api/handlers"
	"l4.3/internal/model"
)

func (h *EventHandler) GetEventsForRange(c *gin.Context) {

	eventsRange := c.Query("range")
	userIDStr := c.Query("user_id")

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		userID = handlers.StringToUUID(userIDStr)

	}

	list, err := h.serv.GetEventsRange(c.Request.Context(), &model.GetEventsRangeRequest{
		UserID: userID,
		Range:  eventsRange,
	})
	if err != nil {
		handlers.NewErrorResponse(c, mappingServiceError(err))
		return
	}

	c.JSON(http.StatusOK, list)

}
