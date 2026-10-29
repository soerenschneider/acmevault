package vault

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	vault "github.com/hashicorp/vault/api"
	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/acmevault/internal/metrics"
)

const (
	vaultTokenRenewerComponent = "token-renewer"
	logComponent               = "token_rewewer"
)

const defaultLoginRetryInterval = 15 * time.Second

type TokenRenewer struct {
	client             *vault.Client
	auth               vault.AuthMethod
	once               sync.Once
	loginRetryInterval time.Duration
}

func NewTokenRenewer(client *vault.Client, auth vault.AuthMethod) (*TokenRenewer, error) {
	if client == nil {
		return nil, errors.New("empty client passed")
	}

	if auth == nil {
		return nil, errors.New("empty authmethod passed")
	}

	return &TokenRenewer{
		client:             client,
		auth:               auth,
		loginRetryInterval: defaultLoginRetryInterval,
	}, nil
}

// StartTokenRenewal logs in to Vault and keeps the token alive until ctx is cancelled. Once the first login
// succeeded, wg.Done() is called. Failed logins are retried indefinitely.
func (t *TokenRenewer) StartTokenRenewal(ctx context.Context, wg *sync.WaitGroup) {
	t.once.Do(func() {
		ready := false
		for ctx.Err() == nil {
			loginResp, err := t.login(ctx)
			if err != nil {
				if !sleep(ctx, t.loginRetryInterval) {
					return
				}
				continue
			}

			if !ready {
				wg.Done()
				ready = true
			}

			if err := t.manageTokenLifecycle(ctx, loginResp); err != nil {
				log.Error().Str(logComponent, vaultTokenRenewerComponent).Err(err).Msg("unable to start managing token lifecycle")
				if !sleep(ctx, t.loginRetryInterval) {
					return
				}
			}
		}
	})
}

func (t *TokenRenewer) login(ctx context.Context) (*vault.Secret, error) {
	log.Info().Str(logComponent, vaultTokenRenewerComponent).Msg("Logging in to Vault")
	loginResp, err := t.client.Auth().Login(ctx, t.auth)
	if err != nil {
		if ctx.Err() != nil {
			return nil, err
		}

		metrics.VaultLoginErrors.Inc()
		event := log.Error().Str(logComponent, vaultTokenRenewerComponent).Err(err)
		if respErr, ok := errors.AsType[*vault.ResponseError](err); ok {
			event = event.Int("status_code", respErr.StatusCode)
		}
		event.Msg("unable to authenticate to Vault")
		return nil, err
	}

	metrics.VaultLogins.Inc()
	return loginResp, nil
}

// sleep waits for the given duration and returns false if ctx has been cancelled in the meantime.
func sleep(ctx context.Context, duration time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(duration):
		return true
	}
}

// Starts token lifecycle management. Returns only fatal errors as errors,
// otherwise returns nil so we can attempt login again.
func (t *TokenRenewer) manageTokenLifecycle(ctx context.Context, token *vault.Secret) error {
	renew := token.Auth.Renewable // You may notice a different top-level field called Renewable. That one is used for dynamic secrets renewal, not token renewal.
	if !renew {
		// wait for most of the token's lifetime to not log in again immediately
		wait := time.Duration(token.Auth.LeaseDuration) * time.Second * 2 / 3
		log.Warn().Str(logComponent, vaultTokenRenewerComponent).Msgf("Token is not configured to be renewable. Re-attempting login in %s.", wait)
		sleep(ctx, max(wait, t.loginRetryInterval))
		return nil
	}

	watcher, err := t.client.NewLifetimeWatcher(&vault.LifetimeWatcherInput{
		Secret:    token,
		Increment: 3600, // Learn more about this optional value in https://www.vaultproject.io/docs/concepts/lease#lease-durations-and-renewal
	})
	if err != nil {
		return fmt.Errorf("unable to initialize new lifetime watcher for renewing auth token: %w", err)
	}

	go watcher.Start()
	defer watcher.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		// `DoneCh` will return if renewal fails, or if the remaining lease
		// duration is under a built-in threshold and either renewing is not
		// extending it or renewing is disabled. In any case, the caller
		// needs to attempt to log in again.
		case err := <-watcher.DoneCh():
			if err != nil {
				metrics.VaultTokenRenewErrors.Inc()
				log.Error().Str(logComponent, vaultTokenRenewerComponent).Err(err).Msg("Failed to renew token, re-attempting login.")
				return nil
			}
			// This occurs once the token has reached max TTL.
			log.Warn().Str(logComponent, vaultTokenRenewerComponent).Msg("Token can no longer be renewed. Re-attempting login.")
			return nil

		// Successfully completed renewal
		case renewal := <-watcher.RenewCh():
			metrics.VaultTokenRenewals.Inc()
			metrics.TokenTtl.Set(float64(renewal.Secret.Auth.LeaseDuration))
			log.Info().Str(logComponent, vaultTokenRenewerComponent).Int("token_ttl", renewal.Secret.Auth.LeaseDuration).Msgf("Successfully renewed token")
		}
	}
}
