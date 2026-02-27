# Java vs Go 核心概念对比指南

这份文档详细对比了Java和Go的核心概念，帮助Java程序员快速理解Go的设计思想。

## 📋 目录
1. [基础语法](#基础语法)
2. [类型系统](#类型系统)
3. [面向对象](#面向对象)
4. [错误处理](#错误处理)
5. [并发编程](#并发编程)
6. [Web开发](#web开发)
7. [依赖管理](#依赖管理)

---

## 基础语法

### 变量声明

**Java:**
```java
// 显式类型声明
String name = "张三";
int age = 25;
final double PI = 3.14159;

// 类型推断 (Java 10+)
var message = "Hello";
```

**Go:**
```go
// 显式类型声明
var name string = "张三"
var age int = 25
const PI float64 = 3.14159

// 短声明（类型推断）- 最常用
message := "Hello"
count := 42
```

**关键区别:**
- Go的`:=`只能在函数内使用
- Go的常量用`const`，Java用`final`
- Go的类型在变量名后面

### 函数定义

**Java:**
```java
// 单返回值
public String getName() {
    return "张三";
}

// 方法重载
public int add(int a, int b) {
    return a + b;
}

public double add(double a, double b) {
    return a + b;
}
```

**Go:**
```go
// 单返回值
func getName() string {
    return "张三"
}

// 多返回值（Go特色）
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("除数不能为0")
    }
    return a / b, nil
}

// 命名返回值
func getUser() (name string, age int) {
    name = "张三"
    age = 25
    return // 自动返回name和age
}

// Go不支持方法重载！
```

**关键区别:**
- Go支持多返回值（常用于返回值+错误）
- Go不支持方法重载
- Go的函数是一等公民，可以作为变量传递

### 控制流

**Java:**
```java
// if-else
if (age >= 18) {
    System.out.println("成年人");
} else {
    System.out.println("未成年");
}

// for循环
for (int i = 0; i < 10; i++) {
    System.out.println(i);
}

// for-each
for (String item : list) {
    System.out.println(item);
}

// while
while (condition) {
    // ...
}
```

**Go:**
```go
// if-else（可以包含初始化语句）
if age >= 18 {
    println("成年人")
} else {
    println("未成年")
}

// if with initialization
if err := doSomething(); err != nil {
    println("错误:", err)
}

// for循环（Go只有for，没有while）
for i := 0; i < 10; i++ {
    println(i)
}

// for-range（类似for-each）
for index, item := range list {
    println(index, item)
}

// 无限循环（替代while(true)）
for {
    // ...
}

// 条件循环（替代while）
for condition {
    // ...
}
```

**关键区别:**
- Go的if/for不需要括号
- Go只有`for`循环，没有`while`
- Go的`range`可以同时返回索引和值

---

## 类型系统

### 基本类型

**Java:**
```java
// 基本类型
byte b = 1;
short s = 2;
int i = 3;
long l = 4L;
float f = 5.0f;
double d = 6.0;
boolean flag = true;
char c = 'A';

// 包装类型
Integer num = 10;
String str = "Hello";
```

**Go:**
```go
// 整数类型
var b int8 = 1
var s int16 = 2
var i int32 = 3  // 也叫rune（用于Unicode字符）
var l int64 = 4
var ui uint = 5  // 无符号整数

// 浮点类型
var f float32 = 5.0
var d float64 = 6.0

// 布尔类型
var flag bool = true

// 字符串（UTF-8编码）
var str string = "Hello"

// 字节类型
var bt byte = 'A'  // byte是uint8的别名
```

**关键区别:**
- Go没有包装类型，所有类型都是值类型
- Go的`int`大小取决于平台（32位或64位）
- Go的字符串是不可变的UTF-8字节序列

### 数组和切片

**Java:**
```java
// 数组（固定大小）
int[] arr = new int[5];
String[] names = {"张三", "李四", "王五"};

// ArrayList（动态大小）
List<String> list = new ArrayList<>();
list.add("张三");
list.add("李四");
```

**Go:**
```go
// 数组（固定大小，很少使用）
var arr [5]int
names := [3]string{"张三", "李四", "王五"}

// 切片（动态大小，最常用）
var slice []int
slice = append(slice, 1, 2, 3)

// 使用make创建切片
users := make([]string, 0, 10)  // 长度0，容量10
users = append(users, "张三")
users = append(users, "李四")

// 切片操作
subSlice := users[0:1]  // 切片的切片
```

**关键区别:**
- Go的数组是值类型，切片是引用类型
- Go的切片更像Java的ArrayList
- Go的`append`用于添加元素

### Map

**Java:**
```java
// HashMap
Map<String, Integer> map = new HashMap<>();
map.put("张三", 25);
map.put("李四", 30);

// 获取值
Integer age = map.get("张三");
if (age != null) {
    System.out.println(age);
}
```

**Go:**
```go
// map（必须初始化）
var m map[string]int
m = make(map[string]int)
m["张三"] = 25
m["李四"] = 30

// 简短声明
users := map[string]int{
    "张三": 25,
    "李四": 30,
}

// 获取值（返回两个值）
age, exists := users["张三"]
if exists {
    println(age)
}

// 删除键
delete(users, "张三")
```

**关键区别:**
- Go的map必须用`make`初始化
- Go的map查找返回两个值：值和是否存在
- Go用`delete`函数删除键

---

## 面向对象

### 类 vs 结构体

**Java:**
```java
// 类定义
public class User {
    // 私有字段
    private Long id;
    private String name;
    private int age;

    // 构造函数
    public User(Long id, String name, int age) {
        this.id = id;
        this.name = name;
        this.age = age;
    }

    // Getter/Setter
    public String getName() {
        return name;
    }

    public void setName(String name) {
        this.name = name;
    }

    // 方法
    public void sayHello() {
        System.out.println("Hello, " + name);
    }
}
```

**Go:**
```go
// 结构体定义
type User struct {
    ID   int64  `json:"id"`    // 大写=public
    Name string `json:"name"`  // 小写=private
    age  int    // 小写字段，包外不可见
}

// "构造函数"（只是普通函数）
func NewUser(id int64, name string, age int) *User {
    return &User{
        ID:   id,
        Name: name,
        age:  age,
    }
}

// 方法（接收者）
func (u *User) SayHello() {
    fmt.Printf("Hello, %s\n", u.Name)
}

// Getter（Go不推荐使用Get前缀）
func (u *User) Age() int {
    return u.age
}

// Setter
func (u *User) SetAge(age int) {
    u.age = age
}
```

**关键区别:**
- Go没有类，使用结构体
- Go没有构造函数，使用`New`前缀的函数
- Go的方法通过接收者绑定到类型
- Go用大小写控制可见性（大写=public，小写=private）

### 继承 vs 组合

**Java:**
```java
// 继承
public class Animal {
    protected String name;

    public void eat() {
        System.out.println(name + " is eating");
    }
}

public class Dog extends Animal {
    public void bark() {
        System.out.println(name + " is barking");
    }
}
```

**Go:**
```go
// Go没有继承，使用组合（嵌入）
type Animal struct {
    Name string
}

func (a *Animal) Eat() {
    fmt.Printf("%s is eating\n", a.Name)
}

type Dog struct {
    Animal  // 嵌入Animal（匿名字段）
}

func (d *Dog) Bark() {
    fmt.Printf("%s is barking\n", d.Name)
}

// 使用
dog := Dog{Animal: Animal{Name: "旺财"}}
dog.Eat()   // 可以直接调用Animal的方法
dog.Bark()
```

**关键区别:**
- Go使用组合而非继承
- Go的嵌入类型可以"提升"方法
- Go更鼓励"组合优于继承"的设计

### 接口

**Java:**
```java
// 接口定义
public interface Drawable {
    void draw();
}

// 显式实现
public class Circle implements Drawable {
    @Override
    public void draw() {
        System.out.println("Drawing circle");
    }
}
```

**Go:**
```go
// 接口定义
type Drawable interface {
    Draw()
}

// 隐式实现（无需声明implements）
type Circle struct {
    Radius float64
}

func (c *Circle) Draw() {
    fmt.Println("Drawing circle")
}

// 只要实现了Draw方法，就自动实现了Drawable接口
var d Drawable = &Circle{Radius: 5.0}
d.Draw()
```

**关键区别:**
- Go的接口是隐式实现的
- Go的接口通常很小（1-3个方法）
- Go的空接口`interface{}`可以表示任何类型（类似Java的Object）

---

## 错误处理

### 异常 vs 错误值

**Java:**
```java
// 抛出异常
public void readFile(String path) throws IOException {
    if (!fileExists(path)) {
        throw new FileNotFoundException("文件不存在");
    }
    // 读取文件...
}

// 捕获异常
try {
    readFile("test.txt");
} catch (FileNotFoundException e) {
    System.err.println("错误: " + e.getMessage());
} catch (IOException e) {
    System.err.println("IO错误: " + e.getMessage());
} finally {
    // 清理资源
}
```

**Go:**
```go
// 返回错误
func readFile(path string) ([]byte, error) {
    if !fileExists(path) {
        return nil, errors.New("文件不存在")
    }
    // 读取文件...
    return data, nil
}

// 检查错误
data, err := readFile("test.txt")
if err != nil {
    fmt.Println("错误:", err)
    return
}
// 使用data...

// defer用于清理资源（类似finally）
func processFile(path string) error {
    file, err := os.Open(path)
    if err != nil {
        return err
    }
    defer file.Close()  // 函数返回前自动执行

    // 处理文件...
    return nil
}
```

**关键区别:**
- Go没有异常，使用返回值表示错误
- Go的错误是普通的值，不会中断程序流程
- Go用`defer`延迟执行清理代码
- Go的`panic/recover`类似Java的异常，但很少使用

### 自定义错误

**Java:**
```java
// 自定义异常
public class UserNotFoundException extends Exception {
    public UserNotFoundException(String message) {
        super(message);
    }
}

throw new UserNotFoundException("用户不存在: " + userId);
```

**Go:**
```go
// 自定义错误类型
type UserNotFoundError struct {
    UserID int64
}

func (e *UserNotFoundError) Error() string {
    return fmt.Sprintf("用户不存在: %d", e.UserID)
}

// 返回自定义错误
func getUser(id int64) (*User, error) {
    if !exists(id) {
        return nil, &UserNotFoundError{UserID: id}
    }
    return user, nil
}

// 类型断言检查错误类型
user, err := getUser(123)
if err != nil {
    if notFoundErr, ok := err.(*UserNotFoundError); ok {
        fmt.Println("用户ID:", notFoundErr.UserID)
    }
}
```

---

## 并发编程

### 线程 vs Goroutine

**Java:**
```java
// 创建线程
Thread thread = new Thread(() -> {
    System.out.println("在新线程中运行");
});
thread.start();

// 使用ExecutorService
ExecutorService executor = Executors.newFixedThreadPool(10);
executor.submit(() -> {
    System.out.println("在线程池中运行");
});
executor.shutdown();
```

**Go:**
```go
// 创建goroutine（轻量级线程）
go func() {
    fmt.Println("在新goroutine中运行")
}()

// goroutine非常轻量，可以创建成千上万个
for i := 0; i < 10000; i++ {
    go func(id int) {
        fmt.Println("Goroutine", id)
    }(i)
}
```

**关键区别:**
- Goroutine比线程更轻量（几KB vs 几MB）
- Go的调度器自动管理goroutine
- 创建goroutine只需`go`关键字

### 同步机制

**Java:**
```java
// synchronized
public synchronized void increment() {
    count++;
}

// Lock
private final Lock lock = new ReentrantLock();

public void doSomething() {
    lock.lock();
    try {
        // 临界区
    } finally {
        lock.unlock();
    }
}

// BlockingQueue
BlockingQueue<String> queue = new LinkedBlockingQueue<>();
queue.put("item");
String item = queue.take();
```

**Go:**
```go
// Mutex（互斥锁）
var mu sync.Mutex
var count int

func increment() {
    mu.Lock()
    count++
    mu.Unlock()
}

// Channel（Go的特色）
ch := make(chan string)

// 发送数据
go func() {
    ch <- "item"
}()

// 接收数据
item := <-ch

// 带缓冲的channel
buffered := make(chan int, 10)
buffered <- 1
buffered <- 2
```

**关键区别:**
- Go推荐使用channel而非共享内存
- Go的座右铭："不要通过共享内存来通信，而要通过通信来共享内存"
- Channel是Go的一等公民

### WaitGroup

**Java:**
```java
// CountDownLatch
CountDownLatch latch = new CountDownLatch(3);

for (int i = 0; i < 3; i++) {
    new Thread(() -> {
        // 执行任务
        latch.countDown();
    }).start();
}

latch.await();  // 等待所有任务完成
```

**Go:**
```go
// WaitGroup
var wg sync.WaitGroup

for i := 0; i < 3; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        // 执行任务
    }(i)
}

wg.Wait()  // 等待所有goroutine完成
```

---

## Web开发

### Spring Boot vs Gin

**Java (Spring Boot):**
```java
@RestController
@RequestMapping("/api/users")
public class UserController {

    @Autowired
    private UserService userService;

    @GetMapping
    public ResponseEntity<List<User>> getAllUsers() {
        return ResponseEntity.ok(userService.findAll());
    }

    @GetMapping("/{id}")
    public ResponseEntity<User> getUser(@PathVariable Long id) {
        return ResponseEntity.ok(userService.findById(id));
    }

    @PostMapping
    public ResponseEntity<User> createUser(@RequestBody User user) {
        return ResponseEntity.status(HttpStatus.CREATED)
            .body(userService.create(user));
    }
}
```

**Go (Gin):**
```go
type UserController struct {
    userService *UserService
}

func (c *UserController) RegisterRoutes(r *gin.Engine) {
    api := r.Group("/api/users")
    {
        api.GET("", c.getAllUsers)
        api.GET("/:id", c.getUser)
        api.POST("", c.createUser)
    }
}

func (c *UserController) getAllUsers(ctx *gin.Context) {
    users := c.userService.FindAll()
    ctx.JSON(http.StatusOK, users)
}

func (c *UserController) getUser(ctx *gin.Context) {
    id := ctx.Param("id")
    user := c.userService.FindById(id)
    ctx.JSON(http.StatusOK, user)
}

func (c *UserController) createUser(ctx *gin.Context) {
    var user User
    if err := ctx.ShouldBindJSON(&user); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    created := c.userService.Create(&user)
    ctx.JSON(http.StatusCreated, created)
}
```

**关键区别:**
- Go没有注解，使用函数注册路由
- Go没有自动依赖注入，需要手动注入
- Gin的`gin.Context`类似Spring的Request/Response

---

## 依赖管理

**Java (Maven):**
```xml
<dependencies>
    <dependency>
        <groupId>org.springframework.boot</groupId>
        <artifactId>spring-boot-starter-web</artifactId>
        <version>3.2.0</version>
    </dependency>
</dependencies>
```

**Go (go.mod):**
```go
module myproject

go 1.21

require (
    github.com/gin-gonic/gin v1.10.0
    gorm.io/gorm v1.25.12
)
```

**命令对比:**
| Java (Maven) | Go | 说明 |
|---|---|---|
| `mvn install` | `go mod download` | 下载依赖 |
| `mvn clean package` | `go build` | 编译项目 |
| `mvn test` | `go test` | 运行测试 |
| `mvn dependency:tree` | `go mod graph` | 查看依赖树 |

---

## 总结

### Go的优势
- ✅ 编译快速，部署简单（单一二进制文件）
- ✅ 并发模型简单强大（goroutine + channel）
- ✅ 语法简洁，学习曲线平缓
- ✅ 内置工具链完善（格式化、测试、性能分析）
- ✅ 内存占用小，性能优秀

### Java的优势
- ✅ 生态系统成熟，库丰富
- ✅ 企业级框架完善（Spring全家桶）
- ✅ 工具链强大（IDE、调试、监控）
- ✅ 泛型支持更完善
- ✅ 面向对象特性更丰富

### 选择建议
- **微服务、云原生**: Go更适合
- **企业级应用、复杂业务**: Java更成熟
- **高并发、低延迟**: Go性能更好
- **团队熟悉度**: 选择团队更熟悉的语言

---

希望这份对比指南能帮助你快速理解Go的设计思想！
