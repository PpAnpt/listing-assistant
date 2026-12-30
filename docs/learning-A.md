# บันทึกการเรียนรู้ (A) — หน้าอัปโหลด (P2, #2)

## Vite proxy
- `web/vite.config.ts` ส่ง `/api` และ `/healthz` ไปที่ `VITE_API_TARGET` (ค่าเริ่มต้น `http://localhost:8080`) เบราว์เซอร์จึงไม่ต้องใช้ CORS
- เครื่องที่ใช้พอร์ตอื่นให้ตั้งใน `web/.env.local` (ถูก ignore ด้วย `*.local`)
- ตอน backend ปิด proxy ตอบ 502 ที่ไม่มี JSON `client.ts` จึงต้องรับกรณีนี้เอง

## API client
- `src/api/client.ts` เป็นที่เดียวที่เรียก `fetch`
- ส่ง `FormData` โดยไม่ตั้ง `Content-Type` เบราว์เซอร์ใส่ boundary ให้เอง
- timeout 70 วินาที เพราะ backend ลอง Gemini ได้ 2 ครั้ง ครั้งละ 30 วินาที

## Preview รูป
- `PhotoPreview` สร้าง object URL ใน effect และ revoke ใน cleanup
- ตั้ง `src` ผ่าน ref แทน `setState` ใน effect (lint เตือนว่า render ซ้ำ)

## Windows Application Control บล็อก oxlint
- `test` และ `build` รันบนเครื่องได้ แต่ `lint` ต้องรันใน Docker
- รันจาก root ของ repo ใน PowerShell (โฟลเดอร์จริง mount แบบอ่านอย่างเดียว ไม่แตะ `node_modules` บนเครื่อง)

```powershell
docker run --rm -v "${PWD}/web:/src:ro" node:24-alpine sh -c 'mkdir /tmp/web && cd /src && tar --exclude=./node_modules --exclude=./dist --exclude="*.local" -cf - . | tar -xf - -C /tmp/web && cd /tmp/web && npm ci && npm run lint'
```

## หน้าตรวจข้อมูล (P5, #6)
- logic การตรวจอยู่ใน `web/src/lib/review.ts` (ไม่มี React) จึง test ได้ตรง ๆ
- นับความยาวด้วย `[...value.trim()].length` ให้ตรงกับ backend ที่นับเป็น rune
- กันส่งซ้ำด้วย `useRef` เพราะกดสองครั้งใน tick เดียวกัน state ยังไม่อัปเดต (เจอจริง: ส่ง PUT 2 ครั้ง)
- ถ้า `PUT` error สิ่งที่เลือกไว้ยังอยู่ เพราะ state อยู่ใน `ReviewPage` ซึ่งไม่ถูก unmount
- ถ้า Vite dev server ให้หน้าว่างหลังแก้ไฟล์ และ console บอกว่าไม่มี `default` export ให้ restart dev server (เจอครั้งหนึ่ง: cache ไฟล์ตอนยังเขียนไม่เสร็จ)

## หน้า Copy (P5, #6)
- title และ description มาจากคำตอบของ `PUT` ไม่ได้ประกอบเองฝั่งเว็บ
- `white-space: pre-wrap` ทำให้ `\n` ใน description ขึ้นบรรทัดใหม่
- `navigator.clipboard` ใช้ได้เฉพาะ `https` หรือ `localhost` ถ้าเปิดจากมือถือผ่าน IP ในวง LAN จะ copy ไม่ได้ และหน้าเว็บจะบอกให้เลือกข้อความเอง
- "List another item" ล้าง state ใน `App` หน้าอื่นถูก unmount ข้อมูลในหน้าจึงหายไปเอง

## การย้อนกลับ (P5, #6)
- ของที่ต้องอยู่ข้ามหน้า (รูป, draft, ข้อที่เลือก, เวลาเริ่ม) อยู่ใน reducer `web/src/lib/session.ts` เพราะ state ในหน้าจะหายเมื่อหน้าถูก unmount
- รู้ว่ารูปเปลี่ยนไหมจากการเทียบ object `File` ตัวเดิม (`draft.file === file`) การเลือกไฟล์เดิมจากกล่องเลือกไฟล์อีกรอบนับเป็นรูปใหม่
- `startedAt` เก็บคู่กับ draft `secondsSpent` จึงไม่รีเซ็ตตอนสลับหน้า
- `autoFocus` ต้องเปิดเฉพาะตอนเพิ่งกด Edit ไม่งั้นตอนกลับมาหน้าเดิมจะ focus และเลื่อนจอเอง
- ปุ่ม Back ของเบราว์เซอร์ไม่ได้ผูกกับขั้นตอนเหล่านี้

## แก้ผลจาก Gemini จริง (P10, #9)
- deadline ของฝั่ง Gemini มาเป็น `genai.APIError` code 504 / `DEADLINE_EXCEEDED` ไม่ใช่ `context.DeadlineExceeded` จึงต้องเช็กแยกใน `classifyCallErr`
- การปรับ prompt เรื่อง `visible`/`inferred` ยืนยันด้วย unit test ไม่ได้ ต้องลองกับ Gemini จริง
- ตัวใหญ่ตัวแรกทำใน `rules.Apply` ซึ่งรับเฉพาะค่าจาก AI ค่าที่ผู้ใช้พิมพ์ไปทาง `listing.ResolveConfirm` จึงไม่ถูกแก้
- รัน test ของ Go ใน Docker จาก root (PowerShell):
  `docker run --rm -v "${PWD}:/src" -w /src/api golang:1.27 go test ./...`

## Header ติดด้านบน
- `.header` เป็น `position: sticky` ความสูงเปลี่ยนตามการขึ้นบรรทัด `Header.tsx` จึงวัดด้วย `ResizeObserver` แล้วตั้ง `--header-height`
- `scroll-padding-top` บน `html` กันไม่ให้ header บัง element ที่ focus และรูปที่ sticky ใช้ค่าเดียวกันใน `top`

## README (P11, #10)
- คำสั่งรัน backend ใน Docker ตั้ง `DATABASE_URL` เป็น `host.docker.internal` เพราะใน container `localhost` คือตัว container เอง บน Linux ต้องมี `--add-host=host.docker.internal:host-gateway`
- `-e` ชนะค่าใน `.env` เพราะ `godotenv.Load` ไม่เขียนทับ env ที่มีอยู่แล้ว

## E2E และ screenshot (#25)
- `npm run e2e` เปิดฐานข้อมูล, backend mock และ Vite ของตัวเอง (5440, 8090, 5190) แล้วลบทิ้งใน `globalTeardown`
- backend ของ test mount เฉพาะ `api/` จึงไม่เห็น `.env` และ test เช็กว่า `/healthz` เป็น mock ก่อนอัปโหลด
- ดัก request ต้องเช็ก `pathname.startsWith('/api/')` เพราะ Vite เสิร์ฟไฟล์ใต้ `/src/api/` ด้วย
- ถ่าย screenshot ให้ตั้ง `reducedMotion: 'reduce'` ไม่งั้นอาจได้ภาพตอน transition ยังไม่จบ
