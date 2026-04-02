# setupGcp.md

## Mission

ให้ Claude ทำงานต่อจากไฟล์นี้เพื่อ recheck ทั้งโปรเจกต์ว่าอะไรยังขาดก่อน:

1. เตรียมขึ้น git
2. deploy ขึ้น GCP
3. ส่งมอบระบบให้พร้อมใช้งานจริงมากที่สุด

เป้าหมายไม่ใช่แค่สรุป แต่ให้แก้ไฟล์ / script / doc ที่แก้ได้จริงก่อน แล้วค่อยสรุป blocker ที่ยังต้องให้ user ทำเอง

---

## Read First

อ่านไฟล์เหล่านี้ก่อนเริ่มทุกครั้ง:

- `claude.md`
- `PROJECT_CONTEXT.md`
- `SCRAPER_NOTES.md`
- `.env.example`
- `.gitignore`
- `deploy/cloudbuild.yaml`
- `deploy/gcp/setup.sh`
- `deploy/gcp/secrets.sh`
- `IMPLEMENTATION_STATUS.md`
- `SUPABASE_SETUP_COMPLETE.md`
- `frontend/nuxt.config.ts`
- `deploy/Dockerfile.frontend`
- `deploy/Dockerfile.backend`
- `deploy/Dockerfile.worker`

---

## Current Verified State

ข้อเท็จจริงที่ตรวจแล้วจาก repo ปัจจุบัน:

- frontend build ผ่านล่าสุดใน local
- backend route สำหรับ dashboard manual email มีแล้ว และ path นี้ต้องใช้ `RESEND_API_KEY` กับ `EMAIL_FROM`
- มี deploy script สำหรับ Cloud Build, GCP setup, และ Secret Manager แล้ว
- workspace นี้ยังไม่พบ `.git/` ดังนั้นตอนนี้ยังไม่ใช่ git repo ที่พร้อม push ในสภาพปัจจุบัน
- มี root `node_modules/` และ `.localdata/` อยู่จริงใน workspace
- ยังไม่มี `.dockerignore`

---

## Known High-Risk Gaps

### 1. Secret leakage risk

อันนี้ต้องทำก่อนทุกอย่าง

- `.env.example` ตอนนี้มีค่า secret / project-specific values ลักษณะเหมือนค่าจริงอยู่หลายตัว
- อย่างน้อยมีค่าในกลุ่มนี้อยู่ใน sample file: `SUPABASE_URL`, `SUPABASE_ANON_KEY`, `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_JWT_SECRET`, `RESEND_API_KEY`
- `FRONTEND_SETUP.md` ก็มีค่า Supabase project-specific อยู่ในตัวอย่างด้วย

สิ่งที่ต้องทำ:

- sanitize ทุก sample/doc ให้เหลือ placeholder เท่านั้น
- ถ้าพบว่าค่าพวกนี้เป็นของจริงและเคยถูกแชร์/commit ไปแล้ว ให้ระบุชัดเจนว่าต้อง rotate key ไหนบ้าง

### 2. Git readiness ยังไม่พร้อม

- workspace นี้ยังไม่พบ `.git/`
- root `.gitignore` ยังไม่ ignore `node_modules/` ที่ root
- root `.gitignore` ยังไม่ ignore `.localdata/`
- ต้อง review hidden/local tooling files ด้วย เช่น `.claude/`, `.qodo/`, `.mcp.json` ว่าควร commit หรือ ignore

### 3. Docker build context ยังไม่ปลอดภัย

- `deploy/cloudbuild.yaml` build image จาก context `.`
- ตอนนี้ไม่มี `.dockerignore`
- ถ้าไม่แก้ Docker/Cloud Build จะส่งของไม่จำเป็นขึ้น build context เช่น root `node_modules/`, `.localdata/`, log/cache, local tool folders

### 4. Worker deployment design ไม่ตรงกับ Cloud Run service

- `deploy/Dockerfile.worker` รัน `celery -A main worker --loglevel=info --concurrency=5`
- แต่ `deploy/cloudbuild.yaml` ใช้ `gcloud run deploy worker`
- Celery worker แบบนี้เป็น long-running background process ที่ไม่ได้ serve HTTP บน `$PORT`
- ดังนั้นมันไม่ตรงกับข้อกำหนดของ Cloud Run service แบบปกติ

ให้ถือว่าเป็น deploy blocker จนกว่าจะเลือกแนวทางใหม่ชัดเจน เช่น:

- Cloud Run Jobs
- VM / Compute Engine
- GKE
- หรือ redesign runtime ให้เหมาะกับ Cloud Run จริง

### 5. Redis networking สำหรับ GCP ยังไม่ครบ

