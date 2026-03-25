/*
 Navicat Premium Dump SQL

 Source Server         : 病理
 Source Server Type    : MySQL
 Source Server Version : 50744 (5.7.44-log)
 Source Host           : 47.108.143.146:3306
 Source Schema         : pathology

 Target Server Type    : MySQL
 Target Server Version : 50744 (5.7.44-log)
 File Encoding         : 65001

 Date: 26/03/2026 01:37:01
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for admin_departments
-- ----------------------------
DROP TABLE IF EXISTS `admin_departments`;
CREATE TABLE `admin_departments`  (
  `id` int(10) UNSIGNED NOT NULL AUTO_INCREMENT,
  `parent_id` int(11) NOT NULL DEFAULT 0 COMMENT '父级ID',
  `department_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '部门名称',
  `principal` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '负责人',
  `mobile` varchar(30) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '负责人联系方式',
  `email` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '邮箱',
  `status` smallint(6) NOT NULL DEFAULT 1 COMMENT '1 正常 2 停用',
  `sort` int(11) NOT NULL DEFAULT 1 COMMENT '排序',
  `created_at` datetime NULL DEFAULT NULL COMMENT 'created time',
  `updated_at` datetime NULL DEFAULT NULL COMMENT 'updated time',
  `deleted_at` datetime NULL DEFAULT NULL COMMENT 'delete time',
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '部门表' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of admin_departments
-- ----------------------------
INSERT INTO `admin_departments` VALUES (1, 0, '超级管理员', '', '', '', 1, 1, '2026-03-18 00:13:57', '2026-03-18 03:00:27', NULL);

-- ----------------------------
-- Table structure for admin_jobs
-- ----------------------------
DROP TABLE IF EXISTS `admin_jobs`;
CREATE TABLE `admin_jobs`  (
  `id` int(10) UNSIGNED NOT NULL AUTO_INCREMENT,
  `job_name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '岗位名称',
  `coding` varchar(30) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '创建人ID',
  `status` tinyint(4) NOT NULL DEFAULT 1 COMMENT '1 正常 2 停用',
  `sort` int(11) NOT NULL DEFAULT 1 COMMENT '排序',
  `description` varchar(1000) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '岗位描述',
  `created_at` datetime NULL DEFAULT NULL COMMENT 'created time',
  `updated_at` datetime NULL DEFAULT NULL COMMENT 'updated time',
  `deleted_at` datetime NULL DEFAULT NULL COMMENT 'delete time',
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '岗位表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for admin_log_login
-- ----------------------------
DROP TABLE IF EXISTS `admin_log_login`;
CREATE TABLE `admin_log_login`  (
  `id` int(10) UNSIGNED NOT NULL AUTO_INCREMENT,
  `account` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '登录账户',
  `login_ip` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '登录的IP',
  `browser` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '浏览器',
  `platform` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '平台',
  `login_at` int(11) NOT NULL COMMENT '平台',
  `status` tinyint(4) NOT NULL DEFAULT 1 COMMENT '1:normal 2: forbidden',
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for admin_log_operate
-- ----------------------------
DROP TABLE IF EXISTS `admin_log_operate`;
CREATE TABLE `admin_log_operate`  (
  `id` int(10) UNSIGNED NOT NULL AUTO_INCREMENT,
  `module` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '操作',
  `action` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '操作',
  `params` text CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '参数',
  `ip` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT 'ip 地址',
  `http_method` varchar(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT 'http 请求方式',
  `http_code` smallint(6) NOT NULL COMMENT 'http status code',
  `start_at` int(10) UNSIGNED NOT NULL COMMENT '请求开始时间',
  `time_taken` smallint(6) NOT NULL COMMENT '请求消耗时间/ms',
  `creator_id` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT 'creator id',
  `created_at` datetime NULL DEFAULT NULL COMMENT 'created time',
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '操作日志' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for admin_modules
-- ----------------------------
DROP TABLE IF EXISTS `admin_modules`;
CREATE TABLE `admin_modules`  (
  `id` int(10) UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '模块名称',
  `identifier` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '标识',
  `description` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '模块简介',
  `created_at` datetime NULL DEFAULT NULL COMMENT 'created time',
  `updated_at` datetime NULL DEFAULT NULL COMMENT 'updated time',
  `deleted_at` datetime NULL DEFAULT NULL COMMENT 'delete time',
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of admin_modules
-- ----------------------------
INSERT INTO `admin_modules` VALUES (1, '权限管理', 'permissions', '权限管理模块', '2026-03-24 00:12:52', NULL, NULL);

-- ----------------------------
-- Table structure for admin_permissions
-- ----------------------------
DROP TABLE IF EXISTS `admin_permissions`;
CREATE TABLE `admin_permissions`  (
  `id` int(10) UNSIGNED NOT NULL AUTO_INCREMENT,
  `parent_id` int(11) NOT NULL DEFAULT 0 COMMENT '父级菜单',
  `permission_name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '菜单名称',
  `route` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '前端路由',
  `icon` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '',
  `module` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '所属模块',
  `permission_mark` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '权限标识,使用 @ 分割',
  `component` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '',
  `redirect` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '跳转地址',
  `keepalive` tinyint(4) NOT NULL DEFAULT 1 COMMENT '1 缓存 2 不缓存',
  `type` tinyint(4) NOT NULL DEFAULT 1 COMMENT '1 目录 2 菜单 3 按钮',
  `hidden` tinyint(4) NOT NULL DEFAULT 1 COMMENT '1 显示 2 隐藏',
  `sort` int(11) NOT NULL DEFAULT 1 COMMENT '排序',
  `active_menu` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '访问内页时，需要激活的菜单栏',
  `created_at` datetime NULL DEFAULT NULL COMMENT 'created time',
  `updated_at` datetime NULL DEFAULT NULL COMMENT 'updated time',
  `deleted_at` datetime NULL DEFAULT NULL COMMENT 'delete time',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `t_permissions_module_permission_mark_index`(`permission_mark`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '权限表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of admin_permissions
-- ----------------------------
INSERT INTO `admin_permissions` VALUES (1, 0, '权限管理', '/permission', 'arrow-down-on-square-stack', 'Roles', '', '/layout/index.vue', NULL, 1, 1, 1, 1, '', '2026-03-17 23:09:03', '2026-03-22 23:36:50', NULL);
INSERT INTO `admin_permissions` VALUES (2, 1, '角色管理', 'roles', 'arrow-left-circle', 'Roles', 'Roles', '/permissions/roles/index.vue', NULL, 1, 2, 1, 6, '', '2026-03-17 23:09:03', '2026-03-18 02:27:51', NULL);
INSERT INTO `admin_permissions` VALUES (3, 2, '列表', '', '', 'Roles', 'Roles@index', '', '', 1, 3, 1, 1, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (4, 2, '新增', '', '', 'Roles', 'Roles@store', '', '', 1, 3, 1, 2, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (5, 2, '读取', '', '', 'Roles', 'Roles@show', '', '', 1, 3, 1, 3, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (6, 2, '更新', '', '', 'Roles', 'Roles@update', '', '', 1, 3, 1, 4, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (7, 2, '删除', '', '', 'Roles', 'Roles@destroy', '', '', 1, 3, 1, 5, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (8, 1, '菜单管理', 'permissions', 'finger-print', 'Permissions', 'Permissions', '/permissions/permissions/index.vue', NULL, 1, 2, 1, 1, '', '2026-03-17 23:09:03', '2026-03-18 02:32:16', NULL);
INSERT INTO `admin_permissions` VALUES (9, 8, '列表', '', '', 'Permissions', 'Permissions@index', '', '', 1, 3, 1, 1, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (10, 8, '新增', '', '', 'Permissions', 'Permissions@store', '', '', 1, 3, 1, 2, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (11, 8, '读取', '', '', 'Permissions', 'Permissions@show', '', '', 1, 3, 1, 3, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (12, 8, '更新', '', '', 'Permissions', 'Permissions@update', '', '', 1, 3, 1, 4, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (13, 8, '删除', '', '', 'Permissions', 'Permissions@destroy', '', '', 1, 3, 1, 5, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (14, 8, '禁用/启用', '', '', 'Permissions', 'Permissions@enable', '', '', 1, 3, 1, 6, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (15, 1, '岗位管理', 'jobs', 'globe-americas', 'Jobs', 'Jobs', '/permissions/jobs/index.vue', NULL, 1, 2, 1, 1, '', '2026-03-17 23:09:03', '2026-03-22 23:37:28', NULL);
INSERT INTO `admin_permissions` VALUES (16, 15, '列表', '', '', 'Jobs', 'Jobs@index', '', '', 1, 3, 1, 1, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (17, 15, '新增', '', '', 'Jobs', 'Jobs@store', '', '', 1, 3, 1, 2, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (18, 15, '读取', '', '', 'Jobs', 'Jobs@show', '', '', 1, 3, 1, 3, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (19, 15, '更新', '', '', 'Jobs', 'Jobs@update', '', '', 1, 3, 1, 4, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (20, 15, '删除', '', '', 'Jobs', 'Jobs@destroy', '', '', 1, 3, 1, 5, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (21, 15, '禁用/启用', '', '', 'Jobs', 'Jobs@enable', '', '', 1, 3, 1, 6, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (22, 1, '部门管理', 'departments', 'table-cells', 'Departments', 'Departments', '/permissions/departments/index.vue', NULL, 1, 2, 1, 1, '', '2026-03-17 23:09:03', '2026-03-18 02:27:43', NULL);
INSERT INTO `admin_permissions` VALUES (23, 22, '列表', '', '', 'Departments', 'Departments@index', '', '', 1, 3, 1, 1, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (24, 22, '新增', '', '', 'Departments', 'Departments@store', '', '', 1, 3, 1, 1, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (25, 22, '读取', '', '', 'Departments', 'Departments@show', '', '', 1, 3, 1, 1, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (26, 22, '更新', '', '', 'Departments', 'Departments@update', '', '', 1, 3, 1, 1, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (27, 22, '删除', '', '', 'Departments', 'Departments@destroy', '', '', 1, 3, 1, 1, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (28, 22, '禁用/启用', '', '', 'Departments', 'Departments@enable', '', '', 1, 3, 1, 6, '', '2026-03-17 23:09:03', '2026-03-17 23:09:03', NULL);
INSERT INTO `admin_permissions` VALUES (49, 47, '列表', '', '', 'member', 'members@index', '', NULL, 1, 3, 1, 1, '', '2026-03-26 00:19:33', '2026-03-26 00:19:33', NULL);
INSERT INTO `admin_permissions` VALUES (50, 47, '新增', '', '', 'member', 'members@store', '', NULL, 1, 3, 1, 2, '', '2026-03-26 00:19:33', '2026-03-26 00:19:33', NULL);
INSERT INTO `admin_permissions` VALUES (51, 47, '读取', '', '', 'member', 'members@show', '', NULL, 1, 3, 1, 3, '', '2026-03-26 00:19:33', '2026-03-26 00:19:33', NULL);
INSERT INTO `admin_permissions` VALUES (52, 47, '更新', '', '', 'member', 'members@update', '', NULL, 1, 3, 1, 4, '', '2026-03-26 00:19:33', '2026-03-26 00:19:33', NULL);
INSERT INTO `admin_permissions` VALUES (53, 47, '删除', '', '', 'member', 'members@destroy', '', NULL, 1, 3, 1, 5, '', '2026-03-26 00:19:34', '2026-03-26 00:19:34', NULL);
INSERT INTO `admin_permissions` VALUES (54, 1, '模块管理', 'modules', 'cpu-chip', 'modules', 'modules', '/permissions/modules/index.vue', NULL, 1, 2, 1, 1, '', '2026-03-26 01:34:22', '2026-03-26 01:36:26', NULL);
INSERT INTO `admin_permissions` VALUES (55, 54, '列表', '', '', 'modules', 'modules@index', '', NULL, 1, 3, 1, 1, '', '2026-03-26 01:36:07', '2026-03-26 01:36:07', NULL);
INSERT INTO `admin_permissions` VALUES (56, 54, '新增', '', '', 'modules', 'modules@store', '', NULL, 1, 3, 1, 2, '', '2026-03-26 01:36:07', '2026-03-26 01:36:07', NULL);
INSERT INTO `admin_permissions` VALUES (57, 54, '读取', '', '', 'modules', 'modules@show', '', NULL, 1, 3, 1, 3, '', '2026-03-26 01:36:07', '2026-03-26 01:36:07', NULL);
INSERT INTO `admin_permissions` VALUES (58, 54, '更新', '', '', 'modules', 'modules@update', '', NULL, 1, 3, 1, 4, '', '2026-03-26 01:36:07', '2026-03-26 01:36:07', NULL);
INSERT INTO `admin_permissions` VALUES (59, 54, '删除', '', '', 'modules', 'modules@destroy', '', NULL, 1, 3, 1, 5, '', '2026-03-26 01:36:07', '2026-03-26 01:36:07', NULL);

-- ----------------------------
-- Table structure for admin_role_has_departments
-- ----------------------------
DROP TABLE IF EXISTS `admin_role_has_departments`;
CREATE TABLE `admin_role_has_departments`  (
  `role_id` int(11) NOT NULL COMMENT 'roles primary key',
  `department_id` int(11) NOT NULL COMMENT 'departments primary key'
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = 'role relate departments' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of admin_role_has_departments
-- ----------------------------

-- ----------------------------
-- Table structure for admin_role_has_permissions
-- ----------------------------
DROP TABLE IF EXISTS `admin_role_has_permissions`;
CREATE TABLE `admin_role_has_permissions`  (
  `role_id` int(11) NOT NULL COMMENT 'roles primary key',
  `permission_id` int(11) NOT NULL COMMENT 'permissions primary key'
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = 'role relate permissions' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Table structure for admin_roles
-- ----------------------------
DROP TABLE IF EXISTS `admin_roles`;
CREATE TABLE `admin_roles`  (
  `id` int(10) UNSIGNED NOT NULL AUTO_INCREMENT,
  `role_name` varchar(30) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '角色名称',
  `identify` varchar(30) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '角色的标识，用英文表示',
  `parent_id` int(11) NOT NULL DEFAULT 0 COMMENT '父级ID',
  `description` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '角色描述',
  `data_range` smallint(6) NOT NULL DEFAULT 0 COMMENT '1 全部数据 2 自定义数据 3 仅本人数据 4 部门数据 5 部门及以下数据',
  `created_at` datetime NULL DEFAULT NULL COMMENT 'created time',
  `updated_at` datetime NULL DEFAULT NULL COMMENT 'updated time',
  `deleted_at` datetime NULL DEFAULT NULL COMMENT 'delete time',
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '角色表' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of admin_roles
-- ----------------------------
INSERT INTO `admin_roles` VALUES (1, '超级管理员', 'admin', 0, '', 1, '2026-03-18 00:13:41', '2026-03-18 00:13:41', NULL);

-- ----------------------------
-- Table structure for admin_user_has_jobs
-- ----------------------------
DROP TABLE IF EXISTS `admin_user_has_jobs`;
CREATE TABLE `admin_user_has_jobs`  (
  `user_id` int(11) NOT NULL COMMENT 'users primary key',
  `job_id` int(11) NOT NULL COMMENT 'jobs primary key'
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = 'user relate jobs' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of admin_user_has_jobs
-- ----------------------------

-- ----------------------------
-- Table structure for admin_user_has_roles
-- ----------------------------
DROP TABLE IF EXISTS `admin_user_has_roles`;
CREATE TABLE `admin_user_has_roles`  (
  `user_id` int(11) NOT NULL COMMENT 'users primary key',
  `role_id` int(11) NOT NULL COMMENT 'roles primary key'
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = 'user relate roles' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Table structure for admin_users
-- ----------------------------
DROP TABLE IF EXISTS `admin_users`;
CREATE TABLE `admin_users`  (
  `id` int(10) UNSIGNED NOT NULL AUTO_INCREMENT,
  `username` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '昵称',
  `password` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '密码',
  `email` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '邮箱',
  `avatar` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '头像',
  `remember_token` varchar(1000) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT 'token',
  `department_id` int(11) NOT NULL DEFAULT 0 COMMENT '部门ID',
  `creator_id` int(11) NOT NULL DEFAULT 0,
  `status` tinyint(4) NOT NULL DEFAULT 1 COMMENT '1:normal 2: forbidden',
  `login_ip` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '登录IP',
  `login_at` datetime NULL DEFAULT NULL COMMENT '登录时间',
  `created_at` datetime NULL DEFAULT NULL COMMENT 'created time',
  `updated_at` datetime NULL DEFAULT NULL COMMENT 'updated time',
  `deleted_at` datetime NULL DEFAULT NULL COMMENT 'delete time',
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 3 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '用户表' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of admin_users
-- ----------------------------
INSERT INTO `admin_users` VALUES (1, 'admin', '$2a$10$Di9BH9e.KzPKzo1XLPjUeu.FDQj5niayt/viT.lkk7eWZfYAL9o7.', 'admin@admin.com', '', '', 1, 1, 1, '', '2026-03-26 01:35:13', '2026-03-17 23:09:03', '2026-03-26 01:35:13', NULL);

SET FOREIGN_KEY_CHECKS = 1;
