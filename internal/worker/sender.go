package worker

import (
	"container/heap"
	"context"
	"fmt"
	"time"

	"l4.3/internal/model"
	"l4.3/internal/repository"
	"l4.3/pkg/logger"
)

type PriorityQueue []*model.EventSend

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].NotificationTime.Before(pq[j].NotificationTime)
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	item := x.(*model.EventSend)
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*pq = old[0 : n-1]
	return item
}

type Scheduler struct {
	pq           *PriorityQueue
	timer        *time.Timer
	timerRunning bool
	repo         repository.EventRepository
}

func NewScheduler(repo repository.EventRepository) *Scheduler {
	pq := &PriorityQueue{}
	heap.Init(pq)
	timer := time.NewTimer(1 * time.Hour)
	timer.Stop()

	return &Scheduler{
		pq:           pq,
		timer:        timer,
		timerRunning: false,
		repo:         repo,
	}
}

func StartScheduler(ctx context.Context, events <-chan *model.EventSend, repo repository.EventRepository,
) {
	s := NewScheduler(repo)
	s.Run(ctx, events)
}

func (s *Scheduler) Run(ctx context.Context, events <-chan *model.EventSend) {
	for {
		s.resetTimerIfNeeded()

		select {
		case <-ctx.Done():
			return
		case newEvent := <-events:
			s.processNewEvent(newEvent)
		case <-s.timer.C:
			s.timerRunning = false
			s.processTimer(ctx)
		}
	}
}

func (s *Scheduler) resetTimerIfNeeded() {
	if s.pq.Len() == 0 {
		return
	}

	nextFireTime := (*s.pq)[0].NotificationTime
	if !s.timerRunning {
		duration := time.Until(nextFireTime)
		if duration < 0 {
			duration = 0
		}
		s.timer.Reset(duration)
		s.timerRunning = true
	}
}

func (s *Scheduler) processNewEvent(newEvent *model.EventSend) {
	heap.Push(s.pq, newEvent)

	if (*s.pq)[0] == newEvent {
		if s.timerRunning {
			if !s.timer.Stop() {
				select {
				case <-s.timer.C:
				default:
				}
			}
			s.timerRunning = false
		}
	}
}

func (s *Scheduler) processTimer(ctx context.Context) {
	now := time.Now()
	for s.pq.Len() > 0 {
		head := (*s.pq)[0]
		if head.NotificationTime.After(now) {
			break
		}

		event := heap.Pop(s.pq).(*model.EventSend)
		go sendNotification(event)

		err := s.repo.SetSentStatus(ctx, event.ID)
		if err != nil {
			logger.Error(fmt.Sprintf("sender error: %v", err))
		}
	}
}

func sendNotification(e *model.EventSend) {
	logger.Info(fmt.Sprintf("ALARM! Время пришло для: %s", e.ID))
}
