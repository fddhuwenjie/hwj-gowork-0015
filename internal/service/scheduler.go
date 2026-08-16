package service

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"radioscheduler/internal/clock"
	"radioscheduler/internal/domain"
	"radioscheduler/internal/storage"
)

var (
	ErrStationExists     = errors.New("电台已存在")
	ErrCallsignExists    = errors.New("呼号已存在")
	ErrStationNotFound   = errors.New("电台不存在")
	ErrCallsignNotFound  = errors.New("呼号不存在")
	ErrShiftNotFound     = errors.New("班次不存在")
	ErrOverlap           = errors.New("班次时间与已有班次重叠")
	ErrInvalidTimeRange  = errors.New("时间范围无效")
	ErrCheckInNotAllowed = errors.New("签到时间不在允许窗口内")
	ErrShiftEnded        = errors.New("班次已结束")
	ErrEndTimeInvalid    = errors.New("提前结束时间无效")
)

const checkInLead = 15 * time.Minute // 允许签到提前量

// Scheduler 业务逻辑服务。
type Scheduler struct {
	store  *storage.MemoryStore
	clock  clock.Clock
	mu     sync.Mutex
	nextID int64
}

// NewScheduler 创建新的调度服务实例。
func NewScheduler(store *storage.MemoryStore, clk clock.Clock) *Scheduler {
	return &Scheduler{
		store: store,
		clock: clk,
	}
}

// RegisterStation 登记电台，ID 自动生成。
func (s *Scheduler) RegisterStation(name string) (domain.Station, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if name == "" {
		return domain.Station{}, errors.New("名称不能为空")
	}
	id := s.generateID("st")
	st := domain.Station{ID: id, Name: name}
	// 简单检查重复名称，但不强制唯一
	for _, existing := range s.store.ListStations() {
		if existing.Name == name {
			return domain.Station{}, ErrStationExists
		}
	}
	s.store.SaveStation(st)
	return st, nil
}

// RegisterCallsign 登记呼号，ID 自动生成。
func (s *Scheduler) RegisterCallsign(name string) (domain.Callsign, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if name == "" {
		return domain.Callsign{}, errors.New("名称不能为空")
	}
	id := s.generateID("cs")
	cs := domain.Callsign{ID: id, Name: name}
	for _, existing := range s.store.ListCallsigns() {
		if existing.Name == name {
			return domain.Callsign{}, ErrCallsignExists
		}
	}
	s.store.SaveCallsign(cs)
	return cs, nil
}

// CreateShift 创建值守班次，检查时间重叠。
func (s *Scheduler) CreateShift(stationID, callsignID string, start, end time.Time) (domain.Shift, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !start.Before(end) {
		return domain.Shift{}, ErrInvalidTimeRange
	}
	// 检查电台和呼号是否存在
	if _, err := s.store.GetStation(stationID); err != nil {
		return domain.Shift{}, ErrStationNotFound
	}
	if _, err := s.store.GetCallsign(callsignID); err != nil {
		return domain.Shift{}, ErrCallsignNotFound
	}

	// 查询重叠：分别检查电台和呼号
	overlapping := s.store.FindOverlappingShifts(stationID, "", start, end)
	if len(overlapping) > 0 {
		return domain.Shift{}, ErrOverlap
	}
	overlapping = s.store.FindOverlappingShifts("", callsignID, start, end)
	if len(overlapping) > 0 {
		return domain.Shift{}, ErrOverlap
	}

	sh := domain.Shift{
		StationID:  stationID,
		CallsignID: callsignID,
		Start:      start,
		End:        end,
	}
	sh = s.store.CreateShift(sh)
	return sh, nil
}

// CheckIn 人员签到。
func (s *Scheduler) CheckIn(shiftID int64, checkTime time.Time) (domain.Shift, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sh, err := s.store.GetShift(shiftID)
	if err != nil {
		return domain.Shift{}, ErrShiftNotFound
	}
	if sh.ActualEnd != nil { // 已提前结束
		return domain.Shift{}, ErrShiftEnded
	}
	if sh.CheckInTime != nil { // 已经签到
		return domain.Shift{}, errors.New("班次已签到")
	}
	// 检查签到时间窗口：允许提前 checkInLead 至班次结束
	if checkTime.Before(sh.Start.Add(-checkInLead)) || checkTime.After(sh.End) {
		return domain.Shift{}, ErrCheckInNotAllowed
	}
	// 注意：如果当前时间已超过班次结束时间，则不允许签到（除非时间窗口包含过去？但已结束班次不能签到）
	// 这里通过检查 checkTime <= End 已经隐含，但若 End 已过，checkTime 很难小于 End，因为现在时间已过。
	// 我们额外检查：如果班次已经正常结束（当前时间 > End），则不允许签到。
	if s.clock.Now().After(sh.End) {
		return domain.Shift{}, ErrShiftEnded
	}

	sh.CheckInTime = &checkTime
	if err := s.store.UpdateShift(sh); err != nil {
		return domain.Shift{}, err
	}
	return sh, nil
}

// EndShift 提前结束班次。
func (s *Scheduler) EndShift(shiftID int64, endTime time.Time) (domain.Shift, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sh, err := s.store.GetShift(shiftID)
	if err != nil {
		return domain.Shift{}, ErrShiftNotFound
	}
	if sh.ActualEnd != nil {
		return domain.Shift{}, ErrShiftEnded
	}
	// 检查提前结束时间有效性：必须在班次开始之后且在原始结束之前
	if !endTime.After(sh.Start) || !endTime.Before(sh.End) {
		return domain.Shift{}, ErrEndTimeInvalid
	}
	// 可选：如果已签到，提前结束时间不能早于签到时间；未签到时不做限制。
	// 为了简单，我们检查若已签到则结束时间不能早于签到时间。
	if sh.CheckInTime != nil && endTime.Before(*sh.CheckInTime) {
		return domain.Shift{}, ErrEndTimeInvalid
	}

	sh.ActualEnd = &endTime
	if err := s.store.UpdateShift(sh); err != nil {
		return domain.Shift{}, err
	}
	return sh, nil
}

// GetOccupancy 查询呼号占用情况，返回按开始时间和班次 ID 排序的班次列表。
func (s *Scheduler) GetOccupancy(callsignID string, from, to *time.Time) ([]domain.Shift, error) {
	if _, err := s.store.GetCallsign(callsignID); err != nil {
		return nil, ErrCallsignNotFound
	}
	shifts := s.store.ListShiftsByCallsign(callsignID, from, to)
	// 稳定排序：按开始时间升序，若相同则按 ID 升序
	sort.SliceStable(shifts, func(i, j int) bool {
		if shifts[i].Start.Equal(shifts[j].Start) {
			return shifts[i].ID < shifts[j].ID
		}
		return shifts[i].Start.Before(shifts[j].Start)
	})
	return shifts, nil
}

func (s *Scheduler) ListStations() []domain.Station {
	return s.store.ListStations()
}

func (s *Scheduler) ListCallsigns() []domain.Callsign {
	return s.store.ListCallsigns()
}

// generateID 在服务实例内生成稳定递增的唯一 ID。
func (s *Scheduler) generateID(prefix string) string {
	s.nextID++
	return fmt.Sprintf("%s_%d", prefix, s.nextID)
}
