# 포실 캘린더

개인용 업무 관리 도구. Windows 실행 파일 하나로 동작하고, 데이터는 실행 파일 옆 SQLite 파일 하나에 저장한다.

- 만든 방식: Wails v3 (Go + WebView2), Svelte 5 + TypeScript, SQLite (`modernc.org/sqlite`)

## 실행 · 빌드 · 테스트

VS Code 에서 `Tasks: Run Task` 로 고른다. 터미널에서는 아래 명령을 쓴다 (`%USERPROFILE%\go\bin` 이 PATH 에 있어야 한다).

| 하려는 일 | 명령 | 결과 |
|---|---|---|
| 실행 파일 만들기 | `wails3 task build` | `bin\posil-calendar.exe` |
| 다른 이름으로 만들기 | `wails3 task build APP_NAME=posil-calendar.new` | 프로그램이 떠 있어 덮어쓸 수 없을 때 |
| 개발 모드 | `wails3 task dev` | 고치면 바로 다시 뜸 |
| 검사 · 테스트 | `wails3 task test` | Go 검사 · 테스트, 화면 타입 검사 · 테스트 |

처음 준비: Go, Node 가 있는 PC 에서 `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`.

## 데이터

| 파일 | 내용 |
|---|---|
| `<실행 파일 폴더>\data\work.db` | 업무 · 칩 · 메모 · 설정 전체 |
| `<실행 파일 폴더>\data\app.log` | 실행 기록과 오류 (1MB 를 넘으면 시작할 때 비움) |
| `<백업 폴더>\work_YYMMDD_HHmm.db` | 「새 파일로 저장」으로 만든 백업. 지우지 않는다 |
| `<백업 폴더>\auto_YYMMDD_HHmm.db` | 매일 18:00 자동 백업. 데이터가 바뀐 날만 만들고 최근 14개만 남긴다 |
| `<백업 폴더>\before_restore_*.db` | 복원 직전의 데이터. 지우지 않는다 |

백업 폴더는 처음에는 `<실행 파일 폴더>\backup` 이고 설정에서 바꿀 수 있다.
폴더째 복사하면 다른 PC 에서 그대로 쓸 수 있다. 백업 파일 하나만 옮겨 「복원」으로 불러와도 된다 (복원은 업무 데이터만 바꾸고 설정은 그대로 둔다).

## 구조

의존은 위에서 아래로만 흐른다.

```
main.go                   각 층을 만들어 연결 (로직 없음)
internal/
  shell/                  본 창, 빠른 입력 창, 트레이, 전역 단축키, 파일 대화상자, Windows 알림, 시작 프로그램 등록
  service/                화면이 부르는 API(업무 · 칩 · 설정 · 백업 · 내보내기 · 공휴일), 변경 알림 이벤트
    maintenance.go        때가 되면 하는 일: 반복 업무의 다음 건, 09:00 기한 알림, 18:00 자동 백업
  store/                  SQLite 읽기 · 쓰기 (SQL 은 여기에만), 백업 · 복원
    migrations/           스키마. 번호순으로 한 번씩 적용
  domain/                 업무 · 칩 · 설정 타입과 값 검증, 반복 규칙, 공휴일 표
  appdir/                 데이터 · 로그 파일 위치
frontend/src/
  windows/                창 단위 화면 (본 창과 그 제목 줄 · 왼쪽 메뉴, 빠른 입력 창)
  features/               기능별 화면
    calendar/             월 달력, 막대(끌어 옮기기 · 기간 조절), 머리 줄
    inspector/            달력 오른쪽 칸 (그날 정리, 날짜 미정 목록, 업무 상세)
    quickadd/             할 일 추가 입력 칸 (본 창 머리 줄과 빠른 입력 창이 함께 씀)
    search/               제목 줄의 검색
    report/               업무 보고
    settings/             백업 · 설정
  lib/ui/                 공용 부품 (버튼, 칩, 고르는 줄, 날짜 고르기, 아이콘, 알림). 값과 콜백만 받는다
  lib/state/              화면 상태와 동작
    data                  업무 · 칩 목록 (기준은 DB, 변경 이벤트를 받으면 다시 읽음)
    ui                    지금 보고 있는 달 · 날짜 · 업무 · 걸러 보기
    drag                  끌어 옮기기 · 기간 조절이 진행 중인 동안의 상태
    actions               데이터를 바꾸는 동작 모음 (실패 알림 포함)
    prefs                 사용자 설정과 백업 상태 (기준은 Go 가 저장한 값)
    clock, toast          오늘 날짜, 알림
  lib/api/                Go 서비스 호출을 모은 통로, 이벤트 이름
  lib/core/               날짜 계산, 한 줄 입력 해석, 막대 배치, 목록 고르기, 보고 글 만들기, 단축키 표기 (순수 함수 + 테스트)
  lib/styles/             색 · 간격 변수, 글꼴
```

### 고칠 때 지킬 것

