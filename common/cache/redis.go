package cache

import (
	"aibackend/common/logger"
	"fmt"
	"time"

	"github.com/gomodule/redigo/redis"
)

var RedisPool *redis.Pool

func InitRedis(addr string) error {
	conn, err := redis.Dial("tcp", addr)
	if err != nil {
		return err
	}
	if _, err := conn.Do("PING"); err != nil {
		return err
	}
	RedisPool = &redis.Pool{
		MaxIdle:     5,
		IdleTimeout: 240 * time.Second,
		//MaxActive:   cfg.MaxActive,
		//Wait:        cfg.Wait,
		Dial: func() (redis.Conn, error) {
			c, err := redis.Dial("tcp", addr)
			if err != nil {
				return nil, err
			}
			//if _, err := c.Do("AUTH", cfg.Password); err != nil && cfg.Password != "" {
			//	c.Close()
			//	return nil, err
			//}
			return c, err
		},
		TestOnBorrow: func(c redis.Conn, t time.Time) error {
			_, err := c.Do("PING")
			if err != nil {
				return err
			}
			return nil
		},
	}
	return nil
}

type RedisCli struct {
}

func (rc *RedisCli) AddTimeout(ex_time int64, key string, value string) (ok bool, err error) {
	conn := RedisPool.Get()
	defer func(conn redis.Conn) {
		err := conn.Close()
		if err != nil {
			logger.Info("redis close error:", err)
		}
	}(conn)
	ttl_time, err := redis.Int64(conn.Do("TTL", key))
	if err != nil {
		return false, err
	}
	if ttl_time > 0 {
		_, err := redis.String(conn.Do("SET", key, value, "EX", int(ttl_time+ex_time)))
		if err == redis.ErrNil {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		return true, nil
	} else {
		_, err := redis.String(conn.Do("SET", key, value, "EX", int(ex_time)))
		if err == redis.ErrNil {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		return true, nil

	}
	return true, nil
}
func (rc *RedisCli) Get(key string) (string, error) {
	conn := RedisPool.Get()
	defer conn.Close()
	var data []byte
	data, err := redis.Bytes(conn.Do("GET", key))
	if err != nil {
		return "", fmt.Errorf("error getting key %s: %v", key, err)
	}
	return string(data), err

}
func (rc *RedisCli) TTL(key string) (int, error) {
	conn := RedisPool.Get()
	defer conn.Close()

	ttl, err := redis.Int(conn.Do("TTL", key))
	return ttl, err

}

// Exists ...
func (rc *RedisCli) Exists(key string) (bool, error) {
	conn := RedisPool.Get()
	defer conn.Close()

	ok, err := redis.Bool(conn.Do("EXISTS", key))
	if err != nil {
		return false, fmt.Errorf("error checking if key %s exists: %v", key, err)
	}
	return ok, err
}

func (rc *RedisCli) Del(key string) error {
	conn := RedisPool.Get()
	defer conn.Close()
	_, err := conn.Do("DEL", key)
	if err != nil {
		return err
	}
	return nil
}

func (rc *RedisCli) SetEx(key string, value string, ex int) (bool, error) {
	conn := RedisPool.Get()
	defer conn.Close()
	var err error
	_, err = redis.String(conn.Do("SETEX", key, ex, []byte(value)))
	if err == redis.ErrNil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (rc *RedisCli) Set(key string, value string, ex int) (bool, error) {
	conn := RedisPool.Get()
	defer conn.Close()
	var err error
	if ex == 0 {
		_, err = redis.String(conn.Do("SET", key, []byte(value)))
	} else {
		_, err = redis.String(conn.Do("SET", key, []byte(value), "EX", ex, "NX"))
	}
	if err == redis.ErrNil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
func (rc *RedisCli) SetByte(key string, value []byte, ex int) (bool, error) {
	conn := RedisPool.Get()
	defer conn.Close()
	var err error
	if ex == 0 {
		_, err = redis.String(conn.Do("SET", key, value))
	} else {
		_, err = redis.String(conn.Do("SET", key, value, "EX", ex, "NX"))
	}
	if err == redis.ErrNil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
func (rc *RedisCli) GetByte(key string) ([]byte, error) {
	conn := RedisPool.Get()
	defer conn.Close()
	var data []byte
	data, err := redis.Bytes(conn.Do("GET", key))
	if err != nil {
		return nil, fmt.Errorf("error getting key %s: %v", key, err)
	}
	return data, err

}
