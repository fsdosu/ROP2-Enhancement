-- 未启用 GORM 自动迁移的已有数据库执行一次。
CREATE TABLE IF NOT EXISTS attachments (
    id CHAR(36) NOT NULL PRIMARY KEY,
    form INT UNSIGNED NOT NULL,
    zju_id CHAR(10) NOT NULL,
    question INT UNSIGNED NOT NULL,
    submitted BOOLEAN NOT NULL DEFAULT FALSE,
    name VARCHAR(255) NOT NULL,
    UNIQUE KEY uni_attachment_slot (form, zju_id, question, submitted)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
