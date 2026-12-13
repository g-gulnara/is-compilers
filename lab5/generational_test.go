package main

import "testing"

func TestGenerationalGCAllocation(t *testing.T) {
	gc := NewGenerationalGC(2, 2)

	a, err := gc.alloc(1)
	if err != nil {
		t.Fatal(err)
	}

	b, err := gc.alloc(2)
	if err != nil {
		t.Fatal(err)
	}

	gc.Roots = []*GenObject{a, b}

	_, err = gc.alloc(3)
	if err == nil {
		t.Fatal("expected allocation error")
	}

	if a.ID != 1 || b.ID != 2 {
		t.Error("unexpected object IDs")
	}
}
func TestGenerationalGCPromotion(t *testing.T) {
	gc := NewGenerationalGC(5, 2)

	a, err := gc.alloc(1)
	if err != nil {
		t.Fatal(err)
	}

	gc.Roots = []*GenObject{a}

	if err := gc.minorGC(); err != nil {
		t.Fatal(err)
	}

	if len(gc.Young) != 1 || len(gc.Old) != 0 {
		t.Fatal("object was promoted too early")
	}

	if err := gc.minorGC(); err != nil {
		t.Fatal(err)
	}

	if len(gc.Young) != 0 || len(gc.Old) != 1 {
		t.Fatal("object was not promoted")
	}

	if gc.Roots[0] != gc.Old[0] {
		t.Error("root was not updated after promotion")
	}
}

func TestGenerationalGCUnreachableObjects(t *testing.T) {
	gc := NewGenerationalGC(5, 2)

	_, err := gc.alloc(1)
	if err != nil {
		t.Fatal(err)
	}

	_, err = gc.alloc(2)
	if err != nil {
		t.Fatal(err)
	}

	if err := gc.minorGC(); err != nil {
		t.Fatal(err)
	}

	if len(gc.Young) != 0 {
		t.Error("unreachable objects were not collected")
	}
}

func TestGenerationalGCSharedReference(t *testing.T) {
	gc := NewGenerationalGC(5, 3)

	a, _ := gc.alloc(1)
	b, _ := gc.alloc(2)
	c, _ := gc.alloc(3)

	a.Children = []*GenObject{b, c}
	b.Children = []*GenObject{c}

	gc.Roots = []*GenObject{a}

	if err := gc.minorGC(); err != nil {
		t.Fatal(err)
	}

	newA := gc.Roots[0]
	newB := newA.Children[0]
	newC := newA.Children[1]

	if newB.Children[0] != newC {
		t.Error("shared reference was not preserved")
	}

	if newA == a || newB == b || newC == c {
		t.Error("objects were not copied")
	}
}

func TestGenerationalGCWriteBarrier(t *testing.T) {
	gc := NewGenerationalGC(5, 2)

	oldObj, err := gc.alloc(1)
	if err != nil {
		t.Fatal(err)
	}

	gc.Roots = []*GenObject{oldObj}

	if err := gc.minorGC(); err != nil {
		t.Fatal(err)
	}

	if err := gc.minorGC(); err != nil {
		t.Fatal(err)
	}

	oldObj = gc.Old[0]

	youngObj, err := gc.alloc(2)
	if err != nil {
		t.Fatal(err)
	}

	gc.writeBarrier(oldObj, youngObj)

	if !gc.Remembered[oldObj] {
		t.Fatal("old object was not added to remembered set")
	}

	if err := gc.minorGC(); err != nil {
		t.Fatal(err)
	}

	if len(gc.Young) != 1 {
		t.Fatal("young object referenced by old object was collected")
	}

	if oldObj.Children[0] != gc.Young[0] {
		t.Error("old-to-young reference was not updated")
	}

	if !gc.Remembered[oldObj] {
		t.Error("remembered set entry was lost")
	}
}

