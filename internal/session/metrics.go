package session

import (
	"context"
	"time"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/monitor"
	"github.com/xmhrnx/serverus/internal/transport"
)

func (s *Session) measureLatency(ctx context.Context, p transport.Pinger) {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		d, err := p.Ping(pctx)
		cancel()
		if err == nil {
			s.mu.Lock()
			if ctx.Err() != nil {
				s.mu.Unlock()
				return
			}
			s.latency = d
			s.mu.Unlock()
			s.notify()
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// metricsSource picks how to monitor the server: this computer through
// the OS, others through the probe script for theirs.
func metricsSource(srv domain.Server, conn transport.Conn, os string) monitor.Source {
	if srv.Protocol == domain.ProtocolLocal {
		return monitor.HostSource{}
	}
	if ex, ok := conn.(transport.Executor); ok {
		return monitor.ScriptSource{Exec: ex, OS: os}
	}
	return nil
}

// SetInterval changes the metrics interval of a running collector.
func (s *Session) SetInterval(d time.Duration) {
	s.mu.RLock()
	c := s.collector
	s.mu.RUnlock()
	if c != nil {
		c.SetInterval(d)
	}
}
