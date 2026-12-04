//go:build !js

package event

import "github.com/denisbrodbeck/machineid"

func machineProtectedID(key string) (string, error) {
	return machineid.ProtectedID(key)
}
