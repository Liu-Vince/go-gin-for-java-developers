package main

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

// ============================================
// 1. 基础语法对比：结构体 vs Java类
// ============================================

// User 结构体 - 类似Java的POJO/Entity类
// Go使用struct而不是class，没有继承，只有组合
// 字段首字母大写表示public，小写表示private
type User struct {
	ID    int    `json:"id"`   // 类似Java的 @JsonProperty
	Name  string `json:"name"` // struct tag用于JSON序列化
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// 全局变量 - 模拟数据库
// Go中使用var声明变量，:= 用于短声明（类型推断）
var (
	users  = make(map[int]User) // map类似Java的HashMap
	nextID = 1
	mu     sync.RWMutex // 读写锁，保护并发访问（类似Java的ReentrantReadWriteLock）
)

// ============================================
// 2. 函数定义 vs Java方法
// ============================================

// init函数会在main之前自动执行，类似Java的static块
func init() {
	// 初始化一些测试数据
	users[1] = User{ID: 1, Name: "张三", Email: "zhangsan@example.com", Age: 25}
	users[2] = User{ID: 2, Name: "李四", Email: "lisi@example.com", Age: 30}
	nextID = 3
}

// ============================================
// 3. RESTful API处理函数
// ============================================

// 辅助函数：解析ID参数（避免代码重复）
func parseIDParam(c *gin.Context) (int, bool) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "无效的ID格式",
		})
		return 0, false
	}
	return id, true
}

// getAllUsers - 获取所有用户
// 类似Java: @GetMapping("/users")
// 参数c *gin.Context类似Spring的HttpServletRequest/Response
func getAllUsers(c *gin.Context) {
	// 使用读锁保护并发读取
	mu.RLock()
	defer mu.RUnlock()

	// 将map转换为slice（类似Java的List）
	userList := make([]User, 0, len(users))
	for _, user := range users { // range类似Java的for-each
		userList = append(userList, user) // append类似ArrayList.add()
	}

	// 返回JSON响应，类似ResponseEntity.ok(userList)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": userList,
		"msg":  "success",
	})
}

// getUserByID - 根据ID获取用户
// 类似Java: @GetMapping("/users/{id}")
func getUserByID(c *gin.Context) {
	// 获取路径参数，类似@PathVariable
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	// 使用读锁保护并发读取
	mu.RLock()
	user, exists := users[id]
	mu.RUnlock()

	// 从map中查找，Go的map查找返回两个值：value和是否存在
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "用户不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": user,
		"msg":  "success",
	})
}

// createUser - 创建新用户
// 类似Java: @PostMapping("/users")
func createUser(c *gin.Context) {
	var newUser User

	// 绑定JSON到结构体，类似@RequestBody
	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "请求参数错误: " + err.Error(),
		})
		return
	}

	// 使用写锁保护并发写入
	mu.Lock()
	newUser.ID = nextID
	nextID++
	users[newUser.ID] = newUser
	mu.Unlock()

	c.JSON(http.StatusCreated, gin.H{
		"code": 201,
		"data": newUser,
		"msg":  "创建成功",
	})
}

// updateUser - 更新用户
// 类似Java: @PutMapping("/users/{id}")
func updateUser(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	// 检查用户是否存在
	mu.RLock()
	_, exists := users[id]
	mu.RUnlock()

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "用户不存在",
		})
		return
	}

	var updatedUser User
	if err := c.ShouldBindJSON(&updatedUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "请求参数错误: " + err.Error(),
		})
		return
	}

	// 保持原ID并更新
	updatedUser.ID = id
	mu.Lock()
	users[id] = updatedUser
	mu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": updatedUser,
		"msg":  "更新成功",
	})
}

// deleteUser - 删除用户
// 类似Java: @DeleteMapping("/users/{id}")
func deleteUser(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	// 检查用户是否存在并删除
	mu.Lock()
	_, exists := users[id]
	if exists {
		delete(users, id) // Go使用delete函数删除map元素
	}
	mu.Unlock()

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "用户不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "删除成功",
	})
}

// ============================================
// 4. 中间件 - 类似Java的Filter/Interceptor
// ============================================

// LoggerMiddleware - 日志中间件
// 类似Spring的HandlerInterceptor
func LoggerMiddleware() gin.HandlerFunc {
	// 返回一个处理函数（闭包）
	return func(c *gin.Context) {
		// 请求前处理
		println("📝 [LOG] 请求:", c.Request.Method, c.Request.URL.Path)

		// 调用下一个中间件/处理函数
		c.Next() // 类似chain.doFilter()

		// 请求后处理
		println("📝 [LOG] 响应状态:", c.Writer.Status())
	}
}

// AuthMiddleware - 认证中间件
// 类似Spring Security的Filter
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查请求头中的token
		token := c.GetHeader("Authorization")

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "未提供认证token",
			})
			c.Abort() // 中止请求，类似return
			return
		}

		// 简单验证（实际项目中应该验证JWT等）
		if token != "Bearer secret-token" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "无效的token",
			})
			c.Abort()
			return
		}

		// 验证通过，继续处理
		c.Next()
	}
}

// RecoveryMiddleware - 错误恢复中间件
// 类似Java的全局异常处理器 @ControllerAdvice
func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			// recover()捕获panic，类似Java的try-catch
			if err := recover(); err != nil {
				println("❌ [ERROR] 发生panic:", err)
				c.JSON(http.StatusInternalServerError, gin.H{
					"code": 500,
					"msg":  "服务器内部错误",
				})
			}
		}()
		c.Next()
	}
}

// ============================================
// 5. 主函数 - 应用入口
// ============================================

func main() {
	// 创建Gin引擎，类似Spring Boot的启动
	// gin.Default()包含了Logger和Recovery中间件
	r := gin.New() // 使用gin.New()创建空引擎，手动添加中间件

	// ============================================
	// 注册全局中间件
	// ============================================
	r.Use(RecoveryMiddleware()) // 错误恢复
	r.Use(LoggerMiddleware())   // 日志记录

	// ============================================
	// 路由组 - 类似Spring的@RequestMapping("/api")
	// ============================================

	// 公开API组（无需认证）
	publicAPI := r.Group("/api/public")
	{
		publicAPI.GET("/users", getAllUsers)     // GET /api/public/users
		publicAPI.GET("/users/:id", getUserByID) // GET /api/public/users/1
	}

	// 受保护API组（需要认证）
	protectedAPI := r.Group("/api/protected")
	protectedAPI.Use(AuthMiddleware()) // 应用认证中间件
	{
		protectedAPI.POST("/users", createUser)       // POST /api/protected/users
		protectedAPI.PUT("/users/:id", updateUser)    // PUT /api/protected/users/1
		protectedAPI.DELETE("/users/:id", deleteUser) // DELETE /api/protected/users/1
	}

	// ============================================
	// 启动服务器
	// ============================================
	println("🚀 服务器启动在 http://localhost:8080")
	println("📖 API文档:")
	println("   公开接口:")
	println("   - GET    /api/public/users      获取所有用户")
	println("   - GET    /api/public/users/:id  获取指定用户")
	println("   受保护接口 (需要Header: Authorization: Bearer secret-token):")
	println("   - POST   /api/protected/users      创建用户")
	println("   - PUT    /api/protected/users/:id  更新用户")
	println("   - DELETE /api/protected/users/:id  删除用户")

	// 启动HTTP服务器，类似Spring Boot的run()
	// Go的错误处理：函数返回error时需要检查
	if err := r.Run(":8080"); err != nil {
		panic("启动服务器失败: " + err.Error())
	}
}
