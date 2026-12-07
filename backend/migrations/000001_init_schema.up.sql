-- GoManager v1.0.0 初始数据库表结构（MySQL 8.0 / InnoDB / utf8mb4）

CREATE TABLE IF NOT EXISTS `sys_users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `username` VARCHAR(64) NOT NULL COMMENT '登录用户名',
  `password_hash` VARCHAR(255) NOT NULL COMMENT 'bcrypt 密码哈希',
  `nickname` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '显示昵称',
  `email` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '邮箱',
  `phone` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '手机号',
  `avatar` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像地址',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1=启用 0=禁用',
  `last_login_at` DATETIME NULL COMMENT '最近登录时间',
  `last_login_ip` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '最近登录 IP',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`),
  KEY `idx_status` (`status`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统用户表';

CREATE TABLE IF NOT EXISTS `sys_roles` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(64) NOT NULL COMMENT '角色唯一编码',
  `name` VARCHAR(64) NOT NULL COMMENT '角色名称',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1=启用 0=禁用',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序值',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_status` (`status`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统角色表';

CREATE TABLE IF NOT EXISTS `sys_menus` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `parent_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '父节点 ID，根节点为 0',
  `title` VARCHAR(64) NOT NULL COMMENT '菜单/权限标题',
  `type` TINYINT NOT NULL DEFAULT 2 COMMENT '类型：1=目录 2=菜单 3=按钮/接口权限',
  `path` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '前端路由路径',
  `component` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '前端组件路径',
  `perms` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '权限码，如 sys:user:create',
  `icon` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '图标名称',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序值（升序）',
  `visible` TINYINT NOT NULL DEFAULT 1 COMMENT '是否侧边栏可见：1=显示 0=隐藏',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1=启用 0=禁用',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME NULL,
  PRIMARY KEY (`id`),
  KEY `idx_parent_sort` (`parent_id`, `sort`),
  KEY `idx_perms` (`perms`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='菜单与权限资源表';

CREATE TABLE IF NOT EXISTS `sys_user_roles` (
  `user_id` BIGINT UNSIGNED NOT NULL,
  `role_id` BIGINT UNSIGNED NOT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`, `role_id`),
  KEY `idx_role_id` (`role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户角色关联表';

CREATE TABLE IF NOT EXISTS `sys_role_menus` (
  `role_id` BIGINT UNSIGNED NOT NULL,
  `menu_id` BIGINT UNSIGNED NOT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`role_id`, `menu_id`),
  KEY `idx_menu_id` (`menu_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色菜单关联表';

CREATE TABLE IF NOT EXISTS `sys_dict_types` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(64) NOT NULL COMMENT '字典类型唯一编码',
  `name` VARCHAR(64) NOT NULL COMMENT '字典类型名称',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1=启用 0=禁用',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='数据字典类型表';

CREATE TABLE IF NOT EXISTS `sys_dict_items` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `type_id` BIGINT UNSIGNED NOT NULL COMMENT '关联字典类型 ID',
  `type_code` VARCHAR(64) NOT NULL COMMENT '冗余字典类型编码，加速按 code 查询',
  `label` VARCHAR(64) NOT NULL COMMENT '展示标签',
  `value` VARCHAR(64) NOT NULL COMMENT '字典键值',
  `tag_type` VARCHAR(32) NOT NULL DEFAULT '' COMMENT 'Element Plus Tag 样式',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序值',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1=启用 0=禁用',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_type_value` (`type_code`, `value`),
  KEY `idx_type_sort` (`type_id`, `sort`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='数据字典项表';

CREATE TABLE IF NOT EXISTS `sys_audit_logs` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `trace_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '请求链路追踪 ID',
  `user_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '操作人 ID',
  `username` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人用户名',
  `module` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '业务模块',
  `action` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作动作',
  `method` VARCHAR(16) NOT NULL DEFAULT '' COMMENT 'HTTP 方法',
  `path` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '请求路径',
  `client_ip` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '客户端 IP',
  `user_agent` VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'User-Agent',
  `request_body` TEXT NULL COMMENT '脱敏并截断后的请求体',
  `status_code` INT NOT NULL DEFAULT 200 COMMENT 'HTTP 状态码',
  `biz_code` INT NOT NULL DEFAULT 0 COMMENT '业务错误码',
  `latency_ms` BIGINT NOT NULL DEFAULT 0 COMMENT '耗时（毫秒）',
  `error_msg` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '失败信息摘要',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_trace_id` (`trace_id`),
  KEY `idx_user_time` (`user_id`, `created_at`),
  KEY `idx_module_time` (`module`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='操作审计日志表';

CREATE TABLE IF NOT EXISTS `sys_files` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `orig_name` VARCHAR(255) NOT NULL COMMENT '原始文件名',
  `storage_key` VARCHAR(255) NOT NULL COMMENT '存储对象键（YYYY/MM/uuid.ext）',
  `storage_type` VARCHAR(16) NOT NULL DEFAULT 'local' COMMENT '存储类型：local / s3',
  `mime_type` VARCHAR(128) NOT NULL DEFAULT '' COMMENT 'MIME 类型',
  `size` BIGINT NOT NULL DEFAULT 0 COMMENT '文件字节大小',
  `url` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '可访问 URL',
  `uploader_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '上传人 ID',
  `uploader_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '上传人用户名',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_storage_key` (`storage_key`),
  KEY `idx_uploader` (`uploader_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='文件元数据表';

CREATE TABLE IF NOT EXISTS `sys_notices` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `title` VARCHAR(128) NOT NULL COMMENT '公告标题',
  `content` TEXT NOT NULL COMMENT '公告正文',
  `notice_type` TINYINT NOT NULL DEFAULT 1 COMMENT '类型：1=通知 2=公告',
  `status` TINYINT NOT NULL DEFAULT 0 COMMENT '状态：0=草稿 1=已发布 2=已撤回',
  `publisher_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '发布人 ID',
  `publisher_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '发布人名称',
  `published_at` DATETIME NULL COMMENT '发布时间',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME NULL,
  PRIMARY KEY (`id`),
  KEY `idx_status_pub` (`status`, `published_at`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='通知公告表';

CREATE TABLE IF NOT EXISTS `sys_notice_reads` (
  `notice_id` BIGINT UNSIGNED NOT NULL,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `read_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`notice_id`, `user_id`),
  KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='公告已读记录表';

CREATE TABLE IF NOT EXISTS `sys_cron_jobs` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(64) NOT NULL COMMENT '任务唯一名称',
  `job_key` VARCHAR(64) NOT NULL COMMENT '注册表处理器标识',
  `cron_expr` VARCHAR(64) NOT NULL COMMENT '标准 5 位 Cron 表达式',
  `payload` TEXT NULL COMMENT 'JSON 扩展参数',
  `status` TINYINT NOT NULL DEFAULT 0 COMMENT '状态：1=启用 0=暂停',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '任务说明',
  `last_run_at` DATETIME NULL COMMENT '最近一次触发时间',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_name` (`name`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='定时任务配置表';

CREATE TABLE IF NOT EXISTS `sys_cron_job_logs` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `job_id` BIGINT UNSIGNED NOT NULL COMMENT '关联定时任务 ID',
  `job_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '任务名称快照',
  `job_key` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '处理器标识快照',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '执行结果：1=成功 0=失败',
  `output` TEXT NULL COMMENT '执行输出摘要',
  `error_msg` TEXT NULL COMMENT '失败错误信息',
  `duration_ms` BIGINT NOT NULL DEFAULT 0 COMMENT '执行耗时（毫秒）',
  `started_at` DATETIME NOT NULL COMMENT '开始时间',
  `finished_at` DATETIME NOT NULL COMMENT '结束时间',
  PRIMARY KEY (`id`),
  KEY `idx_job_started` (`job_id`, `started_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='定时任务执行日志表';
