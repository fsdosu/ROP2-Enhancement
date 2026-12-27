# 技术说明

[返回首页](../README.md) · [逐文件对照](CHANGES.md)

前端使用 React 和 TypeScript，后端使用 Go、Gin 和 GORM。下面按改动清单的编号说明页面、接口和数据表之间的关系。

## 1. 逐需求技术实现与数据流说明

### ① 面试选择页文案

在 `/status/:formId`，页面根据 `GET /applicant/interview/list` 返回的场次判断是否已有预约、是否还有可报名场次。有可选场次时显示“纳新负责人已安排以下面试，请您选择一个场次报名。如无合适的面试场次，请联系纳新负责人。”本次只替换这一分支的两处称谓和选场提示。无可报名场次、确认报名等其他分支仍有“管理员”字样。文案本身不改变预约规则。

### ② 报名表二维码

`/apply/:formId?preview=1` 预览页将正常填表链接传入 `QRCodeCanvas`，原生 `size` 从 300 改为 160，保留 `level="H"`。容器沿用 Flex 居中，新增 `margin-top: 16px`。画布直接按目标尺寸生成，未使用 CSS 拉伸，也未改动链接内容。

### ③ 阶段人数与列表一致性

- **查询口径。** 原页面按单阶段分页，浏览器只拿到当前页。扩展现有 `GET /result/intents`，继续接收 `formId`、逗号分隔的 `depart`、`step`、`offset`、`limit` 和 `filter`。后端验证表单归属，按表单及所选部门关联 `intents` 与 `people`，在同一事务内按 `intents.step` 分组计数并读取当前页。
- **返回值。** 保留 `intents`、`count` 和 `filteredCount`，新增 `stepCounts`。`count` 取当前阶段总志愿数，`filteredCount` 另算姓名、学号或手机号搜索后的数量。标签和“共 X 项”采用前者的部门范围，搜索只收窄当前列表。一个人填多个部门志愿可能计入多次。
- **刷新时机。** 标签按已填表 `0`、阶段一 `1`、阶段二 `2`、已录取 `-50`、已拒绝 `-1`、已失效 `-2` 排列，缺失键补零，显示如“阶段一 (1)”。部门改变会重查，`AbortController` 取消旧请求。单条或批量调用 `POST /result/set`，传 `formId`、`intentIds`、`step`，成功后更新 `revision` 重新取数。若最后一页被移空，回到仍有数据的页。这里的“实时”指当前页面操作触发重查，未实现所有管理员之间的实时推送。

### ④ 单场面试页及场次管理

**名单、索引与导出。** `/console/interview/schedule/:interviewId` 先通过 `GET /interview/detail?id=…` 确定场次及所属表单，覆盖浏览器上次选中的表单上下文。再读取 `GET /interview/schedule?id=…&withNotes=true`，按每批最多 100 个学号请求 `GET /result?formId=…&target=…`。以学号索引答卷，按面试名单顺序显示和导出，避免逐人重复取数。

- 选中姓名时更新 `aria-current` 和高亮，通过对应表单节点的 `scrollIntoView` 平滑定位。右侧“下一阶段”按钮调用 `stopPropagation()`，点击时不切换当前阅读位置。
- 推进前用 `GET /result/intents` 按表单、部门、阶段和学号查找志愿，再比对学号、部门和面试开始时间。匹配后复用 `getNextStep` 和 `POST /result/set`，阶段一进入阶段二，阶段二进入已录取。历史名单可能保留已拒绝或已推进的人员，匹配失败时提示并停止。相同开始时间不能唯一标识场次，竞态处理见第 5 节。
- “导出表格”替换“选中全部”。空名单或答卷不全时禁用。导出姓名、学号、手机号及所有题目，**不带面试官私有备注**。单场导出对可能被识别为公式的单元格增加单引号前缀，复用 `toCsv` 处理引号与换行，在 Blob 前加 UTF-8 BOM（`\uFEFF`），通过 `downloadBlob` 下载。

