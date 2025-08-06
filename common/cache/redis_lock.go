package cache

import (
	"errors"
	"time"
)

type Lock struct {
	RedisCli
	timeout int
}

var RedisLock *Lock

func InitRedisLock(addr string, timeout int) error {
	if err := InitRedis(addr); err != nil {
		return err
	}
	RedisLock = new(Lock)
	RedisLock.timeout = timeout
	return nil
}
func (lock *Lock) TryLock1(key string, value string) (ok bool, err error) {
	return lock.Set(key, value, lock.timeout)
}
func (lock *Lock) Unlock1(key string) (err error) {
	return lock.Del(key)
}

func (lock *Lock) TryLock(key string, value string) (ok bool, err error) {
	//return lock.Set(key, value, lock.timeout)
	var j int
	j = 10
	for j > 0 {
		j--
		lockRes, err := lock.Set(key, value, lock.timeout)
		if err != nil {
			time.Sleep(1 * time.Second)
			continue
		}
		if !lockRes {
			time.Sleep(1 * time.Second)
			continue
		}
		break
	}
	return true, nil

}
func (lock *Lock) Unlock(key string) (err error) {
	return lock.Del(key)
}

// redis上锁
func LockKey(key, value string) {
	var j int
	j = 10
	for j > 0 {
		j--
		lockRes, err := RedisLock.TryLock1(key, value)
		if err != nil {
			time.Sleep(1 * time.Second)
			continue
		}
		if !lockRes {
			time.Sleep(1 * time.Second)
			continue
		}
		break
	}
}

// redis解锁
func UnLockKey(key, value string) error {
	v, e := RedisLock.Get(key)
	if e != nil {
		RedisLock.Unlock(key)
		return e
	}
	if v == value {
		RedisLock.Unlock(key)
		return nil
	}
	return errors.New("不同的value，不删除")
}
