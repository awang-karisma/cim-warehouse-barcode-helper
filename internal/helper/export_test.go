package helper

// SetDefaultPort replaces the default port and returns the previous one, so
// that tests don't compete with a Helper running on this computer.
func SetDefaultPort(port int) (previous int) {
	previous, defaultPort = defaultPort, port
	return previous
}
