---
name: 模块生成   
description: 生成模块化代码时触发，用于生成后端接口、前端界面。
---

# 生成步骤

生成模块化代码时必须遵循下方步骤

## Step 0：前置校验
- 必须有模块名
- 检查 dao 是否存在
- 不存在直接终止

## Step 0.1：模块层级判断（新增）
判断是否指定父模块：

### 情况1：指定父模块（sub module）
- API：写入父模块 api 文件
- Service：写入父模块 service 文件
- 前端：生成到父模块目录下

### 情况2：未指定父模块（独立模块）
- API：创建独立 api 文件
- Service：创建独立 service 文件
- 前端：生成二级目录结构

---

## Step 0.2：参考模块
- 必须选择已有模块（permissions / departments）
- 所有代码必须对齐参考模块

---

## Step 1：生成 API

### 情况1：存在父模块
路径：
/backend/api/admin/{parent}.api

规则：
- 在已有 api 文件中追加子模块接口
- 不创建新 api 文件

---

### 情况2：无父模块
路径：
/backend/api/admin/{module}.api

规则：
- 创建新 api 文件

---

统一规则：
- 定义路由 + Request/Response
- handler 名参考已有模块
- 不允许编造字段

---

## Step 1.1：注册 API（仅独立模块需要）

编辑 /backend/backend.api

- 独立模块：
  import "api/admin/{module}.api"

- 子模块：
  ❌ 不需要新增 import

（避免重复导入）

---

## Step 1.2：执行 goctl
goctl api go --api backend.api -dir .

---

## Step 1.3：对齐生成代码
- logic 只调用 service
- 删除业务逻辑

---

## Step 2：生成 Model
路径：/backend/internal/model

规则：
- List / GetByID / Create / Update / Delete / Toggle
- 必须过滤 deleted_at
- 不写业务逻辑

---

## Step 3：生成 Service

### 情况1：存在父模块
路径：
/backend/internal/service/{parent}.go

规则：
- 在已有 service 文件中追加方法
- 不创建新 service

---

### 情况2：无父模块
路径：
/backend/internal/service/{module}.go

规则：
- 创建新 service 文件

---

统一规则：
- 业务逻辑集中
- 禁止直接操作 DB
- 必须有唯一校验

---

## Step 4：修改 Logic
- handler → logic → service
- logic 不写业务

---

## Step 5：生成前端

### 情况1：存在父模块
路径：
/admin/src/views/{parent}/{module}/

文件：
- index.vue
- form/create.vue

---

### 情况2：无父模块（重要）

路径：
/admin/src/views/{module}/{module}/

示例：
member 模块：

/views/member/member/index.vue
/views/member/member/form/create.vue

---

规则：
- 参考已有模块
- 自动推断搜索字段

---

## Step 6：结束
- 提示添加菜单
- 提示重启服务

---

# 全局规则

## 幂等性
- 已存在不覆盖
- 已存在接口不重复

## 一致性
- 所有代码必须参考已有模块

## 禁止
- 禁止直接操作 DB（service 除外）
- 禁止编造字段