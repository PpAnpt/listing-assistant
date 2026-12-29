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

## แยก "ยิง Gemini จริง" ออกเป็น func แยก เพื่อเทสต์ retry/error ได้โดยไม่ต่อเน็ต
- `GeminiAnalyzer.generate` เป็น field type `func(ctx, model, contents, config) (*genai.GenerateContentResponse, error)` เก็บ `client.Models.GenerateContent` ไว้ตอน construct เทสต์ (อยู่ package เดียวกัน) สร้าง `GeminiAnalyzer{...}` ตรง ๆ แล้วยัด func ปลอมลงช่องนี้แทนได้เลย ไม่ต้อง mock HTTP หรือต่อเน็ตจริง
- เพราะ `genai.APIError` implement `error` ด้วย value receiver และ error ที่ http client คืนตอน deadline มักเป็น `context.DeadlineExceeded` (unwrap ได้ด้วย `errors.Is`) เลยให้ func ปลอมคืน error พวกนี้ตรง ๆ ได้ (`genai.APIError{Code: 401}`, `context.DeadlineExceeded`, `context.Canceled`, หรือ error ทั่วไป) ไม่ต้องรอ timer จริงให้ครบเวลาเลย เทสต์เร็วและ deterministic

## กำหนด "retry ได้" / "retry ไม่ได้" ด้วย flag บน error ไม่ใช่แยกจาก code
- `ai_bad_output`/`ai_unavailable`/`ai_timeout` ไม่พอบอกว่า retry ได้ไหม เพราะ `ai_unavailable` เกิดได้ทั้งจาก network ชั่วคราว (retry ได้) และ key/request ผิด 400/401/403 (retry ไม่ได้) เลยเติม field `permanent bool` ที่ไม่ export ใน `ai.Error` ไว้ตัดสินแยกจาก `Code` ที่ใช้ map เข้า HTTP response
- `context.Canceled` ระหว่างเรียก (หรือ parent ctx ถูกยกเลิกก่อนเริ่ม attempt ใหม่) ก็ถือเป็น permanent เหมือนกัน เพราะ "หยุดถ้า context หลักถูกยกเลิก" ไม่ใช่ retry ต่อ

## AI_MODE ต้องรู้จักแน่ชัด ห้าม fallback เงียบ ๆ
- `ai.NewFromEnv()` สร้าง Analyzer ตอน start ครั้งเดียว ไม่ใช่ตอน request: ถ้า `AI_MODE` ไม่ใช่ `mock`/`gemini` หรือ `gemini` แล้วไม่มี `GEMINI_API_KEY`/`GEMINI_MODEL` ให้ error ทันที ไม่มี catch แล้วสลับไป mock เงียบ ๆ ตอน Gemini พังระหว่างใช้งานจริง (นั่นเป็นหน้าที่ของ error code `ai_unavailable` ที่ endpoint ชั้นบนต้องจัดการ ไม่ใช่ซ่อนด้วย mock)

## ทดสอบจริงกับรูปจริง
- รัน `go run ./cmd/spike ~/Desktop/test.jpg` (ย้าย logic ไป `internal/ai.GeminiAnalyzer` แล้ว spike แค่เรียก `Analyzer.Analyze`) ได้ผลลัพธ์ parse ผ่าน ใช้เวลา ~4.5s, field ที่ตอบกลับอยู่ในกลุ่มที่อนุญาตทั้งหมด

