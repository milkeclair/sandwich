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
func (s Store) List(ctx context.Context) ([]Device, error) {
	rows, err := s.DB.QueryContext(ctx, list)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	devices := []Device{}
	for rows.Next() {
		var id string
		var key []byte
		if err := rows.Scan(&id, &key); err != nil {
			return nil, err
		}
		devices = append(devices, Device{ID: id, Key: base64.RawURLEncoding.EncodeToString(key)})
	}
	return devices, rows.Err()
}
