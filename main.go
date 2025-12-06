package main

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

var (
	products []Product
	nextID   int
	mutex    sync.Mutex
)

func main() {

	products = make([]Product, 0)
	nextID = 1

	r := gin.Default()

	r.POST("/products", createProduct)
	r.GET("/products", getAllProducts)
	r.GET("/products/:id", getProductByID)
	r.PUT("/products/:id", updateProduct)
	r.DELETE("/products/:id", deleteProduct)

	r.GET("/", func(c *gin.Context) {
		htmlContent := `
		<html>
		<body>
		<h1>API en Go</h1>
		<p>API para gestión de productos</p>
		<ul>
			<li><a href="/products" target="_blank">Listar productos</a></li>
			<li><a href="/products/1" target="_blank">Obtener producto por ID</a></li>
			<li><a href="/products/1" target="_blank">Actualizar producto</a></li>
			<li><a href="/products/1" target="_blank">Eliminar producto</a></li>
		</ul>
		</body>
		</html>
		`
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(htmlContent))
	})

	r.Run(":8080")
}

func createProduct(c *gin.Context) {
	var newProduct Product

	if err := c.ShouldBindJSON(&newProduct); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if newProduct.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El nombre del producto es requerido"})
		return
	}

	mutex.Lock()

	newProduct.ID = strconv.Itoa(nextID)
	nextID++
	products = append(products, newProduct)
	mutex.Unlock()

	c.JSON(http.StatusCreated, newProduct)
}

func getAllProducts(c *gin.Context) {
	mutex.Lock()
	defer mutex.Unlock()
	c.JSON(http.StatusOK, products)
}

func getProductByID(c *gin.Context) {
	id := c.Param("id")

	mutex.Lock()
	defer mutex.Unlock()

	for _, product := range products {
		if product.ID == id {
			c.JSON(http.StatusOK, product)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Producto no encontrado"})
}

func updateProduct(c *gin.Context) {
	id := c.Param("id")
	var updatedProduct Product

	if err := c.ShouldBindJSON(&updatedProduct); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mutex.Lock()
	defer mutex.Unlock()

	for i, product := range products {
		if product.ID == id {

			updatedProduct.ID = id
			products[i] = updatedProduct
			c.JSON(http.StatusOK, updatedProduct)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Producto no encontrado"})
}

func deleteProduct(c *gin.Context) {
	id := c.Param("id")

	mutex.Lock()
	defer mutex.Unlock()

	for i, product := range products {
		if product.ID == id {
			products = append(products[:i], products[i+1:]...)
			c.Status(http.StatusNoContent)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Producto no encontrado"})
}
