# 改动清单

[返回首页](../README.md) · [技术说明](TECHNICAL.md)

点击文件名可查看源码。下表包含首版功能和后续的私人评价更新。

## 五项需求

| 编号 | 正式需求 | 业务痛点与改造结果 | 涉及端 |
| --- | --- | --- | --- |
| ① | 面试选择页文案优化 | 候选人不清楚该选几场、联系谁。可报名时明确“选择一个场次报名”和“纳新负责人”。 | 纯前端 |
| ② | 报名表二维码优化 | 预览页二维码占用过多空间。缩小生成尺寸，保留链接、二维码与标题的阅读顺序。 | 纯前端 |
| ③ | 候选人各阶段人数实时统计 | 需要逐个切换阶段才能看人数。六个标签常显所选部门的志愿数，操作成功后重新统计。 | 前后端全栈 |
| ④ | 单场面试页交互与导出优化 | 查人、推进、记录评价、导出和改场次分散。按姓名定位，支持私人评价、同轮恢复、独立导出和修改面试。 | 前后端全栈 |
| ⑤ | 新增附件上传题型 | 报名材料与答卷分散，原文件重名且下载有风险。附件按题归属，后台可控下载，导出保留原名。 | 前后端全栈 |

## 逐文件对照

同一文件只列一次，括号标出同时涉及的需求。


