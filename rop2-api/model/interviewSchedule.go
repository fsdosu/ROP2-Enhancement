package model

import (
	"rop2-api/utils"
	"time"

	"gorm.io/gorm"
)

type InterviewSchedule struct {
	Id uint32 `json:"id" gorm:"primaryKey;autoIncrement"` //面试安排id

	ZjuId     PersonId `json:"zjuId" gorm:"type:char(10);uniqueIndex:uni_zjuId_interview"` //学号
	Interview uint32   `json:"interview" gorm:"not null;uniqueIndex:uni_zjuId_interview"`  //面试id，同样指定了此次面试安排归属组织、表单、部门、阶段
	Note      *string  `json:"-" gorm:"type:text"`                                         //仅后台可见，区别于整场面试的公开说明

	CreateAt time.Time `json:"createAt" gorm:"not null;autoCreateTime"`
	UpdateAt time.Time `json:"updateAt" gorm:"not null;autoUpdateTime"`
}

// 查询报名指定面试的所有学号
func GetScheduledIds(interviewId uint32) []PersonId {
	var result []PersonId
	db.Model(&InterviewSchedule{}).Where("interview = ?", interviewId).Pluck("zju_id", &result)
	return result
}

type ScheduleNote struct {
	Id    uint32   `json:"id"`
	ZjuId PersonId `json:"zjuId"`
	Note  string   `json:"note"`
}

func GetScheduleNotes(interviewId uint32) ([]ScheduleNote, error) {
	rows := make([]ScheduleNote, 0)
	err := db.Model(&InterviewSchedule{}).
		Select("id, zju_id, COALESCE(note, '') AS note").
		Where("interview = ?", interviewId).Order("zju_id").Scan(&rows).Error
	return rows, err
}

func UpdateScheduleNote(interviewId, scheduleId uint32, note string) (bool, error) {
	// 同时限定场次和报名记录，防止旧页面写入已移除后重新添加的记录。
	query := db.Model(&InterviewSchedule{}).Where("interview = ? AND id = ?", interviewId, scheduleId)
	res := query.Session(&gorm.Session{}).Update("note", note)
	if res.Error != nil || res.RowsAffected > 0 {
		return res.RowsAffected > 0, res.Error
	}
	// MySQL 重复写入相同值时可能返回 0 行。
	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

func DeleteInterviewSchedule(interviewId uint32, zjuId PersonId) {
	db.Where("interview = ? AND zju_id = ?", interviewId, zjuId).Delete(&InterviewSchedule{})
}

// 添加指定的面试信息，将检查时间（该面试必须未开始）、冻结和可用容量（使用事务查询、插入）。
//
// 注意不检查指定的学生是否有权限选择面试，也不检查其是否选择过面试，只检查面试能否再加人
func AddInterviewScheduleChecked(interviewInst Interview, zjuId PersonId) (code int, obj any) {
	err := db.Transaction(func(tx *gorm.DB) error {
		iv, err := lockInterview(tx, interviewInst.Id)
		if err != nil {
			return err
		}
		if iv.Depart != interviewInst.Depart {
			code, obj = utils.Message("面试部门已更改，请重新选择", 400, 35)
			return nil
		}
		if iv.StartAt.Before(time.Now()) {
			code, obj = utils.Message("面试已开始", 400, 32)
			return nil
		}
		switch iv.Status {
		case Frozen:
			code, obj = utils.Message("面试已冻结", 400, 33)
			return nil
		case Auto:
			var usedCapacity int64
			if err := tx.Model(&InterviewSchedule{}).Where("interview = ?", iv.Id).Count(&usedCapacity).Error; err != nil {
				return err
			}
			if usedCapacity >= int64(iv.Capacity) {
				code, obj = utils.Message("面试已满", 400, 34)
				return nil
			}
		case UnlimitedCapacity:
		default:
			code, obj = utils.Message("面试状态未知", 500, 32)
			return nil
		}
		return addInterviewSchedule(tx, iv.Id, zjuId)
	})
	if err != nil {
		return utils.MessageInternalError()
	}
	if code != 0 {
		return code, obj
	}
	return utils.Success()
}

// 管理员手动安排仍可超额。若编辑刚改了部门，保留原报名和备注。
func AssignInterviewSchedule(target Interview, previous *Interview, zjuId PersonId) error {
	return db.Transaction(func(tx *gorm.DB) error {
		iv, err := lockInterview(tx, target.Id)
		if err != nil {
			return err
		}
		if iv.Depart != target.Depart {
			return ErrInterviewChanged
		}
		if previous != nil {
			if previous.Id == iv.Id {
				return nil
			}
			if err := tx.Where("interview = ? AND zju_id = ?", previous.Id, zjuId).Delete(&InterviewSchedule{}).Error; err != nil {
				return err
			}
		}
		return addInterviewSchedule(tx, iv.Id, zjuId)
	})
}

func addInterviewSchedule(tx *gorm.DB, interviewId uint32, zjuId PersonId) error {
	return tx.Select("interview", "zju_id").Create(&InterviewSchedule{Interview: interviewId, ZjuId: zjuId}).Error
}

// 查看对于指定志愿是否安排了面试
func GetInterviewByIntent(formId uint32, zjuId PersonId, depart uint32, step StepType) *Interview {
	var iv Interview
	result := db.
		Model(&Interview{}).
		Where("interviews.form = ? AND interviews.depart = ? AND interviews.step = ?", formId, depart, step).
		Joins("JOIN interview_schedules ON interviews.id = interview_schedules.interview AND interview_schedules.zju_id = ?", zjuId).
		First(&iv)
	if result.Error != nil || iv.Id <= 0 { //没有找到
		return nil
	}
	return &iv
}
