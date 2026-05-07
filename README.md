# 🛒 GoShop API

> **RESTful Web Service ระบบจัดการสินค้า ด้วยภาษา Go เชื่อมต่อ MySQL**
> พร้อมระบบ Middleware และ CORS สำหรับรองรับ Frontend ข้าม Domain

[![Go](https://img.shields.io/badge/Go-1.22-blue)]()
[![MySQL](https://img.shields.io/badge/MySQL-8.0-orange)]()
[![License](https://img.shields.io/badge/License-MIT-green)]()

---

## 📖 เกี่ยวกับโปรเจกต์

**GoShop API** เป็นโปรเจกต์ตัวอย่างการพัฒนา RESTful Web Service ด้วยภาษา Go (Golang) สำหรับระบบจัดการข้อมูลสินค้า มีการเชื่อมต่อฐานข้อมูล MySQL ผ่าน `database/sql` package รองรับการดึงข้อมูลแบบทั้งหมดและรายตัวผ่าน HTTP Method GET พร้อมระบบ Middleware สำหรับบันทึก Log การใช้งาน และการตั้งค่า CORS เพื่อรองรับการเรียกใช้จาก Frontend ข้าม Domain

โปรเจกต์นี้ใช้เพียง **Standard Library** ของ Go เป็นหลัก เน้นความเรียบง่ายและประสิทธิภาพสูง เหมาะสำหรับการศึกษาพื้นฐาน REST API และการต่อยอดสู่งานระดับ Production

---

## ✨ Features

- ✅ **RESTful API** ด้วย Go (`net/http` standard library)
- ✅ **เชื่อมต่อ MySQL** ด้วย `database/sql` + driver
- ✅ **GET /products** — ดึงข้อมูลสินค้าทั้งหมด
- ✅ **GET /products/{id}** — ดึงข้อมูลสินค้าตาม ID
- ✅ **Middleware Chain** (CORS + Logging)
- ✅ **CORS Support** รองรับ Preflight Request
- ✅ **Error Handling** ครบถ้วนทุกกรณี (400, 404, 405, 500)
- ✅ **SQL Injection Prevention** ด้วย Prepared Statement
- ✅ **Standard JSON Response** รูปแบบสม่ำเสมอ

---

## 🛠️ Tech Stack

| ส่วน | เทคโนโลยี |
|---|---|
| ภาษา | **Go 1.22+** |
| ฐานข้อมูล | **MySQL 8.0+** |
| HTTP Server | `net/http` (standard library) |
| Database Driver | `github.com/go-sql-driver/mysql` |
| JSON Encoder | `encoding/json` (standard library) |

---

## 📁 โครงสร้างโปรเจกต์

```
go-api-project/
├── main.go          # โค้ดหลักทั้งหมด (Handler + Middleware + DB)
├── go.mod           # จัดการ dependencies
├── database.sql     # SQL setup script
└── README.md        # คู่มือการใช้งาน (ไฟล์นี้)
```

---

## 📋 สิ่งที่ต้องเตรียมก่อนเริ่ม (Prerequisites)

ก่อนใช้งาน ตรวจสอบว่าเครื่องของคุณมีโปรแกรมเหล่านี้ติดตั้งครบ:

| โปรแกรม | เวอร์ชันแนะนำ | คำสั่งตรวจสอบ |
|---|---|---|
| Go | 1.22 ขึ้นไป | `go version` |
| MySQL | 8.0 ขึ้นไป | `mysql --version` |
| Git | (ถ้าจะ clone) | `git --version` |

### 📥 ลิงก์ดาวน์โหลด

- **Go:** https://go.dev/dl/
- **MySQL:** https://dev.mysql.com/downloads/mysql/
- **VS Code:** https://code.visualstudio.com/ (พร้อมติดตั้ง Extension "Go")

---

# 🚀 ขั้นตอนการใช้งาน (Step-by-Step Guide)

## 📌 Step 1: เตรียมโฟลเดอร์โปรเจกต์

เปิด Terminal หรือ Command Prompt แล้วสร้างโฟลเดอร์:

```bash
# สร้างโฟลเดอร์
mkdir go-api-project
cd go-api-project

# วางไฟล์ทั้ง 4 ไฟล์ลงในโฟลเดอร์นี้
# - main.go
# - go.mod
# - database.sql
# - README.md
```

---

## 📌 Step 2: เตรียมฐานข้อมูล MySQL

### 2.1 เปิด MySQL Server

ถ้าใช้ **XAMPP** → เปิด XAMPP Control Panel แล้วกด **Start** ที่ MySQL

ถ้าใช้ **MySQL Server แยก** → เปิด service ตามปกติ

### 2.2 สร้างฐานข้อมูลและตาราง

**วิธีที่ 1: ใช้ Command Line**

```bash
mysql -u root -p < database.sql
```

ระบบจะถามรหัสผ่าน → ใส่รหัสผ่านของ MySQL

**วิธีที่ 2: ใช้ MySQL Workbench / phpMyAdmin**

1. เปิด MySQL Workbench
2. เชื่อมต่อ Server
3. เปิดไฟล์ `database.sql`
4. กดปุ่ม ⚡ (Execute)

### 2.3 ตรวจสอบว่าสร้างฐานข้อมูลสำเร็จ

```sql
USE shopdb;
SELECT * FROM products;
```

ควรเห็นข้อมูลสินค้า 5 รายการ

---

## 📌 Step 3: แก้ไขข้อมูลเชื่อมต่อใน main.go

เปิดไฟล์ `main.go` หาบรรทัดนี้ (บรรทัดที่ ~37):

```go
dsn := "root:password@tcp(127.0.0.1:3306)/shopdb?parseTime=true"
```

**แก้ไขให้ตรงกับเครื่องของคุณ:**

```
root:password@tcp(127.0.0.1:3306)/shopdb
 ↑     ↑           ↑           ↑      ↑
user  pass       host        port  database
```

### 📋 ตัวอย่างการแก้ไข

| สถานการณ์ | ตัวอย่าง DSN |
|---|---|
| MySQL ไม่มีรหัสผ่าน | `"root:@tcp(127.0.0.1:3306)/shopdb?parseTime=true"` |
| ใช้ XAMPP (default) | `"root:@tcp(127.0.0.1:3306)/shopdb?parseTime=true"` |
| รหัส `1234` | `"root:1234@tcp(127.0.0.1:3306)/shopdb?parseTime=true"` |
| User อื่น | `"myuser:mypass@tcp(127.0.0.1:3306)/shopdb?parseTime=true"` |

---

## 📌 Step 4: ติดตั้ง Dependencies

ใน Terminal ที่อยู่ในโฟลเดอร์โปรเจกต์:

```bash
go mod tidy
```

คำสั่งนี้จะดาวน์โหลด `go-sql-driver/mysql` มาให้อัตโนมัติ

**ผลลัพธ์ที่คาดหวัง:**
```
go: downloading github.com/go-sql-driver/mysql v1.8.1
go: downloading filippo.io/edwards25519 v1.1.0
go: added github.com/go-sql-driver/mysql v1.8.1
```

---

## 📌 Step 5: รันโปรเจกต์

```bash
go run main.go
```

**ผลลัพธ์ที่คาดหวัง:**
```
✅ Connected to MySQL successfully
🚀 Server running at http://localhost:8080
📍 Endpoints:
   GET  /health
   GET  /products
   GET  /products/{id}
```

🎉 **API พร้อมใช้งานแล้ว!**

> 💡 **เคล็ดลับ:** ถ้าต้องการสร้างไฟล์ executable ใช้คำสั่ง `go build main.go` จะได้ไฟล์ `main.exe` (Windows) หรือ `main` (Mac/Linux)

---

## 📌 Step 6: ทดสอบ API

เปิด Terminal **ใหม่อีกหน้าต่าง** (อย่าปิดหน้าต่างที่รัน server) แล้วใช้คำสั่งทดสอบ:

### ✅ Test 1: Health Check

```bash
curl http://localhost:8080/health
```

**ผลลัพธ์:**
```json
{
  "status": "success",
  "message": "API is running"
}
```

### ✅ Test 2: ดึงสินค้าทั้งหมด

```bash
curl http://localhost:8080/products
```

**ผลลัพธ์:**
```json
{
  "status": "success",
  "message": "Found 5 products",
  "data": [
    {
      "id": 1,
      "name": "โน๊ตบุ๊ค Lenovo ThinkPad",
      "price": 35000.00,
      "stock": 10
    },
    {
      "id": 2,
      "name": "คีย์บอร์ด Mechanical",
      "price": 2500.00,
      "stock": 25
    }
  ]
}
```

### ✅ Test 3: ดึงสินค้าตาม ID

```bash
curl http://localhost:8080/products/1
```

**ผลลัพธ์:**
```json
{
  "status": "success",
  "message": "Product found",
  "data": {
    "id": 1,
    "name": "โน๊ตบุ๊ค Lenovo ThinkPad",
    "price": 35000.00,
    "stock": 10
  }
}
```

### ✅ Test 4: ทดสอบกรณี ID ไม่มี (ควรได้ 404)

```bash
curl http://localhost:8080/products/999
```

**ผลลัพธ์:**
```json
{
  "status": "error",
  "message": "Product ID 999 not found"
}
```

---

## 📌 Step 7: ทดสอบบน Browser หรือ Postman

### 🌐 ทดสอบบน Browser (ง่ายที่สุด)

เปิด browser แล้วเข้าไปที่:

- http://localhost:8080/health
- http://localhost:8080/products
- http://localhost:8080/products/1

### 🚀 ทดสอบบน Postman (มืออาชีพ)

1. เปิด Postman
2. สร้าง Request ใหม่ → เลือก **GET**
3. ใส่ URL: `http://localhost:8080/products`
4. กด **Send**
5. ดูผลลัพธ์ในส่วน Response

---

## 📡 API Endpoints สรุป

| Method | Endpoint | คำอธิบาย | Status Code |
|---|---|---|---|
| GET | `/health` | ตรวจสอบสถานะ API | 200 |
| GET | `/products` | ดึงข้อมูลสินค้าทั้งหมด | 200, 500 |
| GET | `/products/{id}` | ดึงข้อมูลสินค้าตาม ID | 200, 400, 404, 500 |

### 📊 HTTP Status Codes ที่ใช้

| Code | ความหมาย | กรณีที่เกิด |
|---|---|---|
| **200** | OK | ทำงานสำเร็จ |
| **400** | Bad Request | ID ไม่ใช่ตัวเลข |
| **404** | Not Found | ไม่พบข้อมูลตาม ID |
| **405** | Method Not Allowed | ใช้ method อื่นที่ไม่ใช่ GET |
| **500** | Internal Server Error | DB error |

---

## 🛡️ สถาปัตยกรรม Middleware

```
        Client Request
              ↓
    ┌────────────────────┐
    │  CORS Middleware   │  ← ตั้งค่า Headers, จัดการ OPTIONS
    └────────────────────┘
              ↓
    ┌────────────────────┐
    │ Logging Middleware │  ← บันทึก request และเวลาประมวลผล
    └────────────────────┘
              ↓
    ┌────────────────────┐
    │  Router / Handler  │  ← จัดการ logic ตาม endpoint
    └────────────────────┘
              ↓
        Response → Client
```

### 💡 ทำไมต้องใช้ Middleware?

**เปรียบเทียบเชิงตรรกะ:** เหมือนคนเฝ้าประตูที่ต้องตรวจคนเข้า-ออกอาคาร
- **CORS** = ตรวจว่าคนนั้นมาจากที่ไหน อนุญาตเข้าไหม
- **Logging** = จดบันทึกว่าใครเข้ามาเมื่อไหร่ ใช้เวลานานแค่ไหน

ทำให้โค้ด handler หลักไม่ต้องเขียน logic เหล่านี้ซ้ำๆ ทุกที่

---

## 🐛 Troubleshooting (แก้ปัญหาที่พบบ่อย)

### ❌ Error: `Connect DB failed: dial tcp 127.0.0.1:3306: connect: connection refused`

**สาเหตุ:** MySQL Server ยังไม่ได้เปิด

**วิธีแก้:**
- เปิด MySQL Server (XAMPP / Service)
- ตรวจสอบว่า port 3306 ใช้งานได้

### ❌ Error: `Access denied for user 'root'@'localhost'`

**สาเหตุ:** รหัสผ่าน MySQL ไม่ถูกต้อง

**วิธีแก้:** แก้ไข `dsn` ใน `main.go` ให้ตรงกับรหัสผ่านจริง

### ❌ Error: `Unknown database 'shopdb'`

**สาเหตุ:** ยังไม่ได้สร้างฐานข้อมูล

**วิธีแก้:** รัน `database.sql` ตาม Step 2

### ❌ Error: `Port 8080 already in use`

**สาเหตุ:** มีโปรแกรมอื่นใช้ port 8080 อยู่

**วิธีแก้:** เปลี่ยน port ใน `main.go` (บรรทัด `port := ":8080"`) เช่นเปลี่ยนเป็น `:8081`

### ❌ ไม่มีคำสั่ง `curl` บน Windows

**วิธีแก้:**
- ใช้ Browser ทดสอบแทน
- หรือใช้ PowerShell: `Invoke-WebRequest http://localhost:8080/products`
- หรือดาวน์โหลด Postman

---

## 🎓 Concept ที่ใช้ในโปรเจกต์

| Concept | คำอธิบาย | บรรทัดใน main.go |
|---|---|---|
| **Struct** | กำหนดโครงสร้างข้อมูล Product | บรรทัด 18-23 |
| **JSON Tag** | กำหนดชื่อ field ใน JSON | `json:"id"` |
| **Database/sql** | Standard library สำหรับ SQL | บรรทัด 32-49 |
| **Prepared Statement** | ใช้ `?` ป้องกัน SQL Injection | `WHERE id = ?` |
| **Defer** | ปิด resource อัตโนมัติ | `defer rows.Close()` |
| **Middleware Chain** | ห่อ handler หลายชั้น | `corsMiddleware(loggingMiddleware(mux))` |
| **HTTP Status Code** | บอกสถานะการทำงาน | 200, 400, 404, 500 |
| **Error Handling** | จัดการกรณีต่างๆ | `if err != nil` |

---

## 🚀 ต่อยอดได้อย่างไร?

หลังจากเข้าใจโปรเจกต์นี้แล้ว สามารถพัฒนาเพิ่มได้:

1. **เพิ่ม CRUD ครบถ้วน** — POST, PUT, DELETE
2. **JWT Authentication** — เพิ่มระบบ Login
3. **Pagination** — แบ่งหน้าข้อมูล
4. **Search & Filter** — ค้นหาสินค้า
5. **MVC Pattern** — แยกไฟล์เป็น handler/, model/, middleware/
6. **Docker** — ทำเป็น container
7. **Unit Test** — เขียน test ด้วย `testing` package
8. **Swagger/OpenAPI** — สร้างเอกสาร API อัตโนมัติ

---

## 📚 อ้างอิง / แหล่งเรียนรู้เพิ่มเติม

- 📖 [Go Official Documentation](https://go.dev/doc/)
- 📖 [Go by Example](https://gobyexample.com/)
- 📖 [Go-MySQL-Driver](https://github.com/go-sql-driver/mysql)
- 📖 [REST API Best Practices](https://restfulapi.net/)

---

## 👨‍💻 ผู้พัฒนา

**Chakkrawan Soithong (ตั๋ง)**
🎓 Master's in Cyber Security, KMUTNB
💼 Computer Technical Officer (Former)
🌐 [chakkrawan.com](https://chakkrawan.com)

---

## 📄 License

MIT License — ใช้งานได้อย่างอิสระเพื่อการศึกษา

---

> 💚 *พัฒนาด้วยใจรัก เพื่อการเรียนรู้และการแบ่งปัน*
