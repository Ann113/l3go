package main

import (
	"errors"
	"fmt"
)

type StudentGroup struct {
	head *GroupNode
	tail *GroupNode
}

type GroupNode struct {
	student string
	next    *GroupNode
	prev    *GroupNode
}

func NewStudentGroup() *StudentGroup {
	return &StudentGroup{}
}

func NewStudentGroupWithFirst(firstStudent string) *StudentGroup {
	node := &GroupNode{student: firstStudent}
	return &StudentGroup{
		head: node,
		tail: node,
	}
}

func (sg *StudentGroup) findNode(student string) *GroupNode {
	current := sg.head
	for current != nil {
		if current.student == student {
			return current
		}
		current = current.next
	}
	return nil
}

func (sg *StudentGroup) AddStudentAfter(target, newStudent string) {
	targetNode := sg.findNode(target)
	if targetNode == nil {
		return
	}

	newNode := &GroupNode{student: newStudent}
	newNode.next = targetNode.next
	newNode.prev = targetNode

	if targetNode.next != nil {
		targetNode.next.prev = newNode
	}
	targetNode.next = newNode

	if targetNode == sg.tail {
		sg.tail = newNode
	}
}

func (sg *StudentGroup) AddStudentBefore(target, newStudent string) {
	targetNode := sg.findNode(target)
	if targetNode == nil {
		return
	}

	newNode := &GroupNode{student: newStudent}
	newNode.next = targetNode
	newNode.prev = targetNode.prev

	if targetNode.prev != nil {
		targetNode.prev.next = newNode
	} else {
		sg.head = newNode
	}
	targetNode.prev = newNode
}

func (sg *StudentGroup) DeleteStudentAfter(target string) {
	targetNode := sg.findNode(target)
	if targetNode == nil || targetNode.next == nil {
		return
	}

	nodeToDelete := targetNode.next
	targetNode.next = nodeToDelete.next

	if nodeToDelete.next != nil {
		nodeToDelete.next.prev = targetNode
	}

	if nodeToDelete == sg.tail {
		sg.tail = targetNode
	}
}

func (sg *StudentGroup) DeleteStudentBefore(target string) {
	targetNode := sg.findNode(target)
	if targetNode == nil || targetNode.prev == nil {
		return
	}

	nodeToDelete := targetNode.prev

	if nodeToDelete.prev != nil {
		nodeToDelete.prev.next = targetNode
	} else {
		sg.head = targetNode
	}
	targetNode.prev = nodeToDelete.prev

	if nodeToDelete == sg.tail {
		sg.tail = targetNode.prev
	}
}

func (sg *StudentGroup) AddStudentToStart(student string) {
	newNode := &GroupNode{student: student}
	newNode.next = sg.head

	if sg.head != nil {
		sg.head.prev = newNode
	}

	sg.head = newNode

	if sg.tail == nil {
		sg.tail = newNode
	}
}

func (sg *StudentGroup) AddStudentToEnd(student string) {
	newNode := &GroupNode{student: student}

	if sg.head == nil {
		sg.head = newNode
		sg.tail = newNode
		return
	}

	newNode.prev = sg.tail
	sg.tail.next = newNode
	sg.tail = newNode
}

func (sg *StudentGroup) DeleteStudentFromStart() {
	if sg.head == nil {
		return
	}

	nodeToDelete := sg.head
	sg.head = sg.head.next

	if sg.head != nil {
		sg.head.prev = nil
	}

	if nodeToDelete == sg.tail {
		sg.tail = nil
	}
}

func (sg *StudentGroup) DeleteStudentFromEnd() {
	if sg.head == nil {
		return
	}

	if sg.head.next == nil {
		sg.head = nil
		sg.tail = nil
		return
	}

	sg.tail = sg.tail.prev
	sg.tail.next = nil
}

func (sg *StudentGroup) DeleteStudentByValue(student string) error {
	if !sg.Contains(student) {
		return errors.New("нельзя удалить несуществующий элемент")
	}

	nodeToDelete := sg.findNode(student)
	if nodeToDelete == nil {
		return errors.New("элемент не найден")
	}

	if nodeToDelete == sg.head {
		sg.head = nodeToDelete.next
		if sg.head != nil {
			sg.head.prev = nil
		}
	} else {
		if nodeToDelete.prev != nil {
			nodeToDelete.prev.next = nodeToDelete.next
		}
		if nodeToDelete.next != nil {
			nodeToDelete.next.prev = nodeToDelete.prev
		}
	}

	if nodeToDelete == sg.tail {
		sg.tail = nodeToDelete.prev
	}

	return nil
}

func (sg *StudentGroup) PrintForward() {
	current := sg.head
	for current != nil {
		fmt.Print(current.student, " ")
		current = current.next
	}
	fmt.Println()
}

func (sg *StudentGroup) PrintReverse() {
	current := sg.tail
	for current != nil {
		fmt.Print(current.student, " ")
		current = current.prev
	}
	fmt.Println()
}

func (sg *StudentGroup) Contains(student string) bool {
	current := sg.head
	for current != nil {
		if current.student == student {
			return true
		}
		current = current.next
	}
	return false
}

func (sg *StudentGroup) Clear() {
	for sg.head != nil {
		sg.DeleteStudentFromStart()
	}
}

func (sg *StudentGroup) IsEmpty() bool {
	return sg.head == nil
}

func (sg *StudentGroup) GetFirst() string {
	if sg.head == nil {
		return ""
	}
	return sg.head.student
}

func (sg *StudentGroup) GetLast() string {
	if sg.tail == nil {
		return ""
	}
	return sg.tail.student
}