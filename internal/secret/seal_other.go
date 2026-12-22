//go:build !windows

package secret

import "errors"

var errNoStore = errors.New("saving a password is supported only on Windows")

func seal([]byte) ([]byte, error) { return nil, errNoStore }
func open([]byte) ([]byte, error) { return nil, errNoStore }
