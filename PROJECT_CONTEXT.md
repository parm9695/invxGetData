# PROJECT_CONTEXT.md

> อ่านไฟล์นี้ก่อนเริ่มทำงานทุกครั้ง — ประกอบกับ CLAUDE.md

---

## 📁 Repository Structure

```
thai-stock-research/
├── CLAUDE.md                        # Role & strategy (อ่านก่อน)
├── PROJECT_CONTEXT.md               # ไฟล์นี้
├── DATA_SCHEMA.md                   # Excel column mapping ละเอียด
├── SCRAPER_NOTES.md                 # HTML structure + API response examples
│
├── frontend/                        # Nuxt.js 3
│   ├── app.vue
│   ├── nuxt.config.ts
│   ├── pages/
│   │   ├── index.vue                # Dashboard
│   │   ├── login.vue                # Auth (Supabase)
│   │   ├── upload.vue               # Upload Excel
│   │   ├── jobs/
│   │   │   ├── index.vue            # Job history
│   │   │   └── [id].vue             # Job detail + progress
│   │   └── settings/
│   │       └── index.vue            # Email recipients, preferences
│   ├── components/
│   │   ├── UploadZone.vue
│   │   ├── StockTickerList.vue
│   │   ├── JobProgressBar.vue
│   │   └── ResultsTable.vue
│   ├── composables/
│   │   ├── useJobStream.ts          # WebSocket composable
│   │   ├── useUpload.ts
│   │   └── useAuth.ts               # Supabase auth composable
│   ├── stores/
│   │   ├── jobs.ts
│   │   └── auth.ts
│   └── package.json
│
├── backend/                         # Go (Gin)
│   ├── main.go
│   ├── config/
│   │   └── config.go
│   ├── api/
│   │   ├── routes.go
│   │   ├── upload.go
│   │   ├── jobs.go
│   │   ├── ws.go                    # WebSocket handler
│   │   └── auth.go                  # Supabase JWT middleware
│   ├── queue/
│   │   └── redis.go                 # Enqueue jobs + store progress in Redis
│   ├── supabase/
│   │   └── client.go                # Supabase DB client
│   └── go.mod
│
├── workers/                         # Python (scraping + Excel)
│   ├── requirements.txt
│   ├── main.py                      # Celery worker entry
│   ├── set_scraper.py               # SET F45 scraper
│   ├── settrade_scraper.py          # Settrade consensus scraper
│   ├── excel_updater.py             # Write results to .xlsx
│   ├── cookie_manager.py            # Session/cookie refresh
│   ├── stock_detector.py            # Extract tickers from Excel
│   ├── scheduler.py                 # Monthly auto-run logic
│   ├── mailer.py                    # Send email with Excel attachment
│   └── utils.py
│
└── deploy/
    ├── Dockerfile.frontend
    ├── Dockerfile.backend
    ├── Dockerfile.worker
    ├── cloudbuild.yaml
    ├── docker-compose.yml           # Local dev
    └── gcp/
        ├── setup.sh                 # gcloud provision script
        └── secrets.sh               # Create secrets in Secret Manager
```

---

## 🔧 Tech Stack & Versions

| Layer | Tech | Version |
|---|---|---|
| Frontend | Nuxt.js | 3.x |
| Frontend UI | Nuxt UI / @nuxt/ui | latest |
| Frontend State | Pinia | 2.x |
| Backend API | Go + Gin | 1.22 / gin v1 |
| Auth + DB | Supabase (PostgreSQL + Auth + pg_cron) | latest |
| Job Queue + Progress | Redis | 7.x |
| Worker | Python | 3.12 |
| Task Queue | Celery | 5.x |
| Scraping | httpx, Playwright | latest |
| Excel | openpyxl, pandas | latest |
| Email | Resend | — |
| Cloud | GCP (Cloud Run, GCS) + Supabase | — |

---

## 🔄 Job Modes — สำคัญมาก อย่า implement ผิด

