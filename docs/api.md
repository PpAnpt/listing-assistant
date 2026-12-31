# API contract

แหล่งความจริงของ API ห้ามเปลี่ยนโดยไม่บอกทั้งสองคน

ตัวอย่าง: [draft.json](fixtures/draft.json), [confirm.json](fixtures/confirm.json), [error.json](fixtures/error.json)

## Endpoints

| Method | Path | Request | Response |
|---|---|---|---|
| POST | `/api/drafts` | multipart ช่อง `image` (jpeg/png/webp ไม่เกิน 5 MB) | 201 `Listing` |
| GET | `/api/listings/{id}` | - | 200 `Listing` |
| PUT | `/api/listings/{id}` | ดู "ยืนยันประกาศ" | 200 `{id, status, title, description}` |
| GET | `/api/listings/{id}/photo` | - (owner เท่านั้น) | 200 รูป (binary) หรือ 404 |
| POST | `/api/listings/{id}/publish` | `{priceBaht}` (owner เท่านั้น) | 200 `Listing` |
| PATCH | `/api/listings/{id}/price` | `{priceBaht}` (owner เท่านั้น) | 200 `Listing` |
| POST | `/api/listings/{id}/hide` | - (owner เท่านั้น) | 200 `Listing` |
| POST | `/api/listings/{id}/show` | - (owner เท่านั้น) | 200 `Listing` |
| GET | `/api/me/listings` | - (login เท่านั้น) | 200 `{listings: Listing[]}` |
| GET | `/api/market` | query: `q`, `category`, `sort`, `page` (ดูหัวข้อ "ตลาด") | 200 `{listings: Listing[], page, pageSize, totalCount}` |
| GET | `/healthz` | - | 200 `{status, db, aiMode}` |
| POST | `/api/auth/register` | `{email, password, displayName}` | 201 `User` + ตั้ง cookie `session` |
| POST | `/api/auth/login` | `{email, password}` | 200 `User` + ตั้ง cookie `session` |
| POST | `/api/auth/logout` | - | 200 `{}` + ล้าง cookie `session` |
| GET | `/api/auth/me` | - (ใช้ cookie `session`) | 200 `User` หรือ 401 |

`/healthz`: `status` เป็น `ok`/`degraded`, `db` เป็น `ok`/`error`, `aiMode` เป็น `mock`/`gemini` และตอบ 200 แม้ db ล่ม

## ข้อมูล

`Listing`: `{id, status, category, aiMode, title, description, claims[], isOwner, hasPhoto, priceBaht, marketStatus}`

- `isOwner`: true เฉพาะตอนที่ผู้เรียก login อยู่และเป็นเจ้าของ listing นี้ (คำนวณต่อ request ไม่เก็บ owner id ส่งออกไปให้ client)
- `hasPhoto`: true ถ้ามีรูปเก็บไว้ (เฉพาะ listing ที่สร้างตอน login) — ถ้า true ไปดึงรูปที่ `GET /api/listings/{id}/photo`
- `priceBaht`: number หรือ null (ยังไม่เคย publish)
- `marketStatus`: `unpublished` (ค่าเริ่มต้น ยังไม่เคย publish), `published`, `hidden`
- listing แบบไม่ login (ของเก่าตาม v1) ไม่มี owner เลย `isOwner` เป็น false เสมอ, `hasPhoto` เป็น false เสมอ, `marketStatus` ค้างที่ `unpublished` ตลอดไป (ไม่มีทางถูกเอาไปขายได้)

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

- `register`: `email` ต้องเป็นที่อยู่อีเมลล้วน ๆ (ไม่มีชื่อแสดงผล เช่น `Name <a@b.com>` ใช้ไม่ได้) ตัด lowercase ก่อนเก็บ, `password` อย่างน้อย 8 ตัวอักษร และไม่เกิน 72 ไบต์แบบ UTF-8 (ตัวอักษรหลายไบต์ เช่น ภาษาไทย นับเป็นไบต์ ไม่ใช่ตัวอักษร เพราะ bcrypt จำกัดที่ไบต์), `displayName` ตัดช่องว่างหัวท้ายแล้วยาว 1-80 ตัวอักษร (ว่างหรือยาวเกิน = 422 `invalid_request`)
- อีเมลซ้ำ = 422 `email_taken`
- สมัครสำเร็จ = login ให้อัตโนมัติ (ตั้ง cookie `session` ให้เลย)
- `role` เริ่มต้นเป็น `user` เสมอ ยกเว้นอีเมลอยู่ใน environment variable `ADMIN_EMAILS` (คั่นด้วย comma) จะได้ `admin` ตอนสมัคร — ยังไม่มีหน้าจัดการ promote ภายหลัง
- `session`: httpOnly cookie, อายุ 7 วัน, เก็บ token ไว้ในตาราง `sessions`
- `login` ผิด (อีเมลไม่มีในระบบ หรือรหัสผ่านผิด) ตอบ 401 `invalid_credentials` เหมือนกันทั้งสองกรณี (ไม่บอกว่าอีเมลมีจริงไหม)

