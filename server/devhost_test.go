package server_test

import "github.com/bolgov0zero/linager/agent"

// The agents of the end-to-end tests are Linux ones, also when the tests run on a Mac.
func init() { agent.DevLinuxHost() }
