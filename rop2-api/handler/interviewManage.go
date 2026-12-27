package handler

import (
	"errors"
	"rop2-api/model"
	"rop2-api/utils"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

func interviewInit(routerGroup *gin.RouterGroup) {
	interviewGroup := routerGroup.Group("/interview", RequireAdminWithRefresh(true))

	interviewGroup.GET("", listInterviews)
	interviewGroup.GET("/detail", getInterviewDetail)
	interviewGroup.POST("/add", RequireLevel(model.Maintainer), addInterview)
	interviewGroup.POST("/edit", RequireLevel(model.Maintainer), editInterview)
	interviewGroup.POST("/delete", RequireLevel(model.Maintainer), deleteInterview)
	interviewGroup.POST("/freeze", RequireLevel(model.Maintainer), freezeInterview)

	interviewGroup.GET("/schedule", getInterviewScheduledIds)
	interviewGroup.POST("/schedule/note", RequireLevel(model.Maintainer), updateScheduleNote)
	//管理员删除/添加面试报名信息。不受冻结/满人限制
	interviewGroup.POST("/schedule/delete", RequireLevel(model.Maintainer), deleteInterviewSchedule)
	interviewGroup.POST("/schedule/add", RequireLevel(model.Maintainer), addInterviewSchedule)
}

func listInterviews(ctx *gin.Context) {
	id := ctx.MustGet("identity").(AdminIdentity)
	type Arg struct {
		FormId uint32         `form:"formId" binding:"required"`
		Step   model.StepType `form:"step"`
		Depart string         `form:"depart" binding:"required"` //格式: 1,2,3
	}
	arg := &Arg{}
	if ctx.ShouldBindQuery(arg) != nil {
		ctx.AbortWithStatusJSON(utils.MessageBindFail())
		return
	}

	formId := arg.FormId
	if !model.CheckFormOwner(id.At, formId) {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}

	departs := strings.Split(arg.Depart, ",")
	departIds := make([]uint32, len(departs))
	for i, v := range departs {
		parsedUint, _ := strconv.ParseUint(v, 10, 32)
		departIds[i] = uint32(parsedUint)
	}

	ctx.PureJSON(200, model.GetInterviews(formId, departIds, arg.Step))
}

// 根据id获取面试详情，仅限管理员
func getInterviewDetail(ctx *gin.Context) {
	id := ctx.MustGet("identity").(AdminIdentity)
	type Arg struct {
		Id uint32 `form:"id" binding:"required"`
	}
	arg := &Arg{}
	if ctx.ShouldBindQuery(arg) != nil {
		ctx.AbortWithStatusJSON(utils.MessageBindFail())
		return
	}

	interviewId := arg.Id
	qualified, interviewInst := checkInterviewOwner(id, interviewId)
	if !qualified {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}
	ctx.PureJSON(200, interviewInst)
}

// 检查指定面试是否由管理员所在组织创建
func checkInterviewOwner(id AdminIdentity, interviewId uint32) (bool, *model.Interview) {
	interviewInst := model.GetInterviewById(interviewId)
	if interviewInst == nil {
		return false, nil
	} else {
		return model.CheckFormOwner(id.At, interviewInst.Form), interviewInst
	}
}

func addInterview(ctx *gin.Context) {
	id := ctx.MustGet("identity").(AdminIdentity)
	type Arg struct {
		FormId   uint32         `json:"formId" binding:"required"`
		Depart   uint32         `json:"depart" binding:"required"`
		Step     model.StepType `json:"step" binding:"required"`
		Capacity int32          `json:"capacity"`

		Location string    `json:"location" binding:"required"`
		StartAt  time.Time `json:"startAt" binding:"required"`
		EndAt    time.Time `json:"endAt" binding:"required"`
		Comment  *string   `json:"comment"` //可选，也可能是空字符串（也存数据库，由前端再判断）
	}
	arg := &Arg{}
	if ctx.ShouldBindJSON(arg) != nil {
		ctx.AbortWithStatusJSON(utils.MessageBindFail())
		return
	}

	formId := arg.FormId
	if !model.CheckFormOwner(id.At, formId) {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}

	model.AddInterview(arg.FormId, arg.Depart, arg.Step, arg.Capacity, arg.Location, arg.StartAt, arg.EndAt, arg.Comment)
	ctx.PureJSON(200, gin.H{
		"code": 0,
	})
}

func editInterview(ctx *gin.Context) {
	var arg struct {
		Id       uint32    `json:"id" binding:"required"`
		Depart   uint32    `json:"depart" binding:"required"`
		Capacity int32     `json:"capacity"`
		Location string    `json:"location"`
		StartAt  time.Time `json:"startAt" binding:"required"`
		EndAt    time.Time `json:"endAt" binding:"required"`
		Comment  *string   `json:"comment"`
	}
	if ctx.ShouldBindJSON(&arg) != nil {
		ctx.AbortWithStatusJSON(utils.MessageBindFail())
		return
	}
	admin := ctx.MustGet("identity").(AdminIdentity)
	if ok, _ := checkInterviewOwner(admin, arg.Id); !ok {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}
	if dep := model.GetDepart(arg.Depart); dep == nil || dep.Owner != admin.At {
		ctx.AbortWithStatusJSON(utils.Message("请选择本组织的部门", 400, 42))
		return
	}
	if arg.EndAt.Before(arg.StartAt) {
		ctx.AbortWithStatusJSON(utils.Message("结束时间不能早于开始时间", 400, 43))
		return
	}
	if arg.Capacity < 1 || arg.Capacity > 100 {
		ctx.AbortWithStatusJSON(utils.Message("容量必须为 1 到 100 之间的整数", 400, 44))
		return
	}
	arg.Location = strings.TrimSpace(arg.Location)
	if arg.Location == "" || utf8.RuneCountInString(arg.Location) > 50 {
		ctx.AbortWithStatusJSON(utils.Message("地点不能为空且不能超过 50 字", 400, 45))
		return
	}
	if arg.Comment != nil && len(*arg.Comment) > 65535 {
		ctx.AbortWithStatusJSON(utils.Message("面试备注过长", 400, 46))
		return
	}
	err := model.EditInterview(arg.Id, arg.Depart, arg.Capacity, arg.Location, arg.StartAt, arg.EndAt, arg.Comment)
	switch {
	case err == nil:
		ctx.PureJSON(utils.Success())
	case errors.Is(err, model.ErrCapacityTooSmall), errors.Is(err, model.ErrBookedDepartment):
		ctx.AbortWithStatusJSON(utils.Message(err.Error(), 400, 47))
	default:
		ctx.AbortWithStatusJSON(utils.MessageInternalError())
	}
}

func deleteInterview(ctx *gin.Context) {
	id := ctx.MustGet("identity").(AdminIdentity)
	type Arg struct {
		Id uint32 `json:"id" binding:"required"`
	}
	arg := &Arg{}
	if ctx.ShouldBindJSON(arg) != nil {
		ctx.AbortWithStatusJSON(utils.MessageBindFail())
		return
	}

	interviewId := arg.Id
	if qualified, _ := checkInterviewOwner(id, interviewId); !qualified {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}

	model.DeleteInterview(interviewId)
	ctx.PureJSON(utils.Success())
}

func freezeInterview(ctx *gin.Context) {
	id := ctx.MustGet("identity").(AdminIdentity)
	type Arg struct {
		Id uint32 `json:"id" binding:"required"`
	}
	arg := &Arg{}
	if ctx.ShouldBindJSON(arg) != nil {
		ctx.AbortWithStatusJSON(utils.MessageBindFail())
		return
	}

	interviewId := arg.Id
	if qualified, _ := checkInterviewOwner(id, interviewId); !qualified {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}

	model.FreezeInterview(interviewId)
	ctx.PureJSON(utils.Success())
}

// 获取报名某场面试的所有学生
func getInterviewScheduledIds(ctx *gin.Context) {
	id := ctx.MustGet("identity").(AdminIdentity)
	type Arg struct {
		Id        uint32 `form:"id" binding:"required"`
		WithNotes bool   `form:"withNotes"`
	}
	arg := &Arg{}
	if ctx.ShouldBindQuery(arg) != nil {
		ctx.AbortWithStatusJSON(utils.MessageBindFail())
		return
	}

	interviewId := arg.Id
	if qualified, _ := checkInterviewOwner(id, interviewId); !qualified {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}

	if !arg.WithNotes {
		ctx.PureJSON(200, model.GetScheduledIds(interviewId))
		return
	}
	schedules, err := model.GetScheduleNotes(interviewId, id.ZjuId)
	if err != nil {
		ctx.AbortWithStatusJSON(utils.MessageInternalError())
		return
	}
	ctx.Header("Cache-Control", "private, no-store")
	ctx.PureJSON(200, gin.H{"account": id.ZjuId, "schedules": schedules, "canEdit": id.Level >= model.Maintainer})
}

func updateScheduleNote(ctx *gin.Context) {
	var arg struct {
		Id         uint32  `json:"id" binding:"required"`
		ScheduleId uint32  `json:"scheduleId" binding:"required"`
		Account    string  `json:"account" binding:"required"`
		Preference *string `json:"preference"`
		Note       *string `json:"note" binding:"required,max=16000"` // 允许传空字符串清空
	}
	if ctx.ShouldBindJSON(&arg) != nil {
		ctx.AbortWithStatusJSON(utils.MessageBindFail())
		return
	}
	id := ctx.MustGet("identity").(AdminIdentity)
	if qualified, _ := checkInterviewOwner(id, arg.Id); !qualified {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}
	// 防止另一个标签页切换账号后，旧编辑器把草稿写给新账号。
	if arg.Account != id.ZjuId {
		ctx.AbortWithStatusJSON(utils.Message("登录账号已变化，请刷新页面", 403, 46))
		return
	}
	if arg.Preference != nil {
		switch *arg.Preference {
		case "", "推荐", "待定", "不推荐":
		default:
			ctx.AbortWithStatusJSON(utils.MessageBindFail())
			return
		}
	}
	found, err := model.UpdateScheduleNote(arg.Id, arg.ScheduleId, id.ZjuId, *arg.Note, arg.Preference)
	if err != nil {
		ctx.AbortWithStatusJSON(utils.MessageInternalError())
		return
	}
	if !found {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}
	ctx.PureJSON(utils.Success())
}

// 管理员删除面试报名信息
func deleteInterviewSchedule(ctx *gin.Context) {
	id := ctx.MustGet("identity").(AdminIdentity)
	type Arg struct {
		Id    uint32         `json:"id" binding:"required"`
		ZjuId model.PersonId `json:"zjuId" binding:"required"`
	}
	arg := &Arg{}
	if ctx.ShouldBindJSON(arg) != nil {
		ctx.AbortWithStatusJSON(utils.MessageBindFail())
		return
	}

	interviewId := arg.Id
	if qualified, _ := checkInterviewOwner(id, interviewId); !qualified {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}

	model.DeleteInterviewSchedule(interviewId, arg.ZjuId)
	ctx.PureJSON(utils.Success())
}

// 管理员添加面试安排。无视时间、冻结、容量；但同一志愿只能有一个面试安排
func addInterviewSchedule(ctx *gin.Context) {
	id := ctx.MustGet("identity").(AdminIdentity)
	type Arg struct {
		Id    uint32         `json:"id" binding:"required"`
		ZjuId model.PersonId `json:"zjuId" binding:"required"`
	}
	arg := &Arg{}
	if ctx.ShouldBindJSON(arg) != nil {
		ctx.AbortWithStatusJSON(utils.MessageBindFail())
		return
	}

	interviewId := arg.Id
	zjuId := arg.ZjuId
	qualified, interviewInst := checkInterviewOwner(id, interviewId)
	if !qualified {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}

	intents := model.QueryIntentsOfPerson(interviewInst.Form, zjuId)
	find := false
	for _, intent := range intents {
		if intent.Depart == interviewInst.Depart && intent.Step == interviewInst.Step {
			find = true
			break
		}
	}
	if !find {
		ctx.AbortWithStatusJSON(utils.Message("候选人无此部门和阶段的志愿", 400, 41))
		return
	}

	previous := model.GetInterviewByIntent(interviewInst.Form, zjuId, interviewInst.Depart, interviewInst.Step)
	if err := model.AssignInterviewSchedule(*interviewInst, previous, zjuId); err != nil {
		if errors.Is(err, model.ErrInterviewChanged) {
			ctx.AbortWithStatusJSON(utils.Message(err.Error(), 409, 42))
		} else {
			ctx.AbortWithStatusJSON(utils.MessageInternalError())
		}
		return
	}
	ctx.PureJSON(utils.Success())
}
