//go:build darwin && !ios

package main

import (
	"sync"
	"syscall"
	"time"
)

const dirWatchDebounce = 120 * time.Millisecond

type dirWatcher struct {
	onChange func(path string)

	mu      sync.Mutex
	path    string
	kq      int
	dirFD   int
	closed  bool
	stopped chan struct{}
	wg      sync.WaitGroup
}

func newDirWatcher(onChange func(path string)) *dirWatcher {
	return &dirWatcher{
		onChange: onChange,
		kq:       -1,
		dirFD:    -1,
	}
}

func (w *dirWatcher) watch(path string) {
	w.mu.Lock()
	if w.closed || w.path == path {
		w.mu.Unlock()
		return
	}
	w.stopLocked()

	dirFD, err := syscall.Open(path, syscall.O_EVTONLY, 0)
	if err != nil {
		w.mu.Unlock()
		return
	}
	kq, err := syscall.Kqueue()
	if err != nil {
		_ = syscall.Close(dirFD)
		w.mu.Unlock()
		return
	}
	change := syscall.Kevent_t{
		Ident:  uint64(dirFD),
		Filter: syscall.EVFILT_VNODE,
		Flags:  syscall.EV_ADD | syscall.EV_CLEAR,
		Fflags: syscall.NOTE_WRITE | syscall.NOTE_DELETE | syscall.NOTE_RENAME | syscall.NOTE_EXTEND | syscall.NOTE_ATTRIB,
	}
	if _, err := syscall.Kevent(kq, []syscall.Kevent_t{change}, nil, nil); err != nil {
		_ = syscall.Close(kq)
		_ = syscall.Close(dirFD)
		w.mu.Unlock()
		return
	}

	stopped := make(chan struct{})
	w.path = path
	w.kq = kq
	w.dirFD = dirFD
	w.stopped = stopped
	w.wg.Add(1)
	w.mu.Unlock()

	go w.loop(path, kq, stopped)
}

func (w *dirWatcher) loop(path string, kq int, stopped chan struct{}) {
	defer w.wg.Done()

	var timer *time.Timer
	var timerCh <-chan time.Time
	eventsCh := make(chan struct{}, 1)

	go func() {
		events := make([]syscall.Kevent_t, 1)
		for {
			n, err := syscall.Kevent(kq, nil, events, nil)
			if err != nil {
				if err == syscall.EINTR {
					continue
				}
				return
			}
			if n > 0 {
				select {
				case eventsCh <- struct{}{}:
				default:
				}
			}
		}
	}()

	for {
		select {
		case <-stopped:
			if timer != nil {
				timer.Stop()
			}
			return
		case <-eventsCh:
			if timer == nil {
				timer = time.NewTimer(dirWatchDebounce)
				timerCh = timer.C
			} else {
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(dirWatchDebounce)
			}
		case <-timerCh:
			timerCh = nil
			timer = nil
			if w.onChange != nil {
				w.onChange(path)
			}
		}
	}
}

func (w *dirWatcher) close() {
	w.mu.Lock()
	w.closed = true
	w.stopLocked()
	w.mu.Unlock()
}

func (w *dirWatcher) stopLocked() {
	if w.stopped != nil {
		close(w.stopped)
		w.stopped = nil
	}
	if w.kq >= 0 {
		_ = syscall.Close(w.kq)
		w.kq = -1
	}
	if w.dirFD >= 0 {
		_ = syscall.Close(w.dirFD)
		w.dirFD = -1
	}
	w.path = ""
	w.mu.Unlock()
	w.wg.Wait()
	w.mu.Lock()
}
