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
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/getsentry/sentry-go"
)

// 외부 전송 없이 테스트 전용 Hub에서 이벤트를 수집한다.
func testHub(t *testing.T) (*sentry.MockTransport, *[]error) {
	t.Helper()
	transport := new(sentry.MockTransport)
	var originals []error
	client, err := sentry.NewClient(sentry.ClientOptions{
		Dsn: "https://test@example.invalid/1", Transport: transport,
		BeforeSend: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
			originals = append(originals, hint.OriginalException)
			return event
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	connected, e, w, i := sentryConnect, sentryError, sentryWarn, sentryInfo
	t.Cleanup(func() {
		sentryConnect, sentryError, sentryWarn, sentryInfo = connected, e, w, i
		client.Close()
	})
	hub := sentry.NewHub(client, sentry.NewScope())
	sentryConnect, sentryError, sentryWarn, sentryInfo = true, hub, hub, hub
	return transport, &originals
}

type safeNil struct{}

func (*safeNil) Error() string { return "nil-safe" }

type unsafeNil struct{ msg string }

func (e *unsafeNil) Error() string { return e.msg }

func TestSentryFormat(t *testing.T) {
	transport, orig := testHub(t)
	first := errors.New("first")
	last := errors.Join(fmt.Errorf("wrapped: %w", first), errors.New("last"))
	var typed *safeNil
	Error("first=%w last=%v", first, last)
	Warn("warn=%v", first)
	Info("info=%w", typed)
	Info("general=%w id=%d", first, 10)
	Debug("debug=%v", first)
	Trace("trace=%v", first)
	sentryWarn = nil
	Warn("no-hub=%s", first)
	sentryConnect = false
	Error("disabled=%v", first)
	events := transport.Events()
	if len(events) != 4 || len(*orig) != 4 {
		t.Fatalf("events %d, hints %d", len(events), len(*orig))
	}
	for i, want := range []error{last, first, typed, nil} {
		if (*orig)[i] != want || (len(events[i].Exception) > 0) != (want != nil) {
			t.Errorf("event %d: wrong object or route", i)
		}
	}
	if events[3].Message != "general=first id=10" {
		t.Error(events[3].Message)
	}
}

func TestSentryUnsafeNilIsolated(t *testing.T) {
	if os.Getenv("FATIMA_TEST_NIL") == "1" {
		testHub(t)
		var e *unsafeNil
		Error("unsafe=%v", e)
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestSentryUnsafeNilIsolated$")
	cmd.Env = append(os.Environ(), "FATIMA_TEST_NIL=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		if !strings.Contains(string(out), "panic:") || !strings.Contains(string(out), "sentry-go") || !strings.Contains(string(out), "unsafeNil") {
			t.Fatalf("%v: %s", err, out)
		}
		t.Log("isolated known sentry-go panic on nil receiver")
	}
}
