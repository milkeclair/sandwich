package pairing

import (
	"context"
	_ "embed"
)

//go:embed queries/administrative.sql
var administrative string

//go:embed queries/set_administrative.sql
var setAdministrative string

func (s Store) Administrative(ctx context.Context, device Device) bool {
	key, err := device.PublicKey()
	if err != nil || !device.Bound() {
		return false
	}

	var allowed bool

	return s.DB.QueryRowContext(ctx, administrative, device.ID, key, device.Binding).Scan(&allowed) == nil && allowed
}

func (s Store) SetAdministrative(ctx context.Context, setting AdministrativeGrant) error {
	device := setting.Device
	key, err := device.PublicKey()

	if err != nil || !device.Bound() {
		return ErrKey
	}

	result, err := s.DB.ExecContext(ctx, setAdministrative, setting.Allowed, device.ID, key, device.Binding)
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

type AdministrativeGrant struct {
	Device  Device
	Allowed bool
}
