package agent

// assistLocker is a host that can switch the keyboard and the mouse of the computer itself off (what the person sitting at it presses is
// dropped; what the operators send still works). The panel sends the state to every helper of the session whenever it changes, so
// SetLock is called with the same value again and again and must not mind. A host that cannot ignores it.
type assistLocker interface {
	SetLock(on bool)
}

// assistAudio is a host that can send what the computer plays. StartAudio begins to call sink with the payloads of TypeAudio and
// returns an error when there is no sound to take (no device, a format it cannot read); StopAudio ends it. Both may be called twice.
type assistAudio interface {
	StartAudio(sink func(payload []byte)) error
	StopAudio()
}
