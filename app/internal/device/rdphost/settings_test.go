package rdphost

import (
	"errors"
	"testing"
)

type settings map[string]map[string]uint64

func ready() settings {
	return settings{server: {deny: 0}, listener: {require: 1, port: 3389}, policy: {}}
}

func (s settings) read(path, key string) (uint64, bool, error) {
	value, ok := s[path][key]

	return value, ok, nil
}

func started() (bool, error) { return true, nil }

func TestReady(t *testing.T) {
	if err := Validate(ready().read, started); err != nil {
		t.Fatal(err)
	}
}

func TestDisabled(t *testing.T) {
	s := ready()

	s[server][deny] = 1
	if err := Validate(s.read, started); !errors.Is(err, ErrDisabled) {
		t.Fatal(err)
	}
}

func TestPolicyDeny(t *testing.T) {
	s := ready()

	s[policy][deny] = 1
	if err := Validate(s.read, started); !errors.Is(err, ErrDisabled) {
		t.Fatal(err)
	}
}

func TestWithoutNLA(t *testing.T) {
	s := ready()

	s[listener][require] = 0
	if err := Validate(s.read, started); !errors.Is(err, ErrAuthentication) {
		t.Fatal(err)
	}
}

func TestPolicyNLA(t *testing.T) {
	s := ready()

	s[policy][require] = 0
	if err := Validate(s.read, started); !errors.Is(err, ErrAuthentication) {
		t.Fatal(err)
	}
}

func TestPort(t *testing.T) {
	s := ready()

	s[listener][port] = 443
	if err := Validate(s.read, started); !errors.Is(err, ErrPort) {
		t.Fatal(err)
	}
}

func TestMissing(t *testing.T) {
	s := ready()
	delete(s[listener], require)

	if err := Validate(s.read, started); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}

func TestPolicyFailure(t *testing.T) {
	read := func(path, key string) (uint64, bool, error) {
		if path == policy {
			return 0, false, errors.New("読み取り失敗")
		}

		return ready().read(path, key)
	}
	if err := Validate(read, started); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}

func TestStopped(t *testing.T) {
	stopped := func() (bool, error) { return false, nil }
	if err := Validate(ready().read, stopped); !errors.Is(err, ErrStopped) {
		t.Fatal(err)
	}
}

func TestServiceFailure(t *testing.T) {
	failed := func() (bool, error) { return false, errors.New("照会失敗") }
	if err := Validate(ready().read, failed); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}

func TestPending(t *testing.T) {
	progress := &Starting{Checkpoint: 2}
	pending := func() (bool, error) { return false, progress }

	if err := Validate(ready().read, pending); !errors.Is(err, progress) {
		t.Fatal("起動中の進捗を取得できません", err)
	}
}
