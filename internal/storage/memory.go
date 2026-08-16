package storage

import (
	"errors"
	"sync"
	"time"

	"radioscheduler/internal/domain"
)

var (
	ErrStationNotFound  = errors.New("电台不存在")
	ErrCallsignNotFound = errors.New("呼号不存在")
	ErrShiftNotFound    = errors.New("班次不存在")
)

// MemoryStore 线程安全的内存存储实现。
type MemoryStore struct {
	mu          sync.RWMutex
	stations    map[string]domain.Station
	callsigns   map[string]domain.Callsign
	shifts      map[int64]domain.Shift
	nextShiftID int64
}

// NewMemoryStore 创建一个新的内存存储实例。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		stations:    make(map[string]domain.Station),
		callsigns:   make(map[string]domain.Callsign),
		shifts:      make(map[int64]domain.Shift),
		nextShiftID: 1,
	}
}

// SaveStation 保存电台，若已存在则覆盖。
func (s *MemoryStore) SaveStation(st domain.Station) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stations[st.ID] = st
}

// GetStation 根据 ID 获取电台。
func (s *MemoryStore) GetStation(id string) (domain.Station, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if st, ok := s.stations[id]; ok {
		return st, nil
	}
	return domain.Station{}, ErrStationNotFound
}

// ListStations 返回所有电台。
func (s *MemoryStore) ListStations() []domain.Station {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]domain.Station, 0, len(s.stations))
	for _, st := range s.stations {
		list = append(list, st)
	}
	return list
}

// SaveCallsign 保存呼号，若已存在则覆盖。
func (s *MemoryStore) SaveCallsign(c domain.Callsign) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.callsigns[c.ID] = c
}

// GetCallsign 根据 ID 获取呼号。
func (s *MemoryStore) GetCallsign(id string) (domain.Callsign, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if c, ok := s.callsigns[id]; ok {
		return c, nil
	}
	return domain.Callsign{}, ErrCallsignNotFound
}

// ListCallsigns 返回所有呼号。
func (s *MemoryStore) ListCallsigns() []domain.Callsign {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]domain.Callsign, 0, len(s.callsigns))
	for _, c := range s.callsigns {
		list = append(list, c)
	}
	return list
}

// CreateShift 生成新班次 ID 并保存班次。
func (s *MemoryStore) CreateShift(sh domain.Shift) domain.Shift {
	s.mu.Lock()
	defer s.mu.Unlock()
	sh.ID = s.nextShiftID
	s.nextShiftID++
	s.shifts[sh.ID] = sh
	return sh
}

// UpdateShift 更新指定班次，若不存在则返回错误。
func (s *MemoryStore) UpdateShift(sh domain.Shift) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.shifts[sh.ID]; !ok {
		return ErrShiftNotFound
	}
	s.shifts[sh.ID] = sh
	return nil
}

// GetShift 根据 ID 获取班次。
func (s *MemoryStore) GetShift(id int64) (domain.Shift, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if sh, ok := s.shifts[id]; ok {
		return sh, nil
	}
	return domain.Shift{}, ErrShiftNotFound
}

// FindOverlappingShifts 查找与给定电台或呼号在指定时间区间有重叠的班次。
// 参数 stationID 和 callsignID 不能同时为空，否则返回空。
func (s *MemoryStore) FindOverlappingShifts(stationID, callsignID string, start, end time.Time) []domain.Shift {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if stationID == "" && callsignID == "" {
		return nil
	}
	var result []domain.Shift
	for _, sh := range s.shifts {
		if (stationID != "" && sh.StationID == stationID) || (callsignID != "" && sh.CallsignID == callsignID) {
			// 重叠条件：班次有效区间与查询区间相交
			// 有效区间使用 EffectiveEnd，提前结束后释放的后续时段不再视为占用
			effEnd := sh.EffectiveEnd()
			if sh.Start.Before(end) && effEnd.After(start) {
				result = append(result, sh)
			}
		}
	}
	return result
}

// ListShiftsByCallsign 返回指定呼号的所有班次，可选时间范围过滤。
func (s *MemoryStore) ListShiftsByCallsign(callsignID string, from, to *time.Time) []domain.Shift {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []domain.Shift
	for _, sh := range s.shifts {
		if sh.CallsignID != callsignID {
			continue
		}
		effEnd := sh.EffectiveEnd()
		if from != nil && !effEnd.After(*from) {
			continue
		}
		if to != nil && !sh.Start.Before(*to) {
			continue
		}
		result = append(result, sh)
	}
	return result
}
