package tunnel

import (
	"io"
	"os"
)

const agentPipe = `\\.\pipe\openssh-ssh-agent`

func dialAgent() (io.ReadWriteCloser, error) { return os.OpenFile(agentPipe, os.O_RDWR, 0) }
