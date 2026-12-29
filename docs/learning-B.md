# บันทึกการเรียนรู้ (B) — api-base

## go:embed ข้าม directory ไม่ได้
- `go:embed` อ่านไฟล์ได้เฉพาะในและใต้ directory ของไฟล์ `.go` ที่เขียน directive เท่านั้น ห้ามใช้ `../`
- เลยต้องสร้าง `api/migrations/migrations.go` (package `migrations`) ฝัง `001_init.sql` ไว้ในตัวเอง แล้วให้ `internal/store` import package นี้ไปใช้ แทนที่จะ embed ข้ามจาก `internal/store` ตรง ๆ

## migration ที่รันซ้ำได้ (idempotent)
- ใช้ `CREATE TABLE IF NOT EXISTS` รันตอน start ทุกครั้งได้โดยไม่ error แม้ตารางมีอยู่แล้ว
- ทดสอบจริงโดย start/stop server 2 รอบ ไม่มี error

## /healthz ต้องไม่ fail แม้ db ล่ม
- `pgxpool.New` ไม่เชื่อมต่อจริงตอนสร้าง pool (lazy) เชื่อมต่อจริงตอนใช้งานครั้งแรก
- handler เรียก `Pool.Ping(ctx)` ทุกครั้งที่เรียก `/healthz` ถ้า error ให้ตอบ `200` กับ `status: degraded, db: error` แทนที่จะตอบ 500 หรือค้าง
- ทดสอบจริง: `docker compose stop db` ระหว่าง server รันอยู่ แล้วยิง `/healthz` ได้ `200 degraded` จริง และกลับเป็น `ok` เองหลัง `docker compose start db` โดยไม่ต้อง restart server

## godotenv path
- รัน `go run .` จาก `api/` เป็น working directory เสมอ ค่า `../.env` จึงชี้ไปที่ `.env` ที่ root ของ repo ได้ถูกต้อง
