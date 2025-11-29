package event

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"l4.3/internal/mocks"
	"l4.3/internal/model"
	"l4.3/internal/service/event"
)

func TestEventHandler_CreateEvent(t *testing.T) {
	type mockBehavior func(s *mocks.MockEventService, input model.EventInCreate)

	fixedTime := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)

	validInput := model.EventInCreate{
		UserID:    uuid.New().String(),
		TextEvent: "New Event",
		DateEvent: fixedTime,
	}

	tests := []struct {
		name         string
		inputBody    interface{}
		mockBehavior mockBehavior
		expectedCode int
		expectedBody string
	}{
		{
			name:      "Success",
			inputBody: validInput,
			mockBehavior: func(s *mocks.MockEventService, input model.EventInCreate) {
				s.On("CreateEvent", mock.Anything, mock.MatchedBy(func(e *model.EventInCreate) bool {
					return e.UserID == input.UserID && e.TextEvent == input.TextEvent
				})).Return(nil)
			},
			expectedCode: http.StatusCreated,
			expectedBody: `{"result":"event create"}`,
		},
		{
			name:      "Invalid JSON",
			inputBody: "invalid-json",
			mockBehavior: func(s *mocks.MockEventService, input model.EventInCreate) {
			},
			expectedCode: http.StatusBadRequest,
			expectedBody: `invalid data`,
		},
		{
			name:      "Service Error: Bad Date",
			inputBody: validInput,
			mockBehavior: func(s *mocks.MockEventService, input model.EventInCreate) {
				s.On("CreateEvent", mock.Anything, mock.MatchedBy(func(e *model.EventInCreate) bool {
					return e.UserID == input.UserID
				})).Return(event.ErrBadDateEvent)
			},
			expectedCode: http.StatusBadRequest,
			expectedBody: `incorrect date event`,
		},
		{
			name:      "Service Error: Event Exists",
			inputBody: validInput,
			mockBehavior: func(s *mocks.MockEventService, input model.EventInCreate) {
				s.On("CreateEvent", mock.Anything, mock.MatchedBy(func(e *model.EventInCreate) bool {
					return e.UserID == input.UserID
				})).Return(event.ErrEventExist)
			},
			expectedCode: http.StatusBadRequest,
			expectedBody: `event exist`,
		},
		{
			name:      "Service Error: Unknown",
			inputBody: validInput,
			mockBehavior: func(s *mocks.MockEventService, input model.EventInCreate) {
				s.On("CreateEvent", mock.Anything, mock.MatchedBy(func(e *model.EventInCreate) bool {
					return e.UserID == input.UserID
				})).Return(errors.New("some internal error"))
			},
			expectedCode: http.StatusInternalServerError,
			expectedBody: `unknow error`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mocks.NewMockEventService(t)

			if input, ok := tt.inputBody.(model.EventInCreate); ok {
				if tt.mockBehavior != nil {
					tt.mockBehavior(s, input)
				}
			} else {
				if tt.mockBehavior != nil {
					tt.mockBehavior(s, model.EventInCreate{})
				}
			}

			handler := NewEventHandler(s)
			gin.SetMode(gin.TestMode)
			r := gin.Default()
			r.POST("/create_event", handler.CreateEvent)

			var requestBody []byte
			if str, ok := tt.inputBody.(string); ok {
				requestBody = []byte(str)
			} else {
				requestBody, _ = json.Marshal(tt.inputBody)
			}

			w := httptest.NewRecorder()
			req := httptest.NewRequest("POST", "/create_event", bytes.NewBuffer(requestBody))

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)
		})
	}
}

func TestEventHandler_GetEventsForRange(t *testing.T) {
	type mockBehavior func(s *mocks.MockEventService, userID uuid.UUID, rangeParam string)

	userID := uuid.New()
	validEvents := []*model.Event{
		{ID: uuid.New(), TextEvent: "test"},
	}

	tests := []struct {
		name         string
		userIDParam  string
		rangeParam   string
		mockBehavior mockBehavior
		expectedCode int
		expectedBody string
	}{
		{
			name:        "Success",
			userIDParam: userID.String(),
			rangeParam:  "day",
			mockBehavior: func(s *mocks.MockEventService, u uuid.UUID, r string) {
				s.On("GetEventsRange", mock.Anything, &model.GetEventsRangeRequest{
					UserID: u,
					Range:  r,
				}).Return(validEvents, nil)
			},
			expectedCode: http.StatusOK,
			expectedBody: "test",
		},
		{
			name:        "Invalid UserID Format",
			userIDParam: "invalid-uuid",
			rangeParam:  "day",
			mockBehavior: func(s *mocks.MockEventService, u uuid.UUID, r string) {
				s.On("GetEventsRange", mock.Anything, mock.AnythingOfType("*model.GetEventsRangeRequest")).
					Return(nil, event.ErrEventNotFound)
			},
			expectedCode: http.StatusBadRequest,
			expectedBody: "event not found",
		},
		{
			name:        "Service Error: Invalid Range",
			userIDParam: userID.String(),
			rangeParam:  "century",
			mockBehavior: func(s *mocks.MockEventService, u uuid.UUID, r string) {
				s.On("GetEventsRange", mock.Anything, mock.Anything).
					Return(nil, event.ErrInvalidRange)
			},
			expectedCode: http.StatusBadRequest,
			expectedBody: "invalid range",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mocks.NewMockEventService(t)

			uID, _ := uuid.Parse(tt.userIDParam)

			if tt.mockBehavior != nil {
				tt.mockBehavior(s, uID, tt.rangeParam)
			}

			handler := NewEventHandler(s)
			gin.SetMode(gin.TestMode)
			r := gin.Default()
			r.GET("/events", handler.GetEventsForRange)

			w := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/events?user_id="+tt.userIDParam+"&range="+tt.rangeParam, nil)

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)
		})
	}
}

func TestEventHandler_DeleteEvent(t *testing.T) {
	type mockBehavior func(s *mocks.MockEventService, input model.EventInDelete)

	validInput := model.EventInDelete{ID: "1", UserID: "2"}

	tests := []struct {
		name         string
		inputBody    interface{}
		mockBehavior mockBehavior
		expectedCode int
	}{
		{
			name:      "Success",
			inputBody: validInput,
			mockBehavior: func(s *mocks.MockEventService, input model.EventInDelete) {
				s.On("DeleteEvent", mock.Anything, &input).Return(nil)
			},
			expectedCode: http.StatusOK,
		},
		{
			name:      "Not Found",
			inputBody: validInput,
			mockBehavior: func(s *mocks.MockEventService, input model.EventInDelete) {
				s.On("DeleteEvent", mock.Anything, &input).Return(event.ErrEventNotFound)
			},
			expectedCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mocks.NewMockEventService(t)
			if input, ok := tt.inputBody.(model.EventInDelete); ok {
				if tt.mockBehavior != nil {
					tt.mockBehavior(s, input)
				}
			}

			handler := NewEventHandler(s)
			gin.SetMode(gin.TestMode)
			r := gin.Default()
			r.POST("/delete_event", handler.DeleteEvent)

			requestBody, _ := json.Marshal(tt.inputBody)
			w := httptest.NewRecorder()
			req := httptest.NewRequest("POST", "/delete_event", bytes.NewBuffer(requestBody))

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)
		})
	}
}
