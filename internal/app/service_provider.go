package app

import (
	"context"
	"fmt"

	"github.com/rs/zerolog/log"

	eventHandler "l4.3/internal/api/handlers/event"
	"l4.3/internal/client/db"
	"l4.3/internal/client/db/pg"
	"l4.3/internal/client/db/transaction"
	"l4.3/internal/closer"
	"l4.3/internal/config"
	"l4.3/internal/model"
	"l4.3/internal/repository"
	eventRepo "l4.3/internal/repository/event"
	"l4.3/internal/service"
	eventService "l4.3/internal/service/event"
	"l4.3/internal/worker"
)

type serviceProvider struct {
	config *config.Config

	dbClient  db.Client
	txManager db.TxManager

	handlerContainer *HandlerContainer
	serviceContraier *ServiceContraier
	repoContainer    *RepoContainer

	eventsChan chan *model.EventSend
	archive    *worker.Archive
}

type HandlerContainer struct {
	Event *eventHandler.EventHandler
}

type ServiceContraier struct {
	Event service.EventService
}

type RepoContainer struct {
	Event repository.EventRepository
}

func (s *serviceProvider) Config() *config.Config {
	if s.config == nil {
		c, err := config.NewConfig()
		if err != nil {
			log.Fatal().Msgf("Load Config error: %v", err)
		}

		s.config = c
	}
	return s.config
}

func NewServiceProvider() *serviceProvider {
	return &serviceProvider{}
}

func (s *serviceProvider) EventsChannel() chan *model.EventSend {
	if s.eventsChan == nil {
		s.eventsChan = make(chan *model.EventSend, 100)
	}
	return s.eventsChan
}

func (s *serviceProvider) Archive(ctx context.Context) *worker.Archive {
	if s.archive == nil {
		s.archive = worker.NewArchive(s.GetRepoContainer(ctx).Event, s.TxManager(ctx))
	}
	return s.archive
}

func (s *serviceProvider) DBClient(ctx context.Context) db.Client {
	if s.dbClient == nil {
		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s database=%s sslmode=disable",
			s.Config().Postgre.Host, s.Config().Postgre.User, s.Config().Postgre.Password, s.Config().Postgre.DBName,
		)
		db, err := pg.New(ctx, dsn)
		if err != nil {
			log.Fatal().Msgf("Connect database error: %v", err)
		}
		err = db.DB().Ping(ctx)
		if err != nil {
			log.Fatal().Msgf("Ping database error: %v", err)
		}

		closer.Add(func() error {
			err := db.Close()
			return err
		})
		s.dbClient = db
	}

	return s.dbClient

}

func (s *serviceProvider) TxManager(ctx context.Context) db.TxManager {
	if s.txManager == nil {
		tx := transaction.NewTransactionManager(s.dbClient.DB())
		s.txManager = tx
	}
	return s.txManager
}

func (s *serviceProvider) GetRepoContainer(ctx context.Context) *RepoContainer {
	if s.repoContainer == nil {
		event := eventRepo.NewEventRepository(s.DBClient(ctx))
		s.repoContainer = &RepoContainer{
			Event: event,
		}

	}
	return s.repoContainer
}

func (s *serviceProvider) GetServiceContainer(ctx context.Context) *ServiceContraier {
	if s.serviceContraier == nil {
		event := eventService.NewEventService(
			s.GetRepoContainer(ctx).Event,
			s.TxManager(ctx),
			s.EventsChannel(),
		)
		s.serviceContraier = &ServiceContraier{
			Event: event,
		}
	}
	return s.serviceContraier
}

func (s *serviceProvider) GetHandlerContainer(ctx context.Context) *HandlerContainer {
	if s.handlerContainer == nil {
		event := eventHandler.NewEventHandler(s.GetServiceContainer(ctx).Event)
		s.handlerContainer = &HandlerContainer{
			Event: event,
		}
	}
	return s.handlerContainer
}
