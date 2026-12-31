package events

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// testNatsURL skips the test when no NATS server is configured. CI sets it to
// the service container; locally it points at the compose NATS.
func testNatsURL(t *testing.T) string {
	t.Helper()

	url := os.Getenv("TEST_NATS_URL")
	if url == "" {
		t.Skip("TEST_NATS_URL not set")
	}
	return url
}

// openJetStream dials url and ensures the stream, closing the connection when
// the test ends. It is the read-back path used to prove a publish landed.
func openJetStream(t *testing.T, url string) jetstream.JetStream {
	t.Helper()

	nc, err := nats.Connect(url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(nc.Close)

	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatalf("jetstream: %v", err)
	}
	if err := EnsureStream(context.Background(), js, nil); err != nil {
		t.Fatalf("EnsureStream: %v", err)
	}
	return js
}

// waitReady polls the publisher until Ready() equals want.
func waitReady(t *testing.T, p *NatsPublisher, want bool, timeout time.Duration) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for p.Ready() != want {
		if time.Now().After(deadline) {
			t.Fatalf("publisher Ready() != %v", want)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// startNatsServer runs a real NATS server in this process. Each instance gets a
// fresh store directory, so the stream does not survive a restart. Pass
// server.RANDOM_PORT to let the OS pick a free port, or a concrete port to bind
// a known one (the down/up tests reuse the first port). jetStream starts the
// server with JetStream on; pass false to start without it and enable it later
// with EnableJetStream (the reconnect-retry test does this). Note: nats-server
// treats Port 0 as the default 4222, not "any free port".
func startNatsServer(t *testing.T, port int, jetStream bool) *server.Server {
	t.Helper()

	opts := &server.Options{
		Host:      "127.0.0.1",
		Port:      port,
		JetStream: jetStream,
		StoreDir:  t.TempDir(),
		NoLog:     true,
	}
	srv, err := server.NewServer(opts)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	srv.Start()
	if !srv.ReadyForConnections(10 * time.Second) {
		t.Fatalf("server did not become ready (addr=%v)", srv.Addr())
	}
	t.Cleanup(srv.Shutdown)
	return srv
}

// TestNatsPublishReturnsOnlyAfterAck is the first box of #9: the event lands in
// the stream and Publish returns nil only after the broker acked it, so the
// relay can safely mark the row sent.
func TestNatsPublishReturnsOnlyAfterAck(t *testing.T) {
	url := testNatsURL(t)
	ctx := context.Background()

	publisher := NewNatsPublisher(url, nil)
	publisher.Start(ctx)
	defer publisher.Close()
	waitReady(t, publisher, true, 10*time.Second)

	msgID, err := newUUID()
	if err != nil {
		t.Fatalf("newUUID: %v", err)
	}
	subject := "sarmiz.order.order.created"
	payload := []byte(`{"order_id":"o-1"}`)

	if err := publisher.Publish(ctx, subject, msgID, payload); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	// Publish returned nil, and the broker already acked, so the message must
	// be readable now. A separate connection proves it persisted, not just that
	// the publisher's own buffer accepted it.
	js := openJetStream(t, url)
	stream, err := js.Stream(ctx, StreamName)
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	msg, err := stream.GetLastMsgForSubject(ctx, subject)
	if err != nil {
		t.Fatalf("GetLastMsgForSubject: %v", err)
	}
	if got := msg.Header.Get(jetstream.MsgIDHeader); got != msgID {
		t.Errorf("msg id = %q, want %q", got, msgID)
	}
	if string(msg.Data) != string(payload) {
		t.Errorf("payload = %s, want %s", msg.Data, payload)
	}

	// Prove Publish is synchronous, not fire-and-forget: when the broker cannot
	// accept the event, Publish returns the error. Deleting the stream makes the
	// broker reject the publish (WithExpectStream expects SARMIZ), and only a
	// synchronous Publish surfaces that. A PublishAsync would swallow it and
	// this case would wrongly pass (mentor review).
	admin := openJetStream(t, url)
	if err := admin.DeleteStream(ctx, StreamName); err != nil {
		t.Fatalf("DeleteStream: %v", err)
	}
	rejectedID, err := newUUID()
	if err != nil {
		t.Fatalf("newUUID: %v", err)
	}
	if err := publisher.Publish(ctx, subject, rejectedID, payload); err == nil {
		t.Error("Publish with the stream deleted returned nil, want an error")
	}

	// Recreate the stream so the tests that follow find it.
	if err := EnsureStream(ctx, admin, nil); err != nil {
		t.Fatalf("EnsureStream: %v", err)
	}
}

// TestNatsDuplicateMsgIDIsDropped is the second box of #9: sending the same
// event id twice within the duplicate window stores one message, so a relay
// retry never delivers an event twice.
func TestNatsDuplicateMsgIDIsDropped(t *testing.T) {
	url := testNatsURL(t)
	ctx := context.Background()

	js := openJetStream(t, url)
	stream, err := js.Stream(ctx, StreamName)
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	before, err := stream.Info(ctx)
	if err != nil {
		t.Fatalf("info: %v", err)
	}

	publisher := NewNatsPublisher(url, nil)
	publisher.Start(ctx)
	defer publisher.Close()
	waitReady(t, publisher, true, 10*time.Second)

	msgID, err := newUUID()
	if err != nil {
		t.Fatalf("newUUID: %v", err)
	}
	subject := "sarmiz.order.order.created"

	// The same event id twice: the second is a duplicate and is dropped.
	if err := publisher.Publish(ctx, subject, msgID, []byte(`{"n":1}`)); err != nil {
		t.Fatalf("first Publish: %v", err)
	}
	if err := publisher.Publish(ctx, subject, msgID, []byte(`{"n":1}`)); err != nil {
		t.Fatalf("second Publish: %v", err)
	}

	after, err := stream.Info(ctx)
	if err != nil {
		t.Fatalf("info: %v", err)
	}
	if delta := after.State.Msgs - before.State.Msgs; delta != 1 {
		t.Errorf("stream grew by %d messages, want 1", delta)
	}
}

// TestNatsDownKeepsRowAndUpPublishesIt is the third box of #9 with a real
// server: while NATS is down the row stays in the outbox and the service keeps
// running; when NATS comes back the publisher reconnects, recreates the stream
// and the relay publishes the row and marks it sent.
func TestNatsDownKeepsRowAndUpPublishesIt(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	// First instance: the publisher connects and the stream is ensured.
	// RANDOM_PORT picks a free port; nats-server would otherwise default to
	// 4222, which may already be taken (the compose NATS uses it locally).
	first := startNatsServer(t, server.RANDOM_PORT, true)
	port := first.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("nats://127.0.0.1:%d", port)

	publisher := NewNatsPublisher(url, nil)
	publisher.Start(ctx)
	defer publisher.Close()
	waitReady(t, publisher, true, 10*time.Second)

	// Take the server down. The publisher notices the lost connection and
	// stops being ready, but it keeps running and keeps trying.
	first.Shutdown()
	waitReady(t, publisher, false, 10*time.Second)

	// An event written while NATS is down stays in the outbox.
	event := addEvent(t, pool)
	relayCtx, cancelRelay := context.WithCancel(ctx)
	defer cancelRelay()
	go NewRelay(pool, publisher, nil).Run(relayCtx)

	// Give the relay a few ticks to try and fail while NATS is down.
	time.Sleep(3 * relayInterval)
	if n := count(t, pool, unsentQuery); n != 1 {
		t.Fatalf("unsent rows while NATS is down = %d, want 1", n)
	}
	if publisher.Ready() {
		t.Error("publisher reports ready while NATS is down")
	}

	// A second instance on the same port with an empty store: the stream is
	// gone, so the publisher must recreate it when it reconnects.
	startNatsServer(t, port, true)
	waitReady(t, publisher, true, 20*time.Second)

	// The relay publishes the row on its next tick and marks it sent.
	deadline := time.Now().Add(20 * time.Second)
	for count(t, pool, sentQuery) != 1 {
		if time.Now().After(deadline) {
			t.Fatal("row was not published after NATS came back")
		}
		time.Sleep(50 * time.Millisecond)
	}

	// The event is really in the recreated stream.
	js := openJetStream(t, url)
	stream, err := js.Stream(ctx, StreamName)
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	msg, err := stream.GetLastMsgForSubject(ctx, event.Type)
	if err != nil {
		t.Fatalf("GetLastMsgForSubject: %v", err)
	}
	if got := msg.Header.Get(jetstream.MsgIDHeader); got != event.ID {
		t.Errorf("msg id = %q, want %q", got, event.ID)
	}

	// The publisher stayed usable across the whole outage.
	if !publisher.Ready() {
		t.Error("publisher is not ready after NATS came back")
	}
}

// captureLogger is a slog.Handler that keeps every message, so a test can wait
// for a specific log line instead of guessing a fixed sleep.
type captureLogger struct {
	mu   sync.Mutex
	msgs []capturedMsg
}

type capturedMsg struct {
	level slog.Level
	msg   string
}

func (c *captureLogger) Enabled(context.Context, slog.Level) bool { return true }

func (c *captureLogger) Handle(_ context.Context, r slog.Record) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.msgs = append(c.msgs, capturedMsg{level: r.Level, msg: r.Message})
	return nil
}

func (c *captureLogger) WithAttrs([]slog.Attr) slog.Handler { return c }

func (c *captureLogger) WithGroup(string) slog.Handler { return c }

// saw reports whether any captured message contains sub.
func (c *captureLogger) saw(sub string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, m := range c.msgs {
		if strings.Contains(m.msg, sub) {
			return true
		}
	}
	return false
}

// count reports how many captured messages at the given level contain sub.
func (c *captureLogger) count(level slog.Level, sub string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, m := range c.msgs {
		if m.level == level && strings.Contains(m.msg, sub) {
			n++
		}
	}
	return n
}

// waitForLog polls until the capture logger has a message containing sub, or
// fails the test after timeout.
func waitForLog(t *testing.T, c *captureLogger, sub string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for !c.saw(sub) {
		if time.Now().After(deadline) {
			t.Fatalf("no log message containing %q within %v", sub, timeout)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestNatsReconnectRetriesStreamCheck is the regression test for the mentor's
// review: after a reconnect the publisher must retry the stream check with
// backoff, because a restarted server may accept connections before JetStream
// is usable. The old one-shot re-check left the publisher not-ready forever and
// events waited in the outbox until somebody restarted the service. Here the
// second server starts WITHOUT JetStream: the publisher reconnects, its re-check
// fails and keeps retrying; when JetStream is enabled the retry succeeds and
// Ready() becomes true.
func TestNatsReconnectRetriesStreamCheck(t *testing.T) {
	ctx := context.Background()

	// First instance with JetStream: the publisher connects and becomes ready.
	first := startNatsServer(t, server.RANDOM_PORT, true)
	port := first.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("nats://127.0.0.1:%d", port)

	// Capture log lines so the test waits until the first re-check has failed
	// (the retry loop is running) before enabling JetStream.
	capLog := &captureLogger{}
	publisher := NewNatsPublisher(url, slog.New(capLog))
	publisher.Start(ctx)
	defer publisher.Close()
	waitReady(t, publisher, true, 10*time.Second)

	// Take it down and bring a second instance on the same port WITHOUT
	// JetStream: it accepts connections before JetStream is usable.
	first.Shutdown()
	second := startNatsServer(t, port, false)

	// Wait for the publisher to reconnect and its stream re-check to fail. This
	// is the exact case the old one-shot code got wrong.
	waitForLog(t, capLog, "nats stream re-check failed", 20*time.Second)

	// Enable JetStream on the second server. The next retry must succeed and
	// Ready() must become true (the old code would stay false forever).
	if err := second.EnableJetStream(nil); err != nil {
		t.Fatalf("EnableJetStream: %v", err)
	}
	waitReady(t, publisher, true, 20*time.Second)
}
