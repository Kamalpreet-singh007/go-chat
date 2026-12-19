package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type CachedRoomStore struct {
	*RoomStore
	rdb *redis.Client
}

func NewCachedRoomStore(roomStore *RoomStore, rdb *redis.Client) *CachedRoomStore {
	return &CachedRoomStore{
		RoomStore: roomStore,
		rdb:       rdb,
	}
}

func (c *CachedRoomStore) GetMemberIds(ctx context.Context, roomId int64) ([]int64, error) {
	key := fmt.Sprintf("go-chat:rooms:%d:members", roomId)
	val, err := c.rdb.Get(ctx, key).Result()
	switch {
	case err == nil:
		var ids []int64
		if jerr := json.Unmarshal([]byte(val), &ids); jerr == nil {
			return ids, nil
		}
		log.Printf("cache: bad json for %s, refetching", key)
	case errors.Is(err, redis.Nil):

	default:
		log.Printf("cache: get %s: %v", key, err)
	}
	ids, err := c.RoomStore.GetMemberIds(ctx, roomId)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(ids)
	if err == nil {
		c.rdb.Set(ctx, key, data, 100*time.Second)
	}
	return ids, nil
}

func (c *CachedRoomStore) AddMember(ctx context.Context, roomId int64, userId int64, isadmin bool) error {
	err := c.RoomStore.AddMember(ctx, roomId, userId, isadmin)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("go-chat:rooms:%d:members", roomId)
	err = c.rdb.Del(ctx, key).Err()
	if err != nil {
		log.Printf("cache: del %s: %v", key, err)
	}

	return nil
}

func (c *CachedRoomStore) RemoveMember(ctx context.Context, roomId int64, userId int64) error {
	err := c.RoomStore.RemoveMember(ctx, roomId, userId)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("go-chat:rooms:%d:members", roomId)
	err = c.rdb.Del(ctx, key).Err()
	if err != nil {
		log.Printf("cache: del %s: %v", key, err)
	}

	return nil
}
