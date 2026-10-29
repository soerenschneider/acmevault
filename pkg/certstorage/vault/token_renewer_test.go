package vault

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	vault "github.com/hashicorp/vault/api"
)

// fakeAuth fails the first failures logins and returns a non-renewable token afterwards.
type fakeAuth struct {
	failures int32
	logins   atomic.Int32
}

func (f *fakeAuth) Login(_ context.Context, _ *vault.Client) (*vault.Secret, error) {
	if f.logins.Add(1) <= f.failures {
		return nil, &vault.ResponseError{StatusCode: 400}
	}
	return &vault.Secret{Auth: &vault.SecretAuth{ClientToken: "token", LeaseDuration: 3600}}, nil
}

func newTestRenewer(t *testing.T, auth vault.AuthMethod) *TokenRenewer {
	t.Helper()

	client, err := vault.NewClient(vault.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	renewer, err := NewTokenRenewer(client, auth)
	if err != nil {
		t.Fatal(err)
	}
	renewer.loginRetryInterval = 10 * time.Millisecond
	return renewer
}

func waitFor(t *testing.T, done <-chan struct{}, msg string) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal(msg)
	}
}

func TestStartTokenRenewal_ReadyAfterFailedLogins(t *testing.T) {
	auth := &fakeAuth{failures: 2}
	renewer := newTestRenewer(t, auth)

	ctx, cancel := context.WithCancel(context.Background())
	wg := &sync.WaitGroup{}
	wg.Add(1)

	stopped := make(chan struct{})
	go func() {
		renewer.StartTokenRenewal(ctx, wg)
		close(stopped)
	}()
	defer func() {
		cancel()
		waitFor(t, stopped, "renewer did not stop after cancellation")
	}()

	ready := make(chan struct{})
	go func() {
		wg.Wait()
		close(ready)
	}()
	waitFor(t, ready, "renewer did not signal readiness after a successful login")

	if got := auth.logins.Load(); got != 3 {
		t.Errorf("logins = %d, want 3", got)
	}
}

func TestStartTokenRenewal_StopsOnCancel(t *testing.T) {
	tests := []struct {
		name     string
		failures int32
	}{
		{name: "while retrying failed logins", failures: 1 << 30},
		{name: "while waiting for non-renewable token", failures: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			renewer := newTestRenewer(t, &fakeAuth{failures: tt.failures})

			ctx, cancel := context.WithCancel(context.Background())
			wg := &sync.WaitGroup{}
			wg.Add(1)

			stopped := make(chan struct{})
			go func() {
				renewer.StartTokenRenewal(ctx, wg)
				close(stopped)
			}()

			time.Sleep(50 * time.Millisecond)
			cancel()
			waitFor(t, stopped, "renewer did not stop after cancellation")
		})
	}
}

func TestSleep(t *testing.T) {
	if !sleep(context.Background(), time.Millisecond) {
		t.Error("sleep() = false, want true")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if sleep(ctx, time.Hour) {
		t.Error("sleep() on cancelled context = true, want false")
	}
}
