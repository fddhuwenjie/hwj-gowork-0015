package domain

import "time"

// Station 电台信息
type Station struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Callsign 呼号信息
type Callsign struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Shift 值守班次
type Shift struct {
	ID          int64      `json:"id"`
	StationID   string     `json:"station_id"`
	CallsignID  string     `json:"callsign_id"`
	Start       time.Time  `json:"start"`
	End         time.Time  `json:"end"`
	ActualEnd   *time.Time `json:"actual_end,omitempty"`
	CheckInTime *time.Time `json:"check_in_time,omitempty"`
}

// EffectiveEnd 返回班次的有效结束时间：若已提前结束则返回实际结束时间，否则返回原始结束时间。
func (s *Shift) EffectiveEnd() time.Time {
	if s.ActualEnd != nil {
		return *s.ActualEnd
	}
	return s.End
}

// IsEnded 判断班次是否已结束（包括提前结束和正常结束）。
func (s *Shift) IsEnded() bool {
	return s.ActualEnd != nil || time.Now().After(s.End)
}

// IsCheckedIn 判断班次是否已签到。
func (s *Shift) IsCheckedIn() bool {
	return s.CheckInTime != nil
}
