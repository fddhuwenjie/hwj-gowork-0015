package service

import (
	"sync"
	"testing"
	"time"

	"radioscheduler/internal/domain"
	"radioscheduler/internal/storage"
)

type fakeClock struct {
	t time.Time
}

func (f *fakeClock) Now() time.Time {
	return f.t
}

func newTestScheduler(now time.Time) *Scheduler {
	store := storage.NewMemoryStore()
	clk := &fakeClock{t: now}
	return NewScheduler(store, clk)
}

func registerTestEntities(s *Scheduler) (string, string, error) {
	st, err := s.RegisterStation("测试电台")
	if err != nil {
		return "", "", err
	}
	cs, err := s.RegisterCallsign("TEST1")
	if err != nil {
		return "", "", err
	}
	return st.ID, cs.ID, nil
}

func TestCreateShiftOverlapStation(t *testing.T) {
	now := time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC)
	s := newTestScheduler(now)
	stID, csID, _ := registerTestEntities(s)

	start1 := now.Add(1 * time.Hour)
	end1 := start1.Add(2 * time.Hour)
	_, err := s.CreateShift(stID, csID, start1, end1)
	if err != nil {
		t.Fatalf("第一次创建班次失败: %v", err)
	}

	// 同一电台重叠班次
	start2 := start1.Add(1 * time.Hour)
	end2 := start2.Add(2 * time.Hour)
	_, err = s.CreateShift(stID, csID, start2, end2)
	if err != ErrOverlap {
		t.Fatalf("期望重叠错误 ErrOverlap，实际: %v", err)
	}
}

func TestCreateShiftOverlapCallsign(t *testing.T) {
	now := time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC)
	s := newTestScheduler(now)
	stID, csID, _ := registerTestEntities(s)
	// 创建第二个电台
	st2, _ := s.RegisterStation("另一个电台")

	start1 := now.Add(1 * time.Hour)
	end1 := start1.Add(2 * time.Hour)
	_, err := s.CreateShift(stID, csID, start1, end1)
	if err != nil {
		t.Fatalf("第一次创建班次失败: %v", err)
	}

	// 不同电台但同一呼号重叠
	start2 := start1.Add(30 * time.Minute)
	end2 := start2.Add(1 * time.Hour)
	_, err = s.CreateShift(st2.ID, csID, start2, end2)
	if err != ErrOverlap {
		t.Fatalf("期望重叠错误 ErrOverlap，实际: %v", err)
	}
}

func TestCreateShiftDifferentCallsignDifferentStationAllowed(t *testing.T) {
	now := time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC)
	s := newTestScheduler(now)
	stID, csID, _ := registerTestEntities(s)
	// 第二个电台与第二个呼号
	st2, _ := s.RegisterStation("另一个电台")
	cs2, _ := s.RegisterCallsign("TEST2")

	start := now.Add(1 * time.Hour)
	end := start.Add(2 * time.Hour)

	// 电台1 + 呼号1 的班次
	if _, err := s.CreateShift(stID, csID, start, end); err != nil {
		t.Fatalf("第一次创建班次失败: %v", err)
	}

	// 不同电台、不同呼号、时间完全重叠，属于合法排班，应当成功
	sh2, err := s.CreateShift(st2.ID, cs2.ID, start, end)
	if err != nil {
		t.Fatalf("不同呼号在不同电台的重叠排班应当成功，实际失败: %v", err)
	}
	if sh2.ID == 0 {
		t.Fatal("班次未创建")
	}
}

func TestCheckInBoundary(t *testing.T) {
	now := time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC)
	s := newTestScheduler(now)
	stID, csID, _ := registerTestEntities(s)

	start := now.Add(1 * time.Hour)
	end := start.Add(2 * time.Hour)
	sh, err := s.CreateShift(stID, csID, start, end)
	if err != nil {
		t.Fatalf("创建班次失败: %v", err)
	}

	// 允许的最早签到时间 = start - 15分钟
	earliest := start.Add(-15 * time.Minute)
	// 恰好等于最早时间，应该允许
	_, err = s.CheckIn(sh.ID, earliest)
	if err != nil {
		t.Fatalf("最早边界签到失败: %v", err)
	}

	// 重新创建班次测试最晚时间
	s = newTestScheduler(now)
	stID, csID, _ = registerTestEntities(s)
	sh, _ = s.CreateShift(stID, csID, start, end)
	// 允许的最晚签到时间 = end
	_, err = s.CheckIn(sh.ID, end)
	if err != nil {
		t.Fatalf("最晚边界签到失败: %v", err)
	}

	// 超出边界：早于最早时间
	s = newTestScheduler(now)
	stID, csID, _ = registerTestEntities(s)
	sh, _ = s.CreateShift(stID, csID, start, end)
	_, err = s.CheckIn(sh.ID, earliest.Add(-time.Nanosecond))
	if err != ErrCheckInNotAllowed {
		t.Fatalf("期望 ErrCheckInNotAllowed，实际: %v", err)
	}

	// 晚于结束时间
	s = newTestScheduler(now)
	stID, csID, _ = registerTestEntities(s)
	sh, _ = s.CreateShift(stID, csID, start, end)
	_, err = s.CheckIn(sh.ID, end.Add(time.Nanosecond))
	if err != ErrCheckInNotAllowed {
		t.Fatalf("期望 ErrCheckInNotAllowed，实际: %v", err)
	}
}

