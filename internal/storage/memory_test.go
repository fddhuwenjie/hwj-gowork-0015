package storage

import (
	"testing"
	"time"

	"radioscheduler/internal/domain"
)

func TestMemoryStoreBasic(t *testing.T) {
	store := NewMemoryStore()
	st := domain.Station{ID: "st1", Name: "电台1"}
	store.SaveStation(st)
	got, err := store.GetStation("st1")
	if err != nil || got.Name != st.Name {
		t.Fatalf("获取电台失败: %v, %+v", err, got)
	}

	cs := domain.Callsign{ID: "cs1", Name: "呼号1"}
	store.SaveCallsign(cs)
	gotCs, err := store.GetCallsign("cs1")
	if err != nil || gotCs.Name != cs.Name {
		t.Fatalf("获取呼号失败: %v, %+v", err, gotCs)
	}

	sh := domain.Shift{
		StationID:  "st1",
		CallsignID: "cs1",
		Start:      time.Now(),
		End:        time.Now().Add(time.Hour),
	}
	created := store.CreateShift(sh)
	if created.ID == 0 {
		t.Fatal("班次 ID 未生成")
	}
	gotShift, err := store.GetShift(created.ID)
	if err != nil || gotShift.StationID != sh.StationID {
		t.Fatalf("获取班次失败: %v, %+v", err, gotShift)
	}
}

func TestFindOverlappingShifts(t *testing.T) {
	store := NewMemoryStore()
	now := time.Now()
	// 创建两个班次，一个电台，一个呼号，有重叠
	sh1 := domain.Shift{StationID: "st1", CallsignID: "cs1", Start: now.Add(1 * time.Hour), End: now.Add(3 * time.Hour)}
	sh1 = store.CreateShift(sh1)
	sh2 := domain.Shift{StationID: "st1", CallsignID: "cs2", Start: now.Add(2 * time.Hour), End: now.Add(4 * time.Hour)}
	sh2 = store.CreateShift(sh2)

	// 查询与 sh1 时间重叠的电台 st1 的班次，应包含两个
	overlaps := store.FindOverlappingShifts("st1", "", now.Add(1*time.Hour), now.Add(3*time.Hour))
	if len(overlaps) != 2 {
		t.Fatalf("期望 2 个重叠班次，实际 %d", len(overlaps))
	}
	// 查询与 sh2 时间不重叠的区间
	overlaps = store.FindOverlappingShifts("st1", "", now.Add(4*time.Hour), now.Add(5*time.Hour))
	if len(overlaps) != 0 {
		t.Fatalf("期望 0 个重叠班次，实际 %d", len(overlaps))
	}
}

func TestFindOverlappingShiftsRespectsEarlyEnd(t *testing.T) {
	store := NewMemoryStore()
	now := time.Now()
	// 原始班次 10:00-14:00，提前到 12:00 结束，释放 12:00 之后的时段
	earlyEnd := now.Add(3 * time.Hour)
	sh := domain.Shift{StationID: "st1", CallsignID: "cs1", Start: now.Add(1 * time.Hour), End: now.Add(5 * time.Hour), ActualEnd: &earlyEnd}
	store.CreateShift(sh)

	// 从释放时刻开始的班次不应视为重叠（按电台查询）
	overlaps := store.FindOverlappingShifts("st1", "", earlyEnd, earlyEnd.Add(time.Hour))
	if len(overlaps) != 0 {
		t.Fatalf("提前结束后释放时段仍判定重叠，期望 0 个，实际 %d", len(overlaps))
	}
	// 与原始结束时间重叠但落在提前结束之前的区间仍应判定重叠（按呼号查询）
	overlaps = store.FindOverlappingShifts("", "cs1", earlyEnd.Add(-time.Hour), now.Add(5*time.Hour))
	if len(overlaps) != 1 {
		t.Fatalf("提前结束前的占用时段应仍判定重叠，期望 1 个，实际 %d", len(overlaps))
	}
}
