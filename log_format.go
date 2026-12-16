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
	"fmt"
	"strings"
	"unicode/utf8"
)

// formatMessage는 Error나 Format을 호출하지 않고 본문 인자를 고른다.
// 오류 이벤트의 마지막 인자만 Trace 전용으로 분리할 수 있다.
func formatMessage(format string, args []any, trace bool) string {
	if trace {
		scan := formatScan{text: format, count: len(args)}
		for !scan.include && scan.advance() {
			verb, arg := scan.directive()
			// "100% success" 같은 문장의 공백과 s를 오류 지정자로 오인하지 않도록 한다.
			if arg == len(args)-1 && (verb == 'x' || verb == 'X' || (!scan.space && strings.ContainsRune("vsqTw", verb))) {
				scan.include = true
			}
		}
		if !scan.include {
			args = args[:len(args)-1]
			if len(args) == 0 && !scan.badIndex {
				return format
			}
		}
	}
	// 첫 % 앞의 w(예: worker)는 출력 동사가 될 수 없다.
	if i := strings.IndexByte(format, '%'); i >= 0 && strings.IndexByte(format[i+1:], 'w') >= 0 && hasError(args) {
		format = logVerbs(format, args)
	}
	return fmt.Sprintf(format, args...)
}

// worker, flow 등의 문자열에 w가 있어도 오류 인자가 없으면 포맷 분석을 생략한다.
func hasError(args []any) bool {
	for _, arg := range args {
		if _, ok := arg.(error); ok {
			return true
		}
	}
	return false
}

// Trace 전용 오류를 제외하면 유효한 인덱스 범위가 달라지므로 실제 본문 인자로 %w를 해석한다.
func logVerbs(format string, args []any) string {
	scan := formatScan{text: format, count: len(args)}
	var out strings.Builder
	copied := 0
	for scan.advance() {
		verb, arg := scan.directive()
		if verb != 'w' || arg < 0 {
			continue
		}
		if _, ok := args[arg].(error); !ok {
			continue
		}
		if copied == 0 {
			out.Grow(len(format))
		}
		out.WriteString(format[copied : scan.pos-1])
		out.WriteByte('v')
		copied = scan.pos
	}
	if copied == 0 {
		return format
	}
	out.WriteString(format[copied:])
	return out.String()
}

// next는 다음 지정자가 사용할 인자의 0부터 시작하는 번호다.
// 인자 위치만 추적하고 실제 값과 포맷 오류의 출력은 fmt에 맡긴다.
type formatScan struct {
	text                    string
	count, pos, next        int
	include, badIndex       bool
	space, invalid, numeric bool
	noClosingBracket        bool
}

func (s *formatScan) advance() bool {
	offset := strings.IndexByte(s.text[s.pos:], '%')
	if offset < 0 {
		return false
	}
	s.pos += offset + 1
	return true
}

func (s *formatScan) take(c byte) bool {
	if s.pos == len(s.text) || s.text[s.pos] != c {
		return false
	}
	s.pos++
	return true
}

// 너비와 정밀도의 상한 및 초과 시 처리 방식은 fmt와 맞춘다.
func (s *formatScan) number() (int, bool) {
	start := s.pos
	n := 0
	for s.pos < len(s.text) && s.text[s.pos] >= '0' && s.text[s.pos] <= '9' {
		if n > 1_000_000 {
			s.pos = len(s.text)
			return 0, false
		}
		n = n*10 + int(s.text[s.pos]-'0')
		s.pos++
	}
	return n, s.pos > start
}

func (s *formatScan) index() bool {
	if !s.take('[') {
		return false
	}
	// fmt는 [n]을 구성할 길이가 부족하면 여는 괄호만 소비한다.
	// 끝의 []에서 남은 ]는 동사로 처리되어 앞선 인덱스 오류를 진단할 수 있다.
	if len(s.text)-s.pos < 2 {
		s.invalid = true
		return false
	}
	start := s.pos
	n, ok := s.number()
	if !ok || !s.take(']') {
		s.invalid = true
		s.pos = start
		if !s.noClosingBracket {
			if end := strings.IndexByte(s.text[start:], ']'); end >= 0 {
				s.pos += end + 1
			} else {
				// 닫는 괄호가 없으면 이후의 잘못된 인덱스에서 같은 구간을 다시 찾지 않는다.
				s.noClosingBracket = true
			}
		}
		return false
	}
	s.numeric = true
	if n < 1 || n > s.count {
		s.invalid = true
	} else {
		s.next = n - 1
	}
	return true
}

func (s *formatScan) star() bool {
	if !s.take('*') {
		return false
	}
	if s.next < s.count {
		if s.next == s.count-1 {
			s.include = true
		}
		s.next++
	}
	return true
}

// directive는 % 다음부터 읽는다. 값 인자가 없으면 음수 인덱스를 반환한다.
func (s *formatScan) directive() (rune, int) {
	s.space, s.invalid, s.numeric = false, false, false
	for s.pos < len(s.text) && strings.IndexByte("#0+- ", s.text[s.pos]) >= 0 {
		if s.text[s.pos] == ' ' {
			s.space = true
		}
		s.pos++
	}
	indexed := s.index()
	if s.star() {
		indexed = false
	} else if _, width := s.number(); indexed && width {
		s.invalid = true
	}
	if s.pos+1 < len(s.text) && s.take('.') {
		if indexed {
			s.invalid = true
		}
		indexed = s.index()
		if s.star() {
			indexed = false
		} else {
			s.number()
		}
	}
	if !indexed {
		s.index()
	}
	if s.pos >= len(s.text) {
		return 0, -1
	}
	verb, size := utf8.DecodeRuneInString(s.text[s.pos:])
	s.pos += size
	if verb == '%' {
		return verb, -1
	}
	if s.invalid {
		if s.numeric {
			s.badIndex = true
		}
		return verb, -1
	}
	if s.next >= s.count {
		return verb, -1
	}
	s.next++
	return verb, s.next - 1
}
