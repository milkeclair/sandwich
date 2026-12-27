package signaling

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

// WithHandoff は既存のRDP接続を保ったまま通常共有を準備する独立したClientを作る。
func WithHandoff(origin string, store Vault) *Client {
	client := WithVault(origin, store)
	client.handoff = true

	return client
}

func (c *Client) restore() (string, error) {
	if c.store == nil {
		return c.credential, nil
	}

	return c.store.Read()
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

	c.enrollment = ""

	return c.save("")
}
