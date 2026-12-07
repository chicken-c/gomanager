-- GoManager 幂等初始化演示数据（使用 INSERT IGNORE 保证可重复执行）
-- 默认账号密码（bcrypt cost=10）：
--   admin    / Admin@123
--   operator / Operator@123

INSERT IGNORE INTO `sys_users` (`id`, `username`, `password_hash`, `nickname`, `email`, `phone`, `avatar`, `status`) VALUES
(1, 'admin', '$2a$10$fSn7PRDVlfKOc7NTZc/pbOQQ6sCkqHgoe0LQ5yI0mntoCS5K4Zzvq', '超级管理员', 'admin@gomanager.dev', '13800138000', '', 1),
(2, 'operator', '$2a$10$kDyz0HTYSm0haqlojs7hEOgLFPyfVtyjVh0mqrHteHlgLLHj8wdEy', '运维操作员', 'operator@gomanager.dev', '13800138001', '', 1);

INSERT IGNORE INTO `sys_roles` (`id`, `code`, `name`, `status`, `sort`, `remark`) VALUES
(1, 'super_admin', '超级管理员', 1, 1, '系统内置超管角色，拥有全量通配权限 *:*:*'),
(2, 'operator', '运维操作员', 1, 2, '拥有看板、用户查看、字典查看、文件查看与公告查看权限'),
(3, 'auditor', '审计只读员', 1, 3, '仅拥有数据看板与操作审计日志只读权限');

INSERT IGNORE INTO `sys_user_roles` (`user_id`, `role_id`) VALUES
(1, 1),
(2, 2);

-- 菜单树与按钮权限码（1=目录 2=菜单 3=按钮/接口权限）
INSERT IGNORE INTO `sys_menus` (`id`, `parent_id`, `title`, `type`, `path`, `component`, `perms`, `icon`, `sort`, `visible`, `status`) VALUES
(1, 0, '数据看板', 2, '/dashboard', 'views/dashboard/index', 'sys:dashboard:view', 'DataBoard', 1, 1, 1),
(2, 0, '系统管理', 1, '/system', '', '', 'Setting', 2, 1, 1),
(3, 2, '用户管理', 2, '/system/users', 'views/user/index', 'sys:user:list', 'User', 1, 1, 1),
(31, 3, '新增用户', 3, '', '', 'sys:user:create', '', 1, 0, 1),
(32, 3, '编辑用户', 3, '', '', 'sys:user:update', '', 2, 0, 1),
(33, 3, '删除用户', 3, '', '', 'sys:user:delete', '', 3, 0, 1),
(34, 3, '重置密码', 3, '', '', 'sys:user:reset-pwd', '', 4, 0, 1),
(35, 3, '分配角色', 3, '', '', 'sys:user:assign-role', '', 5, 0, 1),
(36, 3, '导出用户', 3, '', '', 'sys:user:export', '', 6, 0, 1),
(37, 3, '导入用户', 3, '', '', 'sys:user:import', '', 7, 0, 1),
(4, 2, '角色管理', 2, '/system/roles', 'views/role/index', 'sys:role:list', 'UserFilled', 2, 1, 1),
(41, 4, '新增角色', 3, '', '', 'sys:role:create', '', 1, 0, 1),
(42, 4, '编辑角色', 3, '', '', 'sys:role:update', '', 2, 0, 1),
(43, 4, '删除角色', 3, '', '', 'sys:role:delete', '', 3, 0, 1),
(44, 4, '分配权限', 3, '', '', 'sys:role:assign-menu', '', 4, 0, 1),
(5, 2, '菜单管理', 2, '/system/menus', 'views/menu/index', 'sys:menu:list', 'Menu', 3, 1, 1),
(51, 5, '新增菜单', 3, '', '', 'sys:menu:create', '', 1, 0, 1),
(52, 5, '编辑菜单', 3, '', '', 'sys:menu:update', '', 2, 0, 1),
(53, 5, '删除菜单', 3, '', '', 'sys:menu:delete', '', 3, 0, 1),
(6, 2, '数据字典', 2, '/system/dict', 'views/dict/index', 'sys:dict:list', 'Collection', 4, 1, 1),
(61, 6, '新增字典', 3, '', '', 'sys:dict:create', '', 1, 0, 1),
(62, 6, '编辑字典', 3, '', '', 'sys:dict:update', '', 2, 0, 1),
(63, 6, '删除字典', 3, '', '', 'sys:dict:delete', '', 3, 0, 1),
(7, 0, '运维监控', 1, '/ops', '', '', 'Monitor', 3, 1, 1),
(8, 7, '审计日志', 2, '/ops/audit-logs', 'views/audit/index', 'sys:audit:list', 'Document', 1, 1, 1),
(9, 7, '文件管理', 2, '/ops/files', 'views/file/index', 'sys:file:list', 'Folder', 2, 1, 1),
(91, 9, '上传文件', 3, '', '', 'sys:file:upload', '', 1, 0, 1),
(92, 9, '删除文件', 3, '', '', 'sys:file:delete', '', 2, 0, 1),
(10, 7, '定时任务', 2, '/ops/cron-jobs', 'views/cron/index', 'sys:job:list', 'Timer', 3, 1, 1),
(101, 10, '新增任务', 3, '', '', 'sys:job:create', '', 1, 0, 1),
(102, 10, '编辑任务', 3, '', '', 'sys:job:update', '', 2, 0, 1),
(103, 10, '删除任务', 3, '', '', 'sys:job:delete', '', 3, 0, 1),
(104, 10, '立即执行', 3, '', '', 'sys:job:run', '', 4, 0, 1),
(11, 0, '消息中心', 1, '/message', '', '', 'Bell', 4, 1, 1),
(12, 11, '通知公告', 2, '/message/notices', 'views/notice/index', 'sys:notice:list', 'Notification', 1, 1, 1),
(121, 12, '新增公告', 3, '', '', 'sys:notice:create', '', 1, 0, 1),
(122, 12, '编辑公告', 3, '', '', 'sys:notice:update', '', 2, 0, 1),
(123, 12, '发布/撤回公告', 3, '', '', 'sys:notice:publish', '', 3, 0, 1),
(124, 12, '删除公告', 3, '', '', 'sys:notice:delete', '', 4, 0, 1);

