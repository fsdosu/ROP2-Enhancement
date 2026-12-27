-- Upgrade from the shared-note release. No author can be inferred for legacy notes.
CREATE TABLE IF NOT EXISTS interview_reviews (
  form INT UNSIGNED NOT NULL,
  depart INT UNSIGNED NOT NULL,
  step TINYINT NOT NULL,
  zju_id CHAR(10) NOT NULL,
  author_id VARBINARY(40) NOT NULL,
  last_schedule_id INT UNSIGNED NOT NULL,
  note TEXT NOT NULL,
  preference VARCHAR(16) NOT NULL DEFAULT '',
  PRIMARY KEY (form, depart, step, zju_id, author_id),
  FOREIGN KEY (form) REFERENCES forms(id) ON UPDATE CASCADE ON DELETE CASCADE,
  FOREIGN KEY (depart) REFERENCES departs(id) ON UPDATE CASCADE ON DELETE CASCADE,
  FOREIGN KEY (zju_id) REFERENCES people(zju_id) ON UPDATE CASCADE ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
