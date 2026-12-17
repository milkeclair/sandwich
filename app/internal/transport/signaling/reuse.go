package signaling

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

// Vault は端末ごとに認証情報を保護する。
type Vault interface {
	Read() (string, error)
	Write(string) error
}

// WithVault はアプリ再起動後の本人確認に同じ端末の証明を使う。
func WithVault(origin string, store Vault) *Client {
	c := New(origin)
	c.store = store
	return c
}

// 期限は再ログインの判断にだけ使い、接続の認証は必ずAccessに任せる。
func expired(value string) bool {
	parts := strings.Split(value, ".")
	const sections = 3
	if len(parts) != sections {
		return true
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return true
	}
	var claims struct {
		Expiry int64 `json:"exp"`
	}
	return json.Unmarshal(payload, &claims) != nil || claims.Expiry <= time.Now().Unix()
}

func (c *Client) restore() (string, error) {
	if c.store == nil {
		return c.credential, nil
	}
	key, err := c.store.Read()
	if err != nil {
		return "", err
	}
	if key != "" && expired(key) {
		return "", c.save("")
	}
	return key, nil
}

func (c *Client) save(key string) error {
	if c.store != nil {
		return c.store.Write(key)
	}
	c.credential = key
	return nil
}

// Logout はこの端末の保存分だけを削除する。
func (c *Client) Logout() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.active != nil {
		return ErrAccess
	}
	return c.save("")
}
