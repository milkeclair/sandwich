package pairing

import (
	"context"
	_ "embed"
)

//go:embed queries/screen.sql
var screen string

//go:embed queries/save_screen.sql
var saveScreen string

// TakeScreen は復元情報を一度だけ取り出す。OS側で消費されたかは異常終了後に判別できない。
func (s Store) TakeScreen(ctx context.Context, device Device) ([]byte, error) {
	key, err := device.PublicKey()
	if err != nil || !device.Bound() {
		return nil, ErrKey
	}

	transaction, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	defer func() { _ = transaction.Rollback() }()

	var sealed []byte
	if err := transaction.QueryRowContext(ctx, screen, device.ID, key, device.Binding).Scan(&sealed); err != nil {
		return nil, err
	}

	if len(sealed) > 0 {
		if _, err := transaction.ExecContext(ctx, saveScreen, nil, device.ID, key, device.Binding); err != nil {
			return nil, err
		}
	}

	if err := transaction.Commit(); err != nil {
		return nil, err
	}

	return sealed, nil
}

// SaveScreen は画面の選択中に登録や許可が変わっていたら保存を拒否する。
func (s Store) SaveScreen(ctx context.Context, device Device, sealed []byte) error {
	key, err := device.PublicKey()
	if err != nil || !device.Bound() {
		return ErrKey
	}

	result, err := s.DB.ExecContext(ctx, saveScreen, sealed, device.ID, key, device.Binding)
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