### Mode 1 — Auto Monthly (ไม่มี upload ใหม่)

```
pg_cron รันทุกวันที่ 1 ของเดือน เวลา 08:00 ICT (01:00 UTC)
    ↓
ดึง ticker_config ล่าสุดจาก Supabase (ชุดที่ active)
    ↓
scrape ข้อมูล → search range = 1 เดือนย้อนหลัง
    ↓
เปรียบเทียบกับ stock_cache → update เฉพาะที่เปลี่ยน
    ↓
overwrite ไฟล์ล่าสุดใน GCS (latest/ เท่านั้น ไม่มี archive)
    ↓
ส่ง email พร้อม Excel attachment ไปยัง email_recipients ทุกคน
```

**Search range ตัวอย่าง:**
- รันวันที่ 1 มี.ค. → ค้นหาข่าว 1 ก.พ. – 28 ก.พ.
- รันวันที่ 1 เม.ย. → ค้นหาข่าว 1 มี.ค. – 31 มี.ค.

---

### Mode 2 — Manual Upload (user ส่งไฟล์ใหม่)

```
User upload ไฟล์ใหม่ผ่าน UI
    ↓
detect tickers จากไฟล์ → แสดงให้ user ยืนยัน
    ↓
บันทึก ticker ชุดใหม่ลง ticker_config (replace ชุดเก่าของ file_type นั้น)
    ↓
scrape ข้อมูล → search range = 1 ไตรมาส (3 เดือนย้อนหลัง)
    ↓
update stock_cache + overwrite GCS latest/
    ↓
ส่ง email ทันที
    ↓
Mode 1 จะใช้ ticker ชุดใหม่นี้ต่อไปในทุกเดือน
```

**Search range:** ย้อนหลัง 3 เดือนนับจากวันที่ upload
- Upload วันที่ 15 มี.ค. → ค้นหาข่าว 15 ธ.ค. – 15 มี.ค.

**เหตุผลที่ใช้ range กว้างกว่า:** ไฟล์ที่ upload อาจเก่า ยังไม่เคย scrape มาก่อน จึงต้องย้อนกลับไปครอบคลุมช่วงที่อาจพลาด

---

## 🗄️ Supabase Schema

```sql
-- Auth: ใช้ Supabase Auth built-in (auth.users) ไม่ต้องสร้างเอง

-- รายชื่อ email ที่รับรายงานรายเดือน
CREATE TABLE email_recipients (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email       TEXT NOT NULL UNIQUE,
  name        TEXT,
  active      BOOLEAN DEFAULT true,
  created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- ticker ชุดล่าสุดที่ active (แต่ละ file_type มีชุดของตัวเอง)
CREATE TABLE ticker_config (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  file_type   TEXT NOT NULL,           -- '4q25' | 'invx'
  ticker      TEXT NOT NULL,
  source_file TEXT,                    -- ชื่อไฟล์ที่ upload มา
  added_at    TIMESTAMPTZ DEFAULT NOW(),
  UNIQUE(file_type, ticker)
);

-- cache ข้อมูลล่าสุดของแต่ละ ticker
CREATE TABLE stock_cache (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticker          TEXT NOT NULL,
  file_type       TEXT NOT NULL,
  profit_2025     NUMERIC,             -- 4Q25 only
  profit_2024     NUMERIC,             -- 4Q25 only
  tp_high         NUMERIC,             -- INVX only
  tp_avg          NUMERIC,             -- INVX only
  tp_low          NUMERIC,             -- INVX only
  source_url      TEXT,
  last_scraped_at TIMESTAMPTZ,
  scrape_mode     TEXT,                -- 'manual' | 'auto'
    status          TEXT DEFAULT 'pending', -- 'found' | 'not_found' | 'error'
    UNIQUE(ticker, file_type)
);

-- log การส่ง email (ป้องกันส่งซ้ำ)
CREATE TABLE email_log (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id      TEXT,
  recipient   TEXT NOT NULL,
  subject     TEXT,
  status      TEXT,                    -- 'sent' | 'failed'
  sent_at     TIMESTAMPTZ DEFAULT NOW(),
  error_msg   TEXT
);

-- pg_cron: enable extension แล้ว schedule (ทำครั้งเดียวใน Supabase SQL Editor)
SELECT cron.schedule(
  'monthly-stock-update',
  '0 1 1 * *',
  $$SELECT net.http_post(
      url := 'https://[BACKEND_URL]/api/jobs/auto-run',
      headers := '{"Authorization": "Bearer [CRON_SECRET]"}'::jsonb
  )$$
);
```

