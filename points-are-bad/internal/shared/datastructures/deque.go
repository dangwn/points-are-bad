package datastructures

import "errors"

// Deque is a bounded double-ended queue.
type Deque struct {
	maxlen int
	data   []interface{}
}

// NewDeque creates a Deque with the given maximum capacity.
func NewDeque(maxlen int) (*Deque, error) {
	if maxlen < 1 {
		return nil, errors.New("maxlen must be a positive integer")
	}
	return &Deque{
		maxlen: maxlen,
		data:   make([]interface{}, 0, maxlen),
	}, nil
}

// Append adds an item, evicting the oldest if at capacity.
func (d *Deque) Append(item interface{}) {
	if len(d.data) < d.maxlen {
		d.data = append(d.data, item)
		return
	}
	d.data = append(d.data[1:], item)
}

// Clear removes all items.
func (d *Deque) Clear() {
	d.data = make([]interface{}, 0, d.maxlen)
}

// Get returns the item at the given index.
func (d *Deque) Get(index int) (interface{}, error) {
	if index < 0 || index >= len(d.data) {
		return nil, errors.New("index out of bounds")
	}
	return d.data[index], nil
}

// Len returns the number of items.
func (d *Deque) Len() int {
	return len(d.data)
}

// Pop removes and returns the item at the given index.
func (d *Deque) Pop(index int) (interface{}, error) {
	if index < 0 || index >= len(d.data) {
		return nil, errors.New("index out of bounds")
	}
	val := d.data[index]
	d.data = append(d.data[:index], d.data[index+1:]...)
	return val, nil
}
