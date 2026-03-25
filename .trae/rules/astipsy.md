# 目录结构
├─ .trae            trae规则\
│  └─ rules\
├─ admin            后台前端\
│  ├─ public\
│  └─ src\
├─ backend          后端\
│  ├─ api           接口定义目录\
│  ├─ etc           配置目录\
│  ├─ internal\
│  │  ├─ config     配置层\
│  │  ├─ dao        数据库访问层    数据库请求底层，负责与数据库交互，由gentool生成，不可修改\
│  │  ├─ handler    接口处理层      负责处理http请求，调用业务逻辑层，返回http响应，由genctl生成\
│  │  ├─ logic      前期业务逻辑层   负责前期业务逻辑，调用service层，返回业务逻辑结果，由genctl生成\
│  │  ├─ model      数据模型层      负责处理一切数据库交互\
│  │  ├─ service    业务逻辑层      负责处理业务逻辑，项目核心所在，所有逻辑代码应在此目录下完成\
│  │  ├─ svc        服务层\
│  │  ├─ tools      工具层         负责提供一些工具函数，如加密、解密、校验等\
│  │  └─ types      数据类型层      负责定义项目中使用的数据类型，在api中定义，由genctl生成\
│  ├─ sql           数据库目录\
│  └─ template      api模板目录\
├─ client           客户端前端\
│  ├─ public\
│  └─ src\
│     ├─ assets     静态资源目录\
│     ├─ components 组件目录\
│     ├─ pages      页面目录\
│     ├─ router     路由目录\
├─ PROCESS.md       项目开发流程\
└─ README.md        项目介绍\