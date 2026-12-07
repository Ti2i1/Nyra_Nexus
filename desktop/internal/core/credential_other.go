//go:build !windows

package core

import "errors"

const persistentCredentials = false

func cryptCredential(data, entropy []byte, protect bool) ([]byte, error) {
	return nil, errors.New("persistent credential store unavailable on this platform")
}
