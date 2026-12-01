# Work Planner

개인용 업무 관리 도구. Windows 실행 파일 하나로 동작하고, 데이터는 실행 파일 옆 SQLite 파일 하나에 저장한다.

- 만든 방식: Wails v3 (Go + WebView2), Svelte 5 + TypeScript, SQLite (`modernc.org/sqlite`)

## 실행 · 빌드 · 테스트

VS Code 에서 `Tasks: Run Task` 로 고른다. 터미널에서는 아래 명령을 쓴다 (`%USERPROFILE%\go\bin` 이 PATH 에 있어야 한다).

| 하려는 일 | 명령 | 결과 |
|---|---|---|
| 실행 파일 만들기 | `wails3 task build` | `bin\work-planner.exe` |
| 개발 모드 | `wails3 task dev` | 고치면 바로 다시 뜸 |
| 검사 · 테스트 | `wails3 task test` | Go 검사 · 테스트, 화면 타입 검사 · 테스트 |

처음 준비: Go, Node 가 있는 PC 에서 `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`.

## 데이터

| 파일 | 내용 |
|---|---|
| `<실행 파일 폴더>\data\work.db` | 업무 · 칩 · 메모 · 설정 전체 |
| `<실행 파일 폴더>\data\app.log` | 실행 기록과 오류 (1MB 를 넘으면 시작할 때 비움) |

폴더째 복사하면 다른 PC 에서 그대로 쓸 수 있다.

## 구조

의존은 위에서 아래로만 흐른다.

```
main.go                   각 층을 만들어 연결 (로직 없음)
internal/
  shell/                  본 창, 빠른 입력 창, 트레이, 전역 단축키
  service/                화면이 부르는 API, 변경 알림 이벤트
  store/                  SQLite 읽기 · 쓰기 (SQL 은 여기에만)
    migrations/           스키마. 번호순으로 한 번씩 적용
  domain/                 업무 · 칩 타입과 값 검증
  appdir/                 데이터 · 로그 파일 위치
frontend/src/
  windows/                창 단위 화면 (본 창, 빠른 입력 창)
  features/               기능별 화면 (calendar, quickadd)
  lib/ui/                 공용 부품 (아이콘, 칩, 상태 아이콘, 알림)
  lib/state/              화면 상태 (업무 · 칩 목록, 설정, 오늘 날짜, 알림)
  lib/api/                Go 서비스 호출을 모은 통로, 이벤트 이름
  lib/core/               날짜 계산, 한 줄 입력 해석, 막대 배치 (순수 함수 + 테스트)
  lib/styles/             색 · 간격 변수
```

### 고칠 때 지킬 것

- SQL 은 `internal/store` 에만, Wails 호출은 `frontend/src/lib/api` 와 `internal/shell` 에만 둔다.
- 값 범위(상태 · 우선순위 · 종류)는 `internal/domain` 의 상수가 기준이다. 화면은 자동 생성된 타입(`frontend/bindings`)으로 받는다.
- 데이터를 바꾸는 서비스 메서드는 저장 뒤 이벤트(`tasks:changed` 등)를 낸다. 화면은 그 이벤트를 받아 목록을 다시 읽는다. 창끼리 직접 값을 주고받지 않는다.
- 이벤트 이름은 Go(`internal/service/events.go`, `internal/shell/shell.go`)와 화면(`frontend/src/lib/api/events.ts`) 두 곳에 같은 값으로 있다. 하나를 바꾸면 다른 쪽도 바꾼다.
- 스키마를 바꿀 때는 기존 SQL 을 고치지 않고 `migrations` 에 다음 번호 파일을 추가한다.
- 색 · 간격은 `lib/styles/tokens.css` 의 변수를 쓴다.
- 순수 함수(`lib/core`, `internal/domain`)를 고치면 테스트도 함께 고친다.

## 점검용 옵션

환경 변수 `WORKPLANNER_DEBUG_PORT` 에 포트 번호를 주고 실행하면 그 포트로 화면에 개발자 도구를 붙일 수 있다 (예: Edge 에서 `edge://inspect`).

## 진행 단계

| 단계 | 내용 | 상태 |
|---|---|---|
| 1 | 뼈대: 저장, 업무 추가 · 달력 표시, 본 창 · 트레이 · 단일 실행, 전역 단축키와 빠른 입력 창 | 완료 |
| 2 | 달력 조작(끌기 · 기간 조절), 오른쪽 칸(그날 정리 · 날짜 미정 · 상세), 칩 관리, 검색, 입력 칸 팝업, 시안의 모양 전체 | 예정 |
| 3 | 업무 보고, 백업 · 복원 · 내보내기, 설정, 반복 업무, 공휴일 목록, 기한 알림, 자동 백업, Windows 시작 시 실행 | 예정 |
