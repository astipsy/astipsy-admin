# gozero框架代码规则

## 1. 创建API
接口路由和出入参定义必须在api目录下定义，随后使用goctl工具自动生成API，命令如下：
```
goctl api go --api backend.api -dir .
```

## 2. 创建模型
修改数据库后，使用gentool工具创建模型，命令如下：
```
gentool -c gen.tool.yml
```

## 3. 逻辑代码
核心逻辑代码放在`internal/service`目录下，logic文件均调用service文件中的方法。

## 4. 数据库操作
数据库操作放在`internal/model`目录下，每个表对应一个 Model 文件；Model 内通过 `internal/dao`（gentool 生成的结构体与表名常量）配合 gorm 执行 CRUD。
