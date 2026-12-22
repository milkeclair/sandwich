package host

import "time"

// Answer は仲介通信で署名を確認した応答だけを一度受け取り、登録の確認期限を設定する。
func (s *Session) Answer(sessionID, sdp string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cancel == nil || s.stopped || s.halt != "" || sessionID != s.id || sdp == "" || s.lease != nil {
		return false
	}

	select {
	case s.answer <- sdp:
	default:
		return false
	}

	s.lease = time.AfterFunc(leaseDuration, func() {
		s.mu.Lock()
		defer s.mu.Unlock()

		if s.id == sessionID && s.cancel != nil && s.halt == "" {
			s.halt = eventExpired
			s.cancel()
		}
	})

	return true
}
