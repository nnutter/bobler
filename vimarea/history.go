package vimarea

type snapshot struct {
	lines  [][]rune
	cursor pos
}

type history struct {
	undoStack []snapshot
	redoStack []snapshot
}

func (h *history) clear() {
	h.undoStack = nil
	h.redoStack = nil
}

func (h *history) record(snap snapshot) {
	h.undoStack = append(h.undoStack, snap)
	h.redoStack = nil
}

func (h *history) redo(current snapshot) (snapshot, bool) {
	if len(h.redoStack) == 0 {
		return snapshot{}, false
	}
	last := len(h.redoStack) - 1
	target := h.redoStack[last]
	h.redoStack = h.redoStack[:last]
	h.undoStack = append(h.undoStack, current)
	return target, true
}

func (h *history) undo(current snapshot) (snapshot, bool) {
	if len(h.undoStack) == 0 {
		return snapshot{}, false
	}
	last := len(h.undoStack) - 1
	target := h.undoStack[last]
	h.undoStack = h.undoStack[:last]
	h.redoStack = append(h.redoStack, current)
	return target, true
}
