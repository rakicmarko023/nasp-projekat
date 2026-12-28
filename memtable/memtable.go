package memtable

import (
	"sort"

	"github.com/rakicmarko023/nasp-projekat/model"
)

type Memtable struct {
	Records  map[string]model.Record
	Capacity int
	CurrentSize int
	MaxSize int
}

func NewMemtableByCount(capacity int) Memtable{ // konstruktor prema broju slobodnih mesta
	return Memtable{
		Records: make(map[string]model.Record),
		Capacity: capacity,
	}
}

func NewMemtableBySize(maxSize float64) Memtable{ // konstruktor prema velicini u bajtovima
	return Memtable{
		Records: make(map[string]model.Record),
		MaxSize: int(maxSize * 1024),
		CurrentSize: 0,
	}
}

func (mem Memtable) IsFullByCapacity() bool{ // metoda koja proverava 
	return mem.Capacity == len(mem.Records)
}

func (mem Memtable) CanFitBySize(rec model.Record) (bool,bool){ // metoda koju koristimo da li postoji mesta 

	foundRec, found := mem.FindRecord(rec.Key)
	currentSize := mem.CurrentSize

	if found{
		currentSize = mem.CurrentSize - foundRec.Size()
	}

	if rec.Size() + currentSize > mem.MaxSize{
		return false, found
	}

	return true, found
}

func (mem *Memtable) AddRecord(rec model.Record) bool {


	if mem.Capacity > 0 {	// u slucaju da je memtable preko kapaciteta
		_, found := mem.FindRecord(rec.Key)

		if (mem.IsFullByCapacity() && !found){
			return false
		}

	}else if mem.MaxSize > 0 { // u slucaju da je memtable preko bajtova odredjen

		canFit, isUpdate := mem.CanFitBySize(rec)

		if !canFit{
			return false
		}
		if isUpdate{
			mem.CurrentSize -= mem.Records[rec.Key].Size()
		}
		mem.CurrentSize += rec.Size()
	
	}else{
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

func (mem *Memtable) GetSortedRecords() []model.Record {

	keys := make([]string, 0)

	for key := range mem.Records{
		keys = append(keys, key)
	}
	
	sort.Strings(keys)

	records := make([]model.Record, 0, len(mem.Records))

	for _, key := range keys{
		records = append(records, mem.Records[key])
	}
	return records
}

func (mem *Memtable) Flush() []model.Record {
	
	records := mem.GetSortedRecords()
	return records
}



