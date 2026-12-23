package pairing

import (
	"context"
	"database/sql"
	_ "embed"
)

//go:embed queries/grant.sql
var grant string

//go:embed queries/clear_grants.sql
var clearGrants string

// SetRecovery は導入時に確認した相手をまとめて入れ替える。
// 選択中に片方でも再登録されたら以前の選択を維持する。
func (s Store) SetRecovery(ctx context.Context, sealed []byte, devices []Device) error {
	transaction, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() { _ = transaction.Rollback() }()

	if _, err := transaction.ExecContext(ctx, clearGrants); err != nil {
		return err
	}

	var enabled bool
	if err := transaction.QueryRowContext(ctx, receiver, sealed).Scan(&enabled); err != nil {
		return err
	}

	if !enabled && len(devices) != 0 {
		return ErrKey
	}

	for _, device := range devices {
		if err := device.grantRecovery(ctx, transaction); err != nil {
			return err
		}
	}

	return transaction.Commit()
}

//go:embed queries/standby.sql
var standby string

// Standby は端末登録と復旧許可を同じ時点で確認する。
func (s Store) Standby(ctx context.Context, sealed []byte) (bool, error) {
	var enabled bool
	err := s.DB.QueryRowContext(ctx, standby, sealed).Scan(&enabled)

	return enabled, err
}

func (device Device) grantRecovery(ctx context.Context, transaction *sql.Tx) error {
	key, err := device.PublicKey()
	if err != nil || !device.Bound() {
		return ErrKey
	}

	result, err := transaction.ExecContext(ctx, grant, device.ID, key, device.Binding)
	if err != nil {
		return err
	}

	count, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if count != 1 {
		return ErrKey
	}

	return nil
}
