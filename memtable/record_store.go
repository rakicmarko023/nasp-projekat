package memtable

import (
	"github.com/rakicmarko023/nasp-projekat/model"
)

type RecordStore interface{
	Put(rec model.Record) 
	Get(key string) (model.Record, bool)
	Len() int
	GetSortedRecords() []model.Record
}