package browser

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
)

var errProtocol = errors.New("BROWSER_PROTOCOL")

type params map[string]any // Named CDP parameters, encoded as JSON only at the transport boundary.

type message struct {
	ID      int             `json:"id"`
	Session string          `json:"sessionId"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Result  json.RawMessage `json:"result"`
	Error   json.RawMessage `json:"error"`
}

type client struct {
	ctx     context.Context
	out     io.Writer
	in      *bufio.Scanner
	session string
	id      int
	events  int
	onEvent func(message) error
}

func newClient(ctx context.Context, out io.Writer, in io.Reader) *client {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 8192), 1<<20)
	scanner.Split(func(data []byte, eof bool) (int, []byte, error) {
		if i := bytes.IndexByte(data, 0); i >= 0 {
			return i + 1, data[:i], nil
		}
		if eof && len(data) > 0 {
			return 0, nil, io.ErrUnexpectedEOF
		}
		return 0, nil, nil
	})
	return &client{ctx: ctx, out: out, in: scanner}
}

func (c *client) send(method string, fields params) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	c.id++
	m := params{"id": c.id, "method": method}
	if fields != nil {
		m["params"] = fields
	}
	if c.session != "" {
		m["sessionId"] = c.session
	}
	data, err := json.Marshal(m)
	if err != nil {
		return errProtocol
	}
	if n, err := c.out.Write(append(data, 0)); err != nil || n != len(data)+1 {
		return errProtocol
	}
	return nil
}

// Serialize commands, but service paused requests while waiting for a reply.
// Event payloads and raw protocol errors must never reach a report.
func (c *client) next() (message, error) {
	var m message
	if err := c.ctx.Err(); err != nil {
		return m, err
	}
	c.events++
	if c.events > 4096 || !c.in.Scan() || json.Unmarshal(c.in.Bytes(), &m) != nil || m.Error != nil {
		return m, errProtocol
	}
	if m.Method != "" && c.session != "" && m.Session == c.session && c.onEvent != nil {
		return m, c.onEvent(m)
	}
	return m, nil
}

func (c *client) call(method string, fields params, reply any) error {
	if err := c.send(method, fields); err != nil {
		return err
	}
	id := c.id
	for {
		m, err := c.next()
		if err != nil {
			return err
		}
		if m.ID != id {
			continue
		}
		if reply != nil && json.Unmarshal(m.Result, reply) != nil {
			return errProtocol
		}
		return nil
	}
}
