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
  windows/                창 단위 화면 (본 창과 그 제목 줄 · 왼쪽 메뉴, 빠른 입력 창)
  features/               기능별 화면
    calendar/             월 달력, 막대(끌어 옮기기 · 기간 조절), 머리 줄
    inspector/            달력 오른쪽 칸 (그날 정리, 날짜 미정 목록, 업무 상세)
    quickadd/             할 일 추가 입력 칸 (본 창 머리 줄과 빠른 입력 창이 함께 씀)
    search/               제목 줄의 검색
  lib/ui/                 공용 부품 (버튼, 칩, 고르는 줄, 날짜 고르기, 아이콘, 알림). 값과 콜백만 받는다
  lib/state/              화면 상태와 동작
    data                  업무 · 칩 목록 (기준은 DB, 변경 이벤트를 받으면 다시 읽음)
    ui                    지금 보고 있는 달 · 날짜 · 업무 · 걸러 보기
    drag                  끌어 옮기기 · 기간 조절이 진행 중인 동안의 상태
    actions               데이터를 바꾸는 동작 모음 (실패 알림 포함)
    prefs, clock, toast   설정, 오늘 날짜, 알림
  lib/api/                Go 서비스 호출을 모은 통로, 이벤트 이름
  lib/core/               날짜 계산, 한 줄 입력 해석, 막대 배치, 목록 고르기 (순수 함수 + 테스트)
  lib/styles/             색 · 간격 변수, 글꼴
```

### 고칠 때 지킬 것

- SQL 은 `internal/store` 에만, Wails 호출은 `frontend/src/lib/api` 와 `internal/shell` 에만 둔다.
- 값 범위(상태 · 우선순위 · 종류)는 `internal/domain` 의 상수가 기준이다. 화면은 자동 생성된 타입(`frontend/bindings`)으로 받는다. 예외로 `lib/core/tasks.ts` 는 테스트하기 쉬운 순수 함수로 두려고 `"event"` · `"done"` 두 값을 직접 적어 두었다. 이 값을 바꾸면 그 파일도 바꾼다.
- 업무의 규칙(제목 · 기간 · 상태와 완료일)은 `domain.Task.Apply` 한 곳에서 판단한다. 화면이 보낸 값이 규칙에 어긋나면 서비스가 오류를 돌려주고 화면은 알림을 띄운 뒤 칸을 원래 값으로 되돌린다.
- 화면 조각은 `lib/api` 를 직접 부르지 않고 `lib/state/actions` 를 거친다. 실패 알림과 뒷정리가 거기에 모여 있다.
- 화면 조각끼리 직접 말하지 않는다. 선택 상태는 `lib/state/ui`, 끌기 상태는 `lib/state/drag` 를 읽고 바꾼다.
- 데이터를 바꾸는 서비스 메서드는 저장 뒤 이벤트(`tasks:changed` 등)를 낸다. 화면은 그 이벤트를 받아 목록을 다시 읽는다. 창끼리 직접 값을 주고받지 않는다.
- 이벤트 이름은 Go(`internal/service/events.go`, `internal/shell/shell.go`)와 화면(`frontend/src/lib/api/events.ts`) 두 곳에 같은 값으로 있다. 하나를 바꾸면 다른 쪽도 바꾼다.
- 스키마를 바꿀 때는 기존 SQL 을 고치지 않고 `migrations` 에 다음 번호 파일을 추가한다.
- 색 · 간격은 `lib/styles/tokens.css` 의 변수를 쓴다.
- 순수 함수(`lib/core`, `internal/domain`)를 고치면 테스트도 함께 고친다.

## 점검용 옵션

환경 변수 `WORKPLANNER_DEBUG_PORT` 에 포트 번호를 주고 실행하면 그 포트로 화면에 개발자 도구나 자동 점검 스크립트를 붙일 수 있다 (예: Edge 에서 `edge://inspect`). 이때는 창이 다른 창에 가려져도 화면 갱신이 멈추지 않는다 (자동 점검이 멈추지 않게 하려는 것이며, 평소 실행에는 적용되지 않는다).

## 진행 단계

| 단계 | 내용 | 상태 |
|---|---|---|
| 1 | 뼈대: 저장, 업무 추가 · 달력 표시, 본 창 · 트레이 · 단일 실행, 전역 단축키와 빠른 입력 창 | 완료 |
| 2 | 달력 조작(끌기 · 기간 조절), 오른쪽 칸(그날 정리 · 날짜 미정 · 상세), 칩 관리, 검색, 입력 칸 팝업, 시안의 모양 전체 | 완료 |
| 3 | 업무 보고, 백업 · 복원 · 내보내기, 설정, 반복 업무, 공휴일 목록, 기한 알림, 자동 백업, Windows 시작 시 실행 | 예정 |
