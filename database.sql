-- ============================================
-- 🗄️ SQL Setup สำหรับโปรเจกต์ Go API
-- ============================================

-- 1. สร้าง Database
CREATE DATABASE IF NOT EXISTS shopdb 
    CHARACTER SET utf8mb4 
    COLLATE utf8mb4_unicode_ci;

USE shopdb;

-- 2. สร้าง Table products
CREATE TABLE IF NOT EXISTS products (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    stock INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 3. ใส่ข้อมูลตัวอย่าง
INSERT INTO products (name, price, stock) VALUES
    ('โน๊ตบุ๊ค Lenovo ThinkPad', 35000.00, 10),
    ('คีย์บอร์ด Mechanical', 2500.00, 25),
    ('เมาส์ Logitech MX', 3200.00, 15),
    ('จอมอนิเตอร์ 27 นิ้ว', 8900.00, 8),
    ('SSD Samsung 1TB', 3500.00, 30);

-- 4. ตรวจสอบข้อมูล
SELECT * FROM products;
