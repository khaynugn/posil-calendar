// 선으로 그린 아이콘의 경로 (24x24 기준). 아이콘을 추가할 때는 여기에만 넣는다.
export const ICON_PATHS = {
  check: "M5 12l5 5 9-10",
  pause: "M9 6v12M15 6v12",
  play: "M9 7l8.5 5L9 17z",
  plus: "M12 5v14M5 12h14",
  chevronLeft: "M15 6l-6 6 6 6",
  chevronRight: "M9 6l6 6-6 6",
  calendar: "M4 6h16v14H4zM4 10h16M8 3v4M16 3v4",
  flag: "M5 21V4M5 4h11l-2 4 2 4H5",
} as const;

export type IconName = keyof typeof ICON_PATHS;
