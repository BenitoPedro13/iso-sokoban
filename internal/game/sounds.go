package game

// Minimal SFX stubs with mute toggle.
var muted bool

func ToggleMute() { muted = !muted }
func IsMuted() bool { return muted }

func PlayMove() { if muted { return } /* stub: hook in sound later */ }
func PlayPush() { if muted { return } /* stub */ }
func PlayWin()  { if muted { return } /* stub */ }

