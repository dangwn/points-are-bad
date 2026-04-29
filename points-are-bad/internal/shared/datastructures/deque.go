package datastructures

import (
	"errors"
)

type Deque struct {
	maxlen int
	data   []interface{}
}

func NewDeque(maxlen int) (*Deque, error) {
	if maxlen < 1 {
		return nil, errors.New("maxlen must be a positive integer")
	}
	return &Deque{
		maxlen: maxlen,
		data:   make([]interface{}, 0, maxlen),
	}, nil
}

func (d *Deque) Append(item interface{}) {
	if len(d.data) < d.maxlen {
		d.data = append(d.data, item)
		return
	}
	d.data = append(d.data[1:], item)
}

func (d *Deque) Clear() {
	d.data = make([]interface{}, 0, d.maxlen)
}

func (d *Deque) Get(index int) (interface{}, error) {
	if index < 0 || index >= len(d.data) {
		return nil, errors.New("index out of bounds")
	}
	return d.data[index], nil
}

func (d *Deque) Len() int {
	return len(d.data)
}

func (d *Deque) Pop(index int) (interface{}, error) {
	if index < 0 || index >= len(d.data) {
		return nil, errors.New("index out of bounds")
	}
	val := d.data[index]
	d.data = append(d.data[:index], d.data[index+1:]...)
	return val, nil
}
