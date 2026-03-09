package drivers

import (
	"database/sql"

	"github.com/stratosnet/sds/framework/utils/cache"
	"github.com/stratosnet/sds/framework/utils/database/config"
)

// DBDriver interface
type DBDriver interface {
	Init(config *config.Connect) bool
	IsConnected() bool
	Insert(tableName string, columns []string, data ...[]any) (int64, int64)
	Delete(tableName string, where map[string]any) int64
	Update(tableName string, data, where map[string]any) int64
	FetchAll(tableName string, params map[string]any) ([]map[string]any, error)
	FetchOne(tableName string, params map[string]any) (map[string]any, error)
	Count(tableName string, params map[string]any) int64
	Sum(tableName string, field string, params map[string]any) int64
	SetCacheEngine(cache cache.Cache)
	IsCacheEngineOK() bool
	GetDB() *sql.DB
}
