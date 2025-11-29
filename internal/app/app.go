package app

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"l4.3/internal/api/handlers"
	"l4.3/internal/closer"
	"l4.3/internal/model"
	"l4.3/internal/worker"
	"l4.3/pkg/logger"
)

type App struct {
	serviceProvider *serviceProvider
	server          *http.Server
	wg              sync.WaitGroup
}

func NewApp(ctx context.Context) (*App, error) {
	a := &App{}

	err := a.initDeps(ctx)
	if err != nil {
		return nil, err
	}
	return a, nil

}
func (a *App) Run() error {
	defer func() {
		closer.CloseAll()
		closer.Wait()

		a.wg.Wait()
		_ = logger.Close()
	}()

	return a.runServer()

}

func (a *App) initDeps(ctx context.Context) error {
	inits := []func(context.Context) error{
		a.initServiceProvider,
		a.initServer,
		a.initArchive,
		a.initEventSheduler,
	}

	for _, f := range inits {
		err := f(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}

func (a *App) initEventSheduler(ctx context.Context) error {
	eventsChan := a.serviceProvider.EventsChannel()

	events, err := a.serviceProvider.repoContainer.Event.CollectNotSentEvents(ctx)
	if err != nil {
		return err
	}

	for _, e := range events {
		eventsChan <- &model.EventSend{
			ID:               e.ID,
			NotificationTime: *e.NotificationTime,
		}
	}
	ctx, cancel := context.WithCancel(ctx)

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		worker.StartScheduler(ctx, eventsChan, a.serviceProvider.repoContainer.Event)
	}()

	closer.Add(func() error {
		cancel()
		close(eventsChan)
		return nil
	})
	return nil
}

func (a *App) initArchive(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		a.serviceProvider.Archive(ctx).Clean(ctx, a.serviceProvider.Config().Server.CleanPeriod*time.Minute)
	}()
	closer.Add(func() error {
		cancel()
		return nil
	})
	return nil
}

func (a *App) initServiceProvider(_ context.Context) error {
	a.serviceProvider = NewServiceProvider()
	return nil
}

func (a *App) initServer(ctx context.Context) error {
	handler := a.serviceProvider.GetHandlerContainer(ctx)
	engine := gin.New()
	setupRoutes(handler, engine)

	server := &http.Server{
		Addr:              ":" + a.serviceProvider.Config().Server.Port,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
	}
	a.server = server

	closer.Add(server.Close)

	return nil
}

func (a *App) runServer() error {
	if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func setupRoutes(h *HandlerContainer, e *gin.Engine) {
	e.Use(gin.Recovery(), handlers.LoggingMiddleware())

	e.StaticFS("/swagger", http.Dir("./api/dist"))

	e.GET("/openapi.yaml", func(c *gin.Context) {
		c.File("./api/openapi.yaml")
	})

	e.POST("/create_event", h.Event.CreateEvent)
	e.POST("/update_event", h.Event.UpdateEvent)
	e.POST("/delete_event", h.Event.DeleteEvent)

	e.GET("/events_for_day", h.Event.GetEventsForRange)
	e.GET("/events_for_month", h.Event.GetEventsForRange)
	e.GET("/events_for_week", h.Event.GetEventsForRange)

}
