package memtable

import (
	"sort"

	"github.com/rakicmarko023/nasp-projekat/model"
)

type HashMap struct {
	Records map[string]model.Record
}

func NewHashMap() HashMap {
	return HashMap{
		Records: make(map[string]model.Record),
	}
}

func (hashMap HashMap) Put (rec model.Record){
	hashMap.Records[rec.Key] = rec
}

func (hashMap HashMap) Get(key string) (model.Record, bool){
	
	record, found := hashMap.Records[key]
	if found{
		return record, found
	}
	return model.Record{}, found
} 

func (hashMap HashMap) Len() int{
	return len(hashMap.Records)	
}

func (hashMap HashMap)GetSortedRecords() []model.Record{
	keys := make([]string, 0)

	for key := range hashMap.Records{
		keys = append(keys, key)
	}
	sort.Strings(keys)
	records := make([]model.Record, 0, hashMap.Len())

	for _, key := range keys{
		rec, _ := hashMap.Get(key)
		records = append(records, rec)
	}

	return records
}
