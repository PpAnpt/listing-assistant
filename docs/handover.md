# Handover (2026-12-27)

สถานะ ณ ตอนที่เขียน ก่อนทำต่อให้ตรวจบน GitHub อีกครั้ง

## เสร็จแล้ว

- บอร์ด [listing-assistant (#5)](https://github.com/users/PpAnpt/projects/5) ลิงก์กับ repo แล้ว
- คอลัมน์ Status: Todo, In Progress, Review, Done
- issue #1–#11 (P1–P8, P10–P12) มี checklist "เสร็จเมื่อ" และอยู่ใน Todo ทั้งหมด
- เพิ่ม `asamapornch` เป็นผู้แก้ไขบอร์ด
- กติกา Kanban อยู่ใน `CLAUDE.md` และบันทึกการเรียนรู้อยู่ใน `docs/learning.md` (ทั้งคู่อยู่ใน PR #12)

ยังไม่มีโค้ดของแอป

## ค้าง

- [PR #12](https://github.com/PpAnpt/listing-assistant/pull/12) รออีกคน review และ merge (ห้าม AI merge)
- `asamapornch` ยังไม่กดรับ[คำเชิญเข้า repo](https://github.com/PpAnpt/listing-assistant/invitations)
- ยังไม่ได้ตรวจบนเว็บว่า workflow ของบอร์ดย้ายการ์ดไปช่องไหน (บอร์ด → `⋯` → Workflows)
  - Item added to project → Todo
  - Pull request linked to issue → Review
  - Item closed → Done
  - Pull request merged → Done
- P9 (review และหา bug ตรวจ PR) ยังไม่ได้สร้าง issue

## ทำต่อ

1. เพื่อนรับคำเชิญ แล้ว review และ merge PR #12
2. ตรวจ workflow ตามรายการข้างบน
3. เริ่มงานวัน 1
   - A: P2 หน้าอัปโหลด (#2)
   - B (`asamapornch`): P1 (#1), P3 (#3), P4 (#4), P8 (#5)
4. ก่อนเริ่มแต่ละงาน ทำตาม "กติกา Kanban" และ "โหมดสอน" ใน `CLAUDE.md`

เป้าหมายแรก: อัปโหลด 1 รูปให้ครบทั้งเส้นทางก่อน แล้วค่อยขยายเป็น 3 รูป

## ข้อควรรู้

- เลข P ไม่ตรงกับเลข issue เช่น P8 คือ #5 และ P5 คือ #6
- คำสั่ง `gh project` ต้องมีสิทธิ์ `project`: `gh auth refresh -h github.com -s project`
- ค่า secret เก็บใน `.env` ซึ่งห้าม commit
