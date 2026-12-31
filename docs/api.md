# API contract

แหล่งความจริงของ API ห้ามเปลี่ยนโดยไม่บอกทั้งสองคน

ตัวอย่าง: [draft.json](fixtures/draft.json), [confirm.json](fixtures/confirm.json), [error.json](fixtures/error.json)

## Endpoints

มีแค่ 4 ตัวนี้ (ไม่มี PUT รายข้อ และไม่มี finalize)

| Method | Path | Request | Response |
|---|---|---|---|
| POST | `/api/drafts` | multipart ช่อง `image` (jpeg/png/webp ไม่เกิน 5 MB) | 201 `Listing` |
| GET | `/api/listings/{id}` | - | 200 `Listing` |
| PUT | `/api/listings/{id}` | ดู "ยืนยันประกาศ" | 200 `{id, status, title, description}` |
| GET | `/healthz` | - | 200 `{status, db, aiMode}` |
| POST | `/api/auth/register` | `{email, password, displayName}` | 201 `User` + ตั้ง cookie `session` |
| POST | `/api/auth/login` | `{email, password}` | 200 `User` + ตั้ง cookie `session` |
| POST | `/api/auth/logout` | - | 200 `{}` + ล้าง cookie `session` |
| GET | `/api/auth/me` | - (ใช้ cookie `session`) | 200 `User` หรือ 401 |

`/healthz`: `status` เป็น `ok`/`degraded`, `db` เป็น `ok`/`error`, `aiMode` เป็น `mock`/`gemini` และตอบ 200 แม้ db ล่ม

## ข้อมูล

`Listing`: `{id, status, category, aiMode, title, description, claims[]}`

`Claim`: `{id, field, value, source, evidence, finalValue, reviewStatus}`

`User`: `{id, email, displayName, role}` (ไม่มี password ติดมาด้วย)

| ชื่อ | ค่าที่เป็นได้ |
|---|---|
| `role` | `user`, `admin` |

- `value`, `evidence`, `finalValue` เป็น string หรือ null
- `title`, `description` เป็น `""` ขณะ `reviewing`

| ชื่อ | ค่าที่เป็นได้ |
|---|---|
| `status` | `reviewing`, `confirmed` |
| `category` | `phone`, `camera`, `computer`, `clothing` (รวมกระเป๋าและรองเท้า), `book`, `other` |
| `field` | `item_type`, `brand`, `model`, `color`, `material`, `defect`, `accessory`, `size`, `storage_capacity`, `battery_health`, `working_condition`, `authenticity`, `age`, `repair_history`, `completeness` |
| `source` | `visible`, `inferred`, `unknown`, `user_provided` |
| `reviewStatus` | `pending`, `accepted`, `edited`, `rejected`, `provided`, `skipped` |

## ยืนยันประกาศ

```json
{"secondsSpent": 0, "claims": [{"id": "", "action": "", "value": ""}]}
```

| claim | `action` ที่ใช้ได้ |
|---|---|
| มี `value` | `accept`, `edit`, `reject`, `skip` |
| `value` เป็น null (unknown) | `provide`, `skip` |

- ต้องส่งครบทุก claim ข้อละครั้ง
- `edit` และ `provide` ต้องมี `value` ยาว 1-200 ตัวอักษร (ตัดช่องว่างหัวท้ายก่อน แล้วนับเป็น rune)
- `finalValue`: `accept` = `value`, `edit`/`provide` = ค่าที่ส่งมา, `reject`/`skip` = null
- `provide` เปลี่ยน `source` เป็น `user_provided` ส่วน `edit` คง `source` เดิม
- `id` ที่ไม่รู้จักหรือซ้ำ = 400 `invalid_request`
- `fields_edited` = จำนวนข้อที่ `edited` หรือ `provided`
- `title` มาจาก `item_type`, `brand`, `model`, `color` ที่ accepted/edited/provided คั่นด้วยเว้นวรรค
- `description` บรรทัดละข้อ `ป้าย: ค่า` จาก accepted/edited/provided เท่านั้น เรียงตาม `position`
- `item_type` ต้องใช้ได้ ไม่งั้นยืนยันไม่ได้
- ยืนยันได้ครั้งเดียว

### ป้าย

| `field` | ป้าย | `field` | ป้าย |
|---|---|---|---|
| `item_type` | Item type | `storage_capacity` | Storage capacity |
| `brand` | Brand | `battery_health` | Battery health |
| `model` | Model | `working_condition` | Working condition |
| `color` | Color | `authenticity` | Authenticity |
| `material` | Material | `age` | Age |
| `defect` | Defect | `repair_history` | Repair history |
| `accessory` | Included accessory | `completeness` | Completeness |
| `size` | Size | | |

