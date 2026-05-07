package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// ============================================
// 📦 Struct (คล้าย Class ใน OOP)
// ============================================
type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

// Response สำหรับส่งกลับมาตรฐาน
type Response struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ============================================
// 🗄️ Database Connection (Global Variable)
// ============================================
var db *sql.DB

// initDB เริ่มต้นการเชื่อมต่อ MySQL
func initDB() {
	// Format: username:password@tcp(host:port)/database_name
	dsn := "root:password@tcp(127.0.0.1:3306)/shopdb?parseTime=true"

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("❌ Connect DB failed:", err)
	}

	// ทดสอบการเชื่อมต่อจริง
	if err = db.Ping(); err != nil {
		log.Fatal("❌ Ping DB failed:", err)
	}

	fmt.Println("✅ Connected to MySQL successfully")
}

// ============================================
// 🛡️ MIDDLEWARE
// ============================================

// 1) CORS Middleware - อนุญาตให้ frontend เรียก API ข้าม domain ได้
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// อนุญาตทุก origin (ในงานจริงควรระบุ domain เฉพาะ)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Browser ส่ง OPTIONS มาตรวจก่อน (Preflight Request)
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// 2) Logging Middleware - บันทึก request ทุกครั้งที่เรียก API
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// เรียก handler ตัวถัดไป
		next.ServeHTTP(w, r)

		// บันทึกหลังเสร็จงาน
		log.Printf("📝 [%s] %s %s | ⏱️ %v",
			r.Method,
			r.URL.Path,
			r.RemoteAddr,
			time.Since(start),
		)
	})
}

// ============================================
// 🎯 HANDLERS (ตัวจัดการ API endpoint)
// ============================================

// GET /products - ดึงข้อมูลสินค้าทั้งหมด
func getAllProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Query ข้อมูลจาก DB
	rows, err := db.Query("SELECT id, name, price, stock FROM products")
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Query failed: "+err.Error())
		return
	}
	defer rows.Close() // ปิด connection หลังใช้เสร็จ

	// 2. วน loop เพื่อแปลงข้อมูลเป็น Slice ของ Product
	var products []Product
	for rows.Next() {
		var p Product
		// Scan ค่าเข้าตัวแปร (ต้องเรียงตามลำดับ SELECT)
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
			sendError(w, http.StatusInternalServerError, "Scan failed: "+err.Error())
			return
		}
		products = append(products, p)
	}

	// 3. ส่งผลลัพธ์กลับเป็น JSON
	json.NewEncoder(w).Encode(Response{
		Status:  "success",
		Message: fmt.Sprintf("Found %d products", len(products)),
		Data:    products,
	})
}

// GET /products/{id} - ดึงข้อมูลสินค้าตาม ID
func getProductByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. ดึง ID จาก URL path เช่น /products/5
	path := strings.TrimPrefix(r.URL.Path, "/products/")
	id, err := strconv.Atoi(path)
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	// 2. Query แบบ Prepared Statement (ป้องกัน SQL Injection)
	var p Product
	err = db.QueryRow(
		"SELECT id, name, price, stock FROM products WHERE id = ?",
		id,
	).Scan(&p.ID, &p.Name, &p.Price, &p.Stock)

	// 3. จัดการ error
	if err == sql.ErrNoRows {
		sendError(w, http.StatusNotFound, fmt.Sprintf("Product ID %d not found", id))
		return
	}
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// 4. ส่งผลลัพธ์กลับ
	json.NewEncoder(w).Encode(Response{
		Status:  "success",
		Message: "Product found",
		Data:    p,
	})
}

// productsRouter - แยกเส้นทางระหว่าง GET ทั้งหมด vs GET ตาม ID
func productsRouter(w http.ResponseWriter, r *http.Request) {
	// อนุญาตเฉพาะ GET method
	if r.Method != http.MethodGet {
		sendError(w, http.StatusMethodNotAllowed, "Only GET method is allowed")
		return
	}

	path := r.URL.Path

	// /products → ดึงทั้งหมด
	if path == "/products" || path == "/products/" {
		getAllProducts(w, r)
		return
	}

	// /products/{id} → ดึงตาม ID
	if strings.HasPrefix(path, "/products/") {
		getProductByID(w, r)
		return
	}

	sendError(w, http.StatusNotFound, "Endpoint not found")
}

// ============================================
// 🔧 Helper Functions
// ============================================
func sendError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Response{
		Status:  "error",
		Message: message,
	})
}

// ============================================
// 🚀 MAIN
// ============================================
func main() {
	// 1. เริ่มต้น Database
	initDB()
	defer db.Close()

	// 2. สร้าง Router
	mux := http.NewServeMux()
	mux.HandleFunc("/products", productsRouter)
	mux.HandleFunc("/products/", productsRouter)

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Response{
			Status:  "success",
			Message: "API is running",
		})
	})

	// 3. ห่อ middleware แบบ Chain (ลำดับสำคัญ!)
	// Request → CORS → Logging → Handler
	handler := corsMiddleware(loggingMiddleware(mux))

	// 4. เริ่ม server
	port := ":8080"
	fmt.Printf("🚀 Server running at http://localhost%s\n", port)
	fmt.Println("📍 Endpoints:")
	fmt.Println("   GET  /health")
	fmt.Println("   GET  /products")
	fmt.Println("   GET  /products/{id}")

	if err := http.ListenAndServe(port, handler); err != nil {
		log.Fatal("❌ Server failed:", err)
	}
}