---

## 🗂️ Input Excel Files

### ไฟล์ที่ 1 — Quarterly Results (4Q25)

| Property | Value |
|---|---|
| **ตัวอย่างชื่อไฟล์** | `4Q25_Data__1_.xlsx` |
| **Pattern ชื่อไฟล์** | contains `4Q` หรือ `Data` |
| **Sheet ที่ใช้** | `stock` (sheet index 2) |
| **Sheets ทั้งหมด** | `SUM4Q25`, `AFOSHEET`, `stock` |
| **จำนวน Rows** | ~1009 rows (รวม header + sector) |
| **จำนวน Columns** | 328 columns |
| **จำนวน Stock Tickers** | ~909 tickers |
| **Header อยู่ที่** | Row index 3 (Excel row 4) |
| **ข้อมูลเริ่มที่** | Row index 5 (Excel row 6) |

**Column ที่สำคัญ:**
```
Index 1   (B)  = Stock ticker / sector name
Index 2   (C)  = FY (Fiscal Year end date)
Index 3   (D)  = Con/Un (Consolidated/Unconsolidated)
Index 4   (E)  = Market cap (Btm)
Index 5   (F)  = Net Profit 4Q25
Index 6   (G)  = Net Profit 4Q24
Index 10  (K)  = Net Profit 2025 (preliminary/quarterly sum)
Index 11  (L)  = Net Profit 2024 (preliminary/quarterly sum)
Index 280 (JU) = ✅ TARGET: Audited Annual Net Profit 2025 (Bt mn)
Index 281 (JV) = ✅ TARGET: Audited Annual Net Profit 2024 (Bt mn)
```

**ตัวอย่างข้อมูล (rows จริงจากไฟล์):**
```
Stock   FY          Con/Un  4Q25    4Q24     2025(K)   2024(L)  JU(2025)  JV(2024)
GFPT    2021-12-31  Consol  443.42  382.991  2439.397  1973.819  2439.397  1973.819
LEE     2021-12-31  Consol  43.787  45.352   262.474   145.706   262.474   145.706
NER     2021-12-31  NaN     395.108 359.321  1884.525  1652.466  1884.525  1652.466
PCE     NaN         NaN     52.326  227.738  308.317   624.550   308.317   624.550
```

**หมายเหตุ:** บางแถวใน JU/JV มีค่า preliminary อยู่แล้ว — **overwrite ได้เฉพาะเมื่อเจอ Audited F45 เท่านั้น**

---

### ไฟล์ที่ 2 — Monthly Stock Report (INVX)

| Property | Value |
|---|---|
| **ตัวอย่างชื่อไฟล์** | `INVX_-_260302_Monthly_Stock_Report.xlsx` |
| **Pattern ชื่อไฟล์** | contains `INVX` หรือ `Monthly` หรือ `Report` |
| **Sheet ที่ใช้** | `Report` (sheet index 0) |
| **Sheets ทั้งหมด** | `Report` |
| **จำนวน Rows** | 66 rows |
| **จำนวน Columns** | 32 columns |
| **จำนวน Stock Tickers** | 50 tickers |
| **Header อยู่ที่** | Row index 3–4 (Excel row 4–5, double header) |
| **ข้อมูลเริ่มที่** | Row index 5 (Excel row 6) |

