/**
 * 칩 이름을 비교할 때 쓰는 값. 띄어쓰기와 대소문자를 무시한다.
 * Go 쪽 internal/domain/chip.go 의 ChipKey 와 같은 규칙이어야 한다.
 */
export const chipKey = (name: string): string => name.split(/\s+/).join("").toLowerCase();
