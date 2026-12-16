package app

import (
	"context"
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
	"github.com/redis/go-redis/v9"
)

func Run() error {
	log.Println("Starting server...")
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env")
	}
	db, err := sql.Open("pgx", os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal("Error opening database", err.Error())
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_ADDR"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       1,
	})
	ctx := context.Background()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal("could not connect to redis:", err)
	}
	log.Println("connected to redis successfully")

	mux := http.NewServeMux()
	userStore := store.NewUserStore(db)
	sessionStore := store.NewSessionStore(db)
	roomStore := store.NewRoomStore(db)
	cachedRoomStore := store.NewCachedRoomStore(roomStore, rdb)
	messageStore := store.NewMessageStore(db)

	Authhandler := auth.NewHandler(userStore, sessionStore)
	RoomHandler := room.NewHandler(cachedRoomStore)

	Hub := chat.NewHub()

	svc := chat.NewService(messageStore, cachedRoomStore, Hub, 16)
	ChatHandler := chat.NewHandler(Hub, messageStore, roomStore, svc)

	Authhandler.RegisterRoutes(mux)
	RoomHandler.RegisterRoutes(mux, Authhandler.RequireAuth)
	ChatHandler.RegisterRoutes(mux, Authhandler.RequireAuth)

	return server.StartServer(mux)
}