**Column ที่สำคัญ:**
```
Index 1  (B)  = Ticker
Index 2  (C)  = CG Score (from IOD)
Index 3  (D)  = SET ESG Y/N
Index 4  (E)  = Rating
Index 5  (F)  = Price (End of Month)
Index 6  (G)  = Target Price BLOOMBERG
Index 7  (H)  = ✅ TARGET: ราคาสูงสุด (Highest Analyst TP)
Index 8  (I)  = ✅ TARGET: Target Price SETTRADE (Average)
Index 9  (J)  = ✅ TARGET: ราคาต่ำสุด (Lowest Analyst TP)
Index 10 (K)  = P/E Ratio 2026
Index 11 (L)  = P/E Ratio 2027
```

**ตัวอย่างข้อมูล:**
```
Ticker  Price(F)  TP_Bloomberg(G)  H    TP_Settrade(I)  J
BBL     177.5     174.13           198  171.36          131
KBANK   201       201.07           230  197.88          170
KKP     77.75     73.53            83   74.97           65
```

---

## 🔍 Stock Ticker Detection

```python
def is_stock_ticker(value) -> bool:
    if not isinstance(value, str):
        return False
    v = value.strip()
    if not v:
        return False
    if ' ' in v or '&' in v or len(v) > 6 or len(v) < 2:
        return False
    return v.isupper()

# "BBL"          → True  ✅
# "KBANK"        → True  ✅
# "AGRO & FOOD"  → False ❌ (sector)
# "Agribusiness" → False ❌ (not all caps)
# "BANKING"      → False ❌ (too long)
# nan / float    → False ❌
```

---

## 🌐 API Endpoints (Backend — Go)

```
Base URL: http://localhost:8080 (dev)

# ทุก endpoint ต้องการ Supabase JWT ยกเว้น /api/health
POST   /api/upload              Upload Excel → { job_id, file_type, tickers[] }
GET    /api/jobs                List recent jobs (from Redis)
GET    /api/jobs/:id            Get job status + progress
POST   /api/jobs/:id/run        Trigger scraping (Mode 2 — manual)
GET    /api/jobs/:id/download   Download updated Excel (from GCS)
DELETE /api/jobs/:id            Cancel/delete job

# Auto-run — เรียกจาก pg_cron เท่านั้น (ใช้ CRON_SECRET แทน JWT)
POST   /api/jobs/auto-run       Trigger monthly Mode 1

# Settings
GET    /api/recipients          List email recipients
POST   /api/recipients          Add recipient
DELETE /api/recipients/:id      Remove recipient

WS     /ws/jobs/:id             Real-time progress stream
GET    /api/health              Health check (no auth)
```

**Job state ใน Redis** (TTL 24h):
```json
{
  "id": "abc123",
  "file_type": "4q25",
  "mode": "manual",
  "filename": "4Q25_Data.xlsx",
  "gcs_path": "latest/4q25_updated.xlsx",
  "search_from": "2025-12-01",
  "search_to": "2026-03-15",
  "status": "running",
  "total": 909,
  "done": 45,
  "errors": 2,
  "created_at": "2026-03-31T10:00:00Z"
}
```

---

## 📧 Email

- **Provider:** Resend (เรียกตรงจาก Python worker)
- **Trigger:** หลัง job เสร็จทุกครั้ง (ทั้ง Mode 1 และ Mode 2)
- **Recipients:** ดึงจาก `email_recipients` table (`active = true`)
- **Attachment:** Excel ล่าสุดจาก GCS
- **ป้องกันส่งซ้ำ:** เช็ค `email_log` ก่อนส่งทุกครั้ง

---

## ⚙️ Environment Variables

### 🚨 กฎสำหรับ Claude Code — อ่านก่อนแตะ .env ทุกครั้ง

