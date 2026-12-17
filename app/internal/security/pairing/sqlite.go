package pairing

import (
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"encoding/base64"
	"errors"
	"regexp"
)

var idPattern = regexp.MustCompile("^[1-9][0-9]{8}$")

//go:embed queries/register.sql
var register string

//go:embed queries/find.sql
var find string

//go:embed queries/list.sql
var list string

//go:embed queries/revoke.sql
var revoke string

// Store は配備先ごとに相手の公開鍵と承認設定を管理します。
type (
	Store struct{ DB *sql.DB }
	// Entry は登録時点の端末と現在の許可設定です。
	Entry struct {
		Device
		Automatic bool `json:"automatic"`
	}
)

// Device は表示用IDと照合用の公開鍵の組です。
type Device struct {
	ID  string `json:"id"`
	Key string `json:"key"`
}

func (d Device) decode() ([]byte, error) {
	key, err := base64.RawURLEncoding.Strict().DecodeString(d.Key)
	if err != nil || len(key) != 32 || !idPattern.MatchString(d.ID) {
		return nil, ErrKey
	}
	return key, nil
}

// Known は登録済みIDの鍵が変わった場合はエラーを返します。
func (s Store) Known(ctx context.Context, device Device) (bool, error) {
	key, err := device.decode()
	if err != nil {
		return false, err
	}
	var saved []byte
	err = s.DB.QueryRowContext(ctx, find, device.ID).Scan(&saved)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !bytes.Equal(saved, key) {
		return false, ErrKey
	}
	return true, nil
}

// Register は既存の鍵を上書きせずに相手を登録します。
func (s Store) Register(ctx context.Context, device Device) error {
	key, err := device.decode()
	if err != nil {
		return err
	}
	if _, err = s.DB.ExecContext(ctx, register, device.ID, key); err != nil {
		return err
	}
	known, err := s.Known(ctx, device)
	if err != nil {
		return err
	}
	if !known {
		return ErrKey
	}
	return nil
}

// Revoke はIDと鍵が両方一致する登録を解除します。
func (s Store) Revoke(ctx context.Context, d Device) error {
	key, err := d.decode()
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, revoke, d.ID, key)
	return err
}

// List は操作画面に表示する登録情報を返します。
func (s Store) List(ctx context.Context) ([]Entry, error) {
	rows, err := s.DB.QueryContext(ctx, list)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	devices := []Entry{}
	for rows.Next() {
		var deviceID string
		var key []byte
		var enabled bool
		if err := rows.Scan(&deviceID, &key, &enabled); err != nil {
			return nil, err
		}
		devices = append(devices, Entry{Device: Device{ID: deviceID, Key: base64.RawURLEncoding.EncodeToString(key)}, Automatic: enabled})
	}
	return devices, rows.Err()
}

//go:embed queries/approval.sql
var approval string

//go:embed queries/automatic.sql
var automatic string

// SetApproval は登録済みの相手だけに自動許可を設定します。
func (s Store) SetApproval(ctx context.Context, d Device, enabled bool) error {
	key, err := d.decode()
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx, approval, enabled, d.ID, key)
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

// Automatic は未登録なら自動許可を拒否します。
func (s Store) Automatic(ctx context.Context, device Device) (bool, error) {
	key, err := device.decode()
	if err != nil {
		return false, err
	}
	var enabled bool
	err = s.DB.QueryRowContext(ctx, automatic, device.ID, key).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return enabled, err
}
