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

package log_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	log "github.com/fatima-go/fatima-log"
	"github.com/fatima-go/fatima-log/internal/calltest"
)

type recordingError struct{ verbs string }

func (e *recordingError) Error() string { return "recorded" }
func (e *recordingError) Format(f fmt.State, v rune) {
	e.verbs += string(v)
	fmt.Fprint(f, "recorded")
}

func TestFormatCalls(t *testing.T) {
	e := new(recordingError)
	in := []any{"%w", e}
	log.Error(in...)
	if e.verbs != "vs" || in[0] != "%w" || in[1] != e {
		t.Fatalf("verbs %q args %#v", e.verbs, in)
	}
	log.Error(in...)
	if e.verbs != "vsvs" {
		t.Fatalf("unexpected verbs %q", e.verbs)
	}
	old := log.GetLevel()
	defer log.SetLevel(old)
	log.SetLevel(log.LOG_NONE)
	log.Error(in...)
	log.NewCustomLogger("info").Printf("%v", e)
	if e.verbs != "vsvs" {
		t.Fatal("disabled formatter ran")
	}
}

// 헬퍼 바깥에서 실제 로그를 호출한 줄을 반환한다.
//
//go:noinline
func emitFormattedHelper(custom bool, marker string) int {
	e := errors.New("offline")
	if custom {
		logger := log.NewCustomLogger("warn")
		line := nextLine()
		calltest.ViaLogger(func() { logger.Printf(marker+"=%v", e) })
		return line
	}
	line := nextLine()
	calltest.Trace{}.Fail(marker+"=%v", e)
	return line
}

func TestFormattedHelper(t *testing.T) {
	resetState(t)
	calltest.Register()
	check := func(marker, file, function string, line, caller int) {
		t.Helper()
		marker += "=offline"
		assertSource(t, marker, file, function, line)
		lines := eventOf(t, marker)
		suffix := fmt.Sprintf("log_delivery_test.go:%d]", caller)
		if len(lines) < 4 || !strings.Contains(lines[3], "[TestFormattedHelper(), ") || !strings.HasSuffix(lines[3], suffix) {
			t.Fatalf("unexpected first trace frame for %s: %q", marker, lines)
		}
	}
	for _, custom := range []bool{false, true} {
		marker := fmt.Sprintf("helper-format-%t", custom)
		caller := nextLine()
		line := emitFormattedHelper(custom, marker)
		check(marker, "log_delivery_test", "emitFormattedHelper", line, caller)
	}
	logger := log.NewCustomLogger("warn")
	emit := func(s string) { logger.Printf(s, errors.New("offline")) }
	caller := nextLine()
	line := failFrom(emit, "custom-format=%v")
	check("custom-format", "log_callsite_test", "failFrom", line, caller)
}

// 다음 이벤트를 큐에 넣고 ShowMethod를 바꾸는 동안 출력을 멈춘다.
type gate struct{ release chan struct{} }

func (g gate) String() string { <-g.release; return "ready" }

func TestAsyncFormat(t *testing.T) {
	if os.Getenv("FATIMA_TEST_ASYNC") != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestAsyncFormat$")
		cmd.Env = append(os.Environ(), "FATIMA_TEST_ASYNC=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, output)
		}
		return
	}
	e := errors.New("offline")
	g := gate{make(chan struct{})}
	log.Info("start=%s", g)
	log.SetLevel(log.LOG_INFO)
	log.Debug("blocked=%v", e)
	log.Info("general=%w id=%d", e, 1)
	args := []any{"async=%w", e}
	log.Error(args...)
	log.NewCustomLogger("warn").Printf("custom=%v", e)
	log.SetShowMethod(false)
	close(g.release)
	log.Info("finished")
	deadline := time.Now().Add(5 * time.Second)
	var data []byte
	for time.Now().Before(deadline) {
		data, _ = os.ReadFile(logFilePath)
		if strings.HasSuffix(string(data), "] finished\n") {
			break
		}
		time.Sleep(time.Millisecond)
	}
	out := string(data)
	if strings.Contains(out, "blocked") || strings.Count(out, "TRACE <<<") != 2 {
		t.Fatalf("unexpected events: %s", out)
	}
	for _, part := range []string{"start=ready", "general=offline id=1", "TestAsyncFormat():", "] async=offline\n\t(*errors.errorString) :: offline\n\tTRACE <<<\n\t[", "] custom=offline\n\t(*errors.errorString) :: offline\n\tTRACE <<<\n\t[", "] finished\n"} {
		var ok bool
		_, out, ok = strings.Cut(out, part)
		if !ok {
			t.Fatalf("missing %q: %s", part, data)
		}
	}
	if args[0] != "async=%w" || args[1] != e {
		t.Fatal("mutated caller args")
	}
}

func TestFormatLevels(t *testing.T) {
	for _, tc := range []struct {
		level string
		emit  func(...any)
	}{
		{"WARN", log.Warn}, {"INFO", log.Info}, {"DEBUG", log.Debug}, {"TRACE", log.Trace},
	} {
		marker := "level-" + tc.level
		tc.emit(marker+" failed: %v", errors.New("connection refused"))
		lines := eventOf(t, marker+" failed: connection refused")
		if len(lines) < 4 || !strings.Contains(lines[0], " "+tc.level+" ") || !strings.Contains(lines[2], "TRACE <<<") {
			t.Fatalf("level %s: %q", tc.level, lines)
		}
	}
	log.NewCustomLogger("warn").Printf("custom-id=%d err=%v", 10, errors.New("connection refused"))
	lines := eventOf(t, "custom-id=10 err=connection refused")
	if len(lines) < 4 || !strings.Contains(lines[2], "TRACE <<<") {
		t.Fatal(lines)
	}
}

func TestFormatSnapshot(t *testing.T) {
	resetState(t)
	e := errors.New("offline")
	log.Error()
	log.Warn("snapshot-plain", e)
	log.Error("snapshot-id=%d", 10, e)
	log.Info("snapshot-general=%v id=%d", e, 10)
	for _, tc := range []struct {
		marker, level string
		trace         bool
	}{
		{"snapshot-plain", "WARN", true}, {"snapshot-id=10", "ERROR", true}, {"snapshot-general=offline id=10", "INFO", false},
	} {
		lines := eventOf(t, tc.marker)
		if !strings.Contains(lines[0], " "+tc.level+" ") || !strings.Contains(lines[0], "TestFormatSnapshot():") || !strings.HasSuffix(lines[0], "] "+tc.marker) {
			t.Fatal(lines[0])
		}
		if tc.trace && (len(lines) < 4 || lines[1] != "\t(*errors.errorString) :: offline" || lines[2] != "\tTRACE <<<" || !strings.Contains(lines[3], "[tRunner(), ")) {
			t.Fatalf("bad trace %q", lines)
		}
		if !tc.trace && len(lines) > 1 && strings.HasPrefix(lines[1], "\t") {
			t.Fatalf("unexpected trace %q", lines)
		}
	}
}
