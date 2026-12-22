package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

// Standby は復旧を許可した相手がいない場合に仲介先への接続を省く。
func (d *Devices) Standby(ctx context.Context) (*signaling.Receiver, error) {
	return d.receiver(ctx, pairing.Store.Standby)
}

// InspectRecovery は通常共有だけ許可した相手には復旧の確認要求を進めない。
func (d *Devices) InspectRecovery(ctx context.Context, local string, msg signaling.Incoming) (authentication.Proof, signaling.Decision, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	proof, decision, err := d.inspect(ctx, local, msg)
	if err != nil || msg.Type != "viewerKey" || !decision.Automatic {
		return proof, decision, err
	}

	enabled, err := d.profile.store.Recovery(ctx, d.profile.sealed, d.connection.comparison.side.device)
	if err != nil || !enabled {
		d.connection.comparison = comparison{}
		decision.Automatic = false
	}

	return proof, decision, err
}
