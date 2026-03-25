package health

import (
	"context"
	"fmt"
	"testing"
)

func TestCheckerRegister(t *testing.T) {
	c := NewChecker()
	c.Register("db", func(ctx context.Context) error { return nil })
	c.Register("redis", func(ctx context.Context) error { return fmt.Errorf("down") })

	statuses := c.Check(context.Background())
	if statuses["db"] != StatusServing {
		t.Errorf("expected db serving, got %s", statuses["db"])
	}
	if statuses["redis"] != StatusNotServing {
		t.Errorf("expected redis not serving, got %s", statuses["redis"])
	}
}

func TestOverall(t *testing.T) {
	c := NewChecker()
	c.Register("db", func(ctx context.Context) error { return nil })
	
	status := c.Overall(context.Background())
	if status != StatusServing {
		t.Errorf("expected serving, got %s", status)
	}
}

func TestOverallUnhealthy(t *testing.T) {
	c := NewChecker()
	c.Register("db", func(ctx context.Context) error { return fmt.Errorf("down") })
	
	status := c.Overall(context.Background())
	if status != StatusNotServing {
		t.Errorf("expected not serving, got %s", status)
	}
}
