-- 回滚初始表结构（按无外键冲突顺序逆序删除）

DROP TABLE IF EXISTS `sys_cron_job_logs`;
DROP TABLE IF EXISTS `sys_cron_jobs`;
DROP TABLE IF EXISTS `sys_notice_reads`;
DROP TABLE IF EXISTS `sys_notices`;
DROP TABLE IF EXISTS `sys_files`;
DROP TABLE IF EXISTS `sys_audit_logs`;
DROP TABLE IF EXISTS `sys_dict_items`;
DROP TABLE IF EXISTS `sys_dict_types`;
DROP TABLE IF EXISTS `sys_role_menus`;
DROP TABLE IF EXISTS `sys_user_roles`;
DROP TABLE IF EXISTS `sys_menus`;
DROP TABLE IF EXISTS `sys_roles`;
DROP TABLE IF EXISTS `sys_users`;
