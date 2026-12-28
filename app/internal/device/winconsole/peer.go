package winconsole

type pipePeer struct {
	pid     uint32
	session uint32
	logon   string
}

func (peer pipePeer) matches(endpoint pipePeer, active uint32) bool {
	return peer.sameProcess(endpoint) && sameConsole(peer.session, active)
}

func (peer pipePeer) matchesService(endpoint pipePeer, active uint32) bool {
	return peer.sameProcess(endpoint) && peer.session == 0 && attachedConsole(active)
}

func (peer pipePeer) sameProcess(endpoint pipePeer) bool {
	return peer.pid != 0 && peer.logon != "" && peer == endpoint
}

func matchesRegisteredService(pid, registered, session uint32) bool {
	return pid != 0 && pid == registered && session == 0
}