-- super_admin 绑定全量菜单
INSERT IGNORE INTO `sys_role_menus` (`role_id`, `menu_id`)
SELECT 1, `id` FROM `sys_menus`;

-- operator 绑定只读演示菜单（看板、用户查看、字典查看、文件查看、公告查看）
INSERT IGNORE INTO `sys_role_menus` (`role_id`, `menu_id`) VALUES
(2, 1), (2, 2), (2, 3), (2, 6), (2, 7), (2, 9), (2, 11), (2, 12);

-- auditor 绑定看板与审计日志
INSERT IGNORE INTO `sys_role_menus` (`role_id`, `menu_id`) VALUES
(3, 1), (3, 7), (3, 8);

-- 默认数据字典类型
INSERT IGNORE INTO `sys_dict_types` (`id`, `code`, `name`, `status`, `remark`) VALUES
(1, 'common_status', '通用状态', 1, '通用启用/禁用状态'),
(2, 'notice_type', '公告类型', 1, '通知公告分类'),
(3, 'notice_status', '公告状态', 1, '公告生命周期状态'),
(4, 'menu_type', '菜单类型', 1, '目录/菜单/按钮权限类型'),
(5, 'job_log_status', '任务执行状态', 1, '定时任务执行结果');

-- 默认数据字典项
INSERT IGNORE INTO `sys_dict_items` (`id`, `type_id`, `type_code`, `label`, `value`, `tag_type`, `sort`, `status`, `remark`) VALUES
(1, 1, 'common_status', '启用', '1', 'success', 1, 1, ''),
(2, 1, 'common_status', '禁用', '0', 'danger', 2, 1, ''),
(3, 2, 'notice_type', '系统通知', '1', 'primary', 1, 1, ''),
(4, 2, 'notice_type', '平台公告', '2', 'warning', 2, 1, ''),
(5, 3, 'notice_status', '草稿', '0', 'info', 1, 1, ''),
(6, 3, 'notice_status', '已发布', '1', 'success', 2, 1, ''),
(7, 3, 'notice_status', '已撤回', '2', 'warning', 3, 1, ''),
(8, 4, 'menu_type', '目录', '1', 'info', 1, 1, ''),
(9, 4, 'menu_type', '菜单', '2', 'primary', 2, 1, ''),
(10, 4, 'menu_type', '按钮权限', '3', 'warning', 3, 1, ''),
(11, 5, 'job_log_status', '成功', '1', 'success', 1, 1, ''),
(12, 5, 'job_log_status', '失败', '0', 'danger', 2, 1, '');

-- 默认通知公告
INSERT IGNORE INTO `sys_notices` (`id`, `title`, `content`, `notice_type`, `status`, `publisher_id`, `publisher_name`, `published_at`) VALUES
(1, '欢迎使用 GoManager 后台管理系统', 'GoManager 已完成 P0/P1/P2 全模块初始化。您可以使用 admin（超管）与 operator（运维操作员）账号体验完整 RBAC 权限控制、双令牌无感刷新、审计追踪、Excel 导入导出与定时调度。', 2, 1, 1, 'admin', NOW());

-- 默认定时任务（1 条启用 + 2 条暂停待手动测试）
INSERT IGNORE INTO `sys_cron_jobs` (`id`, `name`, `job_key`, `cron_expr`, `payload`, `status`, `remark`) VALUES
(1, '系统健康心跳巡检', 'health_check_ping', '*/5 * * * *', '{}', 1, '每 5 分钟探测 DB 与 Redis 连通性延迟'),
(2, '历史审计日志归档清理', 'clean_audit_logs', '0 3 * * *', '{"retention_days": 30}', 0, '每日凌晨 3 点清理 30 天前的审计日志'),
(3, '每日运营指标快照', 'daily_stats_snapshot', '0 1 * * *', '{}', 0, '每日凌晨 1 点统计用户、角色与操作量快照');
