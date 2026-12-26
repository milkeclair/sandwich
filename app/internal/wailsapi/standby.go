package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

// OpenStandby は通常画面の受信停止を復旧側の署名にも反映する。
func OpenStandby(ctx context.Context, origin, marker string) (*Devices, error) {
	devices, err := standbyDevices(ctx, origin)
	if err != nil {
		return nil, err
	}

	devices.ownership.marker = marker
	devices.ownership.standby = true

	return devices, nil
}

// Standby は復旧を許可した相手がいない場合に仲介先への接続を省く。
func (d *Devices) Standby(ctx context.Context) (*signaling.Receiver, error) {
	return d.receiver(ctx, pairing.Store.Standby)
}

// InspectRecovery は通常共有だけ許可した相手には復旧の確認要求を進めない。
func (d *Devices) InspectRecovery(ctx context.Context, local string, msg signaling.Incoming) (authentication.Proof, signaling.Decision, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.ownership.stopped() {
		d.connection.comparison = comparison{}

		return authentication.Proof{}, signaling.Decision{}, pairing.ErrKey
	}

	proof, decision, err := d.inspect(ctx, local, msg)
	// 最初の端末照合から確認応答が届くまでに、復旧許可だけが撤回されることがある。
	if err != nil || (!decision.Automatic && !decision.Ready) {
		return proof, decision, err
	}

	enabled, err := d.profile.store.Recovery(ctx, d.profile.sealed, d.connection.comparison.side.device)
	if err != nil || !enabled {
		d.connection.comparison = comparison{}
		decision.Automatic = false
		decision.Ready = false
	}

	return proof, decision, err
}
