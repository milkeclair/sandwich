//go:build windows && amd64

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

func matchesRegisteredService(endpoint pipePeer, registered uint32) bool {
	pid, session := endpoint.pid, endpoint.session

	return pid != 0 && pid == registered && session == 0
}
