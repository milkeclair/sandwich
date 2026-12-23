//go:build freerdp && cgo

package rdp

// #include <freerdp/freerdp.h>
import "C"

import (
	"bytes"
	"context"
	"crypto/x509"
	"errors"
	"runtime/cgo"
	"strings"
	"unicode/utf8"
	"unsafe"
)

// Prompt は確認済みの接続先を表示し、本人が入力したパスワードの所有権を渡す。
type Prompt func(context.Context, string) (Account, error)

// Account は今回のNLA認証だけで使う。パスワードはFreeRDPへの引き渡し後に消去する。
type Account struct {
	User, Domain string
	Password     []byte
}

type login struct {
	ctx       context.Context
	cancel    context.CancelFunc
	prompt    Prompt
	roots     *x509.CertPool
	host      string
	verified  bool
	submitted bool
	err       error
}

func (l *login) request(settings *C.rdpSettings) error {
	if !l.verified || l.prompt == nil || l.submitted {
		return ErrLogin
	}
	prompt := l.prompt
	l.prompt = nil
	if err := l.ctx.Err(); err != nil {
		return err
	}
	account, err := prompt(l.ctx, l.host)
	defer clear(account.Password)
	if l.ctx.Err() != nil {
		return l.ctx.Err()
	}
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	if err != nil || !account.valid() {
		return ErrLogin
	}
	if !account.apply(settings) {
		return ErrLogin
	}
	l.submitted = true
	return nil
}

func (a Account) valid() bool {
	return strings.TrimSpace(a.User) != "" && utf8.ValidString(a.User) && !strings.ContainsRune(a.User, 0) &&
		utf8.ValidString(a.Domain) && !strings.ContainsRune(a.Domain, 0) &&
		len(a.Password) > 0 && utf8.Valid(a.Password) && bytes.IndexByte(a.Password, 0) < 0
}

func (a Account) apply(settings *C.rdpSettings) bool {
	user := (*C.char)(unsafe.Pointer(unsafe.StringData(a.User)))
	domain := (*C.char)(unsafe.Pointer(unsafe.StringData(a.Domain)))
	password := (*C.char)(unsafe.Pointer(unsafe.SliceData(a.Password)))
	return C.freerdp_settings_set_string_len(settings, C.FreeRDP_Username, user, C.size_t(len(a.User))) != 0 &&
		C.freerdp_settings_set_string_len(settings, C.FreeRDP_Domain, domain, C.size_t(len(a.Domain))) != 0 &&
		C.freerdp_settings_set_string_len(settings, C.FreeRDP_Password, password, C.size_t(len(a.Password))) != 0
}

//export loginWindows
func loginWindows(handle C.uintptr_t, settings *C.rdpSettings) C.int {
	link := streamFor(cgo.Handle(handle))
	if link == nil {
		return 0
	}

	link.login.err = link.login.request(settings)
	if link.login.err != nil {
		return 0
	}
	return 1
}
