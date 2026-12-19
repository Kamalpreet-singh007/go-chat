package store

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
	"github.com/redis/go-redis/v9"
)

const (
	sessionCacheMaxTTL = 60 * time.Second
	redisOpTimeout     = 100 * time.Millisecond
)

type CachedSessionStore struct {
	*SessionStore
	rdb *redis.Client
}

type sessionPayload struct {
	Session domain.Session `json:"session"`
	User    domain.User    `json:"user"`
}

func NewCachedSessionStore(s *SessionStore, rdb *redis.Client) *CachedSessionStore {
	return &CachedSessionStore{SessionStore: s, rdb: rdb}
}

func sessionKey(idHash []byte) string {
	return "go-chat:session:" + hex.EncodeToString(idHash)
}

func (c *CachedSessionStore) Get(ctx context.Context, idHash []byte) (domain.Session, domain.User, error) {
	key := sessionKey(idHash)

	rctx, cancel := context.WithTimeout(ctx, redisOpTimeout)
	val, err := c.rdb.Get(rctx, key).Result()
	cancel()

	switch {
	case err == nil:
		var p sessionPayload
		if jerr := json.Unmarshal([]byte(val), &p); jerr == nil &&
			p.User.ID != 0 && p.Session.ExpiresAt.After(time.Now()) {
			log.Println("cache hit")
			return p.Session, p.User, nil
		}
		log.Printf("cache: bad or expired entry for %s, refetching", key)
	case errors.Is(err, redis.Nil):
	default:
		log.Printf("cache: get %s: %v", key, err)
	}

	sess, user, err := c.SessionStore.Get(ctx, idHash)
	if err != nil {
		return domain.Session{}, domain.User{}, err
	}

	ttl := min(time.Until(sess.ExpiresAt), sessionCacheMaxTTL)
	if ttl <= 0 {
		return sess, user, nil
	}

	data, merr := json.Marshal(sessionPayload{Session: sess, User: user})
	if merr != nil {
		log.Printf("cache: marshal %s: %v", key, merr)
		return sess, user, nil
	}

	sctx, scancel := context.WithTimeout(ctx, redisOpTimeout)
	defer scancel()
	if serr := c.rdb.Set(sctx, key, data, ttl).Err(); serr != nil {
		log.Printf("cache: set %s: %v", key, serr)
	}

	return sess, user, nil
}

func (c *CachedSessionStore) DeleteSession(ctx context.Context, idHash []byte) error {

	if err := c.SessionStore.DeleteSession(ctx, idHash); err != nil {
		return err
	}
	key := sessionKey(idHash)
	dctx, cancel := context.WithTimeout(ctx, redisOpTimeout)
	defer cancel()
	if err := c.rdb.Del(dctx, key).Err(); err != nil {
		log.Printf("cache: del %s failed, token stays valid until TTL: %v", key, err)
	}
	log.Println("cache deleted")
	return nil
}
