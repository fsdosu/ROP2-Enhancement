package model

import (
	"time"

	"gorm.io/gorm"
)

// 候选人的某个志愿
type Intent struct {
	//自增主键，志愿id
	Id uint32 `json:"id" gorm:"primaryKey;autoIncrement"`
	//来源表单（也确定了申请的组织）
	Form uint32 `json:"form" gorm:"not null;uniqueIndex:form_zjuid_depart,sort:desc"`
	//申请人学号
	ZjuId string `json:"zjuId" gorm:"type:char(10);not null;uniqueIndex:form_zjuid_depart,sort:desc"`
	//志愿部门，可能为默认部门（如果未选择志愿部门）
	Depart uint32 `json:"depart" gorm:"not null;uniqueIndex:form_zjuid_depart"`
	//志愿排序。1~127=第n志愿
	Order int8 `json:"order" gorm:"not null"`
	//当前所在阶段。1~127=第n阶段(可重命名)
	Step StepType `json:"step" gorm:"not null;default:0"`

	CreateAt time.Time `json:"createAt" gorm:"not null;autoCreateTime"`
	UpdateAt time.Time `json:"updateAt" gorm:"not null;autoUpdateTime"`
}

func SaveIntents(formId uint32, zjuId string, intentDeparts []uint32) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&Intent{}, "form = ? AND zju_id = ?", formId, zjuId).Error; err != nil {
			return err
		}
		intents := make([]Intent, len(intentDeparts))
		for i, v := range intentDeparts {
			intents[i] = Intent{
				Form:   formId,
				ZjuId:  zjuId,
				Depart: v,
				Order:  int8(i + 1),
			}
		}
		return tx.Select("Form", "ZjuId", "Depart", "Order").Create(intents).Error
	})
}

type IntentOutline struct {
	Id     uint32 `json:"id"` //志愿id
	Name   string `json:"name"`
	ZjuId  string `json:"zjuId"`
	Phone  string `json:"phone"`
	Depart uint32 `json:"depart"`
	Order  int8   `json:"order"`

	//候选人报名的面试信息（可能为空）
	InterviewTime *time.Time `json:"interviewTime"`
}
type IntentList struct {
	Intents       []IntentOutline    `json:"intents"`
	Count         int64              `json:"count"`
	FilteredCount int64              `json:"filteredCount"`
	StepCounts    map[StepType]int64 `json:"stepCounts"`
}

func ListIntents(formId uint32, departs []uint32, step StepType, offset, limit int, filter string) (IntentList, error) {
	list := IntentList{Intents: make([]IntentOutline, 0), StepCounts: make(map[StepType]int64)}
	// 在同一事务中读取阶段统计和当前页，避免期间有志愿被移到其他阶段。
	err := db.Transaction(func(tx *gorm.DB) error {
		base := tx.Table("intents").
			Joins("INNER JOIN people ON intents.zju_id = people.zju_id").
			Where("intents.form = ? AND intents.depart IN ?", formId, departs).
			Session(&gorm.Session{})

		// 与列表的“共 X 项”一致，按部门志愿计数，不受搜索和分页影响。
		var counts []struct {
			Step  StepType
			Total int64
		}
		if err := base.Select("intents.step, COUNT(*) AS total").Group("intents.step").Scan(&counts).Error; err != nil {
			return err
		}
		for _, row := range counts {
			list.StepCounts[row.Step] = row.Total
		}
		list.Count = list.StepCounts[step]
		list.FilteredCount = list.Count
		current := base.Where("intents.step = ?", step)
		if filter != "" {
			current = current.Where("people.name REGEXP ? OR people.zju_id REGEXP ? OR people.phone REGEXP ?", filter, filter, filter)
			if err := current.Session(&gorm.Session{}).Count(&list.FilteredCount).Error; err != nil {
				return err
			}
		}

		// 只为当前页附加与志愿的表单、部门和阶段对应的面试时间。
		return current.
			Select("people.name, people.zju_id, people.phone, intents.order, intents.depart, intents.id, scheduled_interviews.start_at as InterviewTime").
			Joins("LEFT JOIN (SELECT interview_schedules.interview, interview_schedules.zju_id, interviews.* from interview_schedules INNER JOIN interviews ON interview_schedules.interview = interviews.id) `scheduled_interviews` ON scheduled_interviews.zju_id = intents.zju_id AND scheduled_interviews.form = intents.form AND scheduled_interviews.depart = intents.depart AND scheduled_interviews.step = intents.step").
			Order("intents.create_at ASC, intents.order ASC, intents.id ASC").
			Offset(offset).Limit(limit).
			Scan(&list.Intents).Error
	})
	return list, err
}

func SetIntents(formId uint32, intentIds []uint32, step StepType) error {
	return db.Transaction(func(tx *gorm.DB) error {
		return tx.Model(&Intent{}).Where("form = ? AND id IN ?", formId, intentIds).Update("step", step).Error
	})
}

func QueryIntentsOfPerson(formId uint32, zjuId string) []Intent {
	intents := make([]Intent, 0)
	db.Where("form = ? AND zju_id = ?", formId, zjuId).Order("`order` ASC").Find(&intents)
	return intents
}
