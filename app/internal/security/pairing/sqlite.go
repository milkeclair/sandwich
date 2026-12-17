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

type Store struct{ DB *sql.DB }
type Entry struct {
	Device
	Automatic bool `json:"automatic"`
}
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
func (s Store) Known(ctx context.Context, d Device) (bool, error) {
	key, err := d.decode()
	if err != nil {
		return false, err
	}
	var saved []byte
	err = s.DB.QueryRowContext(ctx, find, d.ID).Scan(&saved)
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
func (s Store) Register(ctx context.Context, d Device) error {
	key, err := d.decode()
	if err != nil {
		return err
	}
	if _, err = s.DB.ExecContext(ctx, register, d.ID, key); err != nil {
		return err
	}
	known, err := s.Known(ctx, d)
	if err != nil {
		return err
	}
	if !known {
		return ErrKey
	}
	return nil
}
func (s Store) Revoke(ctx context.Context, d Device) error {
	key, err := d.decode()
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, revoke, d.ID, key)
	return err
}
func (s Store) List(ctx context.Context) ([]Entry, error) {
	rows, err := s.DB.QueryContext(ctx, list)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	devices := []Entry{}
	for rows.Next() {
		var id string
		var key []byte
		var enabled bool
		if err := rows.Scan(&id, &key, &enabled); err != nil {
			return nil, err
		}
		devices = append(devices, Entry{Device: Device{ID: id, Key: base64.RawURLEncoding.EncodeToString(key)}, Automatic: enabled})
	}
	return devices, rows.Err()
}

//go:embed queries/approval.sql
var approval string

//go:embed queries/automatic.sql
var automatic string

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
func (s Store) Automatic(ctx context.Context, d Device) (bool, error) {
	key, err := d.decode()
	if err != nil {
		return false, err
	}
	var enabled bool
	err = s.DB.QueryRowContext(ctx, automatic, d.ID, key).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return enabled, err
}
