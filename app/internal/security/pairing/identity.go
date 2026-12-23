package pairing

import (
	"context"
	_ "embed"
)

//go:embed queries/identity.sql
var identity string

//go:embed queries/replace.sql
var replace string

//go:embed queries/reset.sql
var reset string

// Identity は暗号化済みの署名鍵を返す。移行前から使うOS鍵の場合だけnilを返す。
func (s Store) Identity(ctx context.Context) ([]byte, error) {
	var sealed []byte
	err := s.DB.QueryRowContext(ctx, identity).Scan(&sealed)

	return sealed, err
}

// ReplaceIdentity は別プロセスによる再登録を上書きせず、以前の照合と許可を無効にする。
func (s Store) ReplaceIdentity(ctx context.Context, previous, sealed []byte) error {
	if sealed == nil {
		return ErrKey
	}

	transaction, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() { _ = transaction.Rollback() }()

	result, err := transaction.ExecContext(ctx, replace, sealed, previous)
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

	if _, err = transaction.ExecContext(ctx, reset); err != nil {
		return err
	}

	return transaction.Commit()
}

//go:embed queries/receiver.sql
var receiver string

//go:embed queries/reception.sql
var reception string

// Receiver は起動後に他のプロセスで鍵を交換した場合も受信を拒否する。
func (s Store) Receiver(ctx context.Context, sealed []byte) (bool, error) {
	var enabled bool
	err := s.DB.QueryRowContext(ctx, receiver, sealed).Scan(&enabled)

	return enabled, err
}

type Reception struct {
	Sealed  []byte
	Enabled bool
}

// SetReceiver は仲介先で照合した端末鍵に限って受付の再開方法を保存する。
func (s Store) SetReceiver(ctx context.Context, setting Reception) error {
	result, err := s.DB.ExecContext(ctx, reception, setting.Enabled, setting.Sealed)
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

//go:embed queries/recovery.sql
var recovery string

// Recovery は確認の途中に登録が変わっても、異なる時点の許可を組み合わせない。
func (s Store) Recovery(ctx context.Context, sealed []byte, device Device) (bool, error) {
	key, err := device.PublicKey()
	if err != nil {
		return false, err
	}

	if !device.Bound() {
		return false, nil
	}

	var allowed bool
	err = s.DB.QueryRowContext(ctx, recovery, sealed, device.ID, key, device.Binding).Scan(&allowed)

	return allowed, err
}
