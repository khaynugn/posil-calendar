// 선으로 그린 아이콘의 경로 (24x24 기준). 아이콘을 추가할 때는 여기에만 넣는다.
export const ICON_PATHS = {
  check: "M5 12l5 5 9-10",
  checkCircle: "M12 3a9 9 0 100 18 9 9 0 000-18zM8 12l3 3 5-6",
  pause: "M9 6v12M15 6v12",
  play: "M9 7l8.5 5L9 17z",
  plus: "M12 5v14M5 12h14",
  x: "M6 6l12 12M18 6L6 18",
  chevronLeft: "M15 6l-6 6 6 6",
  chevronRight: "M9 6l6 6-6 6",
  calendar: "M4 6h16v14H4zM4 10h16M8 3v4M16 3v4",
  clock: "M12 4a8 8 0 100 16 8 8 0 000-16zM12 8v4l3 2",
  flag: "M5 21V4M5 4h11l-2 4 2 4H5",
  tag: "M4 4h7l9 9-7 7-9-9zM8 8h.01",
  search: "M11 4a7 7 0 100 14 7 7 0 000-14zM20 20l-4-4",
  trash: "M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13",
  bolt: "M13 3L5 13h6l-1 8 8-10h-6z",
  eye: "M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12zM12 9a3 3 0 100 6 3 3 0 000-6z",
  eyeOff: "M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12zM4 4l16 16",
  report: "M6 3h9l4 4v14H6zM14 3v5h5M9 13h7M9 17h7",
  database:
    "M4 6c0-1.7 3.6-3 8-3s8 1.3 8 3-3.6 3-8 3-8-1.3-8-3zM4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3",
  copy: "M9 9h11v11H9zM5 15V4h11",
  download: "M12 4v11M7 11l5 5 5-5M5 20h14",
  hash: "M9 4L7 20M17 4l-2 16M4 9h16M3 15h16",
  repeat: "M4 11a8 8 0 0114-4l2 2M20 4v5h-5M20 13a8 8 0 01-14 4l-2-2M4 20v-5h5",
  panelRight: "M4 5h16v14H4zM15 5v14",
  // 창 버튼 세 개는 12px(절반 배율)로 그린다 (TitleBar 의 WINDOW_GLYPH).
  // 좌표를 홀수로 두어 선의 중심이 화면 픽셀 한가운데에 온다. 그래야 선의 심이 한 줄에 100%로 그려진다.
  // 짝수 좌표로 두면 선이 픽셀 경계에 걸려 두 줄에 반씩 번지고 흐려 보인다.
  // 네모의 모서리는 반지름 1.5px 로 둥글린다.
  minimise: "M5 13h14",
  maximise: "M8 5h8a3 3 0 013 3v8a3 3 0 01-3 3h-8a3 3 0 01-3-3v-8a3 3 0 013-3z",
  closeWindow: "M5 5l14 14M19 5L5 19",
} as const;

export type IconName = keyof typeof ICON_PATHS;