- `deploy/gcp/setup.sh` สร้าง Memorystore Redis แต่ยังไม่ได้สร้าง Serverless VPC Access connector
- script ยังไม่ enable `vpcaccess.googleapis.com`
- `deploy/cloudbuild.yaml` ยังไม่มี `--vpc-connector` สำหรับ service/job ที่ต้องคุยกับ Redis
- Cloud Run จะคุยกับ Memorystore private IP ไม่ได้ถ้าไม่มี network path ที่ถูกต้อง

### 6. Frontend env injection ยังไม่ deterministic

- ใน `deploy/cloudbuild.yaml` ฝั่ง frontend ใช้ `$$SUPABASE_URL`, `$$SUPABASE_ANON_KEY`, `$$BACKEND_URL`
- แต่ใน repo ยังไม่มีหลักฐานชัดเจนว่าค่าเหล่านี้ถูก inject มาจากไหนตอน build/deploy
- ต้องตัดสินใจให้ชัดว่าจะใช้ Cloud Build substitutions, trigger env, runtime env, หรือวิธีอื่น แล้วทำให้เอกสารกับ script ตรงกัน

### 7. IAM / Service Account provisioning ยังไม่ครบ

- `deploy/gcp/setup.sh` กับ `deploy/gcp/secrets.sh` ยังไม่ครอบคลุมการสร้าง service accounts และ binding roles
- ยังต้องยืนยันสิทธิ์อย่างน้อยสำหรับ Secret Manager, GCS, และ service runtime แต่ละตัว

### 8. Production validation ยังไม่ครบ

- ต้อง verify Supabase `pg_cron` schedule จริงใน environment live
- ต้อง verify Resend sender/domain readiness ถ้าไม่ใช้ `onboarding@resend.dev`
- ต้อง verify deploy path สำหรับ backend auto-run URL และ `CRON_SECRET`
- ต้องตัดสินใจเรื่อง SweetAlert2 CDN loader ว่ายอมรับได้ใน production หรือจะย้ายกลับไป package install ภายหลัง

---

## Step-by-Step Work Plan

ทำตามลำดับนี้ และอย่าข้ามข้อ 1

### Step 1. Security cleanup ก่อน push git

1. ตรวจทุก sample/doc/script ว่ามีค่าจริงหลุดอยู่หรือไม่
2. sanitize ให้เหลือ placeholder ทั้งหมด
3. ตรวจไฟล์อย่างน้อย:
	- `.env.example`
	- `FRONTEND_SETUP.md`
	- `PROJECT_CONTEXT.md`
	- `SUPABASE_SETUP_COMPLETE.md`
	- `PG_CRON_SETUP.sql`
	- script ใน `deploy/gcp/`
4. ถ้าพบ secret จริง ให้ระบุใน final report ว่าต้อง rotate key ไหนบ้าง

### Step 2. Git hygiene และ repo readiness

1. ตรวจว่า workspace นี้เป็น repo root จริงหรือไม่
2. ถ้ายังไม่มี `.git/`:
	- อย่าเดาเองว่าควร push ที่ไหน
	- ให้รายงาน user ว่าต้อง init repo หรือเปิด workspace ที่เป็น repo root ก่อน
3. ถ้ามี `.git/` ในภายหลัง:
	- ตรวจ `git status`
	- ยืนยันว่าไม่มี secret, build output, local data, หรือ dependency folders ที่จะถูก commit
4. ปรับ `.gitignore` ให้ครอบคลุมอย่างน้อย:
	- root `node_modules/`
	- `.localdata/`
	- cache/build artifacts ที่ยังตกหล่น
	- hidden local-tool folders ที่ไม่ควรอยู่ใน repo

### Step 3. Docker / Cloud Build context cleanup

1. สร้าง `.dockerignore` ถ้ายังไม่มี
2. exclude อย่างน้อย:
	- `.env`
	- `node_modules/`
	- `.localdata/`
	- `frontend/.nuxt/`
	- `frontend/.output/`
	- `frontend/node_modules/`
	- `workers/__pycache__/`
	- log files
	- local tool folders ที่ไม่ต้องใช้ใน image
3. ยืนยันว่าแต่ละ Dockerfile ยัง build ได้หลังเพิ่ม `.dockerignore`

### Step 4. Resolve worker runtime architecture บน GCP

1. ตรวจโค้ดปัจจุบันว่า worker ต้องเป็น Celery consumer จริงหรือไม่
2. ถ้าใช่ ให้สรุปชัดว่า Cloud Run service ไม่เหมาะกับ image ปัจจุบัน
3. เลือกแนวทาง deploy ที่ถูกต้อง แล้วแก้ script/doc ให้สอดคล้อง
4. ถ้ายังตัดสินใจไม่ได้ ให้ mark เป็น blocker ระดับสูงสุด ไม่ใช่ปล่อยผ่าน