| 需求 | 路径 | 状态 | 核心改动 |
| --- | --- | --- | --- |
| ①（兼④） | [`rop2-web/src/status/StatusPage.tsx`](../rop2-web/src/status/StatusPage.tsx) | 修改 | 调整有场次时的提示，另加已报名场次说明及多标签页刷新。 |
| ②（兼⑤） | [`rop2-web/src/apply/ApplyForm.tsx`](../rop2-web/src/apply/ApplyForm.tsx) | 修改 | 调整二维码尺寸，同时接入附件、草稿、可见题校验和提交等待。 |
| ② | [`rop2-web/src/apply/ApplyForm.scss`](../rop2-web/src/apply/ApplyForm.scss) | 修改 | 在原居中容器上增加 16px 顶部间距。 |
| ③ | [`rop2-web/src/console/result/ResultOverview.tsx`](../rop2-web/src/console/result/ResultOverview.tsx) | 修改 | 一次取回列表与阶段总数，处理筛选切换、请求取消和操作后刷新。 |
| ③ | [`rop2-api/handler/resultManage.go`](../rop2-api/handler/resultManage.go) | 修改 | 列表查询、志愿状态写入出错时返回失败，避免误报成功。 |
| ③ | [`rop2-api/model/intent.go`](../rop2-api/model/intent.go) | 修改 | 共用表单和部门条件，在同一事务中分组计数并查询当前页。 |
| ④ 索引与导出（兼备注、改场） | [`rop2-web/src/console/interview/ScheduleList.tsx`](../rop2-web/src/console/interview/ScheduleList.tsx) | 修改 | 确定所属表单，批量加载名单答卷，组织跳转、推进、导出、备注和修改入口。 |
| ④ 索引与备注 | [`rop2-web/src/console/interview/ScheduleList.scss`](../rop2-web/src/console/interview/ScheduleList.scss) | 新增 | 布局索引、独立滚动区与吸顶备注，适配窄屏。 |
| ④ 展示（兼⑤） | [`rop2-web/src/console/shared/ResultDisplay.tsx`](../rop2-web/src/console/shared/ResultDisplay.tsx) | 修改 | 抽出共享的 `ResultContent`，复用答卷渲染，处理附件下载和文件名格式化。 |
| ④ 备注 | [`rop2-web/src/console/interview/ScheduleNoteEditor.tsx`](../rop2-web/src/console/interview/ScheduleNoteEditor.tsx) | 新增 | 记录个人意向和备注，显示恢复提示、保存状态和重试入口。 |
| ④ 备注 | [`rop2-api/sql/addInterviewScheduleNote.sql`](../rop2-api/sql/addInterviewScheduleNote.sql) | 新增 | 为已有的 `interview_schedules` 表增加可空文本列 `note`。 |
| ④ 私人评价 | [`rop2-api/sql/addInterviewReviews.sql`](../rop2-api/sql/addInterviewReviews.sql) | 新增 | 创建独立的私人评价表，支持同轮重新报名恢复。 |
| ④ 备注与改场 | [`rop2-api/handler/interviewManage.go`](../rop2-api/handler/interviewManage.go) | 修改 | 扩展名单读取，新增备注及改场接口，处理管理员调整报名时的冲突。 |
| ④ 备注与改场 | [`rop2-api/model/interviewSchedule.go`](../rop2-api/model/interviewSchedule.go) | 修改 | 按表单、部门、阶段、候选人和作者保存评价，校验当前报名。 |
| ④ 改场 | [`rop2-api/model/interview.go`](../rop2-api/model/interview.go) | 修改 | 封装场次行锁，复核已报名人数及部门，按字段更新。 |
| ④ 改场 | [`rop2-web/src/api/interview.ts`](../rop2-web/src/api/interview.ts) | 修改 | 用 `saveInterview` 统一新建、修改请求和错误处理。 |
| ④ 改场 | [`rop2-web/src/console/interview/InterviewForm.tsx`](../rop2-web/src/console/interview/InterviewForm.tsx) | 新增 | 共用新建和编辑弹窗，回填、校验、提醒并广播保存结果。 |
| ④ 改场 | [`rop2-web/src/console/interview/InterviewManage.tsx`](../rop2-web/src/console/interview/InterviewManage.tsx) | 修改 | 从管理页提取表单，增加卡片修改入口和保存后列表刷新。 |
| ④ 改场 | [`rop2-web/src/console/interview/InterviewList.tsx`](../rop2-web/src/console/interview/InterviewList.tsx) | 修改 | 跨日、跨年时补充结束日期，减少时间歧义。 |
| ⑤ 题型 | [`rop2-web/src/console/shared/useForm.ts`](../rop2-web/src/console/shared/useForm.ts) | 修改 | 在题型联合中加入 `AttachmentQuestion`。 |
| ⑤ 题型 | [`rop2-web/src/console/form/PreviewWithEditor.tsx`](../rop2-web/src/console/form/PreviewWithEditor.tsx) | 修改 | 增加“附件上传”选项，保留标题、说明和必填属性。 |
| ⑤ 题型 | [`rop2-web/src/shared/FormQuestion.tsx`](../rop2-web/src/shared/FormQuestion.tsx) | 修改 | 扩充答案类型，分派附件组件和校验状态。 |
| ⑤ 题型 | [`rop2-web/src/shared/AttachmentField.tsx`](../rop2-web/src/shared/AttachmentField.tsx) | 新增 | 提供选择、上传中、原名展示、删除、重传及卸载取消。 |
| ⑤ 传输 | [`rop2-web/src/api/attachment.ts`](../rop2-web/src/api/attachment.ts) | 新增 | 前置检查文件和返回值，上传表单数据并鉴权下载。 |
| ⑤ 传输 | [`rop2-web/src/api/core.ts`](../rop2-web/src/api/core.ts) | 修改 | 新增 `postMultipart`，复用令牌处理，让浏览器生成 multipart 边界。 |
| ⑤ 传输（兼④） | [`rop2-web/src/exportUtils.ts`](../rop2-web/src/exportUtils.ts) | 修改 | 共用下载工具延时回收 Blob URL，CSV 转义工具为既有能力。 |
| ⑤ 路由 | [`rop2-api/main.go`](../rop2-api/main.go) | 修改 | 在通用请求体日志中间件前注册附件路由。 |
| ⑤ 鉴权 | [`rop2-api/handler/auth.go`](../rop2-api/handler/auth.go) | 修改 | 登录校验已中止时提前返回，避免继续读取缺失的身份。 |
| ⑤ 传输 | [`rop2-api/handler/attachment.go`](../rop2-api/handler/attachment.go) | 新增 | 注册上传、下载接口，限制请求体、安全落盘并强制下载。 |
| ⑤ 提交 | [`rop2-api/handler/applicantService.go`](../rop2-api/handler/applicantService.go) | 修改 | 传入实际表单定义，区分必填缺失、无效附件与服务端错误。 |
| ⑤ 提交 | [`rop2-api/model/result.go`](../rop2-api/model/result.go) | 修改 | 在答卷事务内确认附件归属与状态，成功后清理被替换文件。 |
| ⑤ 存储 | [`rop2-api/model/attachment.go`](../rop2-api/model/attachment.go) | 新增 | 定义元数据、题组可见性、草稿替换、正式引用及组织范围查询。 |
| ⑤ 存储 | [`rop2-api/model/db.go`](../rop2-api/model/db.go) | 修改 | 把 `Attachment` 加入已有 GORM 自动迁移列表。 |
| ⑤ 存储 | [`rop2-api/sql/addAttachments.sql`](../rop2-api/sql/addAttachments.sql) | 新增 | 创建附件元数据表及每人每题的草稿和正式件唯一约束。 |
| ⑤ 部署 | [`rop2-api/.gitignore`](../rop2-api/.gitignore) | 修改 | 忽略 `uploads/`，防止将上传物纳入源码。 |
| ⑤ 部署 | [`rop2-api/.dockerignore`](../rop2-api/.dockerignore) | 修改 | 将 `uploads/` 排除在镜像构建上下文之外。 |
| ⑤ 部署 | [`rop2-api/compose.yml`](../rop2-api/compose.yml) | 修改 | 为 `go-server` 挂载独立附件卷。 |
| ⑤ 测试 | [`rop2-api/handler/attachment_test.go`](../rop2-api/handler/attachment_test.go) | 新增 | 覆盖文件名白名单、异常名称和匿名下载返回 401。 |
| ⑤ 测试 | [`rop2-api/model/attachment_test.go`](../rop2-api/model/attachment_test.go) | 新增 | 覆盖 UUID 路径、条件题可见性、必填及无效引用。 |
