package middleware

import "gorm.io/gorm"

// DBTX represents the database transaction interface used by middleware.
// It's implemented by *gorm.DB and can be mocked for testing.
type DBTX interface {
	Where(query interface{}, args ...interface{}) DBTX
	First(dest interface{}, conds ...interface{}) DBTX
	Create(value interface{}) DBTX
	Error() error
}

// GormDBTXWrapper wraps *gorm.DB to implement DBTX.
// This is necessary because gorm's chainable methods return *gorm.DB, not the interface.

type GormDBTXWrapper struct {
	db *gorm.DB
}

// NewGormDBTXWrapper creates a new GormDBTXWrapper.
func NewGormDBTXWrapper(db *gorm.DB) DBTX {
	return &GormDBTXWrapper{db: db}
}

func (w *GormDBTXWrapper) Where(query interface{}, args ...interface{}) DBTX {
	w.db = w.db.Where(query, args...)
	return w
}

func (w *GormDBTXWrapper) First(dest interface{}, conds ...interface{}) DBTX {
	w.db = w.db.First(dest, conds...)
	return w
}

func (w *GormDBTXWrapper) Create(value interface{}) DBTX {
	w.db = w.db.Create(value)
	return w
}

func (w *GormDBTXWrapper) Error() error {
	return w.db.Error
}
