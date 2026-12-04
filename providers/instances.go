package providers

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"
)

const (
	instanceListTTL     = time.Hour
	instanceTimeout     = 8 * time.Second
	instanceListTimeout = 10 * time.Second
)

// instancePool keeps a list of public instances fetched from a project's
// official instance list, and tries them in order until one succeeds.
type instancePool struct {
	fetch func(ctx context.Context) ([]string, error)

	mu        sync.Mutex
	instances []string
	fetchedAt time.Time
}

func (p *instancePool) list(ctx context.Context) ([]string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.instances) > 0 && time.Since(p.fetchedAt) < instanceListTTL {
		return slices.Clone(p.instances), nil
	}
	ctx, cancel := context.WithTimeout(ctx, instanceListTimeout)
	defer cancel()
	instances, err := p.fetch(ctx)
	if err != nil {
		return nil, err
	}
	if len(instances) == 0 {
		return nil, errors.New("no usable instances in instance list")
	}
	p.instances, p.fetchedAt = instances, time.Now()
	return slices.Clone(instances), nil
}

// demote moves a failing instance to the end of the list.
func (p *instancePool) demote(instance string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if i := slices.Index(p.instances, instance); i >= 0 {
		p.instances = append(slices.Delete(p.instances, i, i+1), instance)
	}
}

// try calls search with instances in order until one succeeds or ctx is done.
func (p *instancePool) try(ctx context.Context, search func(ctx context.Context, instance string) ([]SearchResult, error)) ([]SearchResult, error) {
	instances, err := p.list(ctx)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for _, instance := range instances {
		attemptCtx, cancel := context.WithTimeout(ctx, instanceTimeout)
		results, err := search(attemptCtx, instance)
		cancel()
		if err == nil {
			return results, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		lastErr = err
		p.demote(instance)
	}
	return nil, lastErr
}