```
❌ ห้าม hardcode ค่าใด ๆ จาก .env ลงใน source code
❌ ห้าม print / log ค่าของ key ออกมา
❌ ห้าม commit .env (มี .gitignore กัน)
✅ อ่านได้เฉพาะ .env.example เพื่อรู้ว่ามี key อะไรบ้าง
✅ ใช้ os.environ.get() (Python) หรือ os.Getenv() (Go) เท่านั้น
✅ ถ้าต้องสร้างไฟล์ใหม่ที่ต้องการ env → import จาก config/settings ที่มีอยู่แล้ว
```

### ไฟล์ที่เกี่ยวข้อง

```
.env                ← ค่าจริง (ไม่ commit — อยู่ใน .gitignore)
.env.example        ← template สาธารณะ (commit ได้ — ไม่มีค่าจริง)
.gitignore          ← ต้องมี .env และ *.env อยู่ในนี้เสมอ
```

### .env.example (template — ไม่มีค่าจริง)

```bash
# ──────────────────────────────────────────
# App
# ──────────────────────────────────────────
APP_ENV=                        # development | production
APP_PORT=8080

# ──────────────────────────────────────────
# Supabase
# ใช้: Auth, PostgreSQL, pg_cron
# หาได้ที่: Supabase Dashboard → Project Settings → API
# ──────────────────────────────────────────
SUPABASE_URL=                   # https://xxxx.supabase.co
SUPABASE_ANON_KEY=              # ใช้: frontend (public safe)
SUPABASE_SERVICE_ROLE_KEY=      # ใช้: backend + worker เท่านั้น (ห้าม expose frontend)

# ──────────────────────────────────────────
# Redis
# ใช้: job queue (Celery), job progress, real-time state
# ──────────────────────────────────────────
REDIS_URL=                      # redis://localhost:6379/0
REDIS_JOB_TTL_HOURS=24

# ──────────────────────────────────────────
# GCP — Cloud Storage
# ใช้: เก็บ Excel input/output
# หาได้ที่: GCP Console → IAM → Service Accounts
# ──────────────────────────────────────────
GCP_PROJECT_ID=
GCS_BUCKET_NAME=                # thai-stock-research-files
GOOGLE_APPLICATION_CREDENTIALS= # /path/to/service-account-key.json

# ──────────────────────────────────────────
# Python Worker — Celery
# ──────────────────────────────────────────
CELERY_BROKER_URL=              # ใช้ REDIS_URL เดียวกัน
CELERY_RESULT_BACKEND=          # ใช้ REDIS_URL เดียวกัน
MAX_CONCURRENT_SCRAPERS=5       # ห้ามเกิน 5 (ป้องกัน IP ban)
SCRAPER_DELAY_SECONDS=1.5

# ──────────────────────────────────────────
# Email — Resend
# ใช้: ส่ง monthly report พร้อม Excel attachment
# หาได้ที่: https://resend.com/api-keys
# ──────────────────────────────────────────
RESEND_API_KEY=                 # re_xxxxxxxxxxxx
EMAIL_FROM=                     # stock-report@yourdomain.com (ต้อง verify domain ก่อน)

# ──────────────────────────────────────────
# SET Scraper
# ใช้: authenticate กับ www.set.or.th
# วิธีรับ: browser devtools → Application → Cookies → www.set.or.th
# อายุ: ~30 นาที (cookie_manager.py จะ refresh อัตโนมัติ)
# ──────────────────────────────────────────
SET_SESSION_COOKIE=

# ──────────────────────────────────────────
# Security
# ใช้: pg_cron เรียก /api/jobs/auto-run (แทน JWT)
# วิธีสร้าง: openssl rand -hex 32
# ──────────────────────────────────────────
CRON_SECRET=

# ──────────────────────────────────────────
# Playwright
# ──────────────────────────────────────────
PLAYWRIGHT_HEADLESS=true        # false เพื่อ debug scraper
```

### Key ใช้กับ Service ไหน

