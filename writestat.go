// Copyright 2026 The TCell Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use file except in compliance with the License.
// You may obtain a copy of the license at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package tcell

// This file is the fork's measurement hook, not a feature. When TCELL_WRITE_LOG names a file, every
// Write made at the final Tty boundary is recorded as "<unix-ns> <bytes-written> <bytes-offered>".
// The PTY parent's read_chunks cannot stand in for this: a parent read is a coalesced kernel view,
// while the frame's own write count and byte count are what a terminal actually receives. It is off
// unless the environment names a file, so a normal build pays one nil check per write.

import (
	"os"
	"strconv"
	"sync"
	"time"
)

var ttyWriteLog struct {
	sync.Mutex
	f *os.File
}

func init() {
	if path := os.Getenv("TCELL_WRITE_LOG"); path != "" {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err == nil {
			ttyWriteLog.f = f
		}
	}
}

// observedTty records the writes made by the frame writer without changing what is written.
type observedTty struct {
	Tty
}

func (o *observedTty) Write(b []byte) (int, error) {
	n, err := o.Tty.Write(b)
	if ttyWriteLog.f != nil {
		line := make([]byte, 0, 48)
		line = strconv.AppendInt(line, time.Now().UnixNano(), 10)
		line = append(line, ' ')
		line = strconv.AppendInt(line, int64(n), 10)
		line = append(line, ' ')
		line = strconv.AppendInt(line, int64(len(b)), 10)
		line = append(line, '\n')
		ttyWriteLog.Lock()
		_, _ = ttyWriteLog.f.Write(line)
		ttyWriteLog.Unlock()
	}
	return n, err
}

// observeTty wraps a Tty when a write log was asked for. It is idempotent, so a second Init does not
// count the same write twice.
func observeTty(t Tty) Tty {
	if t == nil || ttyWriteLog.f == nil {
		return t
	}
	if _, ok := t.(*observedTty); ok {
		return t
	}
	return &observedTty{Tty: t}
}