### Step 5. Fix Redis connectivity design

1. เพิ่มการ enable API ที่เกี่ยวข้องกับ VPC access
2. เพิ่มการสร้าง Serverless VPC Access connector ใน provisioning script ถ้าจะใช้ Cloud Run คุย Redis
3. เพิ่ม deploy flags ที่จำเป็นให้ backend/worker runtime ที่ต้องคุย Redis
4. ตรวจว่า `REDIS_URL` สำหรับ production ใช้ address/port ที่ตรงกับ Memorystore จริง

### Step 6. Reconcile env vars ระหว่าง frontend/backend/deploy

1. เทียบชื่อ env vars ระหว่าง:
	- `frontend/nuxt.config.ts`
	- backend config
	- worker env loading
	- `deploy/cloudbuild.yaml`
	- `.env.example`
2. ทำให้ path การ inject env ชัดเจนและ reproducible
3. ห้ามพึ่ง undocumented manual step ที่ไม่ได้เขียนไว้ใน repo

### Step 7. GCP IAM และ runtime permissions

1. ระบุ service account ที่แต่ละ service/job ควรใช้
2. ระบุ role ขั้นต่ำที่ต้องมี
3. ยืนยันสิทธิ์สำหรับ:
	- Secret Manager access
	- GCS read/write
	- Redis access ผ่าน network path ที่เลือก
4. ถ้าจำเป็น ให้เพิ่ม doc หรือ script สำหรับ bind role เหล่านี้

### Step 8. Supabase / pg_cron production verification

1. ตรวจ schema และ table สำคัญให้ตรงกับ logic ปัจจุบัน
2. ตรวจว่า `pg_cron` และ `net.http_post` พร้อมใช้จริง
3. ตรวจ schedule ของ monthly auto-run
4. ยืนยันว่า production backend URL และ `CRON_SECRET` ถูกใช้ตรง endpoint จริง

### Step 9. Validation run

ก่อนสรุปผล ให้รันหรือยืนยันอย่างน้อย:

1. frontend build
2. backend build
3. worker import/syntax validation
4. script sanity check สำหรับ deploy files
5. ถ้า git พร้อมแล้ว ให้ตรวจว่าไม่มีไฟล์อันตรายรอ commit

### Step 10. Final deliverables

เมื่อทำเสร็จ ให้ส่งมอบ 3 อย่าง:

1. รายการไฟล์ที่แก้จริง
2. รายการ blocker ที่ยังเหลือ พร้อมเหตุผลว่าทำไมยัง unblock ไม่ได้
3. step deploy จริงตั้งแต่เตรียม secret -> provision infra -> deploy -> verify production

---

## Definition Of Done

ถือว่างานนี้เสร็จเมื่อครบทุกข้อ:

- ไม่มีค่าจริงของ secret ค้างใน sample/doc ที่จะถูก push ขึ้น git
- `.gitignore` และ `.dockerignore` ปลอดภัยพอสำหรับ push/build
- deployment architecture ของ worker ถูกตัดสินใจและอธิบายชัดเจน
- `deploy/cloudbuild.yaml`, `deploy/gcp/setup.sh`, `deploy/gcp/secrets.sh` สอดคล้องกัน
- มีรายการ IAM / runtime dependency ที่ชัดเจน
- มีขั้นตอน deploy production แบบ step-by-step ที่ทำตามได้จริง
- มี final report ว่าอะไรพร้อมแล้ว อะไรยัง blocker

---

## Important Constraints

- ห้าม hardcode ค่า `.env` จริงลง source code
- ห้าม print/log secret ออกมา
- ห้าม hardcode ticker
- ห้าม overwrite cell เปล่าใน Excel ถ้า scrape ไม่เจอข้อมูล
- ถ้าจะแก้ architecture ให้แก้ที่ root cause ไม่ใช่แค่ทำให้ doc ดูครบ

---

## Suggested Output Format From Claude

ให้ Claude ตอบกลับในรูปแบบนี้เมื่อทำงานต่อเสร็จ:

1. `Fixed now` — สิ่งที่แก้แล้วใน repo
2. `Still blocked` — สิ่งที่ยัง deploy ไม่ได้ พร้อมเหตุผล
3. `Manual actions` — สิ่งที่ user ต้องทำเองใน GCP / Supabase / Resend
4. `Deploy order` — ลำดับ deploy จริงแบบสั้น กระชับ ทำตามได้