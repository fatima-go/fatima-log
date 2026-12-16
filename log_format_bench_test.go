/*
 * Copyright 2023 github.com/fatima-go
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

package log

import (
	"errors"
	"os"
	"testing"
)

// 접두사와 Trace 조립 비용을 측정한다. 스택 수집과 파일 쓰기는 제외한다.
func BenchmarkPublish(b *testing.B) {
	err := errors.New("connection refused")
	for _, tc := range []struct {
		name string
		args []any
	}{
		{"General", []any{"id=%d status=%s", 10, "ok"}},
		{"GeneralWithW", []any{"worker=%d flow=%s id=%d", 10, "ok", 20}},
		{"GeneralWithWManyArgs", []any{"worker=%d flow=%s id=%d a=%d b=%d c=%d d=%d e=%d", 10, "ok", 20, 1, 2, 3, 4, 5}},
		{"GeneralWithError", []any{"worker=%d err=%v id=%d", 10, err, 20}},
		{"GeneralWithWrap", []any{"worker=%d err=%w id=%d", 10, err, 20}},
		{"TraceManyArgs", []any{"a=%d b=%d c=%d d=%d", 1, 2, 3, 4, err}},
		{"TraceOnly", []any{"failed", err}},
		{"TraceArgs", []any{"id=%d", 10, err}},
		{"Inline", []any{"failed: %v", err}},
		{"Wrap", []any{"failed: %w", err}},
		{"Indexed", []any{"%[1]*.[2]*[3]s", 3, 3, err}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			site := &callSite{source: "service.go:42"}
			var event LogEvent = newGeneralLogEvent(site)
			if e, ok := tc.args[len(tc.args)-1].(error); ok {
				event = newErrorTraceLogEvent(site, e)
			}
			event.setArgs(tc.args...)
			event.setLevel(LOG_ERROR)
			for b.Loop() {
				event.publish()
			}
		})
	}
}

func BenchmarkDisabled(b *testing.B) {
	old := GetLevel()
	defer SetLevel(old)
	SetLevel(LOG_NONE)
	err := errors.New("disabled")
	for b.Loop() {
		Error("failed: %v", err)
	}
}

func BenchmarkFileIO(b *testing.B) {
	f, err := os.CreateTemp(b.TempDir(), "log")
	if err != nil {
		b.Fatal(err)
	}
	defer f.Close()
	line := []byte("2026-12-16 12:34:56.123 ERROR [service.go:42] failed: connection refused\n")
	for b.Loop() {
		if _, err := f.WriteAt(line, 0); err != nil {
			b.Fatal(err)
		}
	}
}
