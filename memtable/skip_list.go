package memtable

import (
	"github.com/rakicmarko023/nasp-projekat/model"
)

func NewSkipList(maxHeight int) *SkipList{
	
	node := Node{
		Next: make([]*Node, maxHeight + 1),
	}
	return &SkipList{
		Head: &node,
	}
}

type SkipList struct{
	Head *Node
}

type Node struct{
	Value model.Record
	Next []*Node
}

func (sl SkipList) Get(key string) (model.Record, bool){

	currentNode := sl.Head
	
	for currentNode.Next[0].Value.Key != key && currentNode.Next[0] != nil{
		currentNode = currentNode.Next[0]
	}
	if currentNode.Next[0] == nil{
		return model.Record{}, false
	}
	return currentNode.Value,true
}

	func (sl SkipList) Put(rec model.Record) bool {

		currentNode := sl.Head

		for currentNode.Next[0] == nil && currentNode.Next[0].Value.Key < rec.Key{
			currentNode = currentNode.Next[0]

		}

		newNode := Node{
			Value: rec,
			Next: currentNode.Next,
		}

		currentNode.Next = newNode
	}