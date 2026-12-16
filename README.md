# Golang logging library #

Package fatima-go/fatima-log implements a logging infrastructure for Go. 

```
# without ShowMethod
2017-04-19 18:09:07.616 INFO  [          t.j.e.http_server:63] Juno HttpServer Initialize()
2017-04-19 18:09:07.616 INFO  [          t.j.e.http_server:76] web guard listen : 10.0.1.2:9180
2017-04-19 18:09:07.616 INFO  [          t.j.w.web_service:67] using url seed : FCSTdnEC
2017-04-19 18:09:07.616 INFO  [          t.j.e.system_base:56] SystemBase Initialize()
2017-04-19 18:09:07.616 INFO  [         t.j.e.http_server:114] Juno HttpServer Bootup()
2017-04-19 18:09:07.616 INFO  [         t.j.e.http_server:127] called StartListening()
2017-04-19 18:09:07.616 INFO  [         t.j.e.http_server:136] start web guard listening...
2017-04-19 18:09:07.616 INFO  [         t.j.e.system_base:105] SystemBase Bootup()

# with ShowMethod
2017-04-19 18:05:37.979 INFO  [   t.j.e.http_server.Initialize():93] JupiterHttpServer Initialize()
2017-04-19 18:05:37.979 INFO  [  t.j.e.http_server.Initialize():106] web server listen : 0.0.0.0:9190
2017-04-19 18:05:37.980 DEBUG [.repo_file_user.loadXmlUserData():62] using xml : /IronForge/FATIMA_HOME/data/jupiter/user_data.xml
2017-04-19 18:05:37.980 INFO  [      t.j.e.http_server.Bootup():140] JupiterHttpServer Bootup()
2017-04-19 18:05:37.980 INFO  [j.e.http_server.StartListening():152] called JupiterHttpServer StartListening()
2017-04-19 18:05:37.980 INFO  [j.e.http_server.StartListening():161] start web server listening...
```

# Install #
```
go get github.com/fatima-go/fatima-log
```


# Example #

```
#!go

package main

import (
	"github.com/fatima-go/fatima-log"
	"time"
	"errors"
)

func main() {
	// need folder path for logging file
	logpath := "/somewhere/logs"

	// you have to create logging preference first
	// if you use empty logpath(""), then log will be written to stdout
	pref := log.NewPreference(logpath)

	// set some properties for logging
	pref.ShowMethod = true
	pref.DefaultLogLevel = log.LOG_DEBUG

	// initialize logging
	log.Initialize(pref)

	// do log
	log.Info("%s", time.Now())
	log.Debug("you can write debug messages...")
	log.Warn("logpath=%s, logpath.len=%d", logpath, len(logpath))
	createError()
}

func createError()  {
	log.Error("error catched", errors.New("sample error"))
}
```

```
# result log message of sample code

2017-04-19 18:45:01.050 INFO  [          q.queryman.main():37] 2017-04-19 18:45:01.050525314 +0900 KST
2017-04-19 18:45:01.050 DEBUG [          q.queryman.main():38] you can write debug messages...
2017-04-19 18:45:01.050 WARN  [          q.queryman.main():39] logpath=/somewhere/logs, logpath.len=29
2017-04-19 18:45:01.050 ERROR [   q.queryman.createError():47] error catched
	(*errors.errorString) :: sample error
	TRACE <<<
	[main(), queryman.queryman.go:40]
	[main(), runtime.proc.go:185]
	[goexit(), runtime.asm_amd64.s:2197]

```

## 오류 메시지와 Trace ##

마지막 인자가 `error`이면 로그 레벨과 관계없이 해당 오류의 Trace를 남긴다.
본문이 마지막 오류를 참조하면 같은 객체로 본문도 포맷한다. 이 규칙은 활성화된 모든 레벨과
`NewCustomLogger(...).Printf`에 적용된다.

```go
err := errors.New("connection refused")
log.Error("failed", err)                 // failed + Trace
log.Error("failed: %v", err)             // failed: connection refused + Trace
log.Warn("id=%d", 10, err)               // id=10 + Trace
log.Warn("id=%d err=%s", 10, err)        // id=10 err=connection refused + Trace
log.Error("err=%w id=%d", err, 10)       // err=connection refused id=10, Trace 없음
log.Error("first=%v", err, anotherErr)   // 첫 오류는 본문에, 마지막 오류는 Trace에
```

