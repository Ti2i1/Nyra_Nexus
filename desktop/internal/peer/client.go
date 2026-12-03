// Package peer owns the native core child and its pipe endpoints.
package peer

import (
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"sync"
	"time"

	"nyra-nexus/desktop/internal/core"
	"nyra-nexus/desktop/internal/wire"
)

type Client struct {
	mu      sync.Mutex
	command *exec.Cmd
	input   io.WriteCloser
	output  *wire.Reader
	nextID  uint64
}

func Start(command *exec.Cmd) (*Client, core.Health, error) {
	hideConsole(command)
	input, err := command.StdinPipe()
	if err != nil {
		return nil, core.Health{}, err
	}
	output, err := command.StdoutPipe()
	if err != nil {
		input.Close()
		return nil, core.Health{}, err
	}
	if err := command.Start(); err != nil {
		input.Close()
		output.Close()
		return nil, core.Health{}, err
	}
	client := &Client{command: command, input: input, output: wire.NewReader(output)}
	var health core.Health
	if err := client.Call("engine.hello", nil, &health); err != nil {
		client.Close()
		return nil, core.Health{}, err
	}
	return client, health, nil
}

func (c *Client) Call(method string, params, result any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.command == nil {
		return errors.New("the core is disconnected")
	}
	payload, err := json.Marshal(params)
	if err != nil {
		return err
	}
	c.nextID++
	request := wire.Request{Version: wire.Version, ID: c.nextID, Method: method, Params: payload}
	type exchange struct {
		response wire.Response
		err      error
	}
	received := make(chan exchange, 1)
	go func() {
		var reply wire.Response
		err := wire.Write(c.input, request)
		if err == nil {
			err = c.output.Read(&reply)
		}
		received <- exchange{reply, err}
	}()
	timeout := 10 * time.Second
	// Explicit Codex discovery can perform two bounded login status probes.
	// Do not kill the core while its legitimate authentication check is running.
	if method == "providers.discover" {
		timeout = 40 * time.Second
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-timer.C:
		c.close(true)
		<-received
		return errors.New("the core timed out and disconnected")
	case message := <-received:
		reply := message.response
		if message.err != nil || reply.Version != wire.Version || reply.ID != request.ID {
			c.close(true)
			return errors.New("the core connection was lost or incompatible")
		}
		if reply.Error != "" {
			return errors.New(reply.Error)
		}
		return wire.Decode(reply.Result, result)
	}
}

func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.close(false)
}

func (c *Client) close(force bool) {
	if c.command == nil {
		return
	}
	c.input.Close()
	cmd := c.command
	c.command = nil
	if force {
		cmd.Process.Kill()
	}
	done := make(chan struct{})
	go func() {
		cmd.Wait()
		close(done)
	}()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
		cmd.Process.Kill()
		<-done
	}
}
