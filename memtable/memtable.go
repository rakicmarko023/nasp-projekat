package memtable

import (
	"github.com/rakicmarko023/nasp-projekat/model"
)

type Memtable struct {
	Records  RecordStore
	Capacity int
	CurrentSize int
	MaxSize int
}

func NewMemtableByCount(capacity int) Memtable{ // konstruktor prema broju slobodnih mesta
	return Memtable{
		Records: NewHashMap(),
		Capacity: capacity,
	}
}

func NewMemtableBySize(maxSize float64) Memtable{ // konstruktor prema velicini u bajtovima
	return Memtable{
		Records: NewHashMap(),
		MaxSize: int(maxSize * 1024),
		CurrentSize: 0,
	}
}

func (mem Memtable) IsFullByCapacity() bool{ // metoda koja proverava 
	return mem.Capacity == mem.Records.Len()
}

func (mem Memtable) CanFitBySize(rec model.Record, foundRec model.Record, found bool) (bool,bool){ // metoda koju koristimo da li postoji mesta 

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


	foundRec, found := mem.Records.Get(rec.Key)	// proveravamo da li je vec postoji taj kljuc. 

	if mem.Capacity > 0 {	// u slucaju da je memtable preko kapaciteta

		if (mem.IsFullByCapacity() && !found){
			return false
		}

	}else if mem.MaxSize > 0 { // u slucaju da je memtable preko bajtova odredjen

		canFit, isUpdate := mem.CanFitBySize(rec, foundRec, found)

		if !canFit{
			return false
		}
		if isUpdate{
			mem.CurrentSize -= foundRec.Size()
		}
		mem.CurrentSize += rec.Size()
	
	}else{
		return false
	}
	
	mem.Records.Put(rec)
	return true
}


func (mem *Memtable) DeleteRecord(key string) bool {
	rec := model.NewTombstone(key)
	success := mem.AddRecord(rec)
	return success
}


func (mem *Memtable) Flush() []model.Record {
	
	records := mem.Records.GetSortedRecords()
	return records
}



