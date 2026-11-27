package vdr

import (
	"context"
	"fmt"
	"time"
)

// WaitInstance polls GetInstance until the instance has status (for example
// "running" after CreateInstance), ctx ends, or 20 minutes pass.
func (s *ComputeService) WaitInstance(ctx context.Context, id, status string) (*Instance, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	for {
		x, err := s.GetInstance(ctx, &IDInput{ID: id})
		if err != nil {
			return nil, err
		}
		if x.Status == status {
			return x, nil
		}
		select {
		case <-ctx.Done():
			return x, fmt.Errorf("vdr: instance %s is %s, not %s: %w", id, x.Status, status, ctx.Err())
		case <-time.After(5 * time.Second):
		}
	}
}

// WaitInstanceDeleted polls GetInstance until the instance is gone.
func (s *ComputeService) WaitInstanceDeleted(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	for {
		_, err := s.GetInstance(ctx, &IDInput{ID: id})
		if IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
}
