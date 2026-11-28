//go:build darwin && !ios

package main

import "testing"

func TestPathHistory(t *testing.T) {
	var history pathHistory
	history.push("/Users/test")
	history.push("/Users/test/Documents")
	history.push("/Users/test/Downloads")

	if got := history.current(); got != "/Users/test/Downloads" {
		t.Fatalf("current() = %q", got)
	}
	if path, ok := history.back(); !ok || path != "/Users/test/Documents" {
		t.Fatalf("back() = %q, %v", path, ok)
	}
	if path, ok := history.back(); !ok || path != "/Users/test" {
		t.Fatalf("back() = %q, %v", path, ok)
	}
	if _, ok := history.back(); ok {
		t.Fatal("back() went past the start")
	}
	if path, ok := history.forward(); !ok || path != "/Users/test/Documents" {
		t.Fatalf("forward() = %q, %v", path, ok)
	}

	history.push("/Applications")
	if history.canForward() {
		t.Fatal("push() kept forward history")
	}
	if path, ok := history.back(); !ok || path != "/Users/test/Documents" {
		t.Fatalf("back() after push = %q, %v", path, ok)
	}
}

func TestPathHistoryPeekDoesNotMove(t *testing.T) {
	var history pathHistory
	history.push("/tmp/a")
	history.push("/tmp/b")
	history.push("/tmp/c")
	if _, ok := history.back(); !ok {
		t.Fatal("back() failed")
	}
	if path, ok := history.peekBack(); !ok || path != "/tmp/a" {
		t.Fatalf("peekBack() = %q, %v", path, ok)
	}
	if path, ok := history.peekForward(); !ok || path != "/tmp/c" {
		t.Fatalf("peekForward() = %q, %v", path, ok)
	}
	if path := history.current(); path != "/tmp/b" {
		t.Fatalf("peek moved current path to %q", path)
	}
}

func TestPathHistoryIgnoresCurrentPath(t *testing.T) {
	var history pathHistory
	history.push("/tmp")
	history.push("/tmp")
	if history.index != 0 || len(history.paths) != 1 {
		t.Fatalf("duplicate push changed history: %#v", history)
	}
}
