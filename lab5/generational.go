package main

import "fmt"

type GenObject struct {
	ID       int
	Age      int
	Children []*GenObject
	Marked   bool
}

type GenerationalGC struct {
	Young        []*GenObject
	Old          []*GenObject
	Roots        []*GenObject
	Remembered   map[*GenObject]bool
	Capacity     int
	OldCapacity  int
	PromotionAge int
}

func NewGenerationalGC(capacity, promotionAge int) *GenerationalGC {
	if capacity < 1 {
		capacity = 1
	}
	if promotionAge < 1 {
		promotionAge = 1
	}

	return &GenerationalGC{
		Capacity:     capacity,
		OldCapacity:  capacity,
		PromotionAge: promotionAge,
		Remembered:   make(map[*GenObject]bool),
	}
}

func (gc *GenerationalGC) alloc(id int) (*GenObject, error) {
	if len(gc.Young) >= gc.Capacity {
		if err := gc.collect(); err != nil {
			return nil, err
		}
	}

	if len(gc.Young) >= gc.Capacity {
		return nil, fmt.Errorf("young generation is full")
	}

	obj := &GenObject{ID: id}
	gc.Young = append(gc.Young, obj)

	return obj, nil
}

func (gc *GenerationalGC) isYoung(obj *GenObject) bool {
	for _, current := range gc.Young {
		if current == obj {
			return true
		}
	}
	return false
}

func (gc *GenerationalGC) isOld(obj *GenObject) bool {
	for _, current := range gc.Old {
		if current == obj {
			return true
		}
	}
	return false
}

func (gc *GenerationalGC) writeBarrier(parent, child *GenObject) {
	if parent == nil {
		return
	}

	parent.Children = append(parent.Children, child)

	if gc.isOld(parent) && gc.isYoung(child) {
		gc.Remembered[parent] = true
	}
}

func (gc *GenerationalGC) minorGC() error {
	forwarding := make(map[*GenObject]*GenObject)
	queue := make([]*GenObject, 0)
	newYoung := make([]*GenObject, 0, gc.Capacity)

	isNewYoung := func(obj *GenObject) bool {
		for _, current := range newYoung {
			if current == obj {
				return true
			}
		}
		return false
	}

	copyObject := func(obj *GenObject) *GenObject {
		if obj == nil || !gc.isYoung(obj) {
			return obj
		}

		if copied, exists := forwarding[obj]; exists {
			return copied
		}

		copied := &GenObject{
			ID:  obj.ID,
			Age: obj.Age + 1,
		}

		forwarding[obj] = copied

		if copied.Age >= gc.PromotionAge {
			gc.Old = append(gc.Old, copied)
		} else {
			newYoung = append(newYoung, copied)
		}

		queue = append(queue, obj)

		return copied
	}

	for i, root := range gc.Roots {
		gc.Roots[i] = copyObject(root)
	}

	newRemembered := make(map[*GenObject]bool)

	for parent := range gc.Remembered {
		if !gc.isOld(parent) {
			continue
		}

		for i, child := range parent.Children {
			parent.Children[i] = copyObject(child)
		}

		for _, child := range parent.Children {
			if isNewYoung(child) {
				newRemembered[parent] = true
				break
			}
		}
	}

	for scan := 0; scan < len(queue); scan++ {
		oldObj := queue[scan]
		newObj := forwarding[oldObj]

		newObj.Children = make([]*GenObject, len(oldObj.Children))

		for i, child := range oldObj.Children {
			newObj.Children[i] = copyObject(child)
		}

		if gc.isOld(newObj) {
			for _, child := range newObj.Children {
				if isNewYoung(child) {
					newRemembered[newObj] = true
					break
				}
			}
		}
	}

	gc.Young = newYoung
	gc.Remembered = newRemembered

	return nil
}

func (gc *GenerationalGC) majorGC() int {
	markStack := make([]*GenObject, 0)

	for _, root := range gc.Roots {
		if gc.isOld(root) {
			markStack = append(markStack, root)
		}
	}

	for _, obj := range gc.Young {
		for _, child := range obj.Children {
			if gc.isOld(child) {
				markStack = append(markStack, child)
			}
		}
	}

	for len(markStack) > 0 {
		obj := markStack[len(markStack)-1]
		markStack = markStack[:len(markStack)-1]

		if obj == nil || obj.Marked {
			continue
		}

		obj.Marked = true

		for _, child := range obj.Children {
			if gc.isOld(child) {
				markStack = append(markStack, child)
			}
		}
	}

	survivors := make([]*GenObject, 0, len(gc.Old))
	freed := 0
	newRemembered := make(map[*GenObject]bool)

	for _, obj := range gc.Old {
		if obj.Marked {
			obj.Marked = false
			survivors = append(survivors, obj)

			for _, child := range obj.Children {
				if gc.isYoung(child) {
					newRemembered[obj] = true
					break
				}
			}
		} else {
			freed++
		}
	}

	gc.Old = survivors
	gc.Remembered = newRemembered

	return freed
}

func (gc *GenerationalGC) collect() error {
	if err := gc.minorGC(); err != nil {
		return err
	}

	if len(gc.Old) > gc.OldCapacity {
		gc.majorGC()
	}

	if len(gc.Old) > gc.OldCapacity {
		return fmt.Errorf("old generation is full")
	}

	return nil
}
