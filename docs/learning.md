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
