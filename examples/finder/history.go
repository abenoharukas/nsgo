//go:build darwin && !ios

package main

type pathHistory struct {
	paths []string
	index int
}

func (h *pathHistory) current() string {
	if len(h.paths) == 0 {
		return ""
	}
	return h.paths[h.index]
}

func (h *pathHistory) push(path string) {
	if h.current() == path {
		return
	}
	if len(h.paths) == 0 {
		h.paths = []string{path}
		h.index = 0
		return
	}
	h.paths = append(h.paths[:h.index+1], path)
	h.index = len(h.paths) - 1
}

func (h *pathHistory) peekBack() (string, bool) {
	if h.index <= 0 {
		return "", false
	}
	return h.paths[h.index-1], true
}

func (h *pathHistory) peekForward() (string, bool) {
	if h.index+1 >= len(h.paths) {
		return "", false
	}
	return h.paths[h.index+1], true
}

func (h *pathHistory) back() (string, bool) {
	path, ok := h.peekBack()
	if !ok {
		return "", false
	}
	h.index--
	return path, true
}

func (h *pathHistory) forward() (string, bool) {
	path, ok := h.peekForward()
	if !ok {
		return "", false
	}
	h.index++
	return path, true
}

func (h *pathHistory) canBack() bool {
	return h.index > 0
}

func (h *pathHistory) canForward() bool {
	return h.index+1 < len(h.paths)
}
