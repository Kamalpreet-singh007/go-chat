package chat


import(
	"net/http"
	"github.com/Kamalpreet-singh007/go-chat/internals/store"
	"strconv"
)

type Handler struct {
	messageStore store.MessageStore	
	roomStore  store.RoomStore
}

func NewHandler (messageStore store.MessageStore, roomStore store.RoomStore) *Handler{
	return &Handler{
		messageStore: messageStore,
		roomStore:    roomStore,
	}
}

func(h *Handler) GetHistory(w http.ResponseWriter, r *http.Request){
	roomID := 	
}