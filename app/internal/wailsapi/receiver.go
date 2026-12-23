package wailsapi

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"regexp"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

var receiverNonce = regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$")

// Receiver は受信登録済みの端末に限り、再開のたびに現在の登録で署名する。
func (d *Devices) Receiver(ctx context.Context) (*signaling.Receiver, error) {
	return d.receiver(ctx, pairing.Store.Receiver)
}

func (d *Devices) receiver(ctx context.Context, allowed func(pairing.Store, context.Context, []byte) (bool, error)) (*signaling.Receiver, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.load(ctx, existingOnly); err != nil || d.profile.store.DB == nil {
		return nil, err
	}

	enabled, err := allowed(d.profile.store, ctx, d.profile.sealed)
	if err != nil || !enabled {
		return nil, err
	}

	if err := d.reserve(ctx); err != nil {
		return nil, err
	}

	// 占有を待つ間に前の受付が受信停止や登録解除を保存することがある。
	if stopped(d.ownership.marker) {
		return nil, nil
	}

	if enabled, err = allowed(d.profile.store, ctx, d.profile.sealed); err != nil || !enabled {
		return nil, err
	}

	device := authentication.Identity(d.profile.key)

	return &signaling.Receiver{Device: device, Sign: d.resumeSigner(device, allowed)}, nil
}

func (d *Devices) resumeSigner(device pairing.Device, allowed func(pairing.Store, context.Context, []byte) (bool, error)) func(context.Context, string) (string, error) {
	return func(ctx context.Context, nonce string) (string, error) {
		d.mu.Lock()
		defer d.mu.Unlock()

		if d.closed || !receiverNonce.MatchString(nonce) || authentication.Identity(d.profile.key) != device {
			return "", pairing.ErrKey
		}

		enabled, err := allowed(d.profile.store, ctx, d.profile.sealed)
		if err != nil {
			return "", err
		}

		// 仲介先の応答を待つ間に別のプロセスが受信停止を保存することがある。
		if !enabled || stopped(d.ownership.marker) {
			return "", pairing.ErrKey
		}

		message := "sandwich/resume/v1/" + d.profile.origin + device.ID + "/" + nonce

		return base64.RawURLEncoding.EncodeToString(ed25519.Sign(d.profile.key, []byte(message))), nil
	}
}

// SignHost はこの端末の受付に対する確認要求だけを署名する。
func (d *Devices) SignHost(ctx context.Context, target, nonce string) (string, string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return "", "", err
	}

	if err := d.load(ctx, allowCreate); err != nil {
		return "", "", err
	}

	self := authentication.Identity(d.profile.key)
	if self.ID != target || !receiverNonce.MatchString(nonce) {
		return "", "", pairing.ErrKey
	}

	if err := d.reserve(ctx); err != nil {
		return "", "", err
	}

	if err := d.checkHost(ctx); err != nil {
		return "", "", err
	}

	signature, err := authentication.Sign(authentication.Registration{Key: d.profile.key, Origin: d.profile.origin, Request: "host/" + target + "/" + nonce})

	return self.Key, signature, err
}

func (d *Devices) checkHost(ctx context.Context) error {
	// 再開要求から確認要求までの間に、別プロセスが最後の復旧許可を撤回し得る。
	if d.ownership.standby {
		enabled, err := d.profile.store.Standby(ctx, d.profile.sealed)
		if err != nil {
			return err
		}

		if !enabled {
			return pairing.ErrKey
		}
	}

	if stopped(d.ownership.marker) {
		return pairing.ErrKey
	}

	return nil
}
