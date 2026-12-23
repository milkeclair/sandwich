package signaling

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestOwnedRequest(t *testing.T) {
	public, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	target, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	lost := Owned{Device: pairing.FromKey(target), Generation: "0123456789abcdef0123456789abcdef"}
	const nonce = "12345678-1234-4234-9234-123456789012"
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v2/devices/challenge", func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Cookie") != "CF_Authorization=sample" {
			t.Error("認証がありません")
		}

		_ = json.NewEncoder(writer).Encode(map[string]string{"nonce": nonce})
	})
	mux.HandleFunc("POST /v2/devices", func(writer http.ResponseWriter, request *http.Request) {
		var req map[string]string
		if json.NewDecoder(request.Body).Decode(&req) != nil {
			t.Error("不正な要求")

			return
		}

		signature, err := base64.RawURLEncoding.DecodeString(req["signature"])

		msg := "sandwich/devices/https://" + request.Host + "/" + lost.Key + "." + lost.Generation + "/" + nonce
		if err != nil || !ed25519.Verify(public, []byte(msg), signature) {
			t.Error("失効対象の署名が一致しません")
		}

		_ = json.NewEncoder(writer).Encode(map[string][]Owned{"devices": {}})
	})
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()
	previous := client
	client = srv.Client()
	defer func() { client = previous }()

	directory := Directory{Origin: srv.URL + "/", Key: key, Ticket: "sample"}
	if _, err = directory.Manage(t.Context(), lost); err != nil {
		t.Fatal(err)
	}
}

func TestEnroll(t *testing.T) {
	public, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	const nonce = "12345678-1234-4234-9234-123456789012"
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v2/devices/enrollment", func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Cookie") != "CF_Authorization=sample" {
			http.Error(writer, "", http.StatusForbidden)

			return
		}

		_ = json.NewEncoder(writer).Encode(map[string]string{"nonce": nonce})
	})
	mux.HandleFunc("POST /v2/devices", func(writer http.ResponseWriter, request *http.Request) {
		var req map[string]string
		if json.NewDecoder(request.Body).Decode(&req) != nil || req["target"] != "enroll" || req["key"] != pairing.FromKey(public).Key {
			http.Error(writer, "", http.StatusBadRequest)

			return
		}

		signature, err := base64.RawURLEncoding.DecodeString(req["signature"])

		msg := "sandwich/devices/https://" + request.Host + "/enroll/" + nonce
		if err != nil || !ed25519.Verify(public, []byte(msg), signature) {
			http.Error(writer, "", http.StatusForbidden)

			return
		}

		_ = json.NewEncoder(writer).Encode(map[string][]Owned{"devices": {}})
	})
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()
	previous := client
	client = srv.Client()
	defer func() { client = previous }()

	directory := Directory{Origin: srv.URL + "/", Key: key, Ticket: "sample"}
	if err = directory.Enroll(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestEnrollWithoutAccess(t *testing.T) {
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	directory := Directory{Origin: "https://sandwich.example/", Key: key}
	if err = directory.Enroll(t.Context()); !errors.Is(err, ErrAccess) {
		t.Fatal(err)
	}
}

func TestEnrollHost(t *testing.T) {
	public, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	const nonce = "12345678-1234-4234-9234-123456789012"
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v2/devices/enrollment", func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Cookie") != "CF_Authorization=sample" {
			t.Error("本人確認がない")
		}

		_ = json.NewEncoder(writer).Encode(map[string]string{"nonce": nonce})
	})
	mux.HandleFunc("POST /v2/devices", func(writer http.ResponseWriter, request *http.Request) {
		var req map[string]string
		if json.NewDecoder(request.Body).Decode(&req) != nil || req["target"] != "enroll-host" {
			http.Error(writer, "", http.StatusBadRequest)

			return
		}

		signature, err := base64.RawURLEncoding.DecodeString(req["signature"])

		message := "sandwich/devices/https://" + request.Host + "/enroll-host/" + nonce
		if err != nil || !ed25519.Verify(public, []byte(message), signature) {
			http.Error(writer, "", http.StatusForbidden)

			return
		}

		_ = json.NewEncoder(writer).Encode(map[string][]Owned{"devices": {}})
	})
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()
	previous := client
	client = srv.Client()
	defer func() { client = previous }()

	directory := Directory{Origin: srv.URL + "/", Key: key, Ticket: "sample"}
	if err = directory.EnrollHost(t.Context()); err != nil {
		t.Fatal(err)
	}
}
