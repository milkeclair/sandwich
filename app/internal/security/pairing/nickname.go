package pairing

import (
	"context"
	_ "embed"
	"strings"
	"unicode"
	"unicode/utf16"
)

//go:embed queries/nickname.sql
var nickname string

//go:embed queries/save_nickname.sql
var saveNickname string

func (s Store) Nickname(ctx context.Context) (string, error) {
	var name string
	err := s.DB.QueryRowContext(ctx, nickname).Scan(&name)

	return name, err
}

func (s Store) SaveNickname(ctx context.Context, name string) (string, error) {
	// 仲介先と入力欄はUTF-16のコード単位で長さを制限する。
	const limit = 32
	if len(utf16.Encode([]rune(name))) > limit || strings.ContainsFunc(name, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) {
		return "", errNickname
	}

	var saved string
	err := s.DB.QueryRowContext(ctx, saveNickname, strings.TrimSpace(name)).Scan(&saved)

	return saved, err
}