**右侧备注与权限。** 默认 `GET /interview/schedule?id=…` 仍返回学号数组。传 `withNotes=true` 后返回 `{account, schedules, canEdit}`，每条包含 `id`、`zjuId`、`note`、`preference`、`restored`。这里的 `id` 是报名记录 ID。前端只向具有编辑权限的用户开放输入框，其他用户只读。

- 右侧输入框放在每份答卷的网格内，`.interview-sheets` 为滚动容器，`.schedule-note` 使用 `position: sticky` 和 `top: 16px`。阅读当前答卷时吸顶，滚到下一位后切换相应备注。
- 停输 600 毫秒、失焦、页面离开事件 `pagehide` 或组件卸载时尝试提交。每条记录串行保存，保存中继续编辑时保留最新值，失败可重试。`POST /interview/schedule/note` 的 `id` 为场次 ID，`scheduleId` 为报名记录 ID，`note` 最多 16000 字符，可用空字符串清空。
- 写入要求 `model.Maintainer` 或更高权限并校验场次所属组织。后端用登录身份确定作者，校验场次和报名 ID。保存时回传 `account` 防止换号误写，`preference` 可填推荐、待定、不推荐或空字符串。只有本人可以读取自己的记录，管理员也不例外。

**新建后修改面试。** 列表“修改”和详情“修改面试”共用 `InterviewForm`。新建走 `POST /interview/add`，修改走新增的 `POST /interview/edit`。编辑提交 `id`、`depart`、`capacity`、`location`、`startAt`、`endAt` 和可选 `comment`。界面以开始时间加持续分钟数计算结束时间，不修改表单和阶段。

- 弹窗打开时复核报名人数，已有报名则锁定部门，提醒管理员重新通知候选人。该提醒不会自动发消息。修改接口校验维护权限、表单和目标部门归属、结束时间不早于开始、容量 1 至 100、去空白后的地点 1 至 50 字，公开说明不超过 65535 字节。
- 保存时在事务内锁定场次并重算报名数，禁止容量低于已报名人数或有人报名后更换部门。用 GORM `Updates` 指定字段。候选人 `POST /applicant/interview/schedule` 和管理员 `POST /interview/schedule/add` 共用场次锁。管理员手工安排仍保留原有超额能力。重复安排同一场保留原记录，同轮直接换场时更新原报名的场次。
- 列表或详情保存成功即重取数据。`BroadcastChannel('rop-interviews')` 通知同源浏览器中的候选人页面按表单重查，另有窗口聚焦及可见页面每 30 秒刷新。跨设备同步有延迟。起止时间跨日、跨年时补充显示结束日期。

### ⑤ 附件题型从建题到下载

1. **保存题目。** 编辑器选 `attachment`，沿用题目 `id`、`title`、`desc`、`optional`。通过原有 `POST /form/edit` 保存到 `forms.children` 的 JSON 题组，`optional` 缺省为必填。无需额外题目表。
2. **上传草稿。** 候选人通过 `GET /applicant/form` 读取题目。`AttachmentField` 使用 Ant Design Upload，选择文件后先检查格式、大小和空文件，通过 `POST /applicant/attachment?formId=…&questionId=…` 上传 `multipart/form-data` 的单个 `file` 字段。成功返回 `{id, name}`。前端保存引用和原名，支持移除、重传，上传中禁用提交。草稿缓存随答案变化写入，避免空白标签页定时覆盖新答案。
3. **提交答卷。** `POST /applicant/form` 继续提交序列化的 `content`，按题号保存 `{id, name}`。前端排除隐藏的附件题，后端从首组 1 沿 `next` 和选择题揭示关系解析可见题组，兼容旧映射和有序选项数组。`SaveFullResult` 在事务中核对附件并将所选草稿转正，与答卷一并提交。替换正式件时在事务成功后清理旧文件。上传成功与提交成功是两个独立状态。
4. **查看和导出。** 简历弹窗和单场详情复用 `ResultContent`，点击原名时携带身份请求 `GET /result/attachment?id=…`，检查响应及下载头后用 Blob 保存。`formatAnswer` 为 CSV 提供原名，空值按未填处理，对公式样式的文件名加前缀。CSV 不嵌入文件内容。
5. **补齐鉴权和日志边界。** `RequireAdminWithRefresh` 调用登录校验后检查 `ctx.IsAborted()`，未登录返回 401 后不会再因 `MustGet("identity")` 触发 panic。`InitAttachments` 在 `handler.Init` 前注册，避免 `logContext` 读完整个文件请求体并记录内容。两条路由各自挂载登录或管理员中间件。JSON 写接口用 `ShouldBindJSON`，上传接口使用 `ShouldBindQuery` 和 multipart 解析。

