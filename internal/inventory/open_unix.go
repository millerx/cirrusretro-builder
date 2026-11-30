//go:build unix

package inventory

import "syscall"

// Avoid waiting on a FIFO if a source changes type after directory enumeration.
const sourceOpenFlags = syscall.O_NONBLOCK | syscall.O_NOFOLLOW
