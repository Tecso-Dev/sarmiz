package events

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	// StreamName is the single JetStream stream every Sarmiz event flows
	// through (decision 0004).
	StreamName = "SARMIZ"

	// Stream caps, confirmed by the mentor on #9 and explained in the kit
	// README. max_age and max_bytes keep the disk of our single server from
	// filling up: the rows stay in PostgreSQL and the panel reads its real
	// state from the API, so old messages carry no value for us.
	streamMaxAge     = 7 * 24 * time.Hour
	streamMaxBytes   = 1 << 30 // 1 GiB
	streamDuplicates = 5 * time.Minute

	// natsConnectTimeout bounds a single dial and the re-check on reconnect.
	natsConnectTimeout = 5 * time.Second
	// The background dial loop backs off between failed attempts. NATS may be
	// down for a long time, so the wait grows but is capped.
	natsMinBackoff = time.Second
	natsMaxBackoff = 30 * time.Second
)

// streamConfig is the configuration of the SARMIZ stream. Subjects cover every
// event (sarmiz.<service>.<entity>.<event>); retention and storage are the
// mentor's choices on #9.
func streamConfig() jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:       StreamName,
		Subjects:   []string{"sarmiz.>"},
		Retention:  jetstream.LimitsPolicy,
		Storage:    jetstream.FileStorage,
		MaxAge:     streamMaxAge,
		MaxBytes:   streamMaxBytes,
		Duplicates: streamDuplicates,
	}
}

// EnsureStream creates the SARMIZ stream when it does not exist yet. With the
// same configuration CreateStream is a no-op. With a different one it returns
// ErrStreamNameAlreadyInUse: we log a warning and continue, so an older pod
// never silently reverts a newer configuration (mentor, #9).
func EnsureStream(ctx context.Context, js jetstream.JetStream, logger *slog.Logger) error {
	if logger == nil {
		logger = slog.Default()
	}

	if _, err := js.CreateStream(ctx, streamConfig()); err != nil {
		if errors.Is(err, jetstream.ErrStreamNameAlreadyInUse) {
			logger.WarnContext(ctx, "jetstream stream exists with a different config",
				slog.String("stream", StreamName))
			return nil
		}
		return fmt.Errorf("events: create stream %s: %w", StreamName, err)
	}
	return nil
}

// NatsPublisher publishes events to NATS JetStream. It dials and ensures the
// stream in the background, so a service starts and takes orders even while
// NATS is down (SPEC: orders are still saved and events wait in the outbox).
// Until the connection and the stream are ready, Publish fails and the relay
// leaves the row waiting; outbox_lag_seconds is the alarm for that case. NATS
// is deliberately not part of /readyz: taking the pod out of service would
// stop orders (mentor, #9).
type NatsPublisher struct {
	url    string
	logger *slog.Logger

	// done is closed by Close so the background dial loop stops.
	done chan struct{}

	mu     sync.Mutex
	nc     *nats.Conn
	js     jetstream.JetStream
	ready  bool
	closed bool
}

// NewNatsPublisher returns a publisher for url. It does not dial; call Start.
// A nil logger falls back to slog.Default(). The url may carry a password, so
// it is never logged.
func NewNatsPublisher(url string, logger *slog.Logger) *NatsPublisher {
	if logger == nil {
		logger = slog.Default()
	}
	return &NatsPublisher{url: url, logger: logger, done: make(chan struct{})}
}

// Start dials NATS and ensures the stream in the background, retrying with
// backoff until they work. It returns immediately, so the service is usable
// before NATS is up. Call it once.
func (p *NatsPublisher) Start(ctx context.Context) {
	go p.dialLoop(ctx)
}

// Ready reports whether the publisher is connected and the stream is ensured.
func (p *NatsPublisher) Ready() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.ready
}

// Publish stores one event and returns nil only after the broker acked it, so
// the relay can mark the row sent. It fails while the publisher is not ready,
// which keeps the row waiting. msgID is the event id: the stream drops a copy
// that is sent again within the duplicate window.
func (p *NatsPublisher) Publish(ctx context.Context, subject, msgID string, payload []byte) error {
	p.mu.Lock()
	ready, js := p.ready, p.js
	p.mu.Unlock()

	if !ready || js == nil {
		return errors.New("events: nats publisher is not ready")
	}
	if _, err := js.Publish(ctx, subject, payload,
		jetstream.WithMsgID(msgID),
		jetstream.WithExpectStream(StreamName),
	); err != nil {
		return fmt.Errorf("events: publish %s: %w", subject, err)
	}
	return nil
}

// Close stops the background dial loop and closes the connection. It is safe
// to call more than once.
func (p *NatsPublisher) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	p.ready = false
	nc := p.nc
	p.nc = nil
	p.js = nil
	p.mu.Unlock()

	close(p.done)
	if nc != nil {
		nc.Close()
	}
}