## 2. 数据库、存储与部署注意事项

### 迁移与发布顺序

1. **先核对目标库和备份。** [`rop2-api/main.go`](../rop2-api/main.go) 中有原有的 `CountOrg() <= 0` 启动分支，会调用 `ResetDb()`。[`rop2-api/model/db.go`](../rop2-api/model/db.go) 中该函数会删除并重建数据库。正式环境应先确认连接、组织数据和恢复方案，隔离这条初始化路径，严禁以重置数据库代替迁移。
2. **按实际配置选择迁移方式。** `utils.Cfg.MigrateDb` 启用时，已有 `AutoMigrate` 包含 `Attachment` 和 `InterviewSchedule`。手工管理的已有库应先核对当前表结构，按需执行以下脚本。不要在自动迁移已建列后重复执行加列脚本。
   - [`rop2-api/sql/addInterviewScheduleNote.sql`](../rop2-api/sql/addInterviewScheduleNote.sql) 执行 `ALTER TABLE interview_schedules ADD COLUMN note TEXT NULL`。该语句没有重复执行保护，列不存在时执行一次。旧备注没有作者，原列保留，不展示或自动归属给任何账号。
   - [`rop2-api/sql/addInterviewReviews.sql`](../rop2-api/sql/addInterviewReviews.sql) 创建 `interview_reviews`。从旧版升级时先建表并核对外键，再配套更新前后端。移除报名或删除场次不会删除评价。同表单、部门、阶段重新报名后自动恢复。删除表单、部门或候选人实体会级联删除评价。
   - [`rop2-api/sql/addAttachments.sql`](../rop2-api/sql/addAttachments.sql) 通过 `CREATE TABLE IF NOT EXISTS` 创建 `attachments`，使用 InnoDB 和 utf8mb4。若表已经存在，需另行比对字段和索引，脚本不会修正旧结构。
3. **挂载持久存储后部署后端，再开放前端入口。** 后端进程相对工作目录使用 `./uploads/`。[`rop2-api/Dockerfile`](../rop2-api/Dockerfile) 的运行目录是 `/app`，[`rop2-api/compose.yml`](../rop2-api/compose.yml) 将命名卷 `rop2_uploads` 挂到 `/app/uploads`。确保运行用户有读写权限，备份和恢复要覆盖数据库与文件卷。多实例需要一致的文件视图。
4. **检查网关和构建边界。** 不把上传目录映射为静态站点。`.gitignore` 和 `.dockerignore` 分别控制 Git 与构建上下文，不提供运行时访问控制。反向代理需允许 10 MiB 文件加 multipart 封装开销。跨域部署还需让前端可读 `Content-Disposition`，否则浏览器端的下载检查可能失败。

**附件表的实际字段。** `attachments.id CHAR(36)` 为主键，`form INT UNSIGNED`、`zju_id CHAR(10)`、`question INT UNSIGNED`、`submitted BOOLEAN DEFAULT FALSE`、`name VARCHAR(255)` 均非空。唯一索引 `uni_attachment_slot (form, zju_id, question, submitted)` 允许每人每表每题各保留一份草稿和一份正式件。原名在 `name`，答卷引用在 `results.content`，文件字节只存于文件系统。迁移脚本未声明外键或级联清理。

### 已实现的六项附件安全防护

