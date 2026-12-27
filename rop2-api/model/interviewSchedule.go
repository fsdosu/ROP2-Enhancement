package model

import (
	"rop2-api/utils"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type InterviewSchedule struct {
	Id uint32 `json:"id" gorm:"primaryKey;autoIncrement"` //面试安排id

	ZjuId     PersonId `json:"zjuId" gorm:"type:char(10);uniqueIndex:uni_zjuId_interview"` //学号
	Interview uint32   `json:"interview" gorm:"not null;uniqueIndex:uni_zjuId_interview"`  //面试id，同样指定了此次面试安排归属组织、表单、部门、阶段
	Note      *string  `json:"-" gorm:"type:text"`                                         //历史共享备注，不再读写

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
	Id         uint32   `json:"id"`
	ZjuId      PersonId `json:"zjuId"`
	Note       string   `json:"note"`
	Preference string   `json:"preference"`
	Restored   bool     `json:"restored"`
}

// 评价属于同一轮的候选人和作者。LastScheduleId 仅用于提示恢复，不关联报名外键。
type InterviewReview struct {
	Form           uint32   `gorm:"primaryKey;autoIncrement:false"`
	Depart         uint32   `gorm:"primaryKey;autoIncrement:false"`
	Step           StepType `gorm:"primaryKey;autoIncrement:false"`
	ZjuId          PersonId `gorm:"primaryKey;type:char(10)"`
	AuthorId       string   `gorm:"primaryKey;type:varbinary(40)"`
	LastScheduleId uint32   `gorm:"not null"`
	Note           string   `gorm:"type:text;not null"`
	Preference     string   `gorm:"type:varchar(16);not null;default:''"`
}

func GetScheduleNotes(interviewId uint32, author string) ([]ScheduleNote, error) {
	rows := make([]ScheduleNote, 0)
	err := db.Table("interview_schedules AS s").
		Select("s.id, s.zju_id, COALESCE(n.note, '') AS note, COALESCE(n.preference, '') AS preference, COALESCE(n.last_schedule_id <> s.id, 0) AS restored").
		Joins("JOIN interviews AS i ON i.id = s.interview").
		Joins("LEFT JOIN interview_reviews AS n ON n.form = i.form AND n.depart = i.depart AND n.step = i.step AND n.zju_id = s.zju_id AND n.author_id = ?", author).
		Where("s.interview = ?", interviewId).Order("s.zju_id").Scan(&rows).Error
	return rows, err
}

func UpdateScheduleNote(interviewId, scheduleId uint32, author, note string, preference *string) (bool, error) {
	err := db.Transaction(func(tx *gorm.DB) error {
		// 锁定并核对当前报名，拒绝移除前打开的旧页面写入。
		var scope struct {
			Form, Depart uint32
			Step         StepType
			ZjuId        PersonId
		}
		if err := tx.Table("interview_schedules AS s").Joins("JOIN interviews AS i ON i.id = s.interview").
			Select("i.form, i.depart, i.step, s.zju_id").Clauses(clause.Locking{Strength: "SHARE"}).
			Where("s.interview = ? AND s.id = ?", interviewId, scheduleId).Take(&scope).Error; err != nil {
			return err
		}
		row := InterviewReview{Form: scope.Form, Depart: scope.Depart, Step: scope.Step, ZjuId: scope.ZjuId, AuthorId: author, LastScheduleId: scheduleId, Note: note}
		columns := []string{"note", "last_schedule_id"}
		// 兼容只提交文字的旧页面，不覆盖已保存的意向。
		if preference != nil {
			row.Preference = *preference
			columns = append(columns, "preference")
		}
		if note == "" {
			query := tx.Where("form = ? AND depart = ? AND step = ? AND zju_id = ? AND author_id = ?", scope.Form, scope.Depart, scope.Step, scope.ZjuId, author)
			if preference == nil {
				return query.Model(&InterviewReview{}).Updates(map[string]any{"note": "", "last_schedule_id": scheduleId}).Error
			}
			if *preference == "" {
				return query.Delete(&InterviewReview{}).Error
			}
		}
		return tx.Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns(columns)}).Create(&row).Error
	})
	if err == gorm.ErrRecordNotFound {
		return false, nil
	}
	return err == nil, err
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
			// 同一志愿直接换场，保持报名主键及所有作者的私人记录。
			if previous.Form != iv.Form || previous.Depart != iv.Depart || previous.Step != iv.Step {
				return ErrInterviewChanged
			}
			moved := tx.Model(&InterviewSchedule{}).Where("interview = ? AND zju_id = ?", previous.Id, zjuId).Update("interview", iv.Id)
			if moved.Error != nil {
				return moved.Error
			}
			if moved.RowsAffected != 1 {
				return ErrInterviewChanged
			}
			return nil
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
