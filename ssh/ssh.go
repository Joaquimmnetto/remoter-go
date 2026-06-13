package ssh

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

type SSHConnection struct {
	user   string
	target string
	client *ssh.Client
}

func SSHAuthKeyFile(keyPath string) (ssh.AuthMethod, error) {
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("error reading key file:\n\t %w", err)
	}
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("error parsing key:\n\t %w", err)
	}
	return ssh.PublicKeys(signer), nil
}

func SSHAuthAgent(socket string) (ssh.AuthMethod, error) {
	agentConn, err := net.Dial("unix", socket)
	if err != nil {
		return nil, fmt.Errorf("error connecting to SSH agent:\n\t %w", err)
	}
	sshAgent := agent.NewClient(agentConn)
	return ssh.PublicKeysCallback(sshAgent.Signers), nil
}

func NewSSHConnection(user, target string, tcpTimeout time.Duration, auth ...ssh.AuthMethod) (*SSHConnection, error) {
	ssh.InsecureIgnoreHostKey()
	//hostKeyCallback, err := knownhosts.New(
	//	os.ExpandEnv("$HOME/.ssh/known_hosts"),
	//)
	config := &ssh.ClientConfig{
		User:    user,
		Auth:    auth,
		Timeout: tcpTimeout,
	}
	client, err := ssh.Dial("tcp", target, config)
	if err != nil {
		return nil, fmt.Errorf("error connecting to SSH:\n\t %w", err)
	}

	return &SSHConnection{
		user:   user,
		target: target,
		client: client,
	}, nil
}

func (ssh *SSHConnection) Close() {
	_ = ssh.client.Close()
}

func (ssh *SSHConnection) transfer(source *os.File, targetPath string) (int, error) {

}

type SSHRunResult struct {
	code int
	err  error
}

func (conn *SSHConnection) Run(command string) (code chan SSHRunResult, stdout io.Reader, stderr io.Reader, err error) {
	session, stdout, stderr, err := conn.configureSession()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("error creating ssh session:\n\t %w", err)
	}
	codeChan := make(chan SSHRunResult, 1)
	err = session.Start(command)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("error starting ssh session:\n\t %w", err)
	}
	go func() {
		if err := session.Wait(); err != nil {
			if ee, ok := errors.AsType[*ssh.ExitError](err); ok {
				codeChan <- SSHRunResult{
					code: ee.ExitStatus(),
					err:  ee,
				}
			} else {
				codeChan <- SSHRunResult{
					code: -1,
					err:  err,
				}
			}
		} else {
			codeChan <- SSHRunResult{
				code: 0,
			}
		}
	}()
	return codeChan, stdout, stderr, nil
}

func scanInto(name string, wg *sync.WaitGroup, r io.Reader, file *os.File) error {
	defer wg.Done()
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		slog.Log(context.Background(), slog.LevelDebug, "remote output", "stream", name, "line", sc.Text())
		_, err := file.WriteString(sc.Text())
		if err != nil {
			return err
		}
	}
}

func (ssh *SSHConnection) configureSession() (*ssh.Session, io.Reader, io.Reader, error) {
	s, err := ssh.client.NewSession()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("error creating ssh session: \n\t %w", err)
	}
	stdout, err := s.StdoutPipe()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("error creating stdout pipe:\n\t %w", err)
	}
	stderr, err := s.StderrPipe()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("error creating stderr pipe:\n\t %w", err)
	}
	return s, stdout, stderr, nil
}
