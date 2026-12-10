<p align="center">
  <img src="build/appicon.png" width="96" alt="포실 캘린더 아이콘">
</p>

<h1 align="center">포실 캘린더</h1>

<p align="center">
  구름처럼 가볍게 쓰는 개인 일정 · 할 일 달력 (Windows · Mac)<br>
  설치 프로그램 없이 바로 실행하고 데이터는 내 컴퓨터에만 저장합니다.
</p>

<p align="center">
  <a href="https://github.com/khaynugn/posil-calendar/releases/latest"><img src="https://img.shields.io/github/v/release/khaynugn/posil-calendar?label=%EC%B5%9C%EC%8B%A0%20%EB%B2%84%EC%A0%84&color=7968eb" alt="최신 버전"></a>
</p>

<p align="center">
  <a href="https://github.com/khaynugn/posil-calendar/releases/latest/download/posil-calendar.exe"><b>Windows 다운로드</b></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/khaynugn/posil-calendar/releases/latest/download/posil-calendar-mac.zip"><b>Mac 다운로드</b></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/khaynugn/posil-calendar/releases">모든 버전</a>
</p>

![포실 캘린더 화면](docs/screenshot.png)

## 시작하기

### Windows

1. 위의 **Windows 다운로드**로 `posil-calendar.exe`를 받습니다.
2. 원하는 폴더에 두고 실행합니다. 설치 과정은 없습니다.
3. 데이터는 exe 옆 `data` 폴더에 저장됩니다. 폴더째 옮기면 다른 PC에서도 그대로 이어서 쓸 수 있습니다.

> **「Windows의 PC 보호」 창이 뜨면**
> 코드 서명이 없는 개인 프로그램이라 처음 실행할 때 이 경고가 뜰 수 있습니다.
> **추가 정보 → 실행**을 누르면 됩니다.

**필요한 환경:** Windows 10 · 11 (64비트), [Microsoft Edge WebView2 런타임](https://developer.microsoft.com/microsoft-edge/webview2/)
WebView2는 Windows 11과 최신 Windows 10에 이미 들어 있습니다.

### Mac

1. 위의 **Mac 다운로드**로 `posil-calendar-mac.zip`을 받아 풀고 `posil-calendar.app`을 「응용 프로그램」 폴더로 옮깁니다.
2. 처음에는 열 수 없다는 창이 뜹니다. Apple 개발자 서명이 없는 개인 프로그램이라서 그렇습니다.
   **시스템 설정 → 개인정보 보호 및 보안** 맨 아래의 **그래도 열기**를 누릅니다. macOS 14 이하에서는 앱을 오른쪽 버튼으로 누른 뒤 열기를 고릅니다.
3. 데이터는 `~/Library/Application Support/posil-calendar`에 저장됩니다.

**필요한 환경:** macOS 12 이상 (Apple 칩 · Intel 겸용)

## 할 수 있는 일

| 기능 | 내용 |
|---|---|
| 월 달력 | 막대를 끌어 날짜를 옮기고 끝을 끌어 기간을 늘이거나 줄입니다. 한국 공휴일이 표시됩니다. |
| 한 줄로 추가 | 날짜를 글로 적으면 알아서 읽습니다. `금요일까지 견적 비교`, `12/10~12/12 제주 여행`, `내일 3일간 자격증 공부` |
| 어디서나 빠른 입력 | 다른 프로그램을 쓰는 중에도 단축키 한 번이면 입력 창이 뜹니다. |
| 할 일과 일정 | 끝내야 하는 **할 일**과 날짜만 있는 **일정**을 나눕니다. 할 일에는 대기, 진행중, 멈춤, 완료 상태와 중요도가 있습니다. |
| 태그 | 업무, 개인, 여행처럼 원하는 이름과 색으로 묶습니다. 태그별로 거르면 그 태그가 붙은 일만 보입니다. |
| 체크리스트 · 메모 | 한 건 안에 세부 항목과 날짜별 메모를 남깁니다. |
| 반복 | 주기는 매일, 매주, 매월, 매년 가운데 고릅니다. |
| 날짜 미정 | 날짜가 아직 없는 일은 오른쪽 칸에 모아 둡니다. 달력과 날짜 미정 사이를 끌어서 오갈 수 있습니다. |
| 업무 보고 | 오늘, 이번 주, 지난 주, 올해 또는 원하는 기간에 한 일을 보고용 글로 정리해 복사합니다. |
| 알림 | 아침에 PC를 처음 켜거나 처음 만질 때 오늘의 할 일과 일정, 기한이 지난 일을 요약해 알려 줍니다. 시각이 있는 일은 알림 시점을 정시부터 30일 전까지 원하는 대로 정합니다. |
| 백업 | 18:00에 자동 백업 파일이 만들어집니다. 수동 백업과 복원, CSV와 JSON 내보내기도 됩니다. |
| 트레이 | 창을 닫아도 트레이(Mac은 메뉴 막대)에 남습니다. Windows를 시작하거나 Mac에 로그인하면 자동으로 실행되게 할 수 있습니다. |

## 단축키

| Windows | Mac | 동작 |
|---|---|---|
| `Alt` + `` ` `` | `Option` + `` ` `` | 어디서나 빠른 입력 창 열기 (설정에서 바꿀 수 있음) |
| `Ctrl` + `K` | `Cmd` + `K` | 검색 |
| `Ctrl` + `B` | `Cmd` + `B` | 왼쪽 메뉴 좁히기 · 펴기 |

## 데이터와 백업

| 위치 | 내용 |
|---|---|
| `data\work.db` | 모든 일정과 태그, 메모, 설정 (SQLite 파일 하나) |
| `backup\auto_YYMMDD_HHmm.db` | 매일 18:00 자동 백업. 데이터가 바뀐 날만 만들고 최근 14개를 남깁니다. |
| `backup\work_YYMMDD_HHmm.db` | 「새 파일로 저장」으로 직접 만든 백업 |

Windows는 exe 옆, Mac은 `~/Library/Application Support/posil-calendar` 안의 위치입니다. 백업 폴더는 설정에서 바꿀 수 있습니다. 백업 파일 하나를 「복원」으로 불러오면 그 시점의 일정으로 돌아갑니다. 설정은 바뀌지 않습니다.

## 직접 빌드하기

Go와 Node.js가 있는 PC에서 아래처럼 빌드합니다. 구조와 고칠 때 지킬 것은 [개발 안내](docs/DEVELOPMENT.md)에 있습니다.

```
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 task build        # bin\posil-calendar.exe 가 만들어집니다
wails3 task darwin:package:universal   # Mac 에서: bin/posil-calendar.app
wails3 task test         # Go · 화면 테스트
```

만든 방식: [Wails v3](https://v3.wails.io/) (Go + WebView2 · Mac WKWebView), Svelte 5 + TypeScript, SQLite

## 라이선스

- 이 프로그램: [MIT](LICENSE)
- 함께 넣은 글꼴 Pretendard: [SIL Open Font License 1.1](frontend/src/lib/styles/Pretendard-LICENSE.txt)