## ขายของ

- `POST /api/drafts` ตอน login อยู่: listing ที่สร้างจะผูกกับ user คนนั้นทันที (ใครอื่นอ่านหรือแก้ไม่ได้) และรูปที่อัปโหลดจะถูกเก็บไว้ (ตอนไม่ login จะไม่เก็บรูปเหมือน v1 เดิมทุกอย่าง)
- รูปที่เก็บ: ตัด EXIF/GPS ออกหมด, แก้ orientation ให้ตั้งตรง (เฉพาะ JPEG ที่มี EXIF orientation), แปลงเป็น JPEG เก็บเสมอไม่ว่าอัปโหลดมาเป็น format ไหน รูปที่เกิน 64 ล้านพิกเซล (กว้าง × สูง) ได้ 400 `invalid_file` (รองรับกล้อง 50 MP)
- `GET /api/listings/{id}` และ `GET /api/listings/{id}/photo`: เจ้าของดูได้เสมอ ส่วนคนอื่น (รวมถึงไม่ login) ดูได้ก็ต่อเมื่อ `marketStatus` เป็น `published` เท่านั้น — ถ้าไม่ใช่เจ้าของและยังไม่ publish (หรือ hidden อยู่) จะได้ 404 `not_found` เหมือน listing ไม่มีอยู่จริง (ไม่บอกว่ามีอยู่แต่ไม่ให้ดู) คนที่ไม่ใช่เจ้าของจะได้ `claims: []` เสมอ (claims มีข้อที่ผู้ขาย reject และ evidence ของ AI) เห็นได้แค่สิ่งที่ยืนยันแล้ว เช่น `title`, `description`, `priceBaht` ส่วน listing ที่ไม่มีเจ้าของ (สร้างตอนไม่ login) ยังได้ `claims` ครบเหมือนเดิม
- `PUT /api/listings/{id}` (ยืนยันประกาศ): ถ้า listing มี owner คนอื่นที่ไม่ใช่เจ้าของยืนยันไม่ได้ ได้ 404 `not_found` เหมือนกัน
- `POST /api/listings/{id}/publish`: ต้อง login, เป็นเจ้าของ, listing ต้อง `confirmed` แล้ว, `priceBaht` เป็นจำนวนเต็ม 1-10,000,000 → ตั้งราคาและเปลี่ยน `marketStatus` เป็น `published`
- `PATCH /api/listings/{id}/price`: เปลี่ยนราคาทีหลังได้ (เจ้าของ, listing ต้อง confirmed, กฎราคาเหมือนกัน) ไม่เปลี่ยน `marketStatus`
- `POST /api/listings/{id}/hide` / `/show`: สลับ `marketStatus` ระหว่าง `published` กับ `hidden` (เจ้าของ, listing ต้อง confirmed) ใช้ได้เฉพาะ listing ที่เคย publish แล้ว: ถ้ายังเป็น `unpublished` (หรือ `/show` ตอนไม่มีราคา) ได้ 422 `not_published` การ `PATCH .../price` อย่างเดียวไม่นับว่า publish
- `GET /api/me/listings`: "My listings" — คืนเฉพาะ listing ที่ confirmed แล้วและเป็นของผู้เรียก (ไม่รวม claims เพื่อให้ตอบเร็ว) ไม่ login = 401 `unauthorized`
- title/description ของ listing ที่จะ publish มาจาก claim ที่ seller ตรวจแล้วเท่านั้น (ตามกฎ "ยืนยันประกาศ" เดิม) — publish ไม่ได้เปลี่ยน title/description เพิ่มเติม

## ตลาด (public, ไม่ต้อง login)

`GET /api/market?q=&category=&sort=&page=` — ค้นหาเฉพาะ listing ที่ `status=confirmed` และ `marketStatus=published` (ไม่รวม `hidden` หรือ `unpublished`)

