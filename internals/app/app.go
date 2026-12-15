package app

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/Kamalpreet-singh007/go-chat/internals/auth"
	"github.com/Kamalpreet-singh007/go-chat/internals/chat"
	"github.com/Kamalpreet-singh007/go-chat/internals/room"
	"github.com/Kamalpreet-singh007/go-chat/internals/server"
	"github.com/Kamalpreet-singh007/go-chat/internals/store"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

func Run() error {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env")
	}
	db, err := sql.Open("pgx", os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal("Error opening database", err.Error())
	}
	db.Ping()
	log.Println("Database connected")

	mux := http.NewServeMux()
	userStore := store.NewUserStore(db)
	sessionStore := store.NewSessionStore(db)
	roomStore := store.NewRoomStore(db)
	messageStore := store.NewMessageStore(db)

	Authhandler := auth.NewHandler(userStore, sessionStore)
	RoomHandler := room.NewHandler(roomStore)

	Hub := chat.NewHub()

	svc := chat.NewService(messageStore, roomStore, Hub, 16)
	ChatHandler := chat.NewHandler(Hub, messageStore, roomStore, svc)

	Authhandler.RegisterRoutes(mux)
	RoomHandler.RegisterRoutes(mux, Authhandler.RequireAuth)
	ChatHandler.RegisterRoutes(mux, Authhandler.RequireAuth)

	return server.StartServer(mux)
}
