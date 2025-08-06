package models

//
//import (
//	"time"
//
//	"github.com/goburrow/cache"
//)
//
//// //cache.WithExpireAfterAccess(1*time.Minute),
//var WebInfoCache cache.LoadingCache
//var CoinTradeInfoCache cache.LoadingCache
//var CoinPriceCache cache.LoadingCache
//
//func InitCache() {
//	WebInfoCache = cache.NewLoadingCache(loadWebInfo,
//		cache.WithMaximumSize(-1),
//		cache.WithExpireAfterAccess(30*time.Second),
//		cache.WithRefreshAfterWrite(30*time.Second),
//	)
//	CoinTradeInfoCache = cache.NewLoadingCache(loadCoinTradefo,
//		cache.WithMaximumSize(-1),
//		cache.WithExpireAfterAccess(30*time.Second),
//		cache.WithRefreshAfterWrite(30*time.Second),
//	)
//	CoinPriceCache = cache.NewLoadingCache(loadCoinPrice,
//		cache.WithMaximumSize(-1),
//		cache.WithExpireAfterAccess(30*time.Second),
//		cache.WithRefreshAfterWrite(30*time.Second),
//	)
//
//}
