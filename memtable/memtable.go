package memtable

import (
	"github.com/rakicmarko023/nasp-projekat/model"
)

type Memtable struct {
	Records  map[string]model.Record
	Capacity int
	MaxSize int
	CurrentSize int
}

func NewMemtable(capacity int) Memtable{
	return Memtable{
		Records: make(map[string]model.Record),
		Capacity: capacity,
		MaxSize: ,
		CurrentSize:0,
	}
}

func (mem Memtable) KbToCapacity(kb int, rec model.Record) int{ // rec.Size()
	return (kb * 1024) / rec.Size()
}

func (mem Memtable) IsFull() bool{
	return mem.Capacity == len(mem.Records)
}

func (mem *Memtable) AddRecord(rec model.Record) bool {

	_, found := mem.FindRecord(rec.Key)

	if mem.IsFull() && !found{
		return false
	}

	mem.Records[rec.Key] = rec
	return true
}

func (mem Memtable) FindRecord(key string) (model.Record, bool) {

	rec, found := mem.Records[key]
	if found{
		return rec, found
	}
	return model.Record{}, found
}

func (mem *Memtable) DeleteRecord(key string) bool {
	rec := model.NewTombstone(key)
	success := mem.AddRecord(rec)
	return success
}


