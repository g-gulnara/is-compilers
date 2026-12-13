
package main

import "testing"

func TestCopyingGC(t *testing.T) {
    gc := NewCopyingGC(5)

    a, _ := gc.alloc(1)
    b, _ := gc.alloc(2)
    c, _ := gc.alloc(3)
    d, _ := gc.alloc(4)
    e, _ := gc.alloc(5)

    a.Children = []*CopyObject{b}
    b.Children = []*CopyObject{c}
    c.Children = []*CopyObject{a}

    d.Children = []*CopyObject{e}

    gc.Roots = []*CopyObject{a}

    err := gc.collect()
    if err != nil {
        t.Fatal(err)
    }

    if len(gc.FromSpace.Objects) != 3 {
        t.Fatalf("expected 3 objects, got %d", len(gc.FromSpace.Objects))
    }

    newA := gc.Roots[0]
    newB := newA.Children[0]
    newC := newB.Children[0]

    if newC.Children[0] != newA {
        t.Error("cycle was not preserved")
    }

    if newA == a || newB == b || newC == c {
        t.Error("objects were not copied")
    }

    if len(gc.ToSpace.Objects) != 0 {
        t.Error("old space was not cleared")
    }
}

func TestCopyingGCSharedReference(t *testing.T) {
    gc := NewCopyingGC(4)

    a, _ := gc.alloc(1)
    b, _ := gc.alloc(2)
    c, _ := gc.alloc(3)

    a.Children = []*CopyObject{b, c}
    b.Children = []*CopyObject{c}

    gc.Roots = []*CopyObject{a}

    if err := gc.collect(); err != nil {
        t.Fatal(err)
    }

    newA := gc.Roots[0]
    newB := newA.Children[0]
    newC := newA.Children[1]

    if newB.Children[0] != newC {
        t.Error("shared reference was not preserved")
    }

    if len(gc.FromSpace.Objects) != 3 {
        t.Errorf("expected 3 objects, got %d", len(gc.FromSpace.Objects))
    }
}


func TestCopyingGCOutOfMemory(t *testing.T) {
    gc := NewCopyingGC(3)

    a, err := gc.alloc(1)
    if err != nil {
        t.Fatal(err)
    }

    b, err := gc.alloc(2)
    if err != nil {
        t.Fatal(err)
    }

    c, err := gc.alloc(3)
    if err != nil {
        t.Fatal(err)
    }

    a.Children = []*CopyObject{b, c}
    gc.Roots = []*CopyObject{a}

    gc.ToSpace.Capacity = 2

    err = gc.collect()

    if err == nil {
        t.Fatal("expected out of memory error")
    }

    if len(gc.Roots) != 1 || gc.Roots[0] != a {
        t.Error("roots were not restored after failed collection")
    }

    if len(gc.FromSpace.Objects) != 3 {
        t.Error("from-space was modified after failed collection")
    }

    for _, obj := range gc.FromSpace.Objects {
        if obj.Forwarding != nil {
            t.Errorf("object %d has an unexpected forwarding pointer", obj.ID)
        }
    }
}
