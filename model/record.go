package model

type Record struct {
	Key       string
	Value     []byte
	Tombstone bool
}

func (r Record) Size() int {
	return len(r.Value) + len(r.Key) + 1
}

func NewRecord(key string, value []byte) Record {
	return Record{
		Key:       key,
		Value:     value,
		Tombstone: false,
	}
}

func NewTombstone(key string) Record {
	return Record{
		Key:       key,
		Value:     nil,
		Tombstone: true,
	}
}