- SQL 은 `internal/store` 에만, Wails 호출은 `frontend/src/lib/api` 와 `internal/shell` 에만 둔다.
- 값 범위(상태 · 우선순위 · 종류)는 `internal/domain` 의 상수가 기준이다. 화면은 자동 생성된 타입(`frontend/bindings`)으로 받는다. 예외로 `lib/core/tasks.ts` 는 테스트하기 쉬운 순수 함수로 두려고 종류 `"event"` 와 상태 네 값(`STATUS`)을 직접 적어 두었다. 이 값을 바꾸면 그 파일도 바꾼다.
- 업무의 규칙(제목 · 기간 · 상태와 완료일)은 `domain.Task.Apply` 한 곳에서 판단한다. 화면이 보낸 값이 규칙에 어긋나면 서비스가 오류를 돌려주고 화면은 알림을 띄운 뒤 칸을 원래 값으로 되돌린다.
- 데이터를 바꾸는 호출은 화면 조각이 `lib/api` 를 직접 부르지 않고 `lib/state/actions` 를 거친다. 실패 알림과 뒷정리가 거기에 모여 있다. 창을 다루는 호출(`api.windows`)만 창 화면(`windows/`)이 직접 부른다.
- 화면 조각끼리 직접 말하지 않는다. 선택 상태는 `lib/state/ui`, 끌기 상태는 `lib/state/drag` 를 읽고 바꾼다.
- 서비스는 창 · 대화상자 · 레지스트리를 직접 다루지 않고 `service.System` 으로 부탁한다 (`internal/shell` 이 구현). 그래서 서비스 테스트는 Windows 없이 돈다.
- 반복 규칙은 하나다: 반복이 켜진 건이 그 반복의 "지금 건"이고, 그 건을 끝내거나 기한이 지나면 다음 건이 생기며 반복 표시가 넘어간다 (`internal/domain/repeat.go`). 앞으로 올 건은 저장하지 않고 화면에서 계산해 달력과 날짜 목록에 흐리게 보여 준다 (`frontend/src/lib/core/repeat.ts`, 규칙 사례는 `internal/domain/testdata/repeat_cases.json` 을 두 쪽 테스트가 함께 읽는다). 주기는 매일 · 매주 · 매월 · 매년. 알려진 한계: 매월 반복은 그 달의 마지막 날에 놓이면 다음 달부터 말일을 따라간다 (11/30 → 12/31).
- 공휴일 표는 Go(`internal/domain/holidays.go`)가 기준이고 화면은 받아서 쓴다. 우주항공청이 매년 6월 말 다음 해 월력요항을 발표하면 `movingHolidays` 에 그해를 더한다. 지금은 2026 · 2027년이 들어 있고, 표가 없는 해는 날짜가 고정된 공휴일만 표시된다.
- 하루에 한 번만 해야 하는 일의 표시(`state.*`)는 설정 표에 두지만 사용자 설정이 아니다. 사용자 설정은 `settings` 한 줄에 JSON 으로 들어 있다.
- 데이터를 바꾸는 서비스 메서드는 저장 뒤 이벤트(`tasks:changed` 등)를 낸다. 화면은 그 이벤트를 받아 목록을 다시 읽는다. 창끼리 직접 값을 주고받지 않는다.
- 이벤트 이름은 Go(`internal/service/events.go`, `internal/shell/shell.go`)와 화면(`frontend/src/lib/api/events.ts`) 두 곳에 같은 값으로 있다. 하나를 바꾸면 다른 쪽도 바꾼다.
- 스키마를 바꿀 때는 기존 SQL 을 고치지 않고 `migrations` 에 다음 번호 파일을 추가한다.
- 색 · 간격은 `lib/styles/tokens.css` 의 변수를 쓴다. 칩 색처럼 색상 각도(`--h`)로 계산하는 색과 강조색 위의 흰 글자(`#fff`)는 그 자리에 적어 둔 곳이 있다. 새로 쓰는 색은 변수로 더한다.
- 순수 함수(`lib/core`, `internal/domain`)를 고치면 테스트도 함께 고친다.

## 점검용 옵션

환경 변수 `POSIL_DEBUG_PORT` 에 포트 번호를 주고 실행하면 그 포트로 화면에 개발자 도구나 자동 점검 스크립트를 붙일 수 있다 (예: Edge 에서 `edge://inspect`). 평소 실행과 다른 점은 셋이다.

- 창이 다른 창에 가려져도 화면 갱신이 멈추지 않는다 (자동 점검이 멈추지 않게).
- 평소 쓰는 프로그램이 떠 있어도 따로 뜬다 ("이미 떠 있는지"를 가리는 이름과 화면 엔진의 저장 폴더 `data\webview-debug` 를 따로 쓴다).
- 데이터는 평소와 같이 실행 파일 옆 `data` 를 쓴다. 쓰던 데이터를 건드리지 않으려면 실행 파일을 다른 폴더에 복사해 띄운다.

`--hidden` 을 붙여 실행하면 창을 띄우지 않고 트레이에서 시작한다 (「Windows 시작 시 실행」이 이렇게 실행한다).

## 진행 단계

| 단계 | 내용 | 상태 |
|---|---|---|
| 1 | 뼈대: 저장, 업무 추가 · 달력 표시, 본 창 · 트레이 · 단일 실행, 전역 단축키와 빠른 입력 창 | 완료 |
| 2 | 달력 조작(끌기 · 기간 조절), 오른쪽 칸(그날 정리 · 날짜 미정 · 상세), 칩 관리, 검색, 입력 칸 팝업, 시안의 모양 전체 | 완료 |
| 3 | 업무 보고, 백업 · 복원 · 내보내기, 설정, 반복 업무, 공휴일 목록, 기한 알림, 자동 백업, Windows 시작 시 실행 | 완료 |

## 라이선스

- 이 프로그램: MIT (`LICENSE`)
- 넣어 둔 글꼴 Pretendard: SIL Open Font License 1.1 (`frontend/src/lib/styles/Pretendard-LICENSE.txt`)
