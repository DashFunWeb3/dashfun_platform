package service

import (
	"context"
	"github.com/allegro/bigcache/v3"
	"log"
	"time"
)

type AvatarService struct {
	avatarCache *bigcache.BigCache
}

func NewAvatarService() *AvatarService {
	s := &AvatarService{}
	cfg := bigcache.DefaultConfig(1 * time.Hour)
	cfg.CleanWindow = 30 * time.Minute
	cache, err := bigcache.New(context.Background(), cfg)
	if err != nil {
		log.Panicln(err.Error())
	}
	s.avatarCache = cache
	return s
}

func (s *AvatarService) GetAvatar(userId string) ([]byte, error) {
	avatarCached, err := s.avatarCache.Get(userId)
	if err == nil {
		return avatarCached, nil
	}

	return nil, nil
}

func (s *AvatarService) UpdateUserAvatarIfNotExist(userId string, avatar []byte) error {
	_, err := s.avatarCache.Get(userId)
	if err == nil {
		// 如果已经存在，则不更新
		return nil
	}
	return s.avatarCache.Set(userId, avatar)
}
