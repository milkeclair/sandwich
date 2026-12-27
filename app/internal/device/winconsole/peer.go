package winconsole

type pipePeer struct {
	pid     uint32
	session uint32
	logon   string
}

func (peer pipePeer) matches(endpoint pipePeer, active uint32) bool {
	return peer.pid != 0 && peer.logon != "" && peer == endpoint && sameConsole(peer.session, active)
}