- 마지막 오류를 값으로 쓰는 동사는 `%v`, `%s`, `%q`, `%x`, `%X`, `%T`, `%w`다.
  공백 플래그는 `% x`, `% X`만 허용한다. 인덱스와 너비·정밀도용 별표도 인자 선택에 반영한다.
- 로그에서 실제 오류에 쓴 `%w`는 `%v`처럼 출력한다. `%+w`와 `%[2]w`도 지원한다.
  이는 fatima-log의 출력 규칙이며 새 오류를 만들거나 래핑하지 않는다.
- 마지막 오류만 Trace에 사용한다. 설정된 Sentry Hub가 있으면 원본 오류를 한 번 전달한다.
  본문에 오류가 있어도 기존 Trace의 오류 행은 유지한다.
- `err.Error()` 문자열이나 nil 인터페이스는 Trace를 만들지 않는다. typed nil은 오류 이벤트다.
  nil 수신자에서 패닉을 일으키는 오류는 Sentry SDK에서도 패닉을 유발할 수 있다.

### 리터럴과 동적 메시지 ###

본문 인자가 남지 않으면 잘못된 숫자 인덱스의 `BADINDEX` 진단을 제외하고 원문을 유지한다.
다른 본문 인자가 있으면 Go의 이스케이프 규칙이 적용된다.

```go
log.Error("100% success", err)    // 100% success
log.Error("%%w", err)             // %%w
log.Error("%%w id=%d", 10, err)   // %w id=10
log.Error("%s", "%v", err)        // %v
log.Error("%s", msg, err)         // 동적으로 만든 메시지는 데이터로 전달
```

URL의 `%20success`나 문장의 `% x`는 유효한 포맷으로 해석될 수 있다.
`%#v`, `%#w` 또는 `%[1]v 50%[1]로`처럼 같은 오류에 여러 동사를 쓰면
`Error()`가 감춘 내부 필드가 노출될 수 있다. `%+v`는 오류 구현에 따라 여러 줄을 출력한다.
서비스 적용 전에 동적 포맷, 민감정보, 로그 검색·알림 규칙, `go vet`의 `-printf.funcs` 설정을 확인한다.
별도 비활성화 설정은 없다. 롤백 시 적용 직전 의존성 버전(기준 버전은 `v1.1.0`)으로 복원해 재빌드·재배포한다.

# Log with STDOUT #
```go
func TestSecretDecryptNative(t *testing.T) {
	log.Initialize(log.NewPreference(""))	// stdout
	.......
}
```

# Logging Properties #

You can set logging preference. below is preference properties

name     | type   | default | remark
---------:| :----- | :----- | :-----
ShowMethod  |  bool | true | whether show method name or not
KeepingFileDays | uint16 | 90 | max days for keeping log files
SourcePrintSize | uint8 | 30 | source expression length
LogfileSizeLimitMB | uint16 | 0 | max log file size in MB (not yet supported)
MaxErrorTraceLevel | uint8 | 10 | max trace level for error
ProcessName | string | program name | running program(process) name
DefaultLogLevel | LogLevel | TRACE | default logging level
DeliveryMode | LogDeliveryMode | DELIVERY_MODE_SYNC | sync or async

## Sentry Integration ##
func SetSentryDsn(dsn string, tags map[string]string)
- dsn : sentry dsn url
- tags : sentry tags...

func SetSentryFlushSecond(second int)
- default 2 seconds

func SetSentryLogLevel(logLevel string)
- default "error"

```
// example code

m := make(map[string]string)
m["environment"] = "prod"
m["serverName"] = "event01"
m["process"] = "myprocess"
log.SetSentryDsn(dsn, m)
log.SetSentryLogLevel("warn")
log.SetSentryFlushSecond(1)
```

## DeliveryMode ##

* DELIVERY_MODE_SYNC
	* write message to file while logging event occured
* DELIVERY_MODE_ASYNC
	* write message using go func(). it could improve program execution because logging will be detached from main.
	* if you use ASYNC mode, you have to call `log.Close()` when your program exit. if not, you may lost some last logging message

# Logging Helper Package #

