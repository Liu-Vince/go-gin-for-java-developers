package main

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// ============================================
// 1. 数据模型层 (Model) - 类似Java的Entity
// ============================================

// Product 产品实体
// gorm.Model包含ID, CreatedAt, UpdatedAt, DeletedAt字段
// 类似JPA的@Entity + 审计字段
type Product struct {
	gorm.Model        // 嵌入gorm.Model，类似Java的继承BaseEntity
	Name       string `json:"name" gorm:"not null"`
	Price      float64 `json:"price" gorm:"not null"`
	Stock      int    `json:"stock" gorm:"default:0"`
	Category   string `json:"category"`
}

// ============================================
// 2. 数据访问层 (Repository) - 类似Java的DAO/Repository
// ============================================

// ProductRepository 产品仓库接口
// Go使用interface定义契约，类似Java的interface
type ProductRepository interface {
	FindAll() ([]Product, error)
	FindByID(id uint) (*Product, error)
	Create(product *Product) error
	Update(product *Product) error
	Delete(id uint) error
}

// productRepositoryImpl 产品仓库实现
// Go没有显式的implements关键字，只要实现了接口的所有方法就算实现了接口
type productRepositoryImpl struct {
	db *gorm.DB // 数据库连接，类似JPA的EntityManager
}

// NewProductRepository 构造函数
// Go没有构造函数，通常使用New前缀的函数
func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepositoryImpl{db: db}
}

// FindAll 查询所有产品
func (r *productRepositoryImpl) FindAll() ([]Product, error) {
	var products []Product
	// GORM查询，类似JPA的findAll()
	err := r.db.Find(&products).Error
	return products, err
}

// FindByID 根据ID查询产品
func (r *productRepositoryImpl) FindByID(id uint) (*Product, error) {
	var product Product
	// First查询第一条记录，类似JPA的findById()
	err := r.db.First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// Create 创建产品
func (r *productRepositoryImpl) Create(product *Product) error {
	// Create插入记录，类似JPA的save()
	return r.db.Create(product).Error
}

// Update 更新产品
func (r *productRepositoryImpl) Update(product *Product) error {
	// Save更新记录，类似JPA的save()
	return r.db.Save(product).Error
}

// Delete 删除产品
func (r *productRepositoryImpl) Delete(id uint) error {
	// Delete删除记录，类似JPA的deleteById()
	return r.db.Delete(&Product{}, id).Error
}

// ============================================
// 3. 业务逻辑层 (Service) - 类似Java的Service
// ============================================

// 自定义错误类型 - 用于业务逻辑验证
// 类似Java中自定义的业务异常
var (
	ErrInvalidProductName  = errors.New("产品名称不能为空")
	ErrInvalidProductPrice = errors.New("产品价格不能为负数")
	ErrInvalidProductStock = errors.New("产品库存不能为负数")
)

// ProductService 产品服务接口
type ProductService interface {
	GetAllProducts() ([]Product, error)
	GetProductByID(id uint) (*Product, error)
	CreateProduct(product *Product) error
	UpdateProduct(id uint, product *Product) error
	DeleteProduct(id uint) error
}

// productServiceImpl 产品服务实现
type productServiceImpl struct {
	repo ProductRepository // 依赖注入Repository
}

// NewProductService 构造函数
func NewProductService(repo ProductRepository) ProductService {
	return &productServiceImpl{repo: repo}
}

// GetAllProducts 获取所有产品
func (s *productServiceImpl) GetAllProducts() ([]Product, error) {
	return s.repo.FindAll()
}

// GetProductByID 根据ID获取产品
func (s *productServiceImpl) GetProductByID(id uint) (*Product, error) {
	return s.repo.FindByID(id)
}

// CreateProduct 创建产品（包含业务逻辑验证）
func (s *productServiceImpl) CreateProduct(product *Product) error {
	// 业务逻辑验证
	if product.Name == "" {
		return ErrInvalidProductName
	}
	if product.Price < 0 {
		return ErrInvalidProductPrice
	}
	if product.Stock < 0 {
		return ErrInvalidProductStock
	}
	return s.repo.Create(product)
}

// UpdateProduct 更新产品
func (s *productServiceImpl) UpdateProduct(id uint, product *Product) error {
	// 检查产品是否存在
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// 业务逻辑验证（与创建时保持一致）
	if product.Name == "" {
		return ErrInvalidProductName
	}
	if product.Price < 0 {
		return ErrInvalidProductPrice
	}
	if product.Stock < 0 {
		return ErrInvalidProductStock
	}

	// 更新字段
	existing.Name = product.Name
	existing.Price = product.Price
	existing.Stock = product.Stock
	existing.Category = product.Category

	return s.repo.Update(existing)
}

// DeleteProduct 删除产品
func (s *productServiceImpl) DeleteProduct(id uint) error {
	// 检查产品是否存在
	_, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(id)
}

// ============================================
// 4. 控制器层 (Controller) - 类似Java的Controller
// ============================================

// ProductController 产品控制器
type ProductController struct {
	service ProductService // 依赖注入Service
}

// NewProductController 构造函数
func NewProductController(service ProductService) *ProductController {
	return &ProductController{service: service}
}

// GetAllProducts 获取所有产品
// 类似 @GetMapping("/products")
func (ctrl *ProductController) GetAllProducts(c *gin.Context) {
	products, err := ctrl.service.GetAllProducts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "查询失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": products,
		"msg":  "success",
	})
}

