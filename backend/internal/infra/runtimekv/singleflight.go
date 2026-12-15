package runtimekv

import "sync"

type singleFlightCall[T any] struct {
	wg  sync.WaitGroup
	val T
	err error
}

// SingleFlight coalesces concurrent calls for the same key without external dependencies.
type SingleFlight[T any] struct {
	mu    sync.Mutex
	calls map[string]*singleFlightCall[T]
}

func (g *SingleFlight[T]) Do(key string, fn func() (T, error)) (T, error) {
	g.mu.Lock()
	if g.calls == nil {
		g.calls = make(map[string]*singleFlightCall[T])
	}
	if c, ok := g.calls[key]; ok {
		g.mu.Unlock()
		c.wg.Wait()
		return c.val, c.err
	}
	c := &singleFlightCall[T]{}
	c.wg.Add(1)
	g.calls[key] = c
	g.mu.Unlock()

	defer func() {
		c.wg.Done()
		g.mu.Lock()
		delete(g.calls, key)
		g.mu.Unlock()
	}()

	c.val, c.err = fn()
	return c.val, c.err
}
