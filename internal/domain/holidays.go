package domain

import (
	"fmt"
	"strconv"
	"time"
)

// 공휴일 표.
//
// 설 · 추석 · 부처님오신날 · 대체공휴일 · 선거일은 해마다 날짜가 달라서, 월력요항이 나온 해만 전체 목록을 갖는다.
// 월력요항은 우주항공청이 매년 6월 말에 다음 해 것을 발표한다. 새로 나오면 movingHolidays 에 그해를 더한다.
// 목록이 없는 해는 날짜가 고정된 공휴일만 표시된다.

// fixedHolidays 는 해마다 같은 날짜인 공휴일이다 (월-일).
var fixedHolidays = map[string]string{
	"01-01": "신정",
	"03-01": "삼일절",
	"05-05": "어린이날",
	"06-06": "현충일",
	"08-15": "광복절",
	"10-03": "개천절",
	"10-09": "한글날",
	"12-25": "성탄절",
}

// fixedSince2026 은 2026년부터 관공서 공휴일이 된 날이다.
var fixedSince2026 = map[string]string{
	"05-01": "노동절",
	"07-17": "제헌절",
}

// movingHolidays 는 해마다 달라지는 공휴일이다 (연도 → 월-일 → 이름). 고정 공휴일은 여기에 적지 않는다.
// 출처: 2026 · 2027년 월력요항.
var movingHolidays = map[int]map[string]string{
	2026: {
		"02-16": "설날 연휴", "02-17": "설날", "02-18": "설날 연휴",
		"03-02": "대체공휴일",
		"05-24": "부처님오신날", "05-25": "대체공휴일",
		"06-03": "지방선거일",
		"08-17": "대체공휴일",
		"09-24": "추석 연휴", "09-25": "추석", "09-26": "추석 연휴",
		"10-05": "대체공휴일",
	},
	2027: {
		"02-06": "설날 연휴", "02-07": "설날", "02-08": "설날 연휴", "02-09": "대체공휴일",
		"05-03": "대체공휴일",
		"05-13": "부처님오신날",
		"07-19": "대체공휴일",
		"08-16": "대체공휴일",
		"09-14": "추석 연휴", "09-15": "추석", "09-16": "추석 연휴",
		"10-04": "대체공휴일", "10-11": "대체공휴일",
		"12-27": "대체공휴일",
	},
}

// HolidayName 은 그 날짜(YYYY-MM-DD)의 공휴일 이름을 돌려준다. 공휴일이 아니면 빈 글자다.
func HolidayName(date string) string {
	if len(date) != len(DateLayout) {
		return ""
	}
	year, err := strconv.Atoi(date[:4])
	if err != nil {
		return ""
	}
	monthDay := date[5:]
	if name := movingHolidays[year][monthDay]; name != "" {
		return name
	}
	if name := fixedHolidays[monthDay]; name != "" {
		return name
	}
	if year >= 2026 {
		return fixedSince2026[monthDay]
	}
	return ""
}

// Holidays 는 fromYear 부터 toYear 까지의 공휴일을 날짜 → 이름으로 돌려준다. 화면이 달력에 표시할 때 쓴다.
func Holidays(fromYear, toYear int) map[string]string {
	out := map[string]string{}
	add := func(year int, table map[string]string) {
		for monthDay, name := range table {
			out[fmt.Sprintf("%04d-%s", year, monthDay)] = name
		}
	}
	for year := fromYear; year <= toYear; year++ {
		add(year, fixedHolidays)
		if year >= 2026 {
			add(year, fixedSince2026)
		}
		add(year, movingHolidays[year])
	}
	return out
}

// IsOffDay 는 쉬는 날(주말 · 공휴일)인지 알려준다.
func IsOffDay(date string) bool {
	day, err := time.Parse(DateLayout, date)
	if err != nil {
		return false
	}
	return day.Weekday() == time.Saturday || day.Weekday() == time.Sunday || HolidayName(date) != ""
}
