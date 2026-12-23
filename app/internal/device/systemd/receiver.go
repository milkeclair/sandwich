//go:build linux && !android

// Package systemd は復旧受付を管理するOSのサービスを照合する。
package systemd

import (
	"bytes"
	"context"
	"math"
	"os"

	"github.com/godbus/dbus/v5"
)

const (
	systemService = "org.freedesktop.systemd1"
	receiverUnit  = "sandwich-receiver.service"
)

// Process はOSから得たプロセス情報。照合が終わるまで呼び出し元がpidfdを保持する。
type Process struct {
	PID, UID, Descriptor int
}

// VerifyReceiver は登録管理サービスの現在の主プロセスだけを許可する。
func (caller Process) VerifyReceiver(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	// 環境変数で照合先のシステムバスを変更させない。
	bus, err := dbus.Connect("unix:path=/run/dbus/system_bus_socket")
	if err != nil {
		return err
	}

	defer func() { _ = bus.Close() }()

	if err := (serviceBus{bus}).verify(ctx, caller); err != nil {
		return err
	}

	return ctx.Err()
}

type serviceBus struct{ *dbus.Conn }

type instance struct {
	path       dbus.ObjectPath
	name       string
	invocation []byte
}

func (bus serviceBus) verify(ctx context.Context, caller Process) error {
	if caller.Descriptor < 0 || caller.Descriptor > math.MaxInt32 {
		return os.ErrPermission
	}

	unit, err := bus.lookup(ctx, dbus.UnixFD(caller.Descriptor))
	if err != nil {
		return err
	}

	if unit.name != receiverUnit || !unit.path.IsValid() || unit.path == "/" {
		return os.ErrPermission
	}

	live, err := bus.running(ctx, unit.path)
	if err != nil {
		return err
	}

	if !live.matches(caller) || !unit.current(live.invocation) {
		return os.ErrPermission
	}

	return nil
}

func (bus serviceBus) lookup(ctx context.Context, handle dbus.UnixFD) (instance, error) {
	manager := bus.Object(systemService, "/org/freedesktop/systemd1")

	var unit instance

	err := manager.CallWithContext(ctx, systemService+".Manager.GetUnitByPIDFD", 0, handle).Store(&unit.path, &unit.name, &unit.invocation)

	return unit, err
}

type running struct {
	main, owner, invocation dbus.Variant
}

func (bus serviceBus) running(ctx context.Context, path dbus.ObjectPath) (running, error) {
	registration := bus.Object(systemService, path)

	var live running

	const property = "org.freedesktop.DBus.Properties.Get"
	if err := registration.CallWithContext(ctx, property, 0, systemService+".Service", "UID").Store(&live.owner); err != nil {
		return running{}, err
	}

	if err := registration.CallWithContext(ctx, property, 0, systemService+".Service", "MainPID").Store(&live.main); err != nil {
		return running{}, err
	}

	if err := registration.CallWithContext(ctx, property, 0, systemService+".Unit", "InvocationID").Store(&live.invocation); err != nil {
		return running{}, err
	}

	return live, nil
}

func (live running) matches(caller Process) bool {
	owner, hasOwner := live.owner.Value().(uint32)
	main, hasMain := live.main.Value().(uint32)

	return hasOwner && hasMain && owner != 0 && main > 1 && int64(owner) == int64(caller.UID) && int64(main) == int64(caller.PID)
}

func (unit instance) current(invocation dbus.Variant) bool {
	const length = 16

	var empty [length]byte
	if len(unit.invocation) != length || bytes.Equal(unit.invocation, empty[:]) {
		return false
	}

	latest, ok := invocation.Value().([]byte)

	return ok && bytes.Equal(unit.invocation, latest)
}
