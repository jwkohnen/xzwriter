//go:build linux || darwin

/*
 * Copyright (c) 2024 Johannes Kohnen <jwkohnen-github@ko-sys.com>
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package xzwriter

import (
	"runtime"
	"syscall"
	"time"
)

const (
	kibi = 1 << 10
)

// Usage returns the resource usage of the xz subprocess. ok is false before
// Close has reaped the process or if the platform does not report rusage.
func (xz *XZWriter) Usage() (Usage, bool) {
	if xz.cmd.ProcessState == nil {
		return Usage{}, false
	}

	ru, ok := xz.cmd.ProcessState.SysUsage().(*syscall.Rusage)
	if !ok {
		return Usage{}, false
	}

	return Usage{
		MaxRSSBytes: maxRSSBytes(ru.Maxrss),
		UserTime:    timevalDuration(ru.Utime),
		SystemTime:  timevalDuration(ru.Stime),
	}, true
}

// maxRSSBytes converts ru_maxrss to bytes. Linux (and Android) report KiB;
// Darwin reports bytes.
func maxRSSBytes(maxrss int64) uint64 {
	if runtime.GOOS == "linux" || runtime.GOOS == "android" {
		return uint64(maxrss) * kibi
	}

	return uint64(maxrss)
}

func timevalDuration(tv syscall.Timeval) time.Duration {
	return time.Duration(tv.Sec)*time.Second + time.Duration(tv.Usec)*time.Microsecond
}
