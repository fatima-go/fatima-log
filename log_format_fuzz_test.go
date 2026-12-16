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
	"strings"
	"testing"
)

func FuzzLogFormat(f *testing.F) {
	for _, seed := range []string{"%[1]*.[2]*[3]s", "%[3]w", "%%w%w", "%[2]v %v", "% T", "%[0]w", "50%로", "%*s", "%[3]2w", "%[1]", "%x", "%[3]w%[1]d",
		"%[9]1.[]", "%[]", "%[0]v", "100% success", "/a%20b", "% w", "% x", "성공률 50%로 하락", "worker=%d err=%w"} {
		f.Add(seed)
	}
	err := errors.New("failed")
	args := []any{6, 2, err}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 128 {
			return
		}
		// 임의 입력을 fmt에 넘기기 전에 연속된 숫자의 길이를 제한한다.
		digits := 0
		for _, r := range input {
			if r >= '0' && r <= '9' {
				digits++
			} else {
				digits = 0
			}
			if digits > 2 {
				return
			}
		}
		// 실제 입력 자체와 오류 하나만 있는 경로를 모두 실행한다.
		formatMessage(input, args, true)
		checkSingleError(t, input, err)
		// 오류가 중간 인자일 때는 %w만 %v와 동일하게 출력해야 한다.
		literal := strings.ReplaceAll(input, "%", "%%")
		general := literal + " %[1]w %[2]d"
		if got, want := formatMessage(general, []any{err, 6}, false), input+" failed 6"; got != want {
			t.Fatalf("middle error %q: got %q want %q", general, got, want)
		}

		// 오류 인자가 없는 일반 로그는 잘못된 입력에서도 fmt와 결과가 같아야 한다.
		plain := []any{6, 2, "failed"}
		if got, want := formatMessage(input, plain, false), fmt.Sprintf(input, plain...); got != want {
			t.Fatalf("general %q != %q", got, want)
		}

		// 명시적으로 인자를 지정한 조각을 조합해 기대값을 독립적으로 구성한다.
		// [2] 다음에 순차 인자를 두어 인자 번호의 진행도 확인한다.
		parts := []struct {
			in, out  string
			includes bool
		}{
			{"%%w", "%%w", false}, {"%[1]d", "%[1]d", false}, {"%[2]d", "%[2]d", false},
			{"%[1]*.[2]*[3]s", "%[1]*.[2]*[3]s", true}, {"%[2]d %w", "%[2]d %v", true},
			{"%[3]T", "%[3]T", true}, {"%+[3]w", "%+[3]v", true}, {"% [3]s", "% [3]s", false},
			{"%[3]*[1]d", "%[3]*[1]d", true}, {"%[4]w", "%[4]w", false}, {"%[3]p", "%[3]p", false},
		}
		var in, out strings.Builder
		include := false
		for i := 0; i < len(input) && i < 16; i++ {
			p := parts[int(input[i])%len(parts)]
			in.WriteString(p.in)
			out.WriteString(p.out)
			include = include || p.includes
		}
		n := 2
		if include {
			n++
		}
		if got, want := formatMessage(in.String(), args, true), fmt.Sprintf(out.String(), args[:n]...); got != want {
			t.Fatalf("%q: got %q want %q", in.String(), got, want)
		}
	})
}

// 입력에서 허용된 동사의 유무를 판정하는 대신, 원문 보존 여부가
// 미리 정해진 형태로 입력을 조합해 실제 결과를 비교한다.
func checkSingleError(t *testing.T, input string, err error) {
	t.Helper()
	args := []any{err}
	got := formatMessage(input, args, true)
	// %w가 없으면 가능한 결과는 원문 또는 Go의 포맷 결과다.
	// 잘못된 숫자 인덱스 진단은 오류 인자를 제외한 결과일 수도 있다.
	if !strings.Contains(input, "w") && got != input && got != fmt.Sprintf(input, err) && got != fmt.Sprintf(input, []any{}...) {
		t.Fatalf("unexpected rendering of %q: %q", input, got)
	}

	// 임의의 문자열 안에 있는 %를 이스케이프한다. 마지막 오류만
	// Trace 전용일 때는 %%까지 원문 그대로 남아야 한다.
	literal := strings.ReplaceAll(input, "%", "%%")
	endings := []string{"%", "%%w", "% s", "% v", "% q", "% T", "% w", "%20b", "%로", "%,", "%[]", "%[1]", "%5%"}
	raw := literal + " " + endings[len(input)%len(endings)]
	if got := formatMessage(raw, args, true); got != raw {
		t.Fatalf("literal %q became %q", raw, got)
	}

	// 같은 문자열에 값 동사나 잘못된 숫자 인덱스가 있으면 fmt로 진단과 출력까지 대조한다.
	formats := []string{"%+v", "%[1]s", "% x", "% X", "%T", "%[2]v", "%[0]s", "%[9]1.[]", "%.*s", "%*s", "%[1]w", "%+w"}
	verb := formats[len(input)%len(formats)]
	format := literal + " " + verb
	want := fmt.Sprintf(literal+" "+strings.ReplaceAll(verb, "w", "v"), err)
	if got := formatMessage(format, args, true); got != want {
		t.Fatalf("single error %q: got %q want %q", format, got, want)
	}
}
