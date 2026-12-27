-- 未启用 GORM 自动迁移的已有数据库执行一次。新建数据库由 InterviewSchedule 模型建列。
ALTER TABLE interview_schedules ADD COLUMN note TEXT NULL;