func TestGenerationalGCMajorGC(t *testing.T) {
	gc := NewGenerationalGC(5, 1)

	a, _ := gc.alloc(1)
	b, _ := gc.alloc(2)
	c, _ := gc.alloc(3)

	gc.Roots = []*GenObject{a, b, c}

	if err := gc.minorGC(); err != nil {
		t.Fatal(err)
	}

	if len(gc.Old) != 3 {
		t.Fatalf("expected 3 old objects, got %d", len(gc.Old))
	}

	gc.Roots = []*GenObject{gc.Old[0]}

	freed := gc.majorGC()

	if freed != 2 {
		t.Errorf("expected 2 freed objects, got %d", freed)
	}

	if len(gc.Old) != 1 {
		t.Errorf("expected 1 surviving object, got %d", len(gc.Old))
	}

	if gc.Old[0].ID != 1 {
		t.Error("unexpected surviving object")
	}
}

func TestGenerationalGCCycle(t *testing.T) {
	gc := NewGenerationalGC(5, 2)

	a, _ := gc.alloc(1)
	b, _ := gc.alloc(2)

	a.Children = []*GenObject{b}
	b.Children = []*GenObject{a}

	gc.Roots = []*GenObject{a}

	if err := gc.minorGC(); err != nil {
		t.Fatal(err)
	}

	if len(gc.Young) != 2 {
		t.Fatal("cycle was not preserved")
	}

	if gc.Young[1].Children[0] != gc.Young[0] {
		t.Error("cycle references were not updated")
	}
}

func TestGenerationalGCAutomaticMinorGC(t *testing.T) {
	gc := NewGenerationalGC(2, 3)

	a, _ := gc.alloc(1)
	_, _ = gc.alloc(2)

	gc.Roots = []*GenObject{a}

	c, err := gc.alloc(3)
	if err != nil {
		t.Fatal(err)
	}

	if len(gc.Young) != 2 {
		t.Fatalf("expected 2 young objects, got %d", len(gc.Young))
	}

	if gc.Roots[0].ID != 1 || c.ID != 3 {
		t.Error("unexpected objects after automatic minor GC")
	}
}

func TestGenerationalGCAutomaticMajorGC(t *testing.T) {
	gc := NewGenerationalGC(5, 1)
	gc.OldCapacity = 1

	a, _ := gc.alloc(1)
	b, _ := gc.alloc(2)

	gc.Roots = []*GenObject{a, b}

	if err := gc.minorGC(); err != nil {
		t.Fatal(err)
	}

	if len(gc.Old) != 2 {
		t.Fatal("expected two promoted objects")
	}

	gc.Roots = []*GenObject{gc.Old[0]}

	if err := gc.collect(); err != nil {
		t.Fatal(err)
	}

	if len(gc.Old) != 1 {
		t.Fatalf("expected 1 old object, got %d", len(gc.Old))
	}

	if gc.Old[0].ID != 1 {
		t.Error("unexpected surviving old object")
	}
}

func TestGenerationalGCNurseryReferenceToOld(t *testing.T) {
	gc := NewGenerationalGC(5, 1)

	oldObj, _ := gc.alloc(1)
	gc.Roots = []*GenObject{oldObj}

	if err := gc.minorGC(); err != nil {
		t.Fatal(err)
	}

	oldObj = gc.Old[0]

	youngObj, _ := gc.alloc(2)
	youngObj.Children = []*GenObject{oldObj}
	gc.Roots = []*GenObject{youngObj}

	gc.OldCapacity = 0

	gc.majorGC()

	if len(gc.Old) != 1 {
		t.Fatal("old object referenced by nursery was collected")
	}
}

func TestGenerationalGCOldGenerationOverflow(t *testing.T) {
	gc := NewGenerationalGC(5, 1)
	gc.OldCapacity = 1

	a, _ := gc.alloc(1)
	b, _ := gc.alloc(2)

	gc.Roots = []*GenObject{a, b}

	if err := gc.minorGC(); err != nil {
		t.Fatal(err)
	}

	err := gc.collect()
	if err == nil {
		t.Fatal("expected old generation overflow error")
	}
}
