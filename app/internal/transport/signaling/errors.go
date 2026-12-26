package signaling

import "errors"

// ErrAccess は本人確認を完了できなかったことを示します。
var ErrAccess = errors.New("本人確認を完了できません")

// ErrRegistration は再接続の根拠になった端末登録がなくなったことを示す。
var ErrRegistration = errors.New("再接続先の登録が解除されました")

// ErrInUse は同じ端末の受付を別のプロセスが管理していることを示す。
var ErrInUse = errors.New("この端末の受付は別のSandwichが管理しています")

// ErrHandoff は復旧用の受付がまだ登録を占有していることを示す。
var ErrHandoff = errors.Join(ErrInUse, errors.New("復旧受付の終了待ちです"))
