package graph

type heapItem struct {
	VertexID int64
	Dist     float64
}

type minHeap struct {
	items []heapItem
}

func newMinHeap() *minHeap {
	return &minHeap{
		items: make([]heapItem, 0),
	}
}

func (h *minHeap) Len() int {
	return len(h.items)
}

func (h *minHeap) Push(item heapItem) {
	h.items = append(h.items, item)
	h.heapifyUp(len(h.items) - 1)
}

func (h *minHeap) Pop() (heapItem, bool) {
	if len(h.items) == 0 {
		return heapItem{}, false
	}
	top := h.items[0]
	lastIdx := len(h.items) - 1
	h.items[0] = h.items[lastIdx]
	h.items = h.items[:lastIdx]
	if len(h.items) > 0 {
		h.heapifyDown(0)
	}
	return top, true
}

func (h *minHeap) heapifyUp(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if h.items[i].Dist >= h.items[parent].Dist {
			break
		}
		h.items[i], h.items[parent] = h.items[parent], h.items[i]
		i = parent
	}
}

func (h *minHeap) heapifyDown(i int) {
	n := len(h.items)
	for {
		smallest := i
		left := 2*i + 1
		right := 2*i + 2

		if left < n && h.items[left].Dist < h.items[smallest].Dist {
			smallest = left
		}
		if right < n && h.items[right].Dist < h.items[smallest].Dist {
			smallest = right
		}
		if smallest == i {
			break
		}
		h.items[i], h.items[smallest] = h.items[smallest], h.items[i]
		i = smallest
	}
}
