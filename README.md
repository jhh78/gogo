# Goprow

포켓베이스와 같은 관리 화면과 REST로 컬렉션을 다루는 백엔드다. 저장소는 PostgreSQL이다. 앱 서버는 상태를 갖지 않아서 여러 대로 띄울 수 있다.

구현 순서와 작업 규칙은 [AGENT.MD](AGENT.MD)에 있다. 한 번에 그 목록의 한 항목만 만든다.

## 지금 되는 것

0.1까지 되어 있다. 명령은 `start`, `stop`, `status` 세 개다. `start`는 뒤에 설정 JSON 경로를 받고, 프로세스 ID를 `.gogo.pid`에 기록한 뒤 종료 신호까지 대기한다. HTTP 서버와 데이터베이스 연결은 아직 없다.

## 요구 사항

- Go 1.27 이상

## 실행

```bash
./build.sh
./build/gogo-darwin-arm64 start gogo.json
```

`./build.sh`는 같은 경로에 맥용 `build/gogo-darwin-arm64`와 리눅스용 `build/gogo-linux-amd64`를 덮어쓴다.

정상이면 표준 출력에 다음이 나온다.

```text
gogo config addr=:8090
gogo running
```

`Ctrl+C` 또는 SIGTERM이면 `gogo stopped`를 출력하고 종료 코드 0으로 끝난다. 다른 터미널에서 `./build/gogo-darwin-arm64 stop`을 실행해도 같은 프로세스를 끝낸다. `./build/gogo-darwin-arm64 status`는 `gogo running pid=...` 또는 `gogo stopped`를 출력한다. 이미 떠 있는 프로세스에 `start`를 다시 하면 종료 코드 1이다. 인자가 이 형식과 다르면 사용법을 출력하고 종료 코드 2로 끝난다.

`start` 뒤의 인자가 설정 파일 경로다. 저장소에 있는 예시는 `gogo.json`이다. 다른 경로를 넘겨도 된다. 파일이 없으면 기동이 실패한다.

디버거는 `.vscode/launch.json`의 `gogo start` 설정을 쓴다. 프로그램은 `src`이고 인자는 `start gogo.json`이다.

코드는 `src` 아래에 둔다. `src/api`는 포켓베이스와 같은 JSON API, `src/web`은 관리 화면, `src/service`는 데이터 처리, `src/model`은 Postgres 연결과 저장 타입이다. 호출은 `api`에서 `service`, `service`에서 `model`로 간다.

## 설정

설정 파일은 JSON이다. 주석은 쓰지 않는다. 항목은 아래에만 적는다.

```json
{
  "addr": ":8090"
}
```

| 필드 | 기본값 | 설명 |
| --- | --- | --- |
| `addr` | `:8090` | HTTP가 들을 주소. 필드를 빼면 기본값을 쓴다. 빈 문자열이나 공백만 있으면 기동이 실패한다. |

주소를 바꾸려면 `addr`을 고친 뒤 `./gogo start gogo.json`을 다시 실행한다. 알 수 없는 필드는 거부한다.

## 테스트

전체 단위 테스트:

```bash
go test ./...
```

이 명령이 확인하는 것:

- 설정 파일의 `addr`을 생략하면 `:8090`이다.
- `addr`에 값을 주면 그 주소를 쓴다.
- `addr`이 공백만 있거나 파일이 없으면 설정 로딩이 실패한다.
- `gogo start`가 설정을 출력한 뒤, 컨텍스트가 끝나면 `gogo stopped`까지 출력하고 PID 파일을 지운다.
- 살아있는 PID가 있으면 `status`는 running, `stop`은 그 프로세스를 끝내고 `status`는 stopped가 된다.
- 이미 실행 중이면 `start`는 실패한다.
- 인자가 없으면 사용법을 출력하고 종료 코드 2를 반환한다.

종료 동작을 프로세스 단위로 보려면 빌드한 뒤 SIGTERM을 보낸다.

```bash
./build.sh
./build/gogo-darwin-arm64 start gogo.json &
kill -TERM $!
```

`gogo running` 다음에 `gogo stopped`가 나오고, `wait`의 종료 코드는 0이다.