- `q`: คำค้น ตัดช่องว่างหัวท้าย ยาวไม่เกิน 100 ตัวอักษร (เกิน = 400 `invalid_request`) ค้นแบบไม่สนตัวพิมพ์เล็กใหญ่ในทั้ง title และ description ตัวอักษร `%` และ `_` ถูก escape ก่อนเสมอ (ไม่งั้นมันจะกลายเป็น wildcard ของ SQL `LIKE`) ไม่ส่ง `q` = ไม่กรองคำค้น `q` และ `category` ที่มีอักขระ NUL หรือไม่ใช่ UTF-8 = 400 `invalid_request`
- `category`: ตรงตัว (ไม่ส่ง = ไม่กรอง หมวดที่ไม่รู้จักแค่ทำให้ได้ 0 ผล ไม่ error)
- `sort`: `newest` (ค่าเริ่มต้น เรียงตาม `confirmed_at` ใหม่สุดก่อน) หรือ `price` (ราคาน้อยไปมาก) ค่าอื่นเป็น 400 `invalid_request`
- `page`: เริ่มที่ 1, หน้าละ 20 รายการ (`pageSize`) ไม่ใช่จำนวนเต็ม 1-1,000,000 = 400 `invalid_request`
- query ทุกคิวรีใช้ parameterized query (`$1`, `$2`, ...) ทั้งหมด ไม่มีการต่อ string ค่าที่ผู้ใช้พิมพ์เข้าไปใน SQL ตรง ๆ; ส่วน `ORDER BY` เลือกจาก literal คงที่ 2 แบบในโค้ด Go เท่านั้น (ไม่ใช่เอาค่าจาก query string ไปต่อ SQL ตรง ๆ)
- รายการที่ได้ไม่มี `claims` และไม่มีข้อมูลผู้ขายใด ๆ (ไม่ส่ง email แน่นอน — `Listing` ไม่เคยมีฟิลด์นี้อยู่แล้ว) ในรายการนี้ `aiMode` เป็น `""` และ `isOwner` เป็น false เสมอ
- หน้ารายละเอียด: ใช้ `GET /api/listings/{id}` และ `GET /api/listings/{id}/photo` ตัวเดิม (เพราะ listing ที่ publish แล้วเปิดให้ใครก็ดูได้ตามกฎด้านบน)

## Errors

รูปแบบ: `{"error": {"code": "", "message": ""}}`

| HTTP | `code` |
|---|---|
| 400 | `invalid_file`, `invalid_request` |
| 401 | `unauthorized`, `invalid_credentials` |
| 404 | `not_found` |
| 409 | `already_confirmed` |
| 413 | `file_too_large` |
| 422 | `invalid_action`, `invalid_value`, `unresolved_claims` (ตรวจไม่ครบ), `missing_required`, `invalid_email`, `weak_password`, `email_taken`, `invalid_price`, `not_confirmed`, `not_published`, `invalid_request` (`displayName` ไม่ถูกต้อง) |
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
- ไม่เก็บรูป ยกเว้นตอน login อยู่ (ดูหัวข้อ "ขายของ")

ช่องที่ต้องเป็น `unknown` เสมอ (สร้าง claim ให้ครบทุกช่องตาม `category` แม้ AI ไม่ได้ตอบมา):

| `category` | `field` |
|---|---|
| `phone`, `computer` | `working_condition`, `battery_health`, `storage_capacity`, `authenticity`, `age`, `repair_history` |
| `camera` | `working_condition`, `battery_health`, `authenticity`, `age`, `repair_history` |
| `clothing` | `size`, `authenticity`, `age` |
| `book` | `completeness` |
| `other` | `working_condition`, `age`, `authenticity` |

## Database

- `listings`: `id`, `status`, `ai_category`, `ai_mode`, `model_name`, `prompt_version`, `latency_ms`, `final_title`, `final_description`, `seconds_spent`, `fields_edited`, `created_at`, `confirmed_at`, `owner_id`, `photo_data`, `photo_content_type`, `price_baht`, `market_status`, `published_at`
- `claims`: `id`, `listing_id`, `position`, `field`, `value`, `source`, `evidence`, `final_value`, `review_status`
- `users`: `id`, `email` (unique), `password_hash`, `display_name`, `role`, `created_at`
- `sessions`: `token` (primary key), `user_id`, `created_at`, `expires_at`