## S5 (feat/api-drafts): `POST /api/drafts`, `GET /api/listings/{id}`
- จำกัดขนาดด้วย `http.MaxBytesReader(w, r.Body, 5<<20)` ครอบทั้ง request body (ไม่ใช่แค่ไฟล์) เพราะ multipart มี overhead เล็กน้อย เกินแล้ว `ParseMultipartForm`/`io.ReadAll` จะคืน `*http.MaxBytesError` เช็กด้วย `errors.As` เพื่อแยก `file_too_large` (413) จาก `invalid_file` (400) อื่น ๆ
- `net/http.DetectContentType` **ไม่รู้จัก webp** เลยเขียนเช็ก signature เองทั้ง 3 ชนิด (jpeg `FF D8 FF`, png 8 byte magic, webp `RIFF....WEBP`) ตรวจจากเนื้อไฟล์จริงตามที่ `docs/api.md` สั่ง ไม่เชื่อนามสกุลไฟล์หรือ header `Content-Type` ที่ client ส่งมา
- แยก `ListingStore` เป็น interface เล็ก ๆ ใน `httpapi` (มีแค่ `Ping`/`CreateListing`/`GetListing`) แทนที่จะผูกกับ `*store.Store` ตรง ๆ ทำให้เทสต์ handler ด้วย fake store + fake `ai.Analyzer` ได้ครบทุก error code (`invalid_file`, `file_too_large`, `ai_bad_output/unavailable/timeout`, `not_found`) โดยไม่ต้องมี Postgres หรือต่อเน็ตจริงตอนรัน `go test`
- `CreateListing` ใส่ listing + claims ทั้งหมดในธุรกรรมเดียว (`Pool.Begin` → insert listing → insert claims ทีละแถว → `Commit`, มี `defer tx.Rollback` กันเหนียว) ไม่มีจุดไหนเขียนรูปลง disk/DB เลยตามกฎ "ไม่เก็บรูป"
- เช็ก id ใน path ด้วย regex รูปแบบ UUID ก่อนค่อยคิวรี DB ถ้ารูปแบบผิดตอบ `not_found` ทันที (ไม่ยิง query เปล่า ๆ และไม่ต้องแยกเคส "invalid id format" ออกจาก docs/api.md เพิ่มเอง)
- ทดสอบจริงด้วย curl ผ่าน `docker compose up -d` + `AI_MODE=mock`: 201 สำเร็จ (ตรงกับ `docs/fixtures/draft.json`), GET สำเร็จ, GET not_found (ทั้ง id สุ่มกับ id รูปแบบผิด), POST invalid_file (ไฟล์ไม่ใช่รูป/ไม่มี field image), POST file_too_large (>5MB) — ผ่านทุกเคส

## S9 (feat/api-confirm): `PUT /api/listings/{id}`
- แยก S5/S9 ให้เป็นคนละ branch/PR จริง ๆ (ไม่ใช่แค่คนละ commit): ตอนเขียนโค้ดแรกเผลอใส่ logic ยืนยันประกาศ (`ResolveConfirm`, `ConfirmListing`, PUT handler) รวมเข้ากับ S5 ไปแล้วในคราวเดียว ต้องย้อนมาตัด `internal/listing`/`store.go`/`httpapi.go` ให้เหลือแค่ draft/get ก่อน commit บน `feat/api-drafts` แล้วค่อยเติม confirm กลับบน `feat/api-confirm` — บทเรียน: ถ้างานแบ่งเป็นหลาย branch ต้อง commit ให้ตรงขอบเขตทันทีที่เขียนเสร็จแต่ละก้อน อย่าเขียนรวดเดียวทั้งหมดแล้วค่อยแยกทีหลัง
- `ResolveConfirm` (pure function ใน `internal/listing`) รับ claims เดิม + action list แล้วตรวจกฎทั้งหมดใน `docs/api.md` หัวข้อ "ยืนยันประกาศ" ในฟังก์ชันเดียว คืน `*ConfirmError{Code, Message}` ที่ map เข้า error code ได้ตรง ๆ ทำให้เทียบกับ `docs/fixtures/draft.json` + `confirm.json` ได้ตรง ๆ ในเทสต์ (decode fixture จริงแล้วเทียบ title/description) โดยไม่ต้องแตะ DB เลย
- จุดกำกวมที่ตัดสินใจเอง (ไม่ได้ถามเพราะไม่ใช่จุดที่กระทบ contract): ลำดับเช็ก error ใน `ResolveConfirm` คือ unknown/duplicate id (`invalid_request`) → action ไม่ตรงกับ value null/non-null หรือ action ไม่รู้จัก (`invalid_action`) → ความยาว value (`invalid_value`) → claim ไม่ครบ (`unresolved_claims`) → item_type ใช้ไม่ได้ (`missing_required`) ตรวจทีละ action ตามลำดับที่ client ส่งมา เจอผิดข้อแรกก็ตอบเลย
- `ConfirmListing` ใช้ `SELECT status FROM listings WHERE id = $1 FOR UPDATE` ในธุรกรรมเดียวกับที่จะ update กันสอง request confirm listing เดียวกันพร้อมกัน (lock แถวไว้จนกว่า tx จะ commit/rollback) ทดสอบจริงด้วยการยิง `curl` สอง process พร้อมกัน (`&` + `wait`) ไปที่ listing เดียวกัน ได้ผลลัพธ์ 1 คำขอ 200 (confirmed) อีกคำขอ 409 (`already_confirmed`) ทุกครั้งที่ลอง ไม่มี race ที่ทั้งคู่ผ่าน
- ทดสอบจริงด้วย curl ผ่าน `docker compose up -d` + `AI_MODE=mock` ครบทุก error code ของ PUT: สำเร็จ (title/description ตรงตามกฎ), `already_confirmed` (409, ยืนยันซ้ำ), `not_found` (404), `invalid_request` (400, unknown claim id), `unresolved_claims`, `invalid_action`, `invalid_value`, `missing_required` (422 ทั้งหมด), และ race condition 2 request พร้อมกัน

