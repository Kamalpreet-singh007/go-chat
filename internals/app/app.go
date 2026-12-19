package app

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Kamalpreet-singh007/go-chat/internals/auth"
	"github.com/Kamalpreet-singh007/go-chat/internals/chat"
	"github.com/Kamalpreet-singh007/go-chat/internals/room"
	"github.com/Kamalpreet-singh007/go-chat/internals/server"
	"github.com/Kamalpreet-singh007/go-chat/internals/store"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

func Run(cfg *Config) error {
	log.Println("Starting server...")

	//db connection
	db, err := sql.Open("pgx", cfg.DbUrl)
	if err != nil {
		log.Fatal("Error opening database", err.Error())
	}
	if err = db.Ping(); err != nil {
		log.Fatalf("could not connect to db: %s", err)
	}
	log.Println("db connected succesfully")
	defer db.Close()

	//redis connection
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	pctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(pctx).Err(); err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	log.Println("connected to redis successfully")
	defer rdb.Close()

	// All stores
	userStore := store.NewUserStore(db)
	sessionStore := store.NewSessionStore(db)
	messageStore := store.NewMessageStore(db)
	roomStore := store.NewRoomStore(db)

	// Cached stores
	cachedSessionStore := store.NewCachedSessionStore(sessionStore, rdb)
	cachedRoomStore := store.NewCachedRoomStore(roomStore, rdb)

	//broadast layer
	hub := chat.NewHub()
	svc := chat.NewService(messageStore, cachedRoomStore, hub, 16)

	//handlers
	Authhandler := auth.NewHandler(userStore, cachedSessionStore)
	RoomHandler := room.NewHandler(cachedRoomStore)
	ChatHandler := chat.NewHandler(hub, messageStore, roomStore, svc)

	//register routes
	mux := http.NewServeMux()
	Authhandler.RegisterRoutes(mux)
	RoomHandler.RegisterRoutes(mux, Authhandler.RequireAuth)
	ChatHandler.RegisterRoutes(mux, Authhandler.RequireAuth)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err = server.StartServer(ctx, cfg.Port, mux)
	stop()
	hub.ShutDown()
	svc.Shutdown()

	return err
}
