//go:build !windows

package tunnel

import (
	"io"
	"net"
	"os"
)

func dialAgent() (io.ReadWriteCloser, error) { return net.Dial("unix", os.Getenv("SSH_AUTH_SOCK")) }