## ตามแก้ PR #18 (ยังอยู่ branch feat/api-confirm): รูปเกือบ 5 MB, log, AI_MODE ว่าง, แปลอังกฤษ
- บั๊ก: `http.MaxBytesReader(w, r.Body, 5<<20)` จำกัด **ทั้ง request body** ไม่ใช่แค่ไฟล์ รูปที่เกือบ 5 MB พอบวก multipart boundary/header เข้าไปก็เกิน 5 MB แล้วโดนตอบ 413 ทั้งที่ตัวรูปเองไม่เกิน แก้โดยแยกเป็น 2 ค่า: `maxImageBytes = 5<<20` (ขนาดรูปจริงตาม docs/api.md) กับ `maxRequestBytes = maxImageBytes + 1<<20` (ใช้กับ `MaxBytesReader`/`ParseMultipartForm` เผื่อ overhead ของ multipart) แล้วเช็ก `len(data) > maxImageBytes` อีกชั้นหลังอ่านไฟล์จริงเพื่อบังคับ limit 5 MB ตาม contract — เขียนเทสต์แยก 3 เคสให้ครอบคุมจุดกำกวมนี้โดยเฉพาะ: เกือบ 5 MB ต้องผ่าน, เกิน 5 MB แต่ยังไม่เกิน request cap ต้องโดน 413 จาก len check, เกิน request cap ไปเลยต้องโดน 413 จาก `MaxBytesReader`
- เพิ่ม `log.Printf` คู่กับทุกจุดที่ตอบ 500 `internal` หรือ AI error (502/503/504) ให้เห็น error จริงใน server log โดยที่ response กลับไปหา client ยังเป็นข้อความทั่วไปเหมือนเดิม (ไม่รั่วรายละเอียด implementation) และไม่ log ตัวรูป (`data []byte`) หรือ `GEMINI_API_KEY` เลยในทุกจุดที่เพิ่ม
- บั๊ก: `main.go` มี fallback `aiMode == "" → "mock"` ของตัวเอง แต่ `ai.NewFromEnv()` อ่าน `os.Getenv("AI_MODE")` ซ้ำเองอีกรอบโดยไม่มี fallback นี้ ถ้าไม่ตั้ง `AI_MODE` เลยจะ `log.Fatalf` ตอน start ทั้งที่ main.go ตั้งใจให้ default เป็น mock แก้โดยเพิ่ม `case "mock", "":` ใน switch ของ `NewFromEnv` ให้ตรงกับพฤติกรรมของ main.go จริง ๆ (ไม่ใช่ fallback ตอน Gemini พังระหว่างใช้งาน ซึ่งยังห้ามอยู่เหมือนเดิม แค่ตอน startup ที่ env ไม่ได้ตั้งมาเลย)
- แปล comment/log/error message ในทุกไฟล์ใต้ `api/` จากไทยเป็นอังกฤษให้หมด (รวม `cmd/spike`, `migrations` ที่มาจาก branch ก่อนหน้าด้วย) เพราะ CLAUDE.md กำหนดให้แอปทั้งหมดเป็นอังกฤษ — เอกสารสอน/บันทึกใน `docs/` ยังคงเป็นไทยตามเดิม (คนละเรื่องกับภาษาของแอป)
