
package main

import "testing"

func TestMarkAndSweep(t *testing.T) {
    a := &Object{ID: 1}
    b := &Object{ID: 2}
    c := &Object{ID: 3}
    d := &Object{ID: 4}
    e := &Object{ID: 5}

    a.Children = []*Object{b}
    b.Children = []*Object{c}
    c.Children = []*Object{a}

    d.Children = []*Object{e}

    heap := Heap{
        Objects: []*Object{a, b, c, d, e},
        Roots:   []*Object{a},
    }

    freed := heap.collect()

    if freed != 2 {
        t.Errorf("expected 2 freed objects, got %d", freed)
    }

    if len(heap.Objects) != 3 {
        t.Errorf("expected 3 surviving objects, got %d", len(heap.Objects))
    }

    expected := map[int]bool{
        1: true,
        2: true,
        3: true,
    }

    for _, obj := range heap.Objects {
        if !expected[obj.ID] {
            t.Errorf("unexpected surviving object: %d", obj.ID)
        }
    }

    for _, obj := range heap.Objects {
        if obj.Marked {
            t.Errorf("object %d is still marked", obj.ID)
        }
    }
}


func TestMarkAndSweepWithNilReferences(t *testing.T) {
    a := &Object{ID: 1}
    b := &Object{ID: 2}

    a.Children = []*Object{nil, b, nil}

    heap := Heap{
        Objects: []*Object{a, b},
        Roots:   []*Object{a},
    }

    freed := heap.collect()

    if freed != 0 {
        t.Errorf("expected 0 freed objects, got %d", freed)
    }

    if len(heap.Objects) != 2 {
        t.Errorf("expected 2 surviving objects, got %d", len(heap.Objects))
    }
}

func TestMarkAndSweepEmptyHeap(t *testing.T) {
    heap := Heap{}

    freed := heap.collect()

    if freed != 0 {
        t.Errorf("expected 0 freed objects, got %d", freed)
    }

    if len(heap.Objects) != 0 {
        t.Errorf("expected empty heap, got %d objects", len(heap.Objects))
    }
}