// GetProductByID 根据ID获取产品
// 类似 @GetMapping("/products/{id}")
func (ctrl *ProductController) GetProductByID(c *gin.Context) {
	var uri struct {
		ID uint `uri:"id" binding:"required"`
	}

	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "无效的ID",
		})
		return
	}

	product, err := ctrl.service.GetProductByID(uri.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "产品不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": product,
		"msg":  "success",
	})
}

// CreateProduct 创建产品
// 类似 @PostMapping("/products")
func (ctrl *ProductController) CreateProduct(c *gin.Context) {
	var product Product

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "请求参数错误: " + err.Error(),
		})
		return
	}

	if err := ctrl.service.CreateProduct(&product); err != nil {
		// 区分业务验证错误和系统错误
		if errors.Is(err, ErrInvalidProductName) ||
		   errors.Is(err, ErrInvalidProductPrice) ||
		   errors.Is(err, ErrInvalidProductStock) {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"msg":  err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "创建失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code": 201,
		"data": product,
		"msg":  "创建成功",
	})
}

// UpdateProduct 更新产品
// 类似 @PutMapping("/products/{id}")
func (ctrl *ProductController) UpdateProduct(c *gin.Context) {
	var uri struct {
		ID uint `uri:"id" binding:"required"`
	}

	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "无效的ID",
		})
		return
	}

	var product Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "请求参数错误: " + err.Error(),
		})
		return
	}

	if err := ctrl.service.UpdateProduct(uri.ID, &product); err != nil {
		// 区分业务验证错误、不存在错误和系统错误
		if errors.Is(err, ErrInvalidProductName) ||
		   errors.Is(err, ErrInvalidProductPrice) ||
		   errors.Is(err, ErrInvalidProductStock) {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"msg":  err.Error(),
			})
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"code": 404,
				"msg":  "产品不存在",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "更新失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "更新成功",
	})
}

// DeleteProduct 删除产品
// 类似 @DeleteMapping("/products/{id}")
func (ctrl *ProductController) DeleteProduct(c *gin.Context) {
	var uri struct {
		ID uint `uri:"id" binding:"required"`
	}

	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "无效的ID",
		})
		return
	}

	if err := ctrl.service.DeleteProduct(uri.ID); err != nil {
		// 区分不存在错误和系统错误
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"code": 404,
				"msg":  "产品不存在",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "删除失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "删除成功",
	})
}

// ============================================
// 5. 应用启动 - 类似Spring Boot的Application类
// ============================================

func main() {
	// ============================================
	// 初始化数据库连接
	// ============================================
	// 使用SQLite作为示例（生产环境建议使用MySQL/PostgreSQL）
	// 类似Spring Boot的DataSource配置
	db, err := gorm.Open(sqlite.Open("products.db"), &gorm.Config{})
	if err != nil {
		panic("连接数据库失败: " + err.Error())
	}

	// 自动迁移数据库表结构
	// 类似JPA的ddl-auto=update
	if err := db.AutoMigrate(&Product{}); err != nil {
		panic("数据库迁移失败: " + err.Error())
	}

	// ============================================
	// 依赖注入 - 类似Spring的@Autowired
	// ============================================
	// Go没有自动依赖注入框架，需要手动注入
	productRepo := NewProductRepository(db)
	productService := NewProductService(productRepo)
	productController := NewProductController(productService)

	// ============================================
	// 初始化Gin引擎
	// ============================================
	r := gin.Default()

	// ============================================
	// 注册路由 - 类似Spring的@RequestMapping
	// ============================================
	api := r.Group("/api/v1")
	{
		products := api.Group("/products")
		{
			products.GET("", productController.GetAllProducts)
			products.GET("/:id", productController.GetProductByID)
			products.POST("", productController.CreateProduct)
			products.PUT("/:id", productController.UpdateProduct)
			products.DELETE("/:id", productController.DeleteProduct)
		}
	}

	// ============================================
	// 启动服务器
	// ============================================
	println("🚀 分层架构服务器启动在 http://localhost:8081")
	println("📖 API文档:")
	println("   - GET    /api/v1/products      获取所有产品")
	println("   - GET    /api/v1/products/:id  获取指定产品")
	println("   - POST   /api/v1/products      创建产品")
	println("   - PUT    /api/v1/products/:id  更新产品")
	println("   - DELETE /api/v1/products/:id  删除产品")

	if err := r.Run(":8081"); err != nil {
		panic("启动服务器失败: " + err.Error())
	}
}