func TestEndShiftReleaseAndRecreate(t *testing.T) {
	now := time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC)
	s := newTestScheduler(now)
	stID, csID, _ := registerTestEntities(s)

	start := now.Add(1 * time.Hour)
	end := start.Add(4 * time.Hour)
	sh, err := s.CreateShift(stID, csID, start, end)
	if err != nil {
		t.Fatalf("创建班次失败: %v", err)
	}

	// 提前结束，释放后半段时间
	earlyEnd := start.Add(2 * time.Hour)
	_, err = s.EndShift(sh.ID, earlyEnd)
	if err != nil {
		t.Fatalf("提前结束失败: %v", err)
	}

	// 现在可以创建与释放时间重叠的新班次
	newStart := earlyEnd
	newEnd := newStart.Add(1 * time.Hour)
	_, err = s.CreateShift(stID, csID, newStart, newEnd)
	if err != nil {
		t.Fatalf("释放后创建重叠班次失败: %v", err)
	}
}

func TestOccupancySorting(t *testing.T) {
	now := time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC)
	s := newTestScheduler(now)
	stID, csID, _ := registerTestEntities(s)

	// 创建多个班次，故意乱序开始时间，且有一个相同开始时间
	start1 := now.Add(2 * time.Hour)
	end1 := start1.Add(1 * time.Hour)
	start2 := start1.Add(-1 * time.Hour) // 更早
	end2 := start2.Add(1 * time.Hour)
	start3 := start1 // 与 start1 相同
	end3 := start3.Add(30 * time.Minute)

	s.store.CreateShift(domain.Shift{StationID: stID, CallsignID: csID, Start: start2, End: end2}) // ID 1
	s.store.CreateShift(domain.Shift{StationID: stID, CallsignID: csID, Start: start1, End: end1}) // ID 2
	s.store.CreateShift(domain.Shift{StationID: stID, CallsignID: csID, Start: start3, End: end3}) // ID 3

	// 查询无时间范围
	result, err := s.GetOccupancy(csID, nil, nil)
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if len(result) != 3 {
		t.Fatalf("期望 3 个班次，实际 %d", len(result))
	}
	// 期望顺序：按开始时间升序，相同则按 ID 升序
	if result[0].ID != 1 || result[1].ID != 2 || result[2].ID != 3 {
		t.Fatalf("排序错误: %+v", result)
	}
}

func TestOccupancySupportsOneSidedTimeRanges(t *testing.T) {
	now := time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC)
	s := newTestScheduler(now)
	stID, csID, _ := registerTestEntities(s)
	_, _ = s.CreateShift(stID, csID, now.Add(time.Hour), now.Add(2*time.Hour))
	from := now.Add(90 * time.Minute)
	to := now.Add(90 * time.Minute)
	if got, err := s.GetOccupancy(csID, &from, nil); err != nil || len(got) != 1 {
		t.Fatalf("仅指定起始时间查询失败: len=%d err=%v", len(got), err)
	}
	if got, err := s.GetOccupancy(csID, nil, &to); err != nil || len(got) != 1 {
		t.Fatalf("仅指定结束时间查询失败: len=%d err=%v", len(got), err)
	}
}

func TestConcurrentOverlappingShiftHasSingleWinner(t *testing.T) {
	now := time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC)
	s := newTestScheduler(now)
	stID, csID, _ := registerTestEntities(s)
	start := now.Add(time.Hour)
	end := start.Add(time.Hour)
	begin := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-begin
			_, err := s.CreateShift(stID, csID, start, end)
			errs <- err
		}()
	}
	close(begin)
	wg.Wait()
	close(errs)
	successes := 0
	for err := range errs {
		if err == nil {
			successes++
		} else if err != ErrOverlap {
			t.Fatalf("竞争失败方应返回 ErrOverlap，实际 %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("重叠班次应只有一个创建成功，实际 %d", successes)
	}
}
