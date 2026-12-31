# บันทึกการเรียนรู้

## Kanban บน GitHub

- issue เก็บรายละเอียดงานใน repo ส่วนการ์ดแสดง issue บนบอร์ดพร้อมสถานะ
- เริ่มงาน: หาการ์ด, assign คนทำ, ย้ายเป็น In Progress, สร้าง branch และตกลงแผนก่อนเขียนโค้ด
- อีกคน review และ merge PR แล้วการ์ดไป Done ตอนเริ่มงานถัดไปให้ตรวจว่าไปจริง
- gh ต้องมีสิทธิ์ `project` (`gh auth refresh -h github.com -s project`) การสร้างบอร์ดบนเว็บไม่ได้เพิ่มสิทธิ์ให้ CLI
- เปลี่ยนชื่อตัวเลือก Status ให้ส่ง ID เดิมไปด้วย การ์ดจะไม่หลุดสถานะ

## env และ Docker Compose

- `.env.example` มีแค่ชื่อตัวแปรและค่าตัวอย่าง commit ได้ ส่วน `.env` มี key และรหัสจริง ห้าม commit เพราะ repo เป็น public
- ใน container คำว่า `localhost` หมายถึง container นั้นเอง API ต้องต่อฐานข้อมูลด้วยชื่อ service ของ Compose กับพอร์ต 5432

## v2 PR แรก: `feat/auth-accounts` (users/sessions)

- `golang.org/x/crypto` เป็น indirect dependency อยู่แล้ว (ผ่าน pgx/genai) การ import `bcrypt` ตรง ๆ แค่เปลี่ยนบรรทัดใน go.mod จาก indirect เป็น direct ไม่ใช่การเพิ่ม library ใหม่จริง ๆ — ยังควรแจ้งทีมไว้เพราะเป็นของอ่อนไหว (hash รหัสผ่าน)
- migration ใหม่ต้องรันกับ DB เดิมได้: ใช้ `CREATE TABLE IF NOT EXISTS` ทุกตาราง แล้วให้ `store.Migrate` รันทุกไฟล์ embed ตามลำดับ (ไม่ใช่แค่ไฟล์เดียว)
- เพิ่ม `GET /api/auth/me` ที่ทุกหน้าเรียกตอนโหลด ทำให้ e2e test เดิม (`flow.spec.ts`) ที่นับจำนวน request `/api/*` พังเพราะมี GET แทรกเข้ามา (React StrictMode เรียก effect 2 รอบตอน dev ด้วย เลยเห็น GET 2 ครั้ง) — แก้โดยกรอง path `/api/auth/` ออกจากการนับ เพราะมันเป็นคนละเรื่องกับ flow ที่ทดสอบ
- เครื่องนี้ไม่มี Microsoft Edge ให้รัน e2e ต้องสั่ง `E2E_CHANNEL=chrome npm run e2e` แทน (มี Google Chrome ติดตั้งอยู่)

## แก้ review ของ PR #31 (ลงขาย)

- เช็กเจ้าของอย่างเดียวไม่พอ ต้องเช็กสถานะปัจจุบันด้วย: `/show` เคยข้ามกฎราคาของ `/publish` ได้
- test ที่ใช้ fake store ตรวจ SQL และกฎใน store ไม่ได้ จึงเพิ่ม test ที่ต่อฐานข้อมูลจริง (ตั้ง `TEST_DATABASE_URL` เป็นฐานข้อมูลชั่วคราว)
- ขนาดไฟล์ไม่ได้บอกหน่วยความจำที่ต้องใช้ ต้องอ่าน header ด้วย `DecodeConfig` เช็กจำนวนพิกเซลก่อน decode

## แก้ review ของ PR #33 (ตลาด)

- เปิด endpoint เดิมให้สาธารณะ ต้องดูทุก field ที่ตอบ ไม่ใช่แค่ว่าใครเรียกได้: `claims` มีข้อที่ผู้ขาย reject
- หน้าเว็บไม่แสดง ไม่ได้แปลว่าไม่รั่ว เพราะเรียก API ตรง ๆ ได้
- ค่าจาก query string ที่ฐานข้อมูลรับไม่ได้ (NUL, เลข page ใหญ่เกิน) ต้องตอบ 400 ไม่ใช่ปล่อยให้เป็น 500

## เก็บงานสุดท้าย: logout ต้องล้างแท็บ Sell

- ซ่อน component ด้วย `hidden` ทำให้ state ยังอยู่ ต้องคิดด้วยว่าตอน logout ต้องทิ้งอะไร
- ให้ `key` ใหม่กับ component = สร้างใหม่ทั้งก้อน คำตอบของ request ที่ค้างอยู่จะไม่กลับเข้าหน้าใหม่
- `key` ต้องไม่ซ้ำกันระหว่าง component ที่อยู่ระดับเดียวกัน ไม่อย่างนั้น React วาดหน้าซ้ำ (e2e เดิมจับได้)
