package model

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 每位候选人的每道附件题保留一份正式文件和至多一份未提交草稿。
type Attachment struct {
	Id        string   `json:"id" gorm:"type:char(36);primaryKey"`
	Form      uint32   `json:"-" gorm:"not null;uniqueIndex:uni_attachment_slot"`
	ZjuId     PersonId `json:"-" gorm:"type:char(10);not null;uniqueIndex:uni_attachment_slot"`
	Question  uint32   `json:"-" gorm:"not null;uniqueIndex:uni_attachment_slot"`
	Submitted bool     `json:"-" gorm:"not null;default:false;uniqueIndex:uni_attachment_slot"`
	Name      string   `json:"name" gorm:"type:varchar(255);not null"`
}

const UploadDir = "uploads"

var attachmentID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
var ErrInvalidAttachment = errors.New("附件无效或已被替换，请重新上传")
var ErrRequiredAttachment = errors.New("请上传所有必填附件")

func AttachmentPath(id string) (string, error) {
	if !attachmentID.MatchString(id) {
		return "", ErrInvalidAttachment
	}
	return filepath.Join(UploadDir, id), nil
}

func removeAttachment(id string) {
	path, err := AttachmentPath(id)
	if err == nil {
		if err = os.Remove(path); err != nil && !os.IsNotExist(err) {
			log.Printf("清理旧附件失败: %v", err)
		}
	}
}

// 上传和提交都先锁定同一个填表人，防止重传时覆盖已经提交的文件。
func SaveAttachmentDraft(file Attachment) error {
	var old Attachment
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&Person{}, "zju_id = ?", file.ZjuId).Error; err != nil {
			return err
		}
		if err := tx.Where("form = ? AND zju_id = ? AND question = ? AND submitted = false", file.Form, file.ZjuId, file.Question).Limit(1).Find(&old).Error; err != nil {
			return err
		}
		if old.Id != "" {
			if err := tx.Delete(&old).Error; err != nil {
				return err
			}
		}
		return tx.Create(&file).Error
	})
	if err == nil && old.Id != "" {
		removeAttachment(old.Id)
	}
	return err
}

// 只允许所属组织查看当前答卷真实引用的附件，草稿不对管理员开放。
func GetSubmittedAttachment(owner uint32, id string) (*Attachment, error) {
	var file Attachment
	err := db.Model(&Attachment{}).Select("attachments.*").
		Joins("JOIN forms ON forms.id = attachments.form AND forms.owner = ?", owner).
		Joins("JOIN results ON results.form = attachments.form AND results.zju_id = attachments.zju_id").
		Where("attachments.id = ? AND attachments.submitted = true", id).
		Where(`JSON_UNQUOTE(JSON_EXTRACT(results.content, CONCAT('$."', attachments.question, '".id'))) = attachments.id`).
		Take(&file).Error
	return &file, err
}

type questionGroup struct {
	Id       uint32
	Next     uint32
	Children []struct {
		Id       uint32
		Type     string
		Optional bool
		Choices  json.RawMessage
	}
}

func HasAttachmentQuestion(form *Form, question uint32) bool {
	var groups []questionGroup
	if json.Unmarshal([]byte(form.Children), &groups) != nil {
		return false
	}
	for _, g := range groups {
		for _, q := range g.Children {
			if q.Id == question && q.Type == "attachment" {
				return true
			}
		}
	}
	return false
}

// 与前端 calcRevealGroups 一致，支持旧版选项映射和有序选项数组。
func revealedChoices(raw, answer json.RawMessage) []uint32 {
	var labels []string
	if json.Unmarshal(answer, &labels) != nil {
		var value string
		if json.Unmarshal(answer, &value) != nil {
			return nil
		}
		labels = []string{value}
	}
	var targets map[string]uint32
	if json.Unmarshal(raw, &targets) != nil {
		var ordered []struct {
			Label  string
			Reveal uint32
		}
		if json.Unmarshal(raw, &ordered) != nil {
			return nil
		}
		targets = make(map[string]uint32)
		for _, v := range ordered {
			targets[v.Label] = v.Reveal
		}
	}
	var ids []uint32
	for _, label := range labels {
		if targets[label] != 0 {
			ids = append(ids, targets[label])
		}
	}
	return ids
}

func attachmentAnswers(children, content string) (map[uint32]Attachment, error) {
	var groups []questionGroup
	var answers map[string]json.RawMessage
	if json.Unmarshal([]byte(children), &groups) != nil || json.Unmarshal([]byte(content), &answers) != nil {
		return nil, ErrInvalidAttachment
	}
	result := make(map[uint32]Attachment)
	remaining := make(map[uint32]questionGroup)
	for _, g := range groups {
		remaining[g.Id] = g
	}
	queue := []uint32{1}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		g, ok := remaining[id]
		if !ok {
			continue
		}
		delete(remaining, id)
		if g.Next != 0 {
			queue = append(queue, g.Next)
		}
		for _, q := range g.Children {
			raw := answers[strconv.FormatUint(uint64(q.Id), 10)]
			switch q.Type {
			case "choice", "choice-depart":
				queue = append(queue, revealedChoices(q.Choices, raw)...)
			case "attachment":
				var file Attachment
				if len(raw) == 0 || string(raw) == "null" || string(raw) == `""` {
					if !q.Optional {
						return nil, ErrRequiredAttachment
					}
				} else if json.Unmarshal(raw, &file) != nil || !attachmentID.MatchString(file.Id) || file.Name == "" {
					return nil, ErrInvalidAttachment
				}
				result[q.Id] = file
			}
		}
	}
	return result, nil
}

// 与答卷同一事务提交，校验填表人、表单、题号和原文件名。事务成功后才能清理被替换文件。
func commitAttachments(tx *gorm.DB, form uint32, user PersonId, answers map[uint32]Attachment) ([]string, error) {
	if len(answers) == 0 {
		return nil, nil
	}
	var files []Attachment
	if err := tx.Where("form = ? AND zju_id = ?", form, user).Find(&files).Error; err != nil {
		return nil, err
	}
	var obsolete []string
	for q, answer := range answers {
		var selected *Attachment
		for i := range files {
			f := &files[i]
			if f.Question != q {
				continue
			}
			if f.Id == answer.Id && f.Name == answer.Name {
				selected = f
			} else if f.Submitted || answer.Id == "" {
				obsolete = append(obsolete, f.Id)
			}
		}
		if answer.Id != "" {
			if selected == nil {
				return nil, ErrInvalidAttachment
			}
			path, _ := AttachmentPath(answer.Id)
			if stat, err := os.Lstat(path); err != nil || !stat.Mode().IsRegular() {
				return nil, ErrInvalidAttachment
			}
		}
	}
	if len(obsolete) > 0 {
		if err := tx.Where("id IN ?", obsolete).Delete(&Attachment{}).Error; err != nil {
			return nil, err
		}
	}
	for _, f := range files {
		if !f.Submitted && answers[f.Question].Id == f.Id {
			if err := tx.Model(&f).Update("submitted", true).Error; err != nil {
				return nil, err
			}
		}
	}
	return obsolete, nil
}
