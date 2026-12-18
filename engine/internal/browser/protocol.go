package browser

// A browser can ask for an image while BrewQA is waiting for a command to finish. This code
// keeps both conversations moving and matches replies to their requests.
// See https://chromedevtools.github.io/devtools-protocol/

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
)

// errProtocol is the safe result for an unreadable or inconsistent browser reply. The original
// message stays private.
var errProtocol = errors.New("BROWSER_PROTOCOL")

// params holds named settings for a fixed browser command. An example is the width and height
// of a screenshot.
type params map[string]any // Named CDP parameters, encoded as JSON only at the transport boundary.

// message represents one browser reply or event. A reply carries the number of the command it
// answers.
type message struct {
	ID      int             `json:"id"`
	Session string          `json:"sessionId"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Result  json.RawMessage `json:"result"`
	Error   json.RawMessage `json:"error"`
}

// client keeps track of the connection, active page and outstanding commands for one owned
// browser.
type client struct {
	ctx          context.Context
	browserPID   int
	out          io.Writer
	in           *bufio.Scanner
	session      string
	id           int
	events       int
	screenshotID int
	onEvent      func(message) error
}

// newClient opens the reader and writer for one run with a bounded reply size. A requested
// image can be larger than an ordinary event.
func newClient(ctx context.Context, out io.Writer, in io.Reader) *client {
	scanner := bufio.NewScanner(in)
	// The only larger response permitted below is the requested base64 PNG.
	scanner.Buffer(make([]byte, 8192), 8<<20)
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

// send numbers an outgoing command and sends it on the private channel. Browser-wide questions
// such as the version need no page selection.
func (c *client) send(method string, fields params) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	c.id++
	m := params{"id": c.id, "method": method}
	if fields != nil {
		m["params"] = fields
	}
	// Process metadata belongs to the browser target. Keep the page session
	// active for any events that arrive while waiting for these replies.
	if c.session != "" && method != "Browser.getVersion" && method != "SystemInfo.getProcessInfo" {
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

// next reads a single bounded message and handles any incoming page event. An image request can
// be answered while a page is loading.
// Serialize commands, but service paused requests while waiting for a reply.
// Event payloads and raw protocol errors must never reach a report.
func (c *client) next() (message, error) {
	var m message
	if err := c.ctx.Err(); err != nil {
		return m, err
	}
	c.events++
	if c.events > 4096 || !c.in.Scan() || (len(c.in.Bytes()) > 1<<20 && c.screenshotID == 0) || json.Unmarshal(c.in.Bytes(), &m) != nil || m.Error != nil || (len(c.in.Bytes()) > 1<<20 && m.ID != c.screenshotID) {
		return m, errProtocol
	}
	if m.Method != "" && c.session != "" && m.Session == c.session && c.onEvent != nil {
		return m, c.onEvent(m)
	}
	return m, nil
}

// call waits for the reply with the matching command number. An unrelated event cannot count as
// proof that a click succeeded.
func (c *client) call(method string, fields params, reply any) error {
	if err := c.send(method, fields); err != nil {
		return err
	}
	id := c.id
	if method == "Page.captureScreenshot" {
		c.screenshotID = id
		defer func() { c.screenshotID = 0 }()
	}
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
