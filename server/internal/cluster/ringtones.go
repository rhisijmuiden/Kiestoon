package cluster

// Uploaded phone ringtones (<data>/ringtones) go to the standby too.
func init() { Replicated = append(Replicated, "ringtones") }
