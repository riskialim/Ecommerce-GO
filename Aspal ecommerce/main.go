package main

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

// 🛒 cart sederhana (sementara global)
var cart []Product

// ================= STRUCT =================
type Product struct {
	ID       int
	Name     string
	Category string
	Price    int
}

func main() {
	var err error

	// ================= DATABASE =================
	db, err = sql.Open("mysql", "root:@tcp(127.0.0.1:3306)/aspal_ecommerce")
	if err != nil {
		panic(err)
	}

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	// ================= GIN =================
	r := gin.Default()

	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	// ================= ROUTE =================
	r.GET("/", showLogin)
	r.GET("/register", showRegister)
	r.GET("/home", home)

	r.POST("/register", register)
	r.POST("/login", login)

	// 🛒 CART
	r.POST("/add-to-cart", addToCart)
	r.GET("/remove-from-cart", removeFromCart)

	// ================= RUN =================
	r.Run(":8080")
}

// ================= VIEW =================

func showLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

func showRegister(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", nil)
}

// ================= HOME =================

func home(c *gin.Context) {

	category := c.Query("category")

	var rows *sql.Rows
	var err error

	if category == "" || category == "all" {
		rows, err = db.Query("SELECT id, name, category, price FROM products")
	} else {
		rows, err = db.Query("SELECT id, name, category, price FROM products WHERE category=?", category)
	}

	if err != nil {
		c.String(500, "Error ambil data")
		return
	}
	defer rows.Close()

	var products []Product

	for rows.Next() {
		var p Product
		rows.Scan(&p.ID, &p.Name, &p.Category, &p.Price)
		products = append(products, p)
	}

	// 🔥 hitung total cart
	total := 0
	for _, item := range cart {
		total += item.Price
	}

	c.HTML(http.StatusOK, "home.html", gin.H{
		"products": products,
		"cart":     cart,
		"total":    total,
	})
}

// ================= CART =================

func addToCart(c *gin.Context) {
	id := c.PostForm("id")

	var p Product
	err := db.QueryRow("SELECT id, name, category, price FROM products WHERE id=?", id).
		Scan(&p.ID, &p.Name, &p.Category, &p.Price)

	if err != nil {
		c.String(500, "Gagal tambah ke keranjang")
		return
	}

	cart = append(cart, p)

	c.Redirect(http.StatusSeeOther, "/home#cart")
}

func removeFromCart(c *gin.Context) {
	indexStr := c.Query("index")

	index, err := strconv.Atoi(indexStr)
	if err != nil {
		c.Redirect(http.StatusSeeOther, "/home#cart")
		return
	}

	if index >= 0 && index < len(cart) {
		cart = append(cart[:index], cart[index+1:]...)
	}

	c.Redirect(http.StatusSeeOther, "/home")
}

// ================= REGISTER =================

func register(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	_, err := db.Exec("INSERT INTO users(username, password) VALUES(?,?)", username, password)
	if err != nil {
		c.String(500, "Register gagal")
		return
	}

	c.Redirect(http.StatusSeeOther, "/")
}

// ================= LOGIN =================

func login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	var id int

	err := db.QueryRow("SELECT id FROM users WHERE username=? AND password=?", username, password).Scan(&id)

	if err != nil {
		c.String(401, "Login gagal, cek username/password")
		return
	}

	c.Redirect(http.StatusSeeOther, "/home")
}
