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
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	log "github.com/fatima-go/fatima-log"
)

type nilError struct{ msg string }

func (e *nilError) Error() string { return e.msg }

type numberedError int

func (numberedError) Error() string { return "numbered" }

type maskedError struct{ private string }

func (*maskedError) Error() string { return "masked" }

func TestLogFormat(t *testing.T) {
	e := errors.New("connection refused")
	e2 := errors.New("timeout")
	wrapped := fmt.Errorf("open: %w", e)
	joined := errors.Join(e, e2)
	var typed *nilError
	type Msg string
	args := func(values ...any) []any { return values }
	cases := []struct {
		in   []any
		want string
	}{
		{args(e), fmt.Sprintf("(%T) :: %s", e, e)},
		{args("failed", e), "failed"},
		{args("failed: %v", e), "failed: connection refused"},
		{args("failed: %s", e), "failed: connection refused"},
		{args("failed: %w", e), "failed: connection refused"},
		{args("id=%d", 10, e), "id=10"},
		{args("id=%d err=%v", 10, e), "id=10 err=connection refused"},
		{args("id=%d err=%s", 10, e), "id=10 err=connection refused"},
		{args("err=%v id=%d", e, 10), "err=connection refused id=10"},
		{args("err=%w id=%d", e, 10), "err=connection refused id=10"},
		{args("failed: %v", e.Error()), "failed: connection refused"},
		{args("failed"), "failed"},
		{args("failed: %v", nil), "failed: <nil>"},
		{args("first=%v last=%v", e, e2), "first=connection refused last=timeout"},
		{args("first=%v", e, e2), "first=connection refused"},
		{args("100%% failed: %v", e), "100% failed: connection refused"},
		{args("%%w id=%d", 10, e), "%w id=10"},
		{args("%[2]v id=%[1]d", 10, e), "connection refused id=10"},
		{args("%[1]d %[1]d", 10, e), "10 10"},
		{args("%*s err=%v", 3, "abc", e), "abc err=connection refused"},
		{args("%.*f err=%v", 2, 1.25, e), "1.25 err=connection refused"},
		{args("%[1]*.[2]*[3]s", 3, 3, e), "con"},
		{args("err=%v next=%v", e), "err=connection refused next=%!v(MISSING)"},
		{args("err=%v", wrapped), "err=open: connection refused"},
		{args("failed: %v", typed), "failed: <nil>"},
		{args("%[2]v", e), "%!v(BADINDEX)"},
		{args("%[0]v", e), "%!v(BADINDEX)"},
		{args("%w", "text"), "%!w(string=text)"},
		{args("%w"), "%!w(MISSING)"},
		{args("%*s", e), "%!(BADWIDTH)%!s(MISSING)"},
		{args("%.*s", e), "%!(BADPREC)%!s(MISSING)"},
		{args("failed", nil), "failed%!(EXTRA <nil>)"},
		{args("failed: %w", nil), "failed: %!w(<nil>)"},
		{args("%s", "url=/a%20success", e), "url=/a%20success"},
		{args("%s", "100% failed", e), "100% failed"},
		{args("%s", "%!v(MISSING)", e), "%!v(MISSING)"},
		{args(Msg("failed: %v"), e), fmt.Sprintf("(%T) :: %s", e, e)},
		{args(42), "42"},
		{args("%[1]w %[1]w", e), "connection refused connection refused"},
		{args("%[2]w %v", 0, e, e2), "connection refused timeout"},
		{args("%[1]w", e, e2), "connection refused"},
		{args("joined=%w", joined), "joined=" + joined.Error()},
	}
	check := func(in []any, want string) {
		t.Helper()
		before, err := os.Stat(logFilePath)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		log.Error(in...)
		data, err := os.ReadFile(logFilePath)
		if err != nil {
			t.Fatal(err)
		}
		if before != nil {
			data = data[before.Size():]
		}
		_, got, ok := strings.Cut(string(data), "] ")
		if !ok || !strings.Contains(string(data), " ERROR ") {
			t.Fatalf("missing prefix: %s", data)
		}
		origin, trace := in[len(in)-1].(error)
		wantTraces := 0
		if trace {
			wantTraces = 1
			if _, str := in[0].(string); str {
				want += fmt.Sprintf("\n\t(%T) :: %s", origin, origin)
			}
			want += "\n\tTRACE <<<"
			got, _, _ = strings.Cut(got, "\n\t[")
		} else {
			got = strings.TrimSuffix(got, "\n")
		}
		if got != want || strings.Count(string(data), "TRACE <<<") != wantTraces {
			t.Errorf("format %q: got %q want %q", fmt.Sprint(in[0]), got, want)
		}
	}
	for _, tc := range cases {
		check(tc.in, tc.want)
	}
	for _, format := range []string{"%[9]1.[]", "%[2]1.[]", "%[][1]T"} {
		check(args(format, e), fmt.Sprintf(format, e))
	}
	check(args("%[]", e), "%[]")
	check(args("worker=%d flow=%s", 1, "ok"), "worker=1 flow=ok")
	check(args("worker=%d err=%w id=%d", 1, e, 2), "worker=1 err=connection refused id=2")
	secret := &maskedError{"hidden-field"}
	check(args("%d", numberedError(5)), "%d")
	mixed := "%[1]v 50%[1]로"
	check(args(mixed, secret), fmt.Sprintf(mixed, secret))
	check(args("%#w", secret), fmt.Sprintf("%#v", secret))
	check(args("%d % w", 1, e), "1 %!w(MISSING)")
	check(args("%[2]w %w", 1, e), "connection refused %!w(MISSING)")
	for _, s := range []string{"100%", "100%%", "%%v", "%%w", "100% failed", "성공률 50%로 하락", "100%, 실패", "url=/a%20b", "100% success", "%d", "%p", "% f", "% v", "% s", "% q", "% T", "% w", "%5", "%[1]", "usage 90%[disk]", "%5%"} {
		check(args(s, secret), s)
	}
	for _, s := range []string{"%T", "%#v", "%+v", "%20s", "%.5s", "%x", "%X", "% x", "% X", "%q", "%[1]v 50%[1]로"} {
		check(args(s, e), fmt.Sprintf(s, e))
	}
	check(args("%+w", e), fmt.Sprintf("%+v", e))
}