// dialLoop keeps trying to connect and ensure the stream until they work or
// the publisher is closed. Once they work the loop returns: later outages are
// handled by the nats.go reconnect and the callbacks below.
func (p *NatsPublisher) dialLoop(ctx context.Context) {
	backoff := natsMinBackoff
	for {
		if ctx.Err() != nil || p.isClosed() {
			return
		}

		nc, err := nats.Connect(p.url, p.dialOptions()...)
		if err != nil {
			// The url may carry a password, so log only a classified reason,
			// never the url or the raw error (mentor review).
			p.logger.WarnContext(ctx, "nats connect failed; retrying",
				slog.String("reason", connectFailureReason(err)))
			if !p.wait(ctx, backoff) {
				return
			}
			backoff = nextBackoff(backoff)
			continue
		}

		js, err := jetstream.New(nc)
		if err != nil {
			nc.Close()
			p.logger.WarnContext(ctx, "jetstream setup failed; retrying",
				slog.String("error", err.Error()))
			if !p.wait(ctx, backoff) {
				return
			}
			backoff = nextBackoff(backoff)
			continue
		}

		if err := EnsureStream(ctx, js, p.logger); err != nil {
			nc.Close()
			p.logger.WarnContext(ctx, "stream setup failed; retrying",
				slog.String("error", err.Error()))
			if !p.wait(ctx, backoff) {
				return
			}
			backoff = nextBackoff(backoff)
			continue
		}

		// Connected and the stream is ready. Hand the connection to the
		// publisher; Close may race with this, so re-check under the lock.
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			nc.Close()
			return
		}
		p.nc = nc
		p.js = js
		p.ready = true
		p.mu.Unlock()

		p.logger.InfoContext(ctx, "nats ready", slog.String("stream", StreamName))
		return
	}
}

// dialOptions turn on the reconnect behaviour the publisher relies on: never
// give up reconnecting (NATS may be down for a long time), report a lost
// connection, and re-check the stream when the connection comes back, because
// a restarted server may have lost it.
func (p *NatsPublisher) dialOptions() []nats.Option {
	return []nats.Option{
		nats.Timeout(natsConnectTimeout),
		nats.MaxReconnects(-1),
		nats.DisconnectHandler(func(*nats.Conn) {
			// Close() also triggers this handler; do not report an outage for
			// an intentional shutdown. Only report a lost connection when it was
			// ready: a dial that never became ready closing here is not an
			// outage (mentor review).
			if p.isClosed() {
				return
			}
			p.mu.Lock()
			wasReady := p.ready
			p.ready = false
			p.mu.Unlock()
			if wasReady {
				p.logger.Warn("nats connection lost; events wait in the outbox")
			}
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			go p.recheckStream(nc)
		}),
	}
}

// recheckStream ensures the stream after a reconnect and retries with backoff:
// a restarted server may accept connections before JetStream is usable. It
// stops when the connection is lost again; the next reconnect starts it anew.
func (p *NatsPublisher) recheckStream(nc *nats.Conn) {
	backoff := natsMinBackoff
	for nc.IsConnected() {
		js := p.jetstream()
		if js == nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), natsConnectTimeout)
		err := EnsureStream(ctx, js, p.logger)
		cancel()
		if err == nil {
			p.mu.Lock()
			p.ready = !p.closed && nc.IsConnected()
			p.mu.Unlock()
			p.logger.Info("nats connection restored")
			return
		}
		p.logger.Warn("nats stream re-check failed; retrying",
			slog.String("error", err.Error()))
		if !p.wait(context.Background(), backoff) {
			return
		}
		backoff = nextBackoff(backoff)
	}
}

// jetstream returns the current JetStream handle, or nil after Close.
func (p *NatsPublisher) jetstream() jetstream.JetStream {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.js
}

func (p *NatsPublisher) isClosed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}

// wait sleeps for d and reports whether it should keep trying. It returns
// false when the context is done or the publisher was closed.
func (p *NatsPublisher) wait(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	case <-p.done:
		return false
	}
}

func nextBackoff(d time.Duration) time.Duration {
	d *= 2
	if d > natsMaxBackoff {
		return natsMaxBackoff
	}
	return d
}

// connectFailureReason maps a dial error to a short reason that is safe to log.
// The url may carry a password, so the reason is a fixed string and never
// includes the url or the raw error. It tells a wrong credential apart from a
// server that is down (mentor review).
func connectFailureReason(err error) string {
	switch {
	case errors.Is(err, nats.ErrAuthorization):
		return "authorization failed; check the NATS user/password"
	case errors.Is(err, nats.ErrNoServers):
		return "no servers available; is NATS up?"
	default:
		return "dial failed; see the NATS server logs"
	}
}

// NatsPublisher must satisfy the relay's Publisher.
var _ Publisher = (*NatsPublisher)(nil)
