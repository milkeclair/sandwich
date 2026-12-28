package pairing

import (
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"encoding/base64"
	"errors"
)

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
		Name      string `json:"name,omitempty"`
		Automatic bool   `json:"automatic"`
		permissions
	}
	permissions struct {
		Recovery       bool `json:"recovery,omitempty"`
		Administrative bool `json:"administrative,omitempty"`
	}
)

// Known は登録済みIDの鍵が変わった場合はエラーを返します。
func (s Store) Known(ctx context.Context, device Device) (bool, error) {
	key, err := device.PublicKey()
	if err != nil {
		return false, err
	}

	var saved []byte
	var binding string

	err = s.DB.QueryRowContext(ctx, find, device.ID).Scan(&saved, &binding)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	if !bytes.Equal(saved, key) {
		return false, ErrKey
	}

	return device.Bound() && device.Binding == binding, nil
}

// Register は既存の鍵を上書きせずに相手を登録します。
func (s Store) Register(ctx context.Context, device Device) error {
	if !device.Bound() {
		return ErrKey
	}

	key, err := device.PublicKey()
	if err != nil {
		return err
	}

	if _, err = s.DB.ExecContext(ctx, register, device.ID, key, device.Binding); err != nil {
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

// Revoke はID、鍵、登録識別子が一致する登録を解除します。
func (s Store) Revoke(ctx context.Context, device Device) error {
	key, err := device.decode()
	if err != nil {
		return err
	}

	_, err = s.DB.ExecContext(ctx, revoke, device.ID, key, device.Binding)

	return err
}

// List は操作画面に表示する登録情報を返します。
func (s Store) List(ctx context.Context) ([]Entry, error) {
	return readEntries(s.DB.QueryContext(ctx, list))
}

func readEntries(rows *sql.Rows, err error) ([]Entry, error) {
	if err != nil {
		return nil, err
	}

	defer func() { _ = rows.Close() }()
	devices := []Entry{}

	for rows.Next() {
		var deviceID, binding, name string
		var key []byte

		var enabled, selected, admin bool
		if err := rows.Scan(&deviceID, &key, &binding, &enabled, &selected, &name, &admin); err != nil {
			return nil, err
		}

		devices = append(devices, Entry{ID: deviceID, Binding: binding, Key: base64.RawURLEncoding.EncodeToString(key), Name: name, Automatic: enabled, Recovery: selected, Administrative: admin})
	}

	return devices, rows.Err()
}

//go:embed queries/approval.sql
var approval string

//go:embed queries/automatic.sql
var automatic string

type Approval struct {
	Device    Device
	Automatic bool
}

// SetApproval は登録済みの相手だけに自動許可を設定します。
func (s Store) SetApproval(ctx context.Context, setting Approval) error {
	if !setting.Device.Bound() {
		return ErrKey
	}

	key, err := setting.Device.decode()
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx, approval, setting.Automatic, setting.Device.ID, key, setting.Device.Binding)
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

	if !device.Bound() {
		return false, nil
	}

	var enabled bool

	err = s.DB.QueryRowContext(ctx, automatic, device.ID, key, device.Binding).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	return enabled, err
}
