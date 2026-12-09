

CREATE TABLE IF NOT EXISTS `accounts` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `account` varchar(45) DEFAULT NULL COMMENT '登录名',
  `password` varchar(45) DEFAULT NULL COMMENT '密码',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '修改时间',
  `state` tinyint DEFAULT '0' COMMENT '状态',
  `role_type` tinyint DEFAULT 0 COMMENT '角色类型',
  `parent_account` varchar(45) DEFAULT NULL COMMENT '父账号',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_account` (`account`),
  KEY `idx_parent` (`parent_account`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '管理端-账号';

CREATE TABLE IF NOT EXISTS `accountapprels` (
  `id` int NOT NULL AUTO_INCREMENT,
  `app_key` varchar(20) DEFAULT '',
  `account_id` int DEFAULT '0',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_app` (`account_id`,`app_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `androidpushconfs` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `app_key` varchar(20) DEFAULT NULL COMMENT 'appKey',
  `push_channel` varchar(10) DEFAULT NULL COMMENT '推送渠道',
  `package` varchar(100) DEFAULT NULL COMMENT 'package',
  `push_conf` varchar(5000) DEFAULT NULL COMMENT '配置参数',
  `push_ext` MEDIUMBLOB DEFAULT NULL COMMENT '其他配置',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_channel` (`app_key`,`push_channel`,`package`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = 'android推送配置';

CREATE TABLE IF NOT EXISTS `appexts` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `app_key` varchar(50) DEFAULT NULL COMMENT '应用key',
  `app_item_key` varchar(50) DEFAULT NULL COMMENT '参数key',
  `app_item_value` varchar(2048) DEFAULT NULL COMMENT '参数value',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `IDX_APPKEY_APPITEMKEY` (`app_key`,`app_item_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = 'app应用-补充配置';

CREATE TABLE IF NOT EXISTS `appnavs` (
  `id` int NOT NULL AUTO_INCREMENT,
  `app_key` varchar(50) DEFAULT NULL,
  `alias_no` varchar(50) DEFAULT NULL,
  `admin_url` varchar(200) DEFAULT NULL,
  `api_url` varchar(200) DEFAULT NULL,
  `ws_url` varchar(200) DEFAULT NULL,
  `app_url` varchar(200) DEFAULT NULL,
  `created_time` datetime(3) DEFAULT NULL,
  `updated_time` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `app_key_UNIQUE` (`app_key`),
  UNIQUE KEY `alias_no_UNIQUE` (`alias_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '应用访问地址与别名';

CREATE TABLE IF NOT EXISTS `apps` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `app_key` varchar(45) NOT NULL COMMENT '应用key',
  `app_secret` varchar(45) NOT NULL COMMENT '应用密钥 16位',
  `app_secure_key` varchar(45) NOT NULL COMMENT '安全key 16位',
  `app_status` tinyint DEFAULT '0' COMMENT '状态',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `app_type` tinyint DEFAULT '0' COMMENT '应用类型',
  `app_name` varchar(100) DEFAULT NULL COMMENT '应用名称',
  `lic_conf` varchar(2048) DEFAULT NULL COMMENT '应用授权配置',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_appkey` (`app_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = 'app应用';

CREATE TABLE IF NOT EXISTS `appnavs` (
  `id` int NOT NULL AUTO_INCREMENT,
  `app_key` varchar(50) DEFAULT NULL,
  `alias_no` varchar(50) DEFAULT NULL,
  `api_url` varchar(500) DEFAULT NULL,
  `ws_url` varchar(500) DEFAULT NULL,
  `app_url` varchar(500) DEFAULT NULL,
  `admin_url` varchar(500) DEFAULT NULL,
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `app_key_UNIQUE` (`app_key`),
  UNIQUE KEY `alias_no_UNIQUE` (`alias_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `banusers` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) NOT NULL COMMENT '用户id',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `end_time` bigint DEFAULT '0' COMMENT '结束时间 为0 为永久封禁',
  `scope_key` varchar(20) NOT NULL DEFAULT 'default' COMMENT '封禁范围 default 用户封禁；platform:该用户指定的平台封禁；device:该用户指定的设备封禁;ip:该用户指定的ip封禁',
  `scope_value` varchar(1000) DEFAULT '与scope_key配合使用',
  `ext` varchar(100) DEFAULT NULL COMMENT '封禁时携带的扩展信息',
  `app_key` varchar(20) NOT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_appkey_userid` (`app_key`,`user_id`,`scope_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '禁用用户';

CREATE TABLE IF NOT EXISTS `banuserrules` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) NOT NULL,
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  `end_time` bigint NOT NULL DEFAULT '0',
  `scope_key` varchar(20) NOT NULL DEFAULT 'default',
  `scope_value` varchar(1000) NOT NULL DEFAULT '',
  `scope_value_hash` char(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `ext` varchar(100) DEFAULT NULL,
  `app_key` varchar(20) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_ban_rule` (`app_key`,`user_id`,`scope_key`,`scope_value_hash`),
  KEY `idx_ban_rule_query` (`app_key`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `bc_hismsgs` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `conver_id` varchar(100) NOT NULL COMMENT '会话id',
  `sender_id` varchar(32) DEFAULT NULL COMMENT '发送者id',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `msg_type` varchar(50) DEFAULT NULL COMMENT '消息类型',
  `msg_id` varchar(20) NOT NULL COMMENT '消息id',
  `send_time` bigint DEFAULT NULL COMMENT '发送时间',
  `msg_seq_no` int DEFAULT NULL COMMENT '消息seq',
  `msg_body` mediumblob COMMENT '消息体',
  `app_key` varchar(20) NOT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  KEY `idx_msgid` (`app_key`,`conver_id`,`msg_id`,`send_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '广播-历史消息表';

CREATE TABLE IF NOT EXISTS `blocks` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) DEFAULT NULL COMMENT '操作人',
  `block_user_id` varchar(32) DEFAULT NULL   COMMENT '被锁定者id',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_appkey_userid` (`app_key`,`user_id`,`block_user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '锁定记录';

CREATE TABLE IF NOT EXISTS `brdinboxmsgs` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `sender_id` varchar(32) DEFAULT NULL COMMENT '发送者id',
  `send_time` bigint DEFAULT NULL COMMENT '发送时间',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `msg_body` mediumblob COMMENT '消息体',
  `app_key` varchar(32) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  KEY `idx_sendtime` (`app_key`,`send_time`),
  KEY `idx_msg_id` (`app_key`,`msg_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '广播-收件箱';

CREATE TABLE IF NOT EXISTS `chatroominfos` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `chat_id` varchar(32) DEFAULT NULL COMMENT '聊天室id',
  `chat_name` varchar(45) DEFAULT NULL COMMENT '聊天室名称',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_chatid` (`app_key`,`chat_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '聊天室信息';

CREATE TABLE IF NOT EXISTS `cmdinboxmsgs` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `send_time` bigint DEFAULT NULL COMMENT '发送时间',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `msg_body` mediumblob COMMENT '消息体',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  `target_id` varchar(32) DEFAULT NULL COMMENT '接收者id',
  `msg_type` varchar(50) DEFAULT NULL COMMENT '消息类型',
  `uniq_tag` varchar(100) DEFAULT NULL COMMENT '唯一标签',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_tag` (`app_key`,`user_id`,`uniq_tag`),
  KEY `idx_appkey_time` (`app_key`,`user_id`,`send_time`),
  KEY `idx_msg_id` (`app_key`,`user_id`,`msg_id`),
  KEY `idx_appkey` (`app_key`,`send_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = 'cmd收件箱';

CREATE TABLE IF NOT EXISTS `cmdsendboxmsgs` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `send_time` bigint DEFAULT NULL COMMENT '发送时间',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `msg_body` mediumblob COMMENT '消息体',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  `target_id` varchar(32) DEFAULT NULL COMMENT '接收者id',
  `msg_type` varchar(50) DEFAULT NULL COMMENT '消息类型',
  `uniq_tag` varchar(100) DEFAULT NULL COMMENT '唯一标签',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_tag` (`app_key`,`user_id`,`uniq_tag`),
  KEY `idx_appkey_userid_time` (`app_key`,`user_id`,`send_time`),
  KEY `idx_msg_id` (`app_key`,`user_id`,`msg_id`),
  KEY `idx_appkey` (`app_key`,`send_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = 'cmd发件箱';

CREATE TABLE IF NOT EXISTS `convercleantimes` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `conver_id` varchar(100) DEFAULT NULL COMMENT '会话id',
  `sub_channel` varchar(32) DEFAULT '',
  `channel_type` tinyint DEFAULT '0' COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `clean_time` bigint DEFAULT '0' COMMENT '清除时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_destroy` (`app_key`,`conver_id`,`sub_channel`,`channel_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '会话清理记录';

CREATE TABLE IF NOT EXISTS `conversations` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `target_id` varchar(32) DEFAULT NULL COMMENT '接收者id',
  `sub_channel` varchar(32) DEFAULT '',
  `channel_type` tinyint DEFAULT '0' COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `latest_msg_id` varchar(20) DEFAULT NULL COMMENT '最新消息id',
  `latest_msg` mediumblob COMMENT '最新消息体',
  `latest_unread_msg_index` int DEFAULT '0' COMMENT '最新未读index',
  `latest_read_msg_index` int DEFAULT '0' COMMENT '最新已读消息index',
  `latest_read_msg_id` varchar(20) DEFAULT NULL COMMENT '最新已读消息id',
  `latest_read_msg_time` bigint DEFAULT '0' COMMENT '最新已读时间',
  `sort_time` bigint DEFAULT '0' COMMENT 'sort time',
  `is_deleted` tinyint DEFAULT '0' COMMENT '是否删除 0 未删除，1已删除',
  `is_top` tinyint DEFAULT '0' COMMENT '是否置顶 0未指定，1置顶',
  `top_updated_time` bigint DEFAULT '0' COMMENT '置顶更新时间',
  `undisturb_type` tinyint DEFAULT '0' COMMENT '免打扰类型：0:取消免打扰；1:普通会话免打扰；',
  `sync_time` bigint DEFAULT '0' COMMENT '同步消息位点',
  `unread_tag` tinyint DEFAULT '0' COMMENT '未读tag',
  `conver_exts` mediumblob,
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_app_key_user_id_target_id` (`app_key`,`user_id`,`target_id`,`sub_channel`,`channel_type`),
  KEY `idx_sync_time` (`app_key`,`user_id`,`sync_time`),
  KEY `idx_update_time` (`app_key`,`user_id`,`sort_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '会话';

CREATE TABLE IF NOT EXISTS `converconfs` (
  `id` int NOT NULL AUTO_INCREMENT,
  `conver_id` varchar(100) DEFAULT '',
  `conver_type` tinyint DEFAULT '0',
  `sub_channel` varchar(32) DEFAULT '',
  `item_key` varchar(100) DEFAULT '',
  `item_value` varchar(2000) DEFAULT '',
  `item_type` tinyint DEFAULT '0',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `app_key` varchar(20) DEFAULT '',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_key` (`app_key`,`conver_id`,`conver_type`,`sub_channel`,`item_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `userconvertags` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` VARCHAR(32) NULL COMMENT '用户id',
  `tag` VARCHAR(50) NULL COMMENT 'tag',
  `tag_name` VARCHAR(50) NULL COMMENT '分组名称',
  `tag_order` INT NULL DEFAULT 0,
  `created_time` DATETIME(3) NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` DATETIME(3) NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `app_key` VARCHAR(20) NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uniq_tag` (`app_key`, `user_id`, `tag`),
  INDEX `idx_tag` (`app_key`, `user_id`, `tag_order`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '会话-分组';

CREATE TABLE IF NOT EXISTS `convertagrels` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` VARCHAR(32) NULL COMMENT '用户id',
  `tag` VARCHAR(50) NULL COMMENT 'tag',
  `target_id` VARCHAR(32) NULL COMMENT '目标id',
  `channel_type` TINYINT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `sub_channel` varchar(32) DEFAULT '',
  `created_time` DATETIME(3) NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `app_key` VARCHAR(20) NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uniq_tag_target` (`app_key`, `user_id`, `tag`, `target_id`, `channel_type`, `sub_channel`),
  KEY `idx_target` (`app_key`, `user_id`, `target_id`, `channel_type`, `sub_channel`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '会话-分组绑定关系表';

CREATE TABLE IF NOT EXISTS `msgstats` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `stat_type` TINYINT NULL DEFAULT 0 COMMENT '统计类型 1上行消息，2分发，3下行消息',
  `channel_type` TINYINT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `time_mark` BIGINT NULL COMMENT '标记时间',
  `count` INT NULL COMMENT '数量',
  `app_key` VARCHAR(20) NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uniq_mark` (`app_key` ASC, `stat_type` ASC, `channel_type` ASC, `time_mark` ASC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '统计-消息统计';

CREATE TABLE IF NOT EXISTS `msgrealtimestats` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `stat_type` tinyint DEFAULT '0' COMMENT '统计类型 1上行消息，2分发，3下行消息',
  `channel_type` tinyint DEFAULT '0' COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `time_mark` bigint DEFAULT '0' COMMENT '30秒时间标记',
  `count` int DEFAULT '0' COMMENT '数量',
  `app_key` varchar(20) DEFAULT '' COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_mark` (`app_key`,`stat_type`,`channel_type`,`time_mark`),
  KEY `idx_time_mark_id` (`time_mark`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '统计-实时消息统计';

CREATE TABLE IF NOT EXISTS `dailyactivities` (
  `id` INT NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `time_mark` BIGINT NULL COMMENT '日期时间标记',
  `count` INT NULL COMMENT '数量',
  `app_key` VARCHAR(20) NULL COMMENT '应用key',
  `created_time` DATETIME(3) NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uniq_mark` (`app_key` ASC, `time_mark` ASC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '统计-每日活跃用户统计';

CREATE TABLE IF NOT EXISTS `useractivities` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` VARCHAR(32) NULL COMMENT '用户id',
  `time_mark` BIGINT NULL COMMENT '标记点',
  `created_time` DATETIME(3) NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `count` INT NULL COMMENT '数量',
  `app_key` VARCHAR(20) NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uniq_userid` (`app_key` ASC, `time_mark` ASC, `user_id` ASC),
  INDEX `idx_time_mark_id` (`time_mark` ASC, `id` ASC),
  INDEX `idx_app_key_userid` (`app_key` ASC, `user_id` ASC, `time_mark` ASC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '统计-用户活跃统计';

CREATE TABLE IF NOT EXISTS `connectcounts` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `connect_type` TINYINT NULL DEFAULT 0,
  `time_mark` BIGINT NULL,
  `count` INT NULL,
  `app_key` VARCHAR(20) NULL,
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uniq_mark` (`app_key`, `connect_type`, `time_mark`),
  KEY `idx_time_mark_id` (`time_mark`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `fileconfs` (
  `id` int unsigned NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `app_key` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '应用key',
  `channel` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT 'oss供应商',
  `conf` json DEFAULT NULL COMMENT '配置',
  `enable` tinyint(1) DEFAULT '0' COMMENT '是否可用 0不可用，1可用',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` datetime(3) DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `app_key` (`app_key`,`channel`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT = '文件配置';

CREATE TABLE IF NOT EXISTS `g_delhismsgs` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `target_id` varchar(32) DEFAULT NULL COMMENT '目标id',
  `sub_channel` varchar(32) DEFAULT '',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `msg_time` bigint DEFAULT 0 COMMENT '消息时间',
  `msg_seq` int DEFAULT 0 COMMENT '消息seq',
  `effective_time` bigint DEFAULT 0,
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_msgid` (`app_key`,`user_id`,`target_id`,`sub_channel`,`msg_id`),
  KEY `idx_target` (`app_key`,`user_id`,`target_id`,`sub_channel`,`msg_time`),
  KEY `idx_appkey_time` (`app_key`,`msg_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '群聊-历史消息已删记录表';

CREATE TABLE IF NOT EXISTS `g_hismsgs` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `conver_id` varchar(100) DEFAULT NULL COMMENT '会话id',
  `sub_channel` varchar(32) DEFAULT '',
  `sender_id` varchar(32) DEFAULT NULL COMMENT '发送者id',
  `receiver_id` varchar(32) DEFAULT NULL COMMENT '接收者id',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `msg_type` varchar(50) DEFAULT NULL COMMENT '消息类型',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `send_time` bigint DEFAULT NULL COMMENT '发送时间',
  `msg_seq_no` int DEFAULT NULL COMMENT '消息seq',
  `msg_body` mediumblob COMMENT '消息体',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  `member_count` int DEFAULT '0' COMMENT '成员数',
  `read_count` int DEFAULT '0' COMMENT '已读数',
  `is_delete` tinyint DEFAULT '0' COMMENT '是否删除 0未删除， 1已删除',
  `is_ext` tinyint DEFAULT '0',
  `is_exset` tinyint DEFAULT '0',
  `msg_ext` mediumblob,
  `msg_exset` mediumblob,
  `destroy_time` bigint DEFAULT 0,
  `life_time_after_read` bigint DEFAULT 0,
  `is_portion` tinyint DEFAULT 0,
  `original_msg_body` mediumblob DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_appkey_converid` (`app_key`,`conver_id`,`sub_channel`,`msg_id`,`send_time`),
  KEY `idx_conver_time` (`app_key`,`conver_id`,`sub_channel`,`send_time`),
  KEY `idx_sender_time` (`app_key`,`conver_id`,`sub_channel`,`sender_id`,`send_time`),
  KEY `idx_appkey_time` (`app_key`,`send_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '群聊-历史消息表';

CREATE TABLE `g_portionrels` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `conver_id` VARCHAR(100) NULL,
  `sub_channel` VARCHAR(32) NULL DEFAULT '',
  `channel_type` TINYINT NULL DEFAULT 0,
  `user_id` VARCHAR(32) NULL,
  `msg_id` VARCHAR(32) NULL,
  `msg_time` BIGINT NULL DEFAULT 0,
  `app_key` VARCHAR(20) NULL DEFAULT '',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_msgid` (`app_key`, `conver_id`, `sub_channel`, `user_id`, `msg_id`),
  KEY `idx_msg_time` (`app_key`, `conver_id`, `sub_channel`, `user_id`, `msg_time`),
  KEY `idx_appkey_time` (`app_key`,`msg_time`)
)ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `gc_hismsgs` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `conver_id` varchar(100) DEFAULT NULL COMMENT '会话id',
  `sender_id` varchar(32) DEFAULT NULL COMMENT '发送者id',
  `receiver_id` varchar(32) DEFAULT NULL COMMENT '接收者id',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `msg_type` varchar(50) DEFAULT NULL COMMENT '消息类型',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `send_time` bigint DEFAULT NULL COMMENT '发送时间',
  `msg_seq_no` int DEFAULT NULL COMMENT '消息seq',
  `msg_body` mediumblob COMMENT '消息体',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  KEY `idx_msg` (`app_key`,`conver_id`,`channel_type`,`send_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '群聊-公告消息表';

CREATE TABLE IF NOT EXISTS `globalconfs` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `conf_key` varchar(50) DEFAULT NULL COMMENT '配置key',
  `conf_value` varchar(2000) DEFAULT NULL COMMENT '配置value',
  `created_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建者',
  `updated_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新者',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_key` (`conf_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '全局配置';

CREATE TABLE IF NOT EXISTS `globalconvers` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `conver_id` varchar(100) DEFAULT NULL COMMENT '会话id',
  `sender_id` varchar(32) DEFAULT NULL COMMENT '发送者',
  `target_id` varchar(32) DEFAULT NULL COMMENT '接收者',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `sub_channel` varchar(32) DEFAULT '',
  `updated_time` bigint DEFAULT NULL COMMENT '更新时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_conver` (`app_key`,`conver_id`,`sub_channel`,`channel_type`),
  KEY `idx_time` (`app_key`,`channel_type`,`updated_time`),
  KEY `idx_targetid` (`app_key`,`channel_type`,`target_id`,`updated_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '全局会话表';

CREATE TABLE IF NOT EXISTS `groupinfoexts` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `group_id` varchar(32) DEFAULT NULL COMMENT '群id',
  `item_key` varchar(50) DEFAULT NULL COMMENT '参数key',
  `item_value` varchar(100) DEFAULT NULL COMMENT '参数value',
  `item_type` tinyint DEFAULT '0' COMMENT '参数类型',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_appkey_groupid` (`app_key`,`group_id`,`item_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '群补充信息';

CREATE TABLE IF NOT EXISTS `groupinfos` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `group_id` varchar(64) DEFAULT NULL COMMENT '群id',
  `group_name` varchar(64) DEFAULT NULL COMMENT '群名称',
  `group_portrait` varchar(200) DEFAULT NULL COMMENT '群头像',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  `is_mute` tinyint DEFAULT '0' COMMENT '是否全局禁言，0：否；1：是；',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_appkey_groupid` (`app_key`,`group_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '群基本信息';

CREATE TABLE IF NOT EXISTS `groupmemberexts` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `group_id` varchar(32) DEFAULT NULL COMMENT '群id',
  `member_id` varchar(32) DEFAULT NULL COMMENT '群成员id',
  `item_key` varchar(50) DEFAULT NULL COMMENT '参数key',
  `item_value` varchar(100) DEFAULT NULL COMMENT '参数value',
  `item_type` tinyint DEFAULT '0' COMMENT '参数类型',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_item_key` (`app_key`,`group_id`,`member_id`,`item_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '群成员-补充信息';

CREATE TABLE IF NOT EXISTS `groupmembers` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `group_id` varchar(64) DEFAULT NULL COMMENT '群id',
  `member_id` varchar(64) DEFAULT NULL COMMENT '成员id',
  `member_type` tinyint DEFAULT '0' COMMENT '成员类型',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `app_key` varchar(45) DEFAULT NULL COMMENT '应用key',
  `is_mute` tinyint DEFAULT '0' COMMENT '是否全局禁言，0：否；1：是；',
  `is_allow` tinyint DEFAULT '0' COMMENT '是否白名单 0:非白名单用户；1:白名单用户；',
  `mute_end_at` bigint DEFAULT '0' COMMENT '禁言结束时间戳',
  `grp_display_name` varchar(100) DEFAULT '',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_appkey_grpid_memid` (`app_key`,`group_id`,`member_id`),
  KEY `idx_memberid` (`app_key`,`member_id`,`group_id`),
  KEY `idx_appkey_groupid_id` (`app_key`, `group_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '群成员';

CREATE TABLE IF NOT EXISTS `grpassistantrels` (
  `id` int NOT NULL COMMENT '主键id',
  `assistant_id` varchar(32) DEFAULT NULL COMMENT '助手id',
  `target_id` varchar(32) DEFAULT NULL COMMENT '接收者id',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_target` (`assistant_id`,`target_id`,`channel_type`,`app_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `grpsnapshots` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `app_key` varchar(20) NOT NULL COMMENT '应用key',
  `group_id` varchar(32) NOT NULL COMMENT '群id',
  `created_time` bigint DEFAULT '0' COMMENT '创建时间',
  `snapshot` mediumblob COMMENT '详情',
  PRIMARY KEY (`id`),
  KEY `idx_group_id` (`app_key`,`group_id`,`created_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '群快照';

CREATE TABLE IF NOT EXISTS `ic_conditions` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `channel_type` varchar(100) DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `msg_type` varchar(1000) DEFAULT NULL COMMENT '消息类型',
  `sender_id` varchar(1000) DEFAULT NULL COMMENT '发送者id',
  `receiver_id` varchar(1000) DEFAULT NULL COMMENT '接收者id',
  `interceptor_id` int DEFAULT NULL,
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  KEY `idx_icid` (`app_key`,`interceptor_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `inboxmsgs` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `send_time` bigint DEFAULT NULL COMMENT '发送时间',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `msg_body` mediumblob COMMENT '消息体',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  `target_id` varchar(32) DEFAULT NULL COMMENT '接收者id',
  `msg_type` varchar(50) DEFAULT NULL COMMENT '消息类型',
  PRIMARY KEY (`id`),
  KEY `IDX_USERID_MSG` (`app_key`,`user_id`,`send_time`),
  KEY `idx_msg_id` (`app_key`,`user_id`,`msg_id`),
  KEY `idx_appkey` (`app_key`,`send_time`)
) ENGINE=InnoDB AUTO_INCREMENT=45612 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '收件箱';

CREATE TABLE IF NOT EXISTS `interceptors` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `name` varchar(50) DEFAULT NULL COMMENT '名称',
  `sort` int NOT NULL DEFAULT '0',
  `request_url` varchar(500) DEFAULT NULL COMMENT '请求地址',
  `request_template` text COMMENT '请求模板',
  `succ_template` varchar(200) DEFAULT NULL COMMENT '成功模板',
  `is_async` tinyint DEFAULT '0' COMMENT '是否异步',
  `conf` varchar(2000) DEFAULT NULL,
  `intercept_type` tinyint DEFAULT '0',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `app_key` varchar(20) NOT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  KEY `idx_sort` (`app_key`,`sort`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `ioscertificates` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `package` varchar(100) DEFAULT NULL,
  `certificate` mediumblob,
  `cert_pwd` varchar(50) DEFAULT NULL COMMENT '认证密码',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `is_product` tinyint DEFAULT '0',
  `cert_path` varchar(255) DEFAULT NULL COMMENT 'cert存入路径',
  `voip_cert` mediumblob COMMENT 'voip certificate',
  `voip_cert_pwd` varchar(50) DEFAULT NULL COMMENT 'voip cert password',
  `voip_cert_path` varchar(255) DEFAULT NULL COMMENT 'voip cert path',
  `auth_type` varchar(8) NOT NULL DEFAULT 'p12',
  `p8_key_id` varchar(32) NOT NULL DEFAULT '',
  `p8_team_id` varchar(32) NOT NULL DEFAULT '',
  `p8_private_key` blob,
  `p8_key_name` varchar(255) NOT NULL DEFAULT '',
  `config_version` bigint NOT NULL DEFAULT '1',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_package` (`app_key`,`package`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `mentionmsgs` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `target_id` varchar(32) DEFAULT NULL COMMENT '接收者id',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `sub_channel` varchar(32) DEFAULT '',
  `sender_id` varchar(32) DEFAULT NULL COMMENT '发送者id',
  `mention_type` tinyint DEFAULT NULL COMMENT '类型',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `msg_time` bigint DEFAULT NULL COMMENT '消息时间',
  `msg_index` int DEFAULT NULL COMMENT '消息index',
  `is_read` tinyint DEFAULT NULL COMMENT '是否已读',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  KEY `idx_uid_tid_type` (`app_key`,`user_id`,`target_id`,`channel_type`,`sub_channel`,`msg_index`,`msg_time`),
  KEY `idx_read` (`app_key`,`user_id`,`target_id`,`channel_type`,`sub_channel`,`is_read`,`msg_time`),
  KEY `idx_user_msgid` (`app_key`,`user_id`,`target_id`,`channel_type`,`sub_channel`,`msg_id`),
  KEY `idx_target_msgid` (`app_key`, `msg_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '@消息记录';

CREATE TABLE IF NOT EXISTS `mergedmsgs` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `parent_msg_id` varchar(20) DEFAULT NULL COMMENT '父消息id',
  `from_id` varchar(32) DEFAULT NULL COMMENT '发送者',
  `target_id` varchar(32) DEFAULT NULL COMMENT '接收者',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `sub_channel` varchar(32) DEFAULT '',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `msg_time` bigint DEFAULT '0' COMMENT '消息时间',
  `msg_body` mediumblob COMMENT '消息体',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_appkey_pmsg` (`app_key`,`parent_msg_id`,`msg_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '聚合消息';

CREATE TABLE IF NOT EXISTS `msgexts` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `key` varchar(50) DEFAULT NULL COMMENT '参数key',
  `value` varchar(1000) DEFAULT NULL COMMENT '参数value',
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `app_key` varchar(45) DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_msgid` (`app_key`,`msg_id`,`key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '消息-补充内容';

CREATE TABLE IF NOT EXISTS `msgexsets` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `msg_id` VARCHAR(20) NULL COMMENT '消息id',
  `key` VARCHAR(50) NULL COMMENT 'key',
  `item` VARCHAR(100) NULL,
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `created_time` DATETIME(3) NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `app_key` VARCHAR(20) NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uniq_item` (`app_key`, `msg_id`, `key`, `item`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `p_delhismsgs` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `target_id` varchar(32) DEFAULT NULL COMMENT '接收者',
  `sub_channel` varchar(32) DEFAULT '',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `msg_time` bigint DEFAULT 0 COMMENT '消息时间',
  `msg_seq` int DEFAULT 0 COMMENT '消息seq',
  `effective_time` bigint DEFAULT 0,
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_msgid` (`app_key`,`user_id`,`target_id`,`sub_channel`,`msg_id`),
  KEY `idx_target` (`app_key`,`user_id`,`target_id`,`sub_channel`,`msg_time`),
  KEY `idx_appkey_time` (`app_key`,`msg_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '单聊-历史消息已删记录表';

CREATE TABLE IF NOT EXISTS `p_hismsgs` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `conver_id` varchar(100) DEFAULT NULL COMMENT '会话id',
  `sub_channel` varchar(32) DEFAULT '',
  `sender_id` varchar(32) DEFAULT NULL COMMENT '发送者',
  `receiver_id` varchar(32) DEFAULT NULL COMMENT '接收者',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `msg_type` varchar(50) DEFAULT NULL COMMENT '消息类型',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `send_time` bigint DEFAULT NULL COMMENT '发送时间',
  `msg_seq_no` int DEFAULT NULL COMMENT '消息seq',
  `msg_body` mediumblob COMMENT '消息体',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  `is_read` tinyint DEFAULT '0' COMMENT '是否已读 0未读，1已读',
  `read_time` bigint DEFAULT 0 COMMENT '消息已读时间', 
  `is_delete` tinyint DEFAULT '0' COMMENT '是否删除 0未删除，1已删除',
  `is_ext` tinyint DEFAULT '0',
  `is_exset` tinyint DEFAULT '0',
  `msg_ext` mediumblob,
  `msg_exset` mediumblob,
  `destroy_time` bigint DEFAULT 0,
  `life_time_after_read` bigint DEFAULT 0,
  `original_msg_body` mediumblob DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_app_key_conver_id` (`app_key`,`conver_id`,`sub_channel`,`msg_id`,`send_time`),
  KEY `idx_conver_time` (`app_key`,`conver_id`,`sub_channel`,`send_time`),
  KEY `idx_sender_time` (`app_key`,`conver_id`,`sub_channel`,`sender_id`,`send_time`),
  KEY `idx_appkey_time` (`app_key`,`send_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '单聊-历史消息';

CREATE TABLE IF NOT EXISTS `pushtokens` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `device_id` varchar(200) DEFAULT NULL COMMENT '设备id',
  `platform` varchar(10) DEFAULT NULL COMMENT '平台',
  `push_channel` varchar(10) DEFAULT NULL COMMENT '推送渠道',
  `package` varchar(200) DEFAULT NULL,
  `push_token` varchar(200) DEFAULT NULL COMMENT '推送token',
  `voip_token` varchar(200) DEFAULT NULL COMMENT 'voip推送token',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_user_id` (`app_key`,`user_id`),
  KEY `idx_device_id` (`app_key`,`device_id`),
  KEY `idx_pushtoken` (`app_key`,`push_token`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '推送token';

CREATE TABLE IF NOT EXISTS `readinfos` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `app_key` varchar(20) NOT NULL COMMENT '应用key',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `sub_channel` varchar(32) DEFAULT '',
  `group_id` varchar(32) DEFAULT NULL COMMENT '群id',
  `member_id` varchar(32) DEFAULT NULL COMMENT '群成员id',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_member` (`app_key`,`channel_type`,`group_id`,`msg_id`,`member_id`,`sub_channel`),
  KEY `idx_memberid` (`app_key`,`channel_type`,`group_id`,`sub_channel`,`member_id`,`msg_id`),
  KEY `idx_msgid` (`app_key`,`channel_type`,`group_id`,`sub_channel`,`msg_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '群已读表';

CREATE TABLE IF NOT EXISTS `s_hismsgs` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `conver_id` varchar(100) DEFAULT NULL COMMENT '会话id',
  `sender_id` varchar(32) DEFAULT NULL COMMENT '发送者id',
  `receiver_id` varchar(32) DEFAULT NULL COMMENT '接收者id',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `msg_type` varchar(50) DEFAULT NULL COMMENT '消息类型',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `send_time` bigint DEFAULT NULL COMMENT '发送时间',
  `msg_seq_no` int DEFAULT NULL COMMENT '消息seq',
  `msg_body` mediumblob COMMENT '消息体',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  `is_read` tinyint DEFAULT NULL COMMENT '是否已读',
  PRIMARY KEY (`id`),
  KEY `idx_appkey_converid` (`app_key`,`conver_id`,`send_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `sendboxmsgs` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `send_time` bigint DEFAULT NULL COMMENT '发送时间',
  `msg_id` varchar(20) DEFAULT NULL COMMENT '消息id',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `msg_body` mediumblob COMMENT '消息体',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  `target_id` varchar(45) DEFAULT NULL COMMENT '接收者id',
  `msg_type` varchar(50) DEFAULT NULL COMMENT '消息类型',
  PRIMARY KEY (`id`),
  KEY `idx_user_id_send_time` (`app_key`,`user_id`,`send_time`),
  KEY `idx_msg_id` (`app_key`,`user_id`,`msg_id`),
  KEY `idx_appkey` (`app_key`,`send_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '发件箱';

CREATE TABLE IF NOT EXISTS `sensitivewords` (
  `id` int unsigned NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `app_key` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '应用key',
  `word` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '敏感词',
  `word_type` tinyint(1) NOT NULL DEFAULT '1' COMMENT '敏感词过滤类型。1：拦截敏感词；2：替换敏感词；',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_word` (`app_key`,`word`),
  KEY `idx_appkey` (`app_key`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT = '敏感词';

CREATE TABLE IF NOT EXISTS `usercleantimes` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `target_id` varchar(32) DEFAULT NULL COMMENT '接收者id',
  `sub_channel` varchar(32) DEFAULT '',
  `channel_type` tinyint DEFAULT NULL COMMENT '会话类型 1单聊, 2群聊，3聊天室，4系统，5群公告，6广播',
  `clean_time` bigint DEFAULT NULL COMMENT '清理时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_app_key_user_id_target_id` (`app_key`,`user_id`,`target_id`,`sub_channel`,`channel_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `userexts` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `item_key` varchar(50) DEFAULT NULL COMMENT '参数key',
  `item_value` varchar(2000) DEFAULT NULL COMMENT '参数value',
  `item_type` tinyint DEFAULT '0' COMMENT '参数类型',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_item_key` (`app_key`,`user_id`,`item_key`),
  KEY `idx_item_key` (`app_key`,`item_key`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '用户-补充信息表';

CREATE TABLE IF NOT EXISTS `users` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_type` tinyint DEFAULT '0' COMMENT '用户类型 0用户, 1机器人',
  `user_id` varchar(32) NOT NULL COMMENT '用户id',
  `nickname` varchar(50) DEFAULT NULL COMMENT '昵称',
  `user_portrait` varchar(200) DEFAULT NULL COMMENT '用户头像',
  `pinyin` varchar(50) DEFAULT NULL,
  `phone` varchar(50) DEFAULT NULL,
  `email` varchar(100) DEFAULT NULL,
  `login_account` varchar(50) DEFAULT NULL,
  `login_pass` varchar(50) DEFAULT NULL,
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_userid` (`app_key`,`user_id`),
  UNIQUE KEY `uniq_phone` (`app_key`,`phone`),
  UNIQUE KEY `uniq_email` (`app_key`,`email`),
  UNIQUE KEY `uniq_account` (`app_key`,`login_account`),
  KEY `idx_userid` (`app_key`,`user_type`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '用户-基本信息表';

CREATE TABLE IF NOT EXISTS `clientlogs` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `app_key` VARCHAR(20) NULL COMMENT '应用key',
  `user_id` VARCHAR(32) NULL COMMENT '用户id',
  `created_time` DATETIME(3) NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `start` BIGINT NULL COMMENT '开始时间',
  `end` BIGINT NULL COMMENT '结束时间',
  `log` MEDIUMBLOB NULL COMMENT '详情',
  `state` TINYINT NULL DEFAULT 0 COMMENT '状态',
  `platform` VARCHAR(20) NULL COMMENT '客户端类型 ios, android, web',
  `device_id` VARCHAR(100) NULL COMMENT '设备id',
  `log_url` VARCHAR(200) NULL COMMENT '日志链接',
  `trace_id` VARCHAR(50) NULL COMMENT '跟踪id',
  `msg_id` VARCHAR(20) NULL COMMENT '消息id',
  `fail_reason` VARCHAR(100) NULL COMMENT '失败原因',
  `description` VARCHAR(100) NULL COMMENT '描述',
  PRIMARY KEY (`id`),
  INDEX `idx_userid` (`app_key` ASC, `user_id` ASC),
  UNIQUE KEY `uniq_msgid` (`app_key`,`msg_id`)
)ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '客户端日志表';

CREATE TABLE IF NOT EXISTS `rtcrooms` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `room_id` varchar(50) DEFAULT NULL COMMENT '房间id',
  `room_type` tinyint DEFAULT '0' COMMENT '房间类型',
  `rtc_channel` tinyint DEFAULT '0',
  `rtc_media_type` tinyint DEFAULT '0',
  `owner_id` varchar(32) DEFAULT NULL COMMENT '创建者',
  `ext` varchar(2000) DEFAULT NULL COMMENT '扩展字段',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `accepted_time` bigint DEFAULT '0' COMMENT '1v1 接通时间',
  `conver_id` VARCHAR(100) NULL,
  `channel_type` TINYINT NULL DEFAULT 0,
  `sub_channel` VARCHAR(32) NULL DEFAULT '',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_roomid` (`app_key`,`room_id`),
  KEY `idx_conver` (`app_key`,`conver_id`,`channel_type`,`sub_channel`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = 'rtc-房间表';

CREATE TABLE IF NOT EXISTS `rtcmembers` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `room_id` varchar(50) DEFAULT NULL COMMENT '房间id',
  `member_id` varchar(32) DEFAULT NULL COMMENT '成员id',
  `device_id` varchar(50) DEFAULT NULL COMMENT '设备id',
  `rtc_state` tinyint DEFAULT '0'  COMMENT '状态',
  `inviter_id` varchar(32) DEFAULT NULL COMMENT '邀请人id',
  `latest_ping_time` bigint DEFAULT '0' COMMENT '最新ping时间',
  `call_time` bigint DEFAULT '0' COMMENT '拨号时间',
  `connect_time` bigint DEFAULT '0' COMMENT '通话开始时间',
  `hangup_time` bigint DEFAULT '0' COMMENT '通话挂断时间',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '应用key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_member` (`app_key`,`room_id`,`member_id`),
  KEY `idx_room` (`app_key`,`member_id`,`room_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = 'rtc-成员表';

CREATE TABLE IF NOT EXISTS `msgtransconfs` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `msg_type` varchar(50) DEFAULT NULL COMMENT '消息类型',
  `json_path` varchar(200) DEFAULT NULL,
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '租户key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_path` (`app_key`,`msg_type`,`json_path`)
)ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `i18nkeys` (
  `id` INT NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `lang` VARCHAR(20) NULL,
  `key` VARCHAR(50) NULL COMMENT 'key',
  `value` VARCHAR(200) NULL COMMENT 'value',
  `created_time` DATETIME(3) NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` DATETIME(3) NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `app_key` VARCHAR(20) NULL COMMENT '租户key',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uniq_key` (`app_key`, `lang`, `key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `friendrels` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(32) DEFAULT NULL COMMENT '用户id',
  `friend_id` varchar(32) DEFAULT NULL COMMENT '朋友userId',
  `display_name` varchar(50) DEFAULT '' COMMENT '好友备注名',
  `order_tag` varchar(20) NULL DEFAULT '' COMMENT '好友的排序标识',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `app_key` varchar(20) DEFAULT NULL COMMENT '租户key',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_friend` (`app_key`,`user_id`,`friend_id`),
  KEY `idx_order` (`app_key`, `user_id`, `order_tag`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT '好友绑定关系表';

CREATE TABLE IF NOT EXISTS `botconvers` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `conver_key` VARCHAR(100) NULL DEFAULT '',
  `conver_type` TINYINT NULL DEFAULT 0,
  `conver_id` VARCHAR(50) NULL DEFAULT '',
  `app_key` VARCHAR(50) NULL DEFAULT '',
  `updated_time` DATETIME(3) NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uniq_key` (`app_key`, `conver_type`, `conver_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `favoritemsgs` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `user_id` VARCHAR(50) NULL,
  `sender_id` VARCHAR(50) NULL,
  `receiver_id` VARCHAR(50) NULL,
  `sub_channel` VARCHAR(32) DEFAULT '',
  `channel_type` TINYINT NULL,
  `msg_id` VARCHAR(50) NULL,
  `msg_time` BIGINT DEFAULT '0',
  `msg_type` VARCHAR(50) NULL,
  `msg_body` MEDIUMBLOB,
  `created_time` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  `app_key` VARCHAR(20) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_userid` (`app_key`, `user_id`, `created_time`),
  UNIQUE KEY `uniq_msgid` (`app_key`, `user_id`, `msg_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `topmsgs` (
  `id` int NOT NULL AUTO_INCREMENT,
  `conver_id` varchar(100) DEFAULT '',
  `sub_channel` VARCHAR(32) DEFAULT '',
  `channel_type` tinyint DEFAULT '0',
  `msg_id` varchar(20) DEFAULT NULL,
  `user_id` varchar(32) DEFAULT NULL,
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `app_key` varchar(20) DEFAULT '',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_msg` (`app_key`,`conver_id`,`sub_channel`,`channel_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `binddevices` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `app_key` varchar(20) DEFAULT '',
  `user_id` varchar(32) DEFAULT '',
  `platform` varchar(20) DEFAULT '',
  `device_id` varchar(100) DEFAULT '',
  `device_company` varchar(45) DEFAULT NULL,
  `device_model` varchar(45) DEFAULT NULL,
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_deviceid` (`app_key`,`user_id`,`device_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `usersubrels` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) DEFAULT '',
  `subscriber_id` varchar(32) DEFAULT '',
  `subscriber_device_id` varchar(50) DEFAULT '',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  `app_key` varchar(20) DEFAULT '',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_subscriber` (`app_key`,`user_id`,`subscriber_id`,`subscriber_device_id`),
  KEY `idx_user` (`app_key`,`subscriber_id`,`subscriber_device_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `performance_metrics` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `node_name` varchar(128) NOT NULL DEFAULT '' COMMENT '节点名称',
  `collect_time` bigint NOT NULL DEFAULT 0 COMMENT '采集时间',
  `metric_type` varchar(128) NOT NULL DEFAULT '' COMMENT '指标类型',
  `metric_value` double NOT NULL DEFAULT 0 COMMENT '指标值',
  `created_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_node_collect_time` (`node_name`,`collect_time`),
  KEY `idx_metric_type_collect_time` (`metric_type`,`collect_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT = '统计-性能指标';

+CREATE TABLE IF NOT EXISTS `inboxmsgs_split` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) DEFAULT NULL,
  `send_time` bigint NOT NULL,
  `msg_id` varchar(20) DEFAULT NULL,
  `channel_type` tinyint DEFAULT NULL,
  `msg_body` mediumblob,
  `app_key` varchar(20) DEFAULT NULL,
  `target_id` varchar(32) DEFAULT NULL,
  `msg_type` varchar(50) DEFAULT NULL,
  PRIMARY KEY (`id`,`send_time`),
  KEY `IDX_USERID_MSG` (`app_key`,`user_id`,`send_time`),
  KEY `idx_msg_id` (`app_key`,`user_id`,`msg_id`),
  KEY `idx_appkey` (`app_key`,`send_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
PARTITION BY RANGE (`send_time`) (
  PARTITION `p_future` VALUES LESS THAN MAXVALUE
);

CREATE TABLE IF NOT EXISTS `sendboxmsgs_split` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) DEFAULT NULL,
  `send_time` bigint NOT NULL,
  `msg_id` varchar(20) DEFAULT NULL,
  `channel_type` tinyint DEFAULT NULL,
  `msg_body` mediumblob,
  `app_key` varchar(20) DEFAULT NULL,
  `target_id` varchar(45) DEFAULT NULL,
  `msg_type` varchar(50) DEFAULT NULL,
  PRIMARY KEY (`id`,`send_time`),
  KEY `idx_user_id_send_time` (`app_key`,`user_id`,`send_time`),
  KEY `idx_msg_id` (`app_key`,`user_id`,`msg_id`),
  KEY `idx_appkey` (`app_key`,`send_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
PARTITION BY RANGE (`send_time`) (
  PARTITION `p_future` VALUES LESS THAN MAXVALUE
);

CREATE TABLE IF NOT EXISTS `cmdinboxmsgs_split` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) DEFAULT NULL,
  `send_time` bigint NOT NULL,
  `partition_day` bigint NOT NULL,
  `msg_id` varchar(20) DEFAULT NULL,
  `channel_type` tinyint DEFAULT NULL,
  `msg_body` mediumblob,
  `app_key` varchar(20) DEFAULT NULL,
  `target_id` varchar(32) DEFAULT NULL,
  `msg_type` varchar(50) DEFAULT NULL,
  `uniq_tag` varchar(100) DEFAULT NULL,
  PRIMARY KEY (`id`,`partition_day`),
  UNIQUE KEY `uniq_tag` (`app_key`,`user_id`,`uniq_tag`,`partition_day`),
  KEY `idx_appkey_time` (`app_key`,`user_id`,`send_time`),
  KEY `idx_msg_id` (`app_key`,`user_id`,`msg_id`),
  KEY `idx_appkey` (`app_key`,`send_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
PARTITION BY RANGE (`partition_day`) (
  PARTITION `p_future` VALUES LESS THAN MAXVALUE
);

CREATE TABLE IF NOT EXISTS `cmdsendboxmsgs_split` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) DEFAULT NULL,
  `send_time` bigint NOT NULL,
  `partition_day` bigint NOT NULL,
  `msg_id` varchar(20) DEFAULT NULL,
  `channel_type` tinyint DEFAULT NULL,
  `msg_body` mediumblob,
  `app_key` varchar(20) DEFAULT NULL,
  `target_id` varchar(32) DEFAULT NULL,
  `msg_type` varchar(50) DEFAULT NULL,
  `uniq_tag` varchar(100) DEFAULT NULL,
  PRIMARY KEY (`id`,`partition_day`),
  UNIQUE KEY `uniq_tag` (`app_key`,`user_id`,`uniq_tag`,`partition_day`),
  KEY `idx_appkey_userid_time` (`app_key`,`user_id`,`send_time`),
  KEY `idx_msg_id` (`app_key`,`user_id`,`msg_id`),
  KEY `idx_appkey` (`app_key`,`send_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
PARTITION BY RANGE (`partition_day`) (
  PARTITION `p_future` VALUES LESS THAN MAXVALUE
);

INSERT IGNORE INTO `globalconfs` (`conf_key`,`conf_value`)VALUES('jimdb_version','20261209');
INSERT IGNORE INTO `accounts`(`account`,`password`)VALUES('admin','7c4a8d09ca3762af61e59520943dc26494f8941b');