| Key | Frontend | Backend (Go) | Worker (Python) |
|---|:---:|:---:|:---:|
| `SUPABASE_URL` | ✅ | ✅ | ✅ |
| `SUPABASE_ANON_KEY` | ✅ | — | — |
| `SUPABASE_SERVICE_ROLE_KEY` | ❌ | ✅ | ✅ |
| `REDIS_URL` | — | ✅ | ✅ |
| `GCP_PROJECT_ID` | — | ✅ | ✅ |
| `GCS_BUCKET_NAME` | — | ✅ | ✅ |
| `GOOGLE_APPLICATION_CREDENTIALS` | — | ✅ | ✅ |
| `CELERY_BROKER_URL` | — | — | ✅ |
| `CELERY_RESULT_BACKEND` | — | — | ✅ |
| `RESEND_API_KEY` | — | ✅ | ✅ |
| `EMAIL_FROM` | — | ✅ | ✅ |
| `SET_SESSION_COOKIE` | — | — | ✅ |
| `CRON_SECRET` | — | ✅ | — |
| `PLAYWRIGHT_HEADLESS` | — | — | ✅ |

---

## 🐳 Local Development

```bash
# 1. Start Redis only (Supabase ใช้ cloud)
docker-compose up -d redis

# 2. Frontend
cd frontend && npm install && npm run dev    # http://localhost:3000

# 3. Backend
cd backend && go mod tidy && go run main.go  # http://localhost:8080

# 4. Python worker
cd workers
pip install -r requirements.txt
playwright install chromium
celery -A main worker --loglevel=info --concurrency=5
```

**docker-compose.yml:**
```yaml
version: '3.8'
services:
  redis:
    image: redis:7
    ports: ["6379:6379"]
```

---

## ☁️ Infrastructure

### GCP Services

| Service | Purpose |
|---|---|
| **Cloud Run** | Frontend, Backend API, Python Worker |
| **Memorystore (Redis)** | Job progress + real-time state |
| **Cloud Storage (GCS)** | Excel input/output (latest only) |
| **Secret Manager** | Keys, cookies, secrets ทั้งหมด |
| **Cloud Build** | CI/CD |
| **Artifact Registry** | Docker images |

### GCS Structure (ไม่มี archive)
```
gs://thai-stock-research-files/
├── input/
│   ├── 4q25_latest.xlsx      ← ไฟล์ที่ upload ล่าสุด (overwrite)
│   └── invx_latest.xlsx
└── latest/
    ├── 4q25_updated.xlsx     ← output ล่าสุด (overwrite ทุกเดือน)
    └── invx_updated.xlsx
```

### Supabase
- Auth, PostgreSQL, pg_cron
- Region: `ap-southeast-1` (Singapore)
- pg_cron ต้อง enable ใน Supabase Dashboard → Database → Extensions

---

## ⚡ Performance Targets

| Metric | Target |
|---|---|
| Scrape per ticker (SET) | < 3 วินาที |
| Scrape per ticker (Settrade) | < 5 วินาที |
| Full 4Q25 run (909 tickers) | < 60 นาที |
| Full INVX run (50 tickers) | < 10 นาที |
| Concurrent scrapers | 5 (ห้ามเกิน) |
| Cookie refresh | ทุก 30 นาที |
| Email หลัง job เสร็จ | < 2 นาที |

---

## 🚨 Known Constraints

1. **SET.or.th** ต้อง visit homepage ก่อนเพื่อรับ cookie ถึงจะเรียก API ได้
2. **Settrade** เป็น SPA — ต้องใช้ Playwright เท่านั้น ใช้ httpx ไม่ได้
3. **JU/JV** อาจมีค่า preliminary อยู่แล้ว — overwrite เฉพาะ Audited F45
4. **Stock list เปลี่ยนได้** — ดึงจาก `ticker_config` เสมอ ห้าม hardcode
5. **Rate limit** — delay 1–2 วินาที + randomize user-agent
6. **pg_cron** ต้อง enable extension ใน Supabase dashboard ก่อน
7. **Resend** ต้อง verify domain DNS ก่อนส่ง email จาก custom domain ได้