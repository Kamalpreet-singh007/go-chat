package chat

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"runtime/debug"
	"sync"
	"time"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
	"github.com/Kamalpreet-singh007/go-chat/internals/store"
)

type MemberLister interface {
	GetMemberIds(ctx context.Context, roomID int64) ([]int64, error)
}
type Service struct {
	messageStore *store.MessageStore
	roomStore    MemberLister
	hub          *Hub
	once         sync.Once
	wg           sync.WaitGroup
	shards       []chan Job
}

type Job struct {
	UserID int64
	RoomID int64
	Body   string
	Reply  func(error)
}

func NewService(ms *store.MessageStore, rs MemberLister, h *Hub, n int) *Service {
	s := &Service{
		messageStore: ms,
		roomStore:    rs,
		hub:          h,
		shards:       make([]chan Job, n),
	}
	for i := range s.shards {
		ch := make(chan Job, 256)
		s.shards[i] = ch
		s.wg.Add(1)
		go s.worker(ch)
	}
	return s
}

func (j Job) Fail(err error) {
	if j.Reply != nil {
		j.Reply(err) // run the function that was stored in the job
	}
}

func (s *Service) Send(userID, roomID int64, body string, reply func(error)) bool {
	j := Job{
		UserID: userID,
		RoomID: roomID,
		Body:   body,
		Reply:  reply,
	}
	ch := s.shards[roomID%int64(len(s.shards))]
	select {
	case ch <- j:
		return true
	default:
		return false
	}
}

func (s *Service) worker(ch <-chan Job) {
	defer s.wg.Done()
	for j := range ch {
		s.process(j)
	}
}

func (s *Service) process(j Job) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("service: panic in room %d: %v\n%s", j.RoomID, r, debug.Stack())
			j.Fail(errors.New("internal error"))
		}
	}()

	sendctx, sendcancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer sendcancel()

	saved, err := s.messageStore.SendMessageToRoom(sendctx, domain.Message{
		RoomID:   j.RoomID,
		SenderID: j.UserID,
		Body:     j.Body,
	})
	if err != nil {
		if !errors.Is(err, domain.ErrNotMember) {
			log.Printf("save message: %v", err)
		}
		j.Fail(err)
		return
	}

	getctx, getcancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer getcancel()

	ids, err := s.roomStore.GetMemberIds(getctx, saved.RoomID)
	if err != nil {
		log.Printf("deliver: members of room %d (message %d saved): %v", saved.RoomID, saved.ID, err)
		return
	}

	data, err := json.Marshal(domain.OutgoingEvent{
		Type:    "message",
		Message: saved,
	})
	if err != nil {
		log.Printf("deliver: marshal message %d: %v", saved.ID, err)
		return
	}

	s.hub.Deliver(ids, data)
}

func (s *Service) Shutdown() {
	s.once.Do(func() {
		for _, ch := range s.shards {
			close(ch)
		}
		log.Printf("shuting down workers ...")
		s.wg.Wait()
	})
}
