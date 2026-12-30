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

## Gemini: ResponseJsonSchema vs ResponseSchema (google.golang.org/genai)
- SDK มี 2 ทางบังคับ JSON ออก: `ResponseSchema` (`*genai.Schema`, type ของ SDK เอง) กับ `ResponseJsonSchema` (type `any`, รับ JSON Schema มาตรฐานตรง ๆ) ใช้ได้แค่ทางใดทางหนึ่ง
- เลือก `ResponseJsonSchema` เพราะเขียนเป็น `map[string]any` ตรงกับโครงสร้างใน `docs/api.md` ได้เลย (enum, anyOf สำหรับ nullable) ไม่ต้องแปลงเป็น type ของ SDK
- จำกัด enum `field` ที่ส่งให้ AI เหลือแค่ field ที่ดูจากรูปได้จริง (`item_type, brand, model, color, material, defect, accessory`) ส่วน field ที่ backend ต้องสร้างเป็น `unknown` เสมอ (เช่น `working_condition`, `authenticity`) ไม่ใส่ไว้ใน enum เลย กัน AI เผลอตอบ field ที่ไม่ควรตอบ
- prompt ต้องสั่งภาษาที่ใช้ตอบด้วยเสมอ ไม่งั้นโมเดลเลือกภาษาเอง (ตอนแรกให้ `value`/`evidence` เป็นไทย ภายหลังเปลี่ยนทั้งแอปเป็นอังกฤษ ก็ต้องแก้ prompt ให้สั่งเป็นอังกฤษตามไปด้วย)

## godotenv path
- รัน `go run .` จาก `api/` เป็น working directory เสมอ ค่า `../.env` จึงชี้ไปที่ `.env` ที่ root ของ repo ได้ถูกต้อง

## แยก "migrate ตอน start" กับ "ping ตอนรันอยู่" ให้คนละพฤติกรรม
- รอบแรกให้ migrate fail แบบ log แล้วรันต่อ มีปัญหา: ถ้าเครื่องใหม่ยังไม่ได้ `docker compose up -d` ตารางจะไม่ถูกสร้าง แต่ `/healthz` กลับตอบ `ok` ทีหลังทันทีที่ db พร้อม (เพราะ `Ping` ผ่านแต่ไม่มีตาราง) หลอกว่าใช้งานได้ทั้งที่ไม่มี schema
- แก้โดยแยกสองกรณีให้ชัด: `db.Migrate(ctx)` ที่ `main.go` ตอน start fail → `log.Fatalf` พร้อมบอกให้รัน `docker compose up -d` (server ไม่ start เลย) ส่วน `Pool.Ping(ctx)` ใน `/healthz` ที่เรียกตอน server รันอยู่แล้ว ยังตอบ `200 degraded` เหมือนเดิมเสมอ เพราะเป็นคนละจุดประสงค์ (migrate = schema พร้อมไหมตอน start, ping = db ต่อติดไหม ณ ตอนนี้)
- ทดสอบจริง 2 กรณี: (1) `docker compose stop db` ก่อน `go run .` → process จบด้วย exit status 1 และ log บอกให้รัน `docker compose up -d` จริง (2) server start สำเร็จแล้ว `docker compose stop db` ระหว่างรัน → `/healthz` ยังตอบ `200 degraded` เหมือนเดิม ไม่ได้รับผลกระทบจากการแก้นี้
