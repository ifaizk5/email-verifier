package tunnel

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"golang.org/x/crypto/ssh/knownhosts"
)

var (
	keyFiles = []string{"id_ed25519", "id_ecdsa", "id_rsa"}

	errNoKey      = errors.New("no SSH key was found on this computer; create one with ssh-keygen, then add it to your server")
	errLockedKey  = errors.New("your SSH key has a passphrase; unlock it first with ssh-add")
	errKeyRefused = errors.New("it did not accept your SSH key or user name")
	errChangedKey = errors.New("its identity has changed since you last connected, so the connection was stopped for safety")
)

// clientConfig returns the SSH settings and a function that closes the key agent.
func clientConfig(server target, sshFolder string) (*ssh.ClientConfig, func(), error) {
	checkHost, algorithms, err := knownServer(server, filepath.Join(sshFolder, "known_hosts"))
	if err != nil {
		return nil, nil, err
	}
	signers, closeAgent := agentSigners()
	fromFiles, isLocked := fileSigners(sshFolder)
	signers = append(signers, fromFiles...)
	if len(signers) == 0 {
		closeAgent()
		if isLocked {
			return nil, nil, errLockedKey
		}
		return nil, nil, errNoKey
	}
	return &ssh.ClientConfig{
		User:              server.user,
		Auth:              []ssh.AuthMethod{ssh.PublicKeys(signers...)},
		HostKeyCallback:   checkHost,
		HostKeyAlgorithms: algorithms,
	}, closeAgent, nil
}

// knownServer trusts only servers the user has already accepted in their own SSH program.
// It also returns the kinds of key on record, so the server is asked for one of those.
func knownServer(server target, path string) (ssh.HostKeyCallback, []string, error) {
	notKnown := fmt.Errorf("it is not known on this computer yet; connect once with %q and accept it", server.command())
	check, err := knownhosts.New(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, notKnown
	}
	if err != nil {
		return nil, nil, fmt.Errorf("the list of known servers could not be read: %w", err)
	}
	algorithms, err := recordedAlgorithms(check, server.host)
	if err != nil {
		return nil, nil, err
	}
	if len(algorithms) == 0 {
		return nil, nil, notKnown
	}
	return check, algorithms, nil
}

func (s target) command() string {
	host, port, _ := net.SplitHostPort(s.host)
	if port == defaultPort {
		return "ssh " + s.user + "@" + host
	}
	return "ssh -p " + port + " " + s.user + "@" + host
}

// recordedAlgorithms compares a key that cannot match, because the refusal lists the real ones.
func recordedAlgorithms(check ssh.HostKeyCallback, host string) ([]string, error) {
	wrongKey, err := ssh.NewPublicKey(ed25519.PublicKey(make([]byte, ed25519.PublicKeySize)))
	if err != nil {
		return nil, err
	}
	var refusal *knownhosts.KeyError
	if !errors.As(check(host, &net.TCPAddr{}, wrongKey), &refusal) {
		return nil, errChangedKey
	}
	var algorithms []string
	for _, known := range refusal.Want {
		if known.Key.Type() == ssh.KeyAlgoRSA {
			algorithms = append(algorithms, ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256)
			continue
		}
		algorithms = append(algorithms, known.Key.Type())
	}
	return algorithms, nil
}

func fileSigners(sshFolder string) (signers []ssh.Signer, isLocked bool) {
	for _, name := range keyFiles {
		content, err := os.ReadFile(filepath.Join(sshFolder, name))
		if err != nil {
			continue
		}
		signer, err := ssh.ParsePrivateKey(content)
		var needsPassphrase *ssh.PassphraseMissingError
		if errors.As(err, &needsPassphrase) {
			isLocked = true
		}
		if err == nil {
			signers = append(signers, signer)
		}
	}
	return signers, isLocked
}

// agentSigners returns the keys the user unlocked with ssh-add. Having no agent is normal.
func agentSigners() ([]ssh.Signer, func()) {
	conn, err := dialAgent()
	if err != nil {
		return nil, func() {}
	}
	signers, err := agent.NewClient(conn).Signers()
	if err != nil {
		conn.Close()
		return nil, func() {}
	}
	return signers, func() { conn.Close() }
}

func explain(err error) error {
	var keyError *knownhosts.KeyError
	switch {
	case errors.As(err, &keyError):
		return errChangedKey
	case strings.Contains(err.Error(), "unable to authenticate"):
		return errKeyRefused
	default:
		return fmt.Errorf("the SSH connection failed: %w", err)
	}
}
