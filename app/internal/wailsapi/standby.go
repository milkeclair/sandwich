package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

// Standby は復旧を許可した相手がいない場合に仲介先への接続を省く。
func (d *Devices) Standby(ctx context.Context) (*signaling.Receiver, error) {
	receiver, err := d.Receiver(ctx)
	if err != nil || receiver == nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	enabled, err := d.store.Standby(ctx)
	if err != nil || !enabled {
		return nil, err
	}
	return receiver, nil
}

// InspectRecovery は通常共有だけ許可した相手には復旧の確認要求を進めない。
func (d *Devices) InspectRecovery(ctx context.Context, local string, msg signaling.Incoming) (authentication.Proof, signaling.Decision, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	proof, decision, err := d.inspect(ctx, local, msg)
	if err != nil || msg.Type != "viewerKey" || !decision.Automatic {
		return proof, decision, err
	}
	enabled, err := d.store.Recovery(ctx, d.sealed, d.comparison.device)
	if err != nil || !enabled {
		d.comparison = comparison{}
		decision.Automatic = false
	}
	return proof, decision, err
}
