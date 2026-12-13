
package main

type Object struct {
    ID       int
    Marked   bool
    Children []*Object
}

type Heap struct {
    Objects []*Object
    Roots   []*Object
}

func (h *Heap) mark() {
    stack := make([]*Object, 0, len(h.Roots))
    stack = append(stack, h.Roots...)

    for len(stack) > 0 {
        obj := stack[len(stack)-1]
        stack = stack[:len(stack)-1]

        if obj == nil || obj.Marked {
            continue
        }

        obj.Marked = true
        stack = append(stack, obj.Children...)
    }
}

func (h *Heap) sweep() int {
    survivors := make([]*Object, 0, len(h.Objects))
    freed := 0

    for _, obj := range h.Objects {
        if obj == nil {
            continue
        }

        if obj.Marked {
            obj.Marked = false
            survivors = append(survivors, obj)
        } else {
            freed++
        }
    }

    h.Objects = survivors

    return freed
}

func (h *Heap) collect() int {
    h.mark()
    return h.sweep()
}
