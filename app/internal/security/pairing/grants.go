package pairing

import (
	"context"
	"database/sql"
	_ "embed"
	"slices"
)

//go:embed queries/grant.sql
var grant string

//go:embed queries/clear_grants.sql
var clearGrants string

type Grants struct {
	Sealed             []byte
	Previous, Selected []Device
}

// Granted は一覧のうち現在復旧を許可した登録を抽出する。
func Granted(entries []Entry) []Device {
	devices := []Device{}

	for _, entry := range entries {
		if entry.Recovery {
			devices = append(devices, entry.Device)
		}
	}

	return devices
}

// SetRecovery は導入時に確認した相手をまとめて入れ替える。
// 選択中に片方でも再登録されたら以前の選択を維持する。
func (s Store) SetRecovery(ctx context.Context, change Grants) error {
	transaction, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() { _ = transaction.Rollback() }()

	if err := change.verify(ctx, transaction); err != nil {
		return err
	}

	if _, err := transaction.ExecContext(ctx, clearGrants); err != nil {
		return err
	}

	for _, device := range change.Selected {
		if err := device.grantRecovery(ctx, transaction); err != nil {
			return err
		}
	}

	return transaction.Commit()
}

func (change Grants) verify(ctx context.Context, transaction *sql.Tx) error {
	// 古い一覧で取り消しを上書きしないよう、照合と更新を同じトランザクションで行う。
	entries, err := readEntries(transaction.QueryContext(ctx, list))
	if err != nil {
		return err
	}

	if !slices.Equal(Granted(entries), change.Previous) {
		return ErrKey
	}

	var enabled bool
	if err := transaction.QueryRowContext(ctx, receiver, change.Sealed).Scan(&enabled); err != nil {
		return err
	}

	if !enabled && len(change.Selected) != 0 {
		return ErrKey
	}

	return nil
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
