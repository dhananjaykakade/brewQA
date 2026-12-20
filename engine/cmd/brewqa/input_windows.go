package main

// Windows supplies the input channel when the assistant starts the local checker.

import "os"

// mcpInput uses the input stream already connected to the host. A request from an assistant
// arrives there without opening a network port.
func mcpInput() (*os.File, error) { return os.Stdin, nil }
