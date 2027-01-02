package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/SisyphusMD/archiver/internal/copier"
	"github.com/SisyphusMD/archiver/internal/daemon"
)

// bigDeletion lists a target whose ID app lost most of its revisions on local.
type bigDeletion struct {
	copier.Runner
	onList func()
}

func (bigDeletion) Prepare(context.Context) error { return nil }

func (r bigDeletion) Revisions(_ context.Context, storage string) (map[string]bool, error) {
	if r.onList != nil {
		r.onList()
	}
	if storage == "local" {
		return map[string]bool{"app:9": true}, nil
	}
	return map[string]bool{"app:1": true, "app:2": true, "app:9": true}, nil
}

type wallClock struct{}

func (wallClock) Now() time.Time                         { return time.Now() }
func (wallClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

func TestAllowLargeCommands(t *testing.T) {
	cw := &copyWorkers{owns: true}
	worker := func(name string, onList func()) *copier.Worker {
		w := copier.New(name, "local", bigDeletion{onList: onList}, wallClock{}, copier.Events{}, copier.State{})
		w.Upkeep = copier.Upkeep{Mirror: true, Own: func() map[string]bool { return map[string]bool{"app": true} }}
		return w
	}
	cancelWhileListing := false
	a := worker("a", func() {
		if cancelWhileListing {
			cancelWhileListing = false
			cw.handle(daemon.CmdCancelAllowLarge)
		}
	})
	b := worker("b", nil)
	cw.workers = []*copier.Worker{a, b}

	got := cw.handle(daemon.CmdAllowLarge)
	if got != "a: one pass within 24 hours may delete app revisions 1,2 | b: one pass within 24 hours may delete app revisions 1,2" {
		t.Errorf("allow: %s", got)
	}
	if got := cw.handle(daemon.CmdCancelAllowLarge); strings.Count(got, "the allowance is cancelled") != 2 {
		t.Errorf("cancel: %s", got)
	}
	if got := cw.handle(daemon.CmdCancelAllowLarge); strings.Count(got, "nothing was allowed") != 2 {
		t.Errorf("second cancel: %s", got)
	}

	// A cancel that arrives while the first worker lists reaches the second one too.
	cancelWhileListing = true
	got = cw.handle(daemon.CmdAllowLarge)
	if strings.Count(got, "cannot plan") != 2 || a.State().AllowLarge != nil || b.State().AllowLarge != nil {
		t.Errorf("armed after a cancel: %s", got)
	}
	if got := cw.handle(daemon.CmdAllowLarge); strings.Count(got, "may delete") != 2 {
		t.Errorf("a cancel must not reach a later command: %s", got)
	}
}
