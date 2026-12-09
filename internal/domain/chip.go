package domain

import (
	"errors"
	"fmt"
	"strings"
)

// Chip 은 사용자가 만들어 업무에 붙이는 꼬리표다. Hue 는 색상 각도(0~359)다.
type Chip struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Hue  int    `json:"hue"`
}

// ChipKey 는 칩 이름을 비교할 때 쓰는 값이다. 띄어쓰기와 대소문자를 무시한다.
// 입력 칸에서 "#기획회의" 라고 적어도 "기획 회의" 칩을 찾기 위해서다.
func ChipKey(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), ""))
}

// ValidateChip 은 칩 이름과 색이 저장해도 되는 값인지 확인한다.
func ValidateChip(name string, hue int) error {
	if ChipKey(name) == "" {
		return errors.New("태그 이름이 비어 있습니다")
	}
	return ValidateHue(hue)
}

// ValidateHue 는 칩 색(색상 각도)이 저장해도 되는 값인지 확인한다.
func ValidateHue(hue int) error {
	if hue < 0 || hue > 359 {
		return fmt.Errorf("색상 각도는 0~359 여야 합니다: %d", hue)
	}
	return nil
}
