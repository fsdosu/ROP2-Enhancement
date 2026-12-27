package model

import (
	"os"
	"rop2-api/utils"
	"strings"
	"testing"
)

func TestMovePrivateReviews(t *testing.T) {
	configDir := os.Getenv("ROP_REVIEW_FIXTURE_DIR")
	if configDir == "" {
		t.Skip("local demo only")
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(configDir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(cwd)
	utils.Init()
	if !strings.Contains(utils.Cfg.DSN, "@tcp(127.0.0.1:13306)/rop2?") {
		t.Fatal("expected local demo")
	}
	utils.Cfg.MigrateDb = false
	Init()
	original := db
	db = original.Begin()
	if db.Error != nil {
		t.Fatal(db.Error)
	}
	defer func() { db.Rollback(); db = original }()
	from := GetInterviewById(1)
	target := GetInterviewById(6)
	if from == nil || target == nil {
		t.Fatal("missing local fixtures")
	}
	var row InterviewSchedule
	if err := db.Where("interview = ?", 1).Last(&row).Error; err != nil {
		t.Fatal(err)
	}
	reviews := map[string]string{"review-A": "推荐", "review-B": "待定"}
	for user, pref := range reviews {
		if ok, err := UpdateScheduleNote(1, row.Id, user, user, &pref); err != nil || !ok {
			t.Fatal(err)
		}
	}
	if err := AssignInterviewSchedule(*target, from, row.ZjuId); err != nil {
		t.Fatal(err)
	}
	if ok, err := UpdateScheduleNote(1, row.Id, "review-A", "stale", nil); err != nil || ok {
		t.Fatal("stale save")
	}
	for user, pref := range reviews {
		rows, err := GetScheduleNotes(6, user)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, v := range rows {
			if v.Id == row.Id && v.Note == user && v.Preference == pref {
				found = true
			}
		}
		if !found {
			t.Fatal("lost private review")
		}
	}

	// 删除并在原场或同一轮的其他场次重新添加。所有更改随外层事务回滚。
	check := func(iv uint32, user, note, pref string, restored bool) uint32 {
		t.Helper()
		rows, err := GetScheduleNotes(iv, user)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range rows {
			if v.ZjuId == row.ZjuId {
				if v.Note != note || v.Preference != pref || v.Restored != restored {
					t.Fatalf("unexpected review in interview %d for %s", iv, user)
				}
				return v.Id
			}
		}
		t.Fatal("missing schedule")
		return 0
	}
	DeleteInterviewSchedule(6, row.ZjuId)
	if err := AssignInterviewSchedule(*target, nil, row.ZjuId); err != nil {
		t.Fatal(err)
	}
	for user, pref := range reviews {
		check(6, user, user, pref, true)
	}
	check(6, "review-C", "", "", false)
	if ok, err := UpdateScheduleNote(6, row.Id, "review-A", "stale", nil); err != nil || ok {
		t.Fatal("removed schedule accepted")
	}
	DeleteInterviewSchedule(6, row.ZjuId)
	if err := AssignInterviewSchedule(*from, nil, row.ZjuId); err != nil {
		t.Fatal(err)
	}
	newID := check(1, "review-A", "review-A", "推荐", true)
	empty := ""
	if ok, err := UpdateScheduleNote(1, newID, "review-A", "", &empty); err != nil || !ok {
		t.Fatal("clear failed")
	}
	DeleteInterviewSchedule(1, row.ZjuId)
	if err := AssignInterviewSchedule(*from, nil, row.ZjuId); err != nil {
		t.Fatal(err)
	}
	check(1, "review-A", "", "", false)
	check(1, "review-B", "review-B", "待定", true)
	// 在空场次中分别只更换一个维度，检查隔离。
	for _, change := range []map[string]any{{"step": 2}, {"depart": 2}, {"form": 3}} {
		if err := db.Model(&Interview{}).Where("id = ?", 6).Updates(map[string]any{"step": 1, "depart": 3, "form": 1}).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&Interview{}).Where("id = ?", 6).Updates(change).Error; err != nil {
			t.Fatal(err)
		}
		if err := addInterviewSchedule(db, 6, row.ZjuId); err != nil {
			t.Fatal(err)
		}
		check(6, "review-B", "", "", false)
		DeleteInterviewSchedule(6, row.ZjuId)
	}
}