1. **身份与组织隔离。** 上传要求登录、表单开放且题号对应附件题。下载要求管理员身份，通过 `forms.owner` 限定本组织，且只允许下载已提交、仍被相应 `results.content` 引用的文件。
2. **请求大小与数量限制。** 每次只接收一个非空文件。前后端上限均为 10 MiB（10,485,760 字节），后端 `MaxBytesReader` 另预留 64 KiB 给 multipart 封装，并单独检查文件字节数。超限返回 413。
3. **格式和原名过滤。** 扩展名忽略大小写，仅允许 `.pdf`、`.png`、`.jpg`、`.jpeg`、`.webp`、`.doc`、`.docx`、`.ppt`、`.pptx`、`.zip`。后端拒绝异常名称、路径分隔符、控制字符及超过 255 字节的原名，读取前 512 字节拦截能被识别为 HTML 的内容。格式不支持时返回 400。
4. **随机命名与路径限制。** `crypto/rand` 生成 UUID v4，不用原名拼路径。严格校验 ID，独占新建文件，目录与文件创建模式分别为 `0700`、`0600`。提交和下载前用 `Lstat` 检查普通文件，拒绝符号链接等异常对象。
5. **防止伪造引用及覆盖。** 上传和提交围绕同一填表人串行处理。提交按表单、用户、题号、UUID 和原名核对归属，拒绝无效、已被替换或跨题引用的附件。重传优先更换草稿，未成功提交时保留原正式件。
6. **强制下载与缓存控制。** 响应使用 `Content-Disposition: attachment` 并通过 `mime.FormatMediaType` 编码原名，配合 `application/octet-stream`、`X-Content-Type-Options: nosniff` 和 `Cache-Control: private, no-store`，降低浏览器内联解释和缓存泄露风险。仍需防范用户下载后自行打开恶意文件。

### 合入验收与回退

- 在隔离的验收库核对旧版名单数组、带备注名单对象、部门统计、末页移空、备注清空及只读权限。测试已有报名时缩容、换部门和修改时间，核对候选人端刷新。
- 附件回归至少覆盖必填与隐藏题、10 MiB 边界和多 1 字节、违规后缀、中文同名、匿名与跨组织下载、草稿和伪造引用。比对两处下载内容与原件，检查 CSV 只包含文件名。后端已有 `TestAttachmentNames`、`TestAnonymousAttachmentDownload`、`TestAttachmentPath`、`TestAttachmentAnswers`，完整链路仍需联调。
- 回退时先停止相关写入并保留数据库与文件卷的一致备份。已含 `attachment` 的表单需核对旧客户端兼容性，避免旧版重新提交覆盖引用。优先回退入口，保留新增列、表和附件，直至确认数据处置方案。

## 3. 使用边界

- **保存边界。** 冻结、600 毫秒自动保存、失焦提交和失败重试已实现。同一账号多窗口编辑仍可能后写覆盖先写。关闭页面时的提交不能保证成功，请确认已保存。
- **阶段推进与统计。** 索引推进先查后写，服务端 `SetIntents` 按表单和志愿 ID 更新，未把原阶段与场次 ID 作为同一次写入的条件。可增加服务端条件更新与冲突提示。若业务改为按自然人去重，需同步重新定义标签、分页与导出统计口径。
- **附件安全与运维。** 现有检查不能证明真实文件格式或内容安全。后续建议增加文件签名与结构验证、隔离扫描和病毒检测，对 ZIP 及 Office 压缩容器限制递归层级、解压后体积及异常条目。再按人、组织设置速率与总量配额，记录不含正文的上传下载审计。
- **草稿与孤立文件。** 前端“删除”先移除当前答案，没有单独的服务端即时删除接口。重传或成功提交可触发相应清理，未提交的草稿、题目删除及数据库与文件系统之间的异常中断仍可能遗留文件。可增加时间字段、过期策略和定期对账，清理前先排除有效引用。

## 4. 验证范围

在剔除本地演示入口的源码副本中，前端 `tsc --noEmit --incremental false` 和后端 `go test ./...` 均通过。视频记录来自本地模拟环境。没有在目标环境验证统一认证、数据库迁移或线上部署。上文的回归清单供后续接入时使用。
