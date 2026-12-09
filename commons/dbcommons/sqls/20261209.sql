-- Allow retry after either table has already been migrated.
SET @column_ddl = (SELECT IF(COUNT(*) = 1, 'SELECT 1', 'ALTER TABLE `p_hismsgs` ADD COLUMN `original_msg_body` MEDIUMBLOB NULL') FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'p_hismsgs' AND COLUMN_NAME = 'original_msg_body' AND DATA_TYPE = 'mediumblob' AND IS_NULLABLE = 'YES');
PREPARE column_stmt FROM @column_ddl;
EXECUTE column_stmt;
DEALLOCATE PREPARE column_stmt;

SET @column_ddl = (SELECT IF(COUNT(*) = 1, 'SELECT 1', 'ALTER TABLE `g_hismsgs` ADD COLUMN `original_msg_body` MEDIUMBLOB NULL') FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'g_hismsgs' AND COLUMN_NAME = 'original_msg_body' AND DATA_TYPE = 'mediumblob' AND IS_NULLABLE = 'YES');
PREPARE column_stmt FROM @column_ddl;
EXECUTE column_stmt;
DEALLOCATE PREPARE column_stmt;
