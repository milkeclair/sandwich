package update

import (
	"context"
	"errors"
)

type manifest struct {
	number string
	digest string
}

// Inspection は確認済みの版番号と、画面に表示できる結果だけを渡す。
type Inspection struct {
	Current string `json:"current"`
	Latest  string `json:"latest,omitempty"`
	State   string `json:"state"`
}

// Inspect は署名済みの更新情報だけを取得する。本体の取得と適用は既存の更新処理で行う。
func (f Feed) Inspect(ctx context.Context) Inspection {
	if f.URL == "" {
		return Inspection{State: "releases"}
	}

	entry, err := f.check(ctx)

	return f.result(entry, err)
}

func (f Feed) result(entry manifest, err error) Inspection {
	result := Inspection{Current: f.Build}

	switch {
	case errors.Is(err, errAccess):
		result.State = "access"
	case errors.Is(err, errOrigin):
		result.State = "origin"
	case errors.Is(err, errInvalid):
		result.State = "invalid"
	case err != nil:
		result.State = "failed"
	case entry.digest == "":
		result.State = "current"
	default:
		result.State = "available"
		result.Latest = entry.number
	}

	return result
}
