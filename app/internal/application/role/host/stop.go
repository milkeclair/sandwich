package host

// Stop はアプリ終了時に次の受け付けも停止します。
func (s *Session) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
	s.interrupt()
}

// Interrupt は受付の再開を妨げずに、準備中または共有中の接続を止める。
func (s *Session) Interrupt() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.interrupt()
}

func (s *Session) interrupt() {
	if s.cancel != nil {
		// 停止と通信断が重なっても、操作側に再試行を促さない。
		if s.halt == "" {
			s.halt = eventEnd
		}

		s.cancel()
	}
}

// Disconnect は切断操作の対象がまだ接続中のときだけ停止する。
func (s *Session) Disconnect(local string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if local != "" && s.id == local {
		s.interrupt()
	}
}
