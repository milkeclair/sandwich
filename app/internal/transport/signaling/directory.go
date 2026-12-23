package signaling

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

var generationPattern = regexp.MustCompile("^[0-9a-f]{32}$")

// Owned は同じ所有者が仲介先で認証した端末です。
type Owned struct {
	Generation string `json:"generation"`
	pairing.Device
	Receiver bool   `json:"receiver"`
	Name     string `json:"name"`
	Seen     int64  `json:"seen"`
}

// Directory は仲介先と端末鍵を固定して登録を管理します。
type Directory struct {
	Origin string
	Key    ed25519.PrivateKey
	Ticket string
}

type query struct {
	path    string
	payload []byte
	result  any
}

func (d Directory) post(ctx context.Context, request query) error {
	origin, err := url.Parse(d.Origin)
	if err != nil || origin.Scheme != httpsScheme || origin.Hostname() == "" || origin.User != nil || d.Origin != "https://"+origin.Host+"/" || d.Ticket == "" || len(d.Key) != ed25519.PrivateKeySize {
		return ErrAccess
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.Origin+"v2/devices"+request.path, bytes.NewReader(request.payload))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", strings.TrimSuffix(d.Origin, "/"))
	req.Header.Set("X-Device-Key", authentication.Identity(d.Key).Key)
	req.AddCookie(&http.Cookie{Name: "CF_Authorization", Value: d.Ticket, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})

	response, err := client.Do(req)
	if err != nil {
		return err
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return ErrAccess
	}

	return decodeResponse(response.Body, request.result)
}

func decodeResponse(body io.Reader, result any) error {
	raw, err := io.ReadAll(io.LimitReader(body, transferLimit+1))
	if err != nil || len(raw) > transferLimit {
		return ErrAccess
	}

	return json.Unmarshal(raw, result)
}

// Manage は対象が空なら一覧を取得し、指定時は一覧取得時の登録だけを失効させます。
func (d Directory) Manage(ctx context.Context, device Owned) ([]Owned, error) {
	target := "list"

	if device != (Owned{}) {
		if _, err := device.PublicKey(); err != nil {
			return nil, err
		}

		if !generationPattern.MatchString(device.Generation) {
			return nil, pairing.ErrKey
		}

		target = device.Key + "." + device.Generation
	}

	return d.signed(ctx, "/challenge", target)
}

// Enroll は利用者が明示的に開始した端末登録にだけ使用する。
func (d Directory) Enroll(ctx context.Context) error {
	_, err := d.signed(ctx, "/enrollment", "enroll")

	return err
}

// EnrollHost は受信用の登録を本人確認と端末署名の両方に結び付ける。
func (d Directory) EnrollHost(ctx context.Context) error {
	_, err := d.signed(ctx, "/enrollment", "enroll-host")

	return err
}

func (d Directory) signed(ctx context.Context, path, target string) ([]Owned, error) {
	var challenge struct{ Nonce string }
	if err := d.post(ctx, query{path: path, payload: []byte("{}"), result: &challenge}); err != nil {
		return nil, err
	}

	const nonceSize = 36
	if len(challenge.Nonce) != nonceSize {
		return nil, ErrAccess
	}

	message := "sandwich/devices/" + d.Origin + target + "/" + challenge.Nonce
	signature := ed25519.Sign(d.Key, []byte(message))

	body, err := json.Marshal(map[string]string{
		"key":          authentication.Identity(d.Key).Key,
		nonceField:     challenge.Nonce,
		"target":       target,
		signatureField: base64.RawURLEncoding.EncodeToString(signature),
	})
	if err != nil {
		return nil, err
	}

	var result struct{ Devices []Owned }
	if err = d.post(ctx, query{payload: body, result: &result}); err != nil {
		return nil, err
	}

	if result.Devices == nil {
		return nil, ErrAccess
	}

	for _, entry := range result.Devices {
		if _, err = entry.PublicKey(); err != nil {
			return nil, err
		}
	}

	return result.Devices, nil
}

// SetReceiver は署名した端末自身の受信登録だけを変更する。
func (d Directory) SetReceiver(ctx context.Context, device Owned, enabled bool) error {
	if len(d.Key) != ed25519.PrivateKeySize || !generationPattern.MatchString(device.Generation) {
		return pairing.ErrKey
	}

	if device.Device != authentication.Identity(d.Key) {
		return pairing.ErrKey
	}

	if enabled == device.Receiver {
		return ErrAccess
	}

	role := "viewer"
	if enabled {
		role = "host"
	}

	_, err := d.signed(ctx, "/challenge", role+"."+device.Generation)

	return err
}