## บัญชีผู้ใช้

- `register`: `email` ต้องเป็นที่อยู่อีเมลล้วน ๆ (ไม่มีชื่อแสดงผล เช่น `Name <a@b.com>` ใช้ไม่ได้) ตัด lowercase ก่อนเก็บ, `password` อย่างน้อย 8 ตัวอักษร และไม่เกิน 72 ไบต์แบบ UTF-8 (ตัวอักษรหลายไบต์ เช่น ภาษาไทย นับเป็นไบต์ ไม่ใช่ตัวอักษร เพราะ bcrypt จำกัดที่ไบต์), `displayName` ตัดช่องว่างหัวท้ายแล้วยาว 1-80 ตัวอักษร
- อีเมลซ้ำ = 422 `email_taken`
- สมัครสำเร็จ = login ให้อัตโนมัติ (ตั้ง cookie `session` ให้เลย)
- `role` เริ่มต้นเป็น `user` เสมอ ยกเว้นอีเมลอยู่ใน environment variable `ADMIN_EMAILS` (คั่นด้วย comma) จะได้ `admin` ตอนสมัคร — ยังไม่มีหน้าจัดการ promote ภายหลัง
- `session`: httpOnly cookie, อายุ 7 วัน, เก็บ token ไว้ในตาราง `sessions`
- `login` ผิด (อีเมลไม่มีในระบบ หรือรหัสผ่านผิด) ตอบ 401 `invalid_credentials` เหมือนกันทั้งสองกรณี (ไม่บอกว่าอีเมลมีจริงไหม)

## Errors

รูปแบบ: `{"error": {"code": "", "message": ""}}`

| HTTP | `code` |
|---|---|
| 400 | `invalid_file`, `invalid_request` |
| 401 | `unauthorized`, `invalid_credentials` |
| 404 | `not_found` |
| 409 | `already_confirmed` |
| 413 | `file_too_large` |
| 422 | `invalid_action`, `invalid_value`, `unresolved_claims` (ตรวจไม่ครบ), `missing_required`, `invalid_email`, `weak_password`, `email_taken` |
| 500 | `internal` |
| 502 | `ai_bad_output` |
| 503 | `ai_unavailable` |
| 504 | `ai_timeout` |

## กฎฝั่ง backend

AI ตอบ `source` ได้แค่ `visible` หรือ `inferred`

- `category` ที่ไม่รู้จัก = `other`
- ทิ้งข้อที่ `field` หรือ `source` ผิด หรือค่าว่าง
- ทิ้งค่าที่มีคำ (ตรวจแบบไม่สนตัวพิมพ์เล็กใหญ่): `fully working`, `works properly`, `authentic`, `genuine`, `never repaired`, `no defects`, `like new`, `100%`
- `visible` ที่ไม่มี `evidence` = `inferred`
- ค่าจาก AI ที่เป็นตัวพิมพ์เล็กทั้งหมด ให้ตัวแรกเป็นตัวใหญ่ (ค่าที่มีตัวใหญ่อยู่แล้ว และค่าที่ผู้ใช้พิมพ์ ไม่แก้)
- `field` ซ้ำเก็บอันแรก ยกเว้น `defect`, `accessory`
- ไม่มี `item_type` ให้สร้างเป็น `unknown`
- ไม่เก็บรูป

ช่องที่ต้องเป็น `unknown` เสมอ (สร้าง claim ให้ครบทุกช่องตาม `category` แม้ AI ไม่ได้ตอบมา):

| `category` | `field` |
|---|---|
| `phone`, `computer` | `working_condition`, `battery_health`, `storage_capacity`, `authenticity`, `age`, `repair_history` |
| `camera` | `working_condition`, `battery_health`, `authenticity`, `age`, `repair_history` |
| `clothing` | `size`, `authenticity`, `age` |
| `book` | `completeness` |
| `other` | `working_condition`, `age`, `authenticity` |

## Database

- `listings`: `id`, `status`, `ai_category`, `ai_mode`, `model_name`, `prompt_version`, `latency_ms`, `final_title`, `final_description`, `seconds_spent`, `fields_edited`, `created_at`, `confirmed_at`
- `claims`: `id`, `listing_id`, `position`, `field`, `value`, `source`, `evidence`, `final_value`, `review_status`
- `users`: `id`, `email` (unique), `password_hash`, `display_name`, `role`, `created_at`
- `sessions`: `token` (primary key), `user_id`, `created_at`, `expires_at`
