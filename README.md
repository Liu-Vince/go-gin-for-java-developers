# Go + Gin 教学项目 - 面向Java程序员

这是一个专门为Java程序员设计的Go + Gin框架教学项目，通过对比Java的方式帮助你快速理解Go语言的核心概念。

## 📚 项目结构

```
awesomeProject/
├── tutorial_simple.go      # 单文件示例（推荐先学习这个）
├── tutorial_layered.go     # 分层架构示例（类似Spring Boot）
├── go.mod                  # 依赖管理（类似pom.xml）
└── README.md              # 本文件
```

## 🎯 学习内容

### 1. 基础语法对比
- **变量声明**: `var` vs Java的类型声明
- **结构体**: `struct` vs Java的`class`
- **接口**: Go的隐式实现 vs Java的`implements`
- **错误处理**: 返回`error` vs Java的异常机制

### 2. RESTful API开发
- **路由定义**: Gin的路由 vs Spring的`@RequestMapping`
- **参数绑定**: `c.ShouldBindJSON()` vs `@RequestBody`
- **路径参数**: `c.Param()` vs `@PathVariable`
- **响应处理**: `c.JSON()` vs `ResponseEntity`

### 3. 中间件机制
- **日志中间件**: 类似Spring的`HandlerInterceptor`
- **认证中间件**: 类似Spring Security的Filter
- **错误恢复**: 类似`@ControllerAdvice`

### 4. 数据库集成
- **GORM**: Go的ORM框架，类似JPA/Hibernate
- **Repository模式**: 数据访问层抽象
- **Service层**: 业务逻辑封装
- **Controller层**: HTTP请求处理

## 🚀 快速开始

### 1. 安装依赖

```bash
# 初始化Go模块（如果还没有）
go mod init awesomeProject

# 安装Gin框架
go get -u github.com/gin-gonic/gin

# 安装GORM（用于分层架构示例）
go get -u gorm.io/gorm
go get -u gorm.io/driver/sqlite
```

### 2. 运行单文件示例

```bash
# 运行简单示例
go run tutorial_simple.go
```

服务器将在 `http://localhost:8080` 启动

### 3. 运行分层架构示例

```bash
# 运行分层架构示例
go run tutorial_layered.go
```

服务器将在 `http://localhost:8081` 启动

## 📖 API测试示例

### 单文件示例 (端口8080)

#### 1. 获取所有用户（公开接口）
```bash
curl http://localhost:8080/api/public/users
```

#### 2. 获取指定用户（公开接口）
```bash
curl http://localhost:8080/api/public/users/1
```

#### 3. 创建用户（需要认证）
```bash
curl -X POST http://localhost:8080/api/protected/users \
  -H "Authorization: Bearer secret-token" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "王五",
    "email": "wangwu@example.com",
    "age": 28
  }'
```

#### 4. 更新用户（需要认证）
```bash
curl -X PUT http://localhost:8080/api/protected/users/1 \
  -H "Authorization: Bearer secret-token" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三（已更新）",
    "email": "zhangsan_new@example.com",
    "age": 26
  }'
```

#### 5. 删除用户（需要认证）
```bash
curl -X DELETE http://localhost:8080/api/protected/users/1 \
  -H "Authorization: Bearer secret-token"
```

### 分层架构示例 (端口8081)

#### 1. 获取所有产品
```bash
curl http://localhost:8081/api/v1/products
```

#### 2. 创建产品
```bash
curl -X POST http://localhost:8081/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "MacBook Pro",
    "price": 12999.99,
    "stock": 50,
    "category": "电子产品"
  }'
```

#### 3. 获取指定产品
```bash
curl http://localhost:8081/api/v1/products/1
```

#### 4. 更新产品
```bash
curl -X PUT http://localhost:8081/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "MacBook Pro M3",
    "price": 13999.99,
    "stock": 30,
    "category": "电子产品"
  }'
```

#### 5. 删除产品
```bash
curl -X DELETE http://localhost:8081/api/v1/products/1
```

## 🔑 核心概念对比

### 1. 包管理
| Go | Java |
|---|---|
| `go.mod` | `pom.xml` / `build.gradle` |
| `go get` | `mvn install` / `gradle build` |
| `import` | `import` |

### 2. 类型系统
| Go | Java |
|---|---|
| `struct` | `class` |
| 组合（embedding） | 继承（extends） |
| 隐式接口实现 | 显式接口实现（implements） |

### 3. 错误处理
| Go | Java |
|---|---|
| 返回 `error` | 抛出 `Exception` |
| `if err != nil` | `try-catch` |
| `panic/recover` | `throw/catch` |

### 4. 并发模型
| Go | Java |
|---|---|
| `goroutine` | `Thread` |
| `channel` | `BlockingQueue` |
| `select` | `CompletableFuture` |

### 5. Web框架
| Go (Gin) | Java (Spring Boot) |
|---|---|
| `gin.Context` | `HttpServletRequest/Response` |
| `c.JSON()` | `@ResponseBody` |
| `c.Param()` | `@PathVariable` |
| `c.ShouldBindJSON()` | `@RequestBody` |
| 中间件 | Filter/Interceptor |

## 💡 学习建议

1. **先运行单文件示例** (`tutorial_simple.go`)
   - 理解Go的基础语法
   - 熟悉Gin的路由和中间件
   - 对比Java的Spring MVC

2. **再学习分层架构** (`tutorial_layered.go`)
   - 理解Go的接口和依赖注入
   - 学习GORM的使用
   - 对比Spring Boot的分层架构

3. **阅读代码注释**
   - 每个关键点都有详细的中文注释
   - 注释中包含与Java的对比说明

4. **动手实践**
   - 修改代码，添加新功能
   - 尝试连接真实数据库（MySQL/PostgreSQL）
   - 实现更复杂的业务逻辑

## 🔧 常见问题

### Q1: Go没有类，如何实现面向对象？
A: Go使用组合而非继承。通过`struct`嵌入和接口实现多态。

### Q2: Go的错误处理为什么不用try-catch？
A: Go鼓励显式错误处理，使代码更清晰。`error`是一个普通的返回值。

### Q3: 如何实现依赖注入？
A: Go没有自动依赖注入框架（如Spring），通常手动注入或使用Wire等工具。

### Q4: GORM vs JPA有什么区别？
A: GORM更轻量，API更简洁，但功能不如JPA丰富。适合快速开发。

### Q5: 如何连接MySQL？
```go
import "gorm.io/driver/mysql"

dsn := "user:password@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local"
db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
```

## 📚 进阶学习资源

- [Go官方文档](https://go.dev/doc/)
- [Gin框架文档](https://gin-gonic.com/docs/)
- [GORM文档](https://gorm.io/docs/)
- [Go by Example](https://gobyexample.com/)

## 🎓 下一步学习

1. **并发编程**: 学习goroutine和channel
2. **测试**: 学习Go的测试框架
3. **微服务**: 学习gRPC和服务发现
4. **部署**: 学习Docker容器化部署

---

祝你学习愉快！如有问题，欢迎提issue。
