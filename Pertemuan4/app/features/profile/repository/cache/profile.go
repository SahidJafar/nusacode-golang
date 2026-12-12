package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"tugas4/app/features/profile/utils/dto"

	"github.com/redis/go-redis/v9"
)

// RepositoryCacheProfileInterface adalah kontrak cache detail profile.
// Jika redis tidak aktif (client nil), semua method aman dipanggil dan tidak melakukan apa-apa.
type RepositoryCacheProfileInterface interface {
	Get(id int64) (data dto.ProfileResponse, found bool)
	Set(data dto.ProfileResponse)
	Delete(id int64)
}

type RepositoryCacheProfileStruct struct {
	Client *redis.Client
	TTL    time.Duration
}

func NewRepositoryCacheProfile(client *redis.Client, ttl time.Duration) RepositoryCacheProfileInterface {
	return &RepositoryCacheProfileStruct{
		Client: client,
		TTL:    ttl,
	}
}

func key(id int64) string {
	return fmt.Sprintf("tugas4:profile:%d", id)
}

func (r *RepositoryCacheProfileStruct) Get(id int64) (data dto.ProfileResponse, found bool) {
	if r.Client == nil {
		return
	}

	val, err := r.Client.Get(context.Background(), key(id)).Result()
	if err != nil {
		return
	}

	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return
	}
	return data, true
}

func (r *RepositoryCacheProfileStruct) Set(data dto.ProfileResponse) {
	if r.Client == nil {
		return
	}

	val, err := json.Marshal(data)
	if err != nil {
		return
	}
	r.Client.Set(context.Background(), key(data.Id), val, r.TTL)
}

func (r *RepositoryCacheProfileStruct) Delete(id int64) {
	if r.Client == nil {
		return
	}
	r.Client.Del(context.Background(), key(id))
}