Applications often wrap logging in their own package (trace id, `key=value` formatting, ...).
Because the source location is taken from the function that calls `log.Info()`, every line is then printed
with the location of the wrapper, not of the code that really logged.

```
# business code calls trace.Info(...) which calls log.Info(...)
2026-09-21 09:18:01.120 INFO  [       s.c.trace.Info():148] [CHEER][evt=9f2c01ab] step=RECEIVED ...
2026-09-21 09:18:01.124 INFO  [       s.c.trace.Info():148] [CHEER][evt=9f2c01ab] step=DONE ...
```

Register the wrapper package as a **logging helper**. Frames of registered packages are skipped and
the first frame outside of them is printed.

```go
package trace

import (
	log "github.com/fatima-go/fatima-log"
)

func init() {
	// register the package which calls this function
	log.RegisterHelperPackage()
}

func (t Trace) Info(step Step, kv ...any) {
	log.Info("%s", t.line(step, kv...))
}

// helper functions may call each other. the depth does not matter
func (t Trace) Done(outcome Outcome) {
	t.Info(StepDone, "outcome", outcome)
}
```

```
2026-09-21 09:18:01.120 INFO  [ s.c.consumer.onMessage():87] [CHEER][evt=9f2c01ab] step=RECEIVED ...
2026-09-21 09:18:01.124 INFO  [  s.c.notify.sendReply():203] [CHEER][evt=9f2c01ab] step=DONE ...
```

* call `RegisterHelperPackage()` once, in `init()` of the helper package. no argument is needed
* frames are skipped **by package**, so you don't have to count call depth and refactoring inside the helper never breaks the location.
  keep the helper package for logging only : a log written by the helper package for its own purpose is also printed with its caller's location
* error trace (`TRACE <<<`) starts from the caller of the printed location, so it is not shifted by helper frames
* direct calls such as `log.Info()` from other packages are not affected. you can mix both styles in one program
* Go runtime frames between helper and caller are skipped too, so a helper called by `defer` while panicking is printed with the function which panicked
* if no caller is found outside of helper packages, the outermost helper frame is printed.
  it happens when a goroutine is started inside the helper package, or the helper call chain is deeper than 16 frames

## Call site cache ##

A call site (program counter) always maps to the same function, file and line, so the source expression `[...]`
is built only once per call site and reused. This applies to every log, with or without helper packages.

* the number of frames to unwind is learned from the deepest helper chain seen so far, so only the needed frames are unwound
* `SetShowMethod()`, `SetSourcePrintSize()` and `RegisterHelperPackage()` reset the cache when the value is really changed
* the cache is bounded by the number of log call sites in your binary (and capped to 8192 entries)

# log folder sample #
```
OSX:juno fatima-go$ ls -ltr
total 4200
-rw-r--r--  1 fatima-go  staff     7654  3  8 16:15 juno.2017-03-08.log
-rw-------  1 fatima-go  staff    10880  3 11 22:57 juno.2017-03-11.log
-rw-------  1 fatima-go  staff    75197  3 12 23:02 juno.2017-03-12.log
-rw-------  1 fatima-go  staff    18801  3 13 09:49 juno.2017-03-13.log
-rw-------  1 fatima-go  staff    10189  3 14 18:29 juno.2017-03-14.log
-rw-------  1 fatima-go  staff    27583  3 15 13:37 juno.2017-03-15.log
-rw-------  1 fatima-go  staff    57586  3 16 19:13 juno.2017-03-16.log
-rw-------  1 fatima-go  staff   112852  3 17 23:59 juno.2017-03-17.log
-rw-------  1 fatima-go  staff   322963  3 18 16:35 juno.2017-03-18.log
-rw-------  1 fatima-go  staff  1208322  3 24 23:30 juno.2017-03-24.log
-rw-------  1 fatima-go  staff    39266  3 25 23:52 juno.2017-03-25.log
-rw-------  1 fatima-go  staff   148527  3 26 19:16 juno.2017-03-26.log
-rw-------  1 fatima-go  staff    45154  4 14 23:26 juno.2017-04-14.log
-rw-------  1 fatima-go  staff    32544  4 17 18:00 juno.2017-04-17.log
-rw-------  1 fatima-go  staff     2334  4 19 18:09 juno.log
OSX:juno fatima-go$
```