
package main

import "fmt"

type CopyObject struct {
    ID        int
    Children  []*CopyObject
    Forwarding *CopyObject
    Original  *CopyObject
}

type Space struct {
    Objects  []*CopyObject
    Capacity int
}

func (s *Space) alloc(id int) (*CopyObject, error) {
    if len(s.Objects) >= s.Capacity {
        return nil, fmt.Errorf("out of memory")
    }

    obj := &CopyObject{ID: id}
    s.Objects = append(s.Objects, obj)

    return obj, nil
}

type CopyingGC struct {
    FromSpace *Space
    ToSpace   *Space
    Roots     []*CopyObject
}

func NewCopyingGC(capacity int) *CopyingGC {
    return &CopyingGC{
        FromSpace: &Space{Capacity: capacity},
        ToSpace:   &Space{Capacity: capacity},
    }
}

func (gc *CopyingGC) alloc(id int) (*CopyObject, error) {
    return gc.FromSpace.alloc(id)
}

func (gc *CopyingGC) copy(obj *CopyObject) (*CopyObject, error) {
    if obj == nil {
        return nil, nil
    }

    if obj.Forwarding != nil {
        return obj.Forwarding, nil
    }

    newObj, err := gc.ToSpace.alloc(obj.ID)
    if err != nil {
        return nil, err
    }

    newObj.Original = obj
    obj.Forwarding = newObj

    return newObj, nil
}

func (gc *CopyingGC) rollback(originalRoots []*CopyObject) {
    gc.Roots = originalRoots

    for _, obj := range gc.FromSpace.Objects {
        obj.Forwarding = nil
    }

    gc.ToSpace.Objects = nil
}

func (gc *CopyingGC) collect() error {
    originalRoots := append([]*CopyObject(nil), gc.Roots...)

    gc.ToSpace.Objects = nil

    for _, obj := range gc.FromSpace.Objects {
        obj.Forwarding = nil
    }

    for i, root := range gc.Roots {
        newRoot, err := gc.copy(root)
        if err != nil {
            gc.rollback(originalRoots)
            return err
        }

        gc.Roots[i] = newRoot
    }

    scan := 0

    for scan < len(gc.ToSpace.Objects) {
        obj := gc.ToSpace.Objects[scan]
        oldObj := obj.Original

        for _, child := range oldObj.Children {
            newChild, err := gc.copy(child)
            if err != nil {
                gc.rollback(originalRoots)
                return err
            }

            obj.Children = append(obj.Children, newChild)
        }

        obj.Original = nil
        scan++
    }

    oldFromSpace := gc.FromSpace
    gc.FromSpace = gc.ToSpace
    gc.ToSpace = oldFromSpace
    gc.ToSpace.Objects = nil

    return nil
}
