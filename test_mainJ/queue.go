package main

import (
	"errors"
	"fmt"
)

type QueueNode struct {
	toy  string
	next *QueueNode
}

type Queue struct {
	head *QueueNode
	tail *QueueNode
}

func NewQueue() *Queue {
	return &Queue{}
}

func (q *Queue) QPUSH(str string) {
	element := &QueueNode{toy: str, next: nil}
	
	if q.head == nil {
		q.head = element
		q.tail = element
	} else {
		q.tail.next = element
		q.tail = element
	}
}

func (q *Queue) QDELETE() error {
	if q.head == nil {
		return errors.New("очередь пуста")
	}
	
	element := q.head
	q.head = q.head.next
	element.next = nil
	
	if q.head == nil {
		q.tail = nil
	}
	
	return nil
}

func (q *Queue) QPOP() (string, error) {
	if q.head == nil {
		return "", errors.New("очередь пуста")
	}
	
	element := q.head
	item := element.toy
	q.head = q.head.next
	element.next = nil
	
	if q.head == nil {
		q.tail = nil
	}
	
	return item, nil
}

func (q *Queue) ReadQueue() {
	if q.head == nil {
		fmt.Println("Очередь пуста")
		return
	}
	
	element := q.head
	for element != nil {
		fmt.Printf("%s ", element.toy)
		element = element.next
	}
	fmt.Println()
}

func (q *Queue) CountQueue() int {
	count := 0
	element := q.head
	
	for element != nil {
		count++
		element = element.next
	}
	
	return count
}

func (q *Queue) ClearQueue() {
	for q.head != nil {
		q.QDELETE()
	}
}