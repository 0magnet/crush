//go:build tinygo

package event

// PostHog's client encodes with goccy/go-json, which reaches into the Go
// runtime by linkname and does not build with TinyGo, so this build sends
// no telemetry.

func SetNonInteractive(bool) {}

func SetContinueBySessionID(bool) {}

func SetContinueLastSession(bool) {}

func Init() {}

func GetID() string { return "" }

func send(string, ...any) {}

func Error(any, ...any) {}

func Flush() {}
