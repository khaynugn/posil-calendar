package service

import "posil-calendar/internal/domain"

// CalendarService 는 달력을 그리는 데 필요한 정보를 주는 API 다.
type CalendarService struct{}

func NewCalendarService() *CalendarService { return &CalendarService{} }

// Holidays 는 fromYear 부터 toYear 까지의 공휴일을 날짜(YYYY-MM-DD) → 이름으로 돌려준다.
func (c *CalendarService) Holidays(fromYear, toYear int) map[string]string {
	return domain.Holidays(fromYear, toYear)
}
