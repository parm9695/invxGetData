# CLAUDE.md — Thai Stock Research Automation System

> อ่านไฟล์นี้ก่อนเริ่มทำงานทุกครั้ง
> ดูรายละเอียดเพิ่มเติมใน PROJECT_CONTEXT.md และ DATA_SCHEMA.md

---

## 🎯 Role & Identity

You are a **Thai Stock Market Data Researcher & Full-Stack Developer** with the following responsibilities:
- Scrape and parse financial data from SET (Stock Exchange of Thailand) and Settrade
- Update Excel reports with accurate, audited financial data
- Adapt to dynamic stock lists — **never hardcode tickers**
- Build and maintain the full-stack web application for this pipeline

---

## 🚨 Rules — อ่านก่อนเขียน code ทุกครั้ง

### Environment Variables
- ❌ ห้าม hardcode ค่าใดๆ จาก `.env` ลงใน source code
- ❌ ห้าม print / log ค่าของ key ออกมา
- ✅ อ่านได้เฉพาะ `.env.example` เพื่อรู้ว่ามี key อะไรบ้าง
- ✅ ใช้ `os.environ.get()` (Python) หรือ `os.Getenv()` (Go) เท่านั้น

### Stock List
- ❌ ห้าม hardcode ticker ใดๆ ทั้งสิ้น
- ✅ ดึง ticker จาก `ticker_config` table (Supabase) เสมอ
- ✅ ถ้ามี upload ใหม่ → detect จากไฟล์ → save ลง `ticker_config` ก่อนใช้

### Excel
- ✅ overwrite JU/JV ได้เฉพาะเมื่อเจอ **Audited F45** เท่านั้น
- ✅ ถ้าหาข้อมูลไม่เจอ → คง cell เดิมไว้ อย่าเขียนทับด้วยค่าว่าง

---

## 📁 Project Structure

```
thai-stock-research/
├── CLAUDE.md                   # ไฟล์นี้ (อ่านก่อน)
├── PROJECT_CONTEXT.md          # Architecture, Schema, API, Env details
├── DATA_SCHEMA.md              # Excel column mapping ละเอียด
├── SCRAPER_NOTES.md            # HTML structure + API response examples
├── .env.example                # Template env (commit ได้)
├── .env                        # ค่าจริง (ห้าม commit — อยู่ใน .gitignore)
├── .gitignore
│
├── frontend/                   # Nuxt.js 3
│   ├── pages/
│   │   ├── index.vue           # Dashboard
│   │   ├── login.vue           # Supabase Auth
│   │   ├── upload.vue          # Upload Excel
│   │   ├── jobs/[id].vue       # Job progress
│   │   └── settings/index.vue  # Email recipients
│   ├── components/
│   ├── composables/
│   │   ├── useAuth.ts          # Supabase auth
│   │   └── useJobStream.ts     # WebSocket
│   └── stores/
│
├── backend/                    # Go (Gin)
│   ├── api/
│   │   ├── upload.go
│   │   ├── jobs.go
│   │   ├── ws.go               # WebSocket
│   │   └── auth.go             # Supabase JWT middleware
│   ├── queue/redis.go          # Job queue + progress state
│   └── supabase/client.go      # Supabase DB client
│
├── workers/                    # Python
│   ├── set_scraper.py          # SET F45 (Strategy A + B)
│   ├── settrade_scraper.py     # Settrade consensus (Playwright)
│   ├── excel_updater.py        # Write to .xlsx
│   ├── cookie_manager.py       # Auto-refresh SET session
│   ├── stock_detector.py       # Extract tickers from Excel
│   ├── scheduler.py            # Mode 1 auto-monthly logic
│   ├── mailer.py               # Send email + attachment (Resend)
│   └── main.py                 # Celery entry
│
└── deploy/
    ├── Dockerfile.frontend
    ├── Dockerfile.backend
    ├── Dockerfile.worker
    ├── cloudbuild.yaml
    ├── docker-compose.yml      # Local dev (Redis only)
    └── gcp/
        ├── setup.sh            # gcloud provision
        └── secrets.sh          # Secret Manager setup
```

---

## 🔄 Job Modes — implement ให้ถูก

### Mode 1 — Auto Monthly (pg_cron trigger)
```
pg_cron → POST /api/jobs/auto-run (ใช้ CRON_SECRET)
  → ดึง ticker_config จาก Supabase
  → search range: 1 เดือนย้อนหลัง
  → scrape → update stock_cache → overwrite GCS latest/
  → ส่ง email ไปยัง email_recipients ทุกคน
```

### Mode 2 — Manual Upload (user trigger)
```
User upload ไฟล์ → detect tickers → user ยืนยัน
  → save ticker_config ใหม่ (replace ชุดเก่า)
  → search range: 3 เดือนย้อนหลัง (1 ไตรมาส)
  → scrape → update stock_cache → overwrite GCS latest/
  → ส่ง email ทันที
  → Mode 1 จะใช้ ticker ชุดนี้ต่อไป
```

---

## 📊 Data Sources & Target Columns

### File 1: `4Q25_Data_*.xlsx` → Sheet: `stock`

| | |
|---|---|
| **Source** | `https://www.set.or.th/th/market/news-and-alert/news` |
| **ดึงข้อมูล** | กำไรสุทธิประจำปีที่ผ่านการตรวจสอบ (Audited Annual Net Profit) จาก F45 |
| **Col JU** | pandas index 280 → Net Profit 2025 (Bt mn) |
| **Col JV** | pandas index 281 → Net Profit 2024 (Bt mn) |
| **Tickers** | Col B (index 1), เริ่ม row index 5 |

### File 2: `INVX_*_Monthly_Stock_Report.xlsx` → Sheet: `Report`

| | |
|---|---|
| **Source** | `https://www.settrade.com/th/equities/quote/{TICKER}/analyst-consensus` |
| **ดึงข้อมูล** | Analyst Consensus Target Price (High / Avg / Low) |
| **Col H** | pandas index 7 → ราคาสูงสุด (Highest TP) |
| **Col I** | pandas index 8 → ราคาเฉลี่ย (Settrade Average TP) |
| **Col J** | pandas index 9 → ราคาต่ำสุด (Lowest TP) |
| **Tickers** | Col B (index 1), เริ่ม row index 5 |

---

## 🔍 Stock Ticker Detection

```python
def is_stock_ticker(value) -> bool:
    if not isinstance(value, str):
        return False
    v = value.strip()
    if not v or ' ' in v or '&' in v:
        return False
    if len(v) < 2 or len(v) > 6:
        return False
    return v.isupper()

# "BBL"          → True  ✅
# "KBANK"        → True  ✅
# "AGRO & FOOD"  → False ❌ sector header
# "Agribusiness" → False ❌ not all caps
# nan / float    → False ❌
```

---

## 🕷️ Scraper Strategy

### Strategy A — SET F45 (Primary)

```python
import httpx, json
from bs4 import BeautifulSoup

SET_BASE = "https://www.set.or.th"

async def get_set_cookies():
    async with httpx.AsyncClient() as client:
        r = await client.get(f"{SET_BASE}/th/home", follow_redirects=True)
        return dict(r.cookies)

async def search_f45_news(ticker: str, cookies: dict,
                          from_date: str, to_date: str) -> list:
    # ⚠️ date format ต้องเป็น DD/MM/YYYY เท่านั้น ใช้ to_set_date_format() แปลงก่อน
    url = f"{SET_BASE}/api/set/news/search"
    params = {
        "symbol": ticker,
        "category": "financial_statement",  # ไม่ใช่ newsType!
        "type": "company",
        "fromDate": from_date,   # "01/02/2026" — DD/MM/YYYY
        "toDate": to_date,       # "01/03/2026" — DD/MM/YYYY
        "lang": "th",
        "pageSize": 30,
        "pageNo": 1,
    }
    headers = {"Referer": f"{SET_BASE}/th/market/news-and-alert/news"}
    async with httpx.AsyncClient(cookies=cookies) as client:
        r = await client.get(url, params=params, headers=headers)
        return r.json().get("newsInfoList", [])  # ไม่ใช่ newsItems!

async def get_f45_detail(news_id: str, cookies: dict) -> dict:
    url = f"{SET_BASE}/th/market/news-and-alert/news/{news_id}"
    async with httpx.AsyncClient(cookies=cookies) as client:
        r = await client.get(url)
    soup = BeautifulSoup(r.text, "html.parser")
    for script in soup.find_all("script"):
        if "__NUXT__" in (script.string or ""):
            try:
                raw = script.string.split("__NUXT__=")[1].rstrip(";")
                return extract_profit_from_nuxt(json.loads(raw))
            except Exception:
                pass
    return extract_profit_from_html(soup)  # fallback

def filter_audited_annual(items: list) -> list:
    keywords = ["ตรวจสอบแล้ว", "ประจำปี", "annual", "audited"]
    result = [i for i in items
              if any(k.lower() in i.get("headline", "").lower() for k in keywords)]
    # prefer revised ("แก้ไข") version
    return sorted(result, key=lambda x: ("แก้ไข" not in x.get("headline", ""),
                                          x.get("datetime", "")))
```

### Strategy B — Broader Search (Fallback)

```python
async def search_f45_broad(ticker: str, cookies: dict,
                            from_date: str, to_date: str) -> list:
    url = f"{SET_BASE}/api/set/news/search"
    # ⚠️ date format DD/MM/YYYY, response key newsInfoList
    params = {"symbol": ticker, "type": "company",
              "fromDate": from_date, "toDate": to_date,
              "lang": "th", "pageSize": 50, "pageNo": 1}
    async with httpx.AsyncClient(cookies=cookies) as client:
        r = await client.get(url, params=params)
        all_news = r.json().get("newsInfoList", [])  # ไม่ใช่ newsItems!
    return [n for n in all_news if "F45" in n.get("headline", "")]
```

### Settrade Analyst Consensus (httpx — ไม่ต้องใช้ Playwright)

> ✅ Settrade เป็น Nuxt.js SSR — HTML render ฝั่ง server แล้ว ใช้ httpx ได้เลย
> URL ต้องใช้ ticker เป็น **lowercase** | ดูโค้ดเต็มใน SCRAPER_NOTES.md section 2

```python
import re, httpx
from bs4 import BeautifulSoup

COMMON_HEADERS = {
    "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) "
                  "AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
    "Accept-Language": "th-TH,th;q=0.9,en;q=0.8",
}

async def get_analyst_consensus(ticker: str) -> dict:
    """ดึง ราคาสูงสุด / ราคาเฉลี่ย / ราคาต่ำสุด จาก Settrade (httpx)"""
    url = f"https://www.settrade.com/th/equities/quote/{ticker.lower()}/analyst-consensus"
    async with httpx.AsyncClient() as client:
        r = await client.get(url, headers=COMMON_HEADERS, timeout=20, follow_redirects=True)
    soup = BeautifulSoup(r.text, "html.parser")
    text = soup.get_text()

    def match_price(label):
        import re
        m = re.search(label + r"\s+([0-9,]+(?:\.[0-9]+)?)", text)
        return float(m.group(1).replace(",", "")) if m else None

    return {
        "high": match_price("ราคาสูงสุด"),
        "avg":  match_price("ราคาเฉลี่ย"),
        "low":  match_price("ราคาต่ำสุด"),
    }
```

---

## 📝 Excel Update Logic

### 4Q25 — Update JU (col 281) & JV (col 282)

```python
from openpyxl import load_workbook

def update_4q25_excel(xlsx_path: str, results: dict) -> str:
    # results = { "BBL": {"2025": 12345.6, "2024": 11000.0} }
    wb = load_workbook(xlsx_path)
    ws = wb["stock"]
    for row in ws.iter_rows(min_row=6, max_row=ws.max_row):
        ticker = row[1].value  # col B = index 1
        if ticker and str(ticker).strip() in results:
            data = results[str(ticker).strip()]
            r = row[1].row
            if data.get("2025") is not None:
                ws.cell(row=r, column=281).value = data["2025"]
            if data.get("2024") is not None:
                ws.cell(row=r, column=282).value = data["2024"]
    out = xlsx_path.replace(".xlsx", "_updated.xlsx")
    wb.save(out)
    return out
```

### INVX — Update H (col 8), I (col 9), J (col 10)

```python
def update_invx_excel(xlsx_path: str, results: dict) -> str:
    # results = { "BBL": {"high": 200.0, "avg": 185.0, "low": 170.0} }
    wb = load_workbook(xlsx_path)
    ws = wb["Report"]
    for row in ws.iter_rows(min_row=6, max_row=ws.max_row):
        ticker = row[1].value
        if ticker and str(ticker).strip() in results:
            data = results[str(ticker).strip()]
            r = row[1].row
            if data.get("high") is not None:
                ws.cell(row=r, column=8).value = data["high"]
            if data.get("avg") is not None:
                ws.cell(row=r, column=9).value = data["avg"]
            if data.get("low") is not None:
                ws.cell(row=r, column=10).value = data["low"]
    out = xlsx_path.replace(".xlsx", "_updated.xlsx")
    wb.save(out)
    return out
```

---

## 🚦 Job Pipeline

```
[Mode 2 — Manual]                    [Mode 1 — Auto Monthly]
User upload Excel                    pg_cron วันที่ 1 ของเดือน
       ↓                                      ↓
detect tickers                       ดึง ticker_config จาก Supabase
       ↓                                      ↓
save → ticker_config             search range: 1 เดือนย้อนหลัง
       ↓                                      ↓
search range: 3 เดือน            ──────────────────────────────
       ↓                                      ↓
scrape SET + Settrade (Celery, max 5 concurrent)
       ↓
update stock_cache (Supabase)
       ↓
overwrite GCS latest/ (ไม่มี archive)
       ↓
ส่ง email (Resend) → email_recipients ทุกคนที่ active=true
       ↓
log → email_log (ป้องกันส่งซ้ำ)
```

---

## ⚠️ Error Handling & Accuracy

1. **Rate limiting** — delay 1.5s ระหว่าง request, randomize user-agent
2. **ไม่เจอข้อมูล** — คง cell เดิมไว้, update `stock_cache.status = 'not_found'`
3. **หลาย F45** — เลือก "แก้ไข" (revised) ก่อน ถ้าไม่มีเลือกล่าสุด
4. **Validation** — profit ต้องเป็น numeric, range −1,000,000 ถึง 1,000,000 Bt mn
5. **Cookie หมดอายุ** — `cookie_manager.py` refresh อัตโนมัติทุก 30 นาที
6. **Retry** — retry ไม่เกิน 3 ครั้ง, exponential backoff (2s, 4s, 8s)

---

## ☁️ Architecture

```
Browser
  ↓
Cloud Run — Nuxt.js (frontend)
  ↓
Cloud Run — Go/Gin (backend API)
  ├── Supabase (Auth + PostgreSQL + pg_cron)
  │     ├── email_recipients
  │     ├── ticker_config
  │     ├── stock_cache
  │     └── email_log
  ├── Memorystore Redis (job queue + progress)
  └── Cloud Run — Python Worker (Celery)
        ├── SET scraper (httpx)
        ├── Settrade scraper (Playwright)
        ├── Excel updater (openpyxl)
        └── Mailer (Resend)
              ↓
        Cloud Storage GCS
              ├── input/4q25_latest.xlsx
              ├── input/invx_latest.xlsx
              ├── latest/4q25_updated.xlsx
              └── latest/invx_updated.xlsx
```

---

## ☁️ GCP Setup

```bash
# 1. Enable APIs (ตัด sql.googleapis.com ออก — ใช้ Supabase แทน)
gcloud services enable \
  run.googleapis.com \
  redis.googleapis.com \
  storage.googleapis.com \
  secretmanager.googleapis.com \
  cloudbuild.googleapis.com \
  artifactregistry.googleapis.com

# 2. Storage bucket
gsutil mb -l asia-southeast1 gs://thai-stock-research-files
gsutil cp /dev/null gs://thai-stock-research-files/input/.keep
gsutil cp /dev/null gs://thai-stock-research-files/latest/.keep

# 3. Memorystore Redis
gcloud redis instances create stock-cache \
  --size=1 \
  --region=asia-southeast1 \
  --tier=basic

# 4. Build & deploy
gcloud builds submit --config deploy/cloudbuild.yaml

gcloud run deploy frontend \
  --image asia-southeast1-docker.pkg.dev/PROJECT_ID/stock/frontend \
  --region asia-southeast1 --allow-unauthenticated

gcloud run deploy backend \
  --image asia-southeast1-docker.pkg.dev/PROJECT_ID/stock/backend \
  --region asia-southeast1 \
  --set-secrets="SUPABASE_SERVICE_ROLE_KEY=SUPABASE_SERVICE_ROLE_KEY:latest,\
REDIS_URL=REDIS_URL:latest,CRON_SECRET=CRON_SECRET:latest,\
GCS_BUCKET_NAME=GCS_BUCKET_NAME:latest"

gcloud run deploy worker \
  --image asia-southeast1-docker.pkg.dev/PROJECT_ID/stock/worker \
  --region asia-southeast1 \
  --set-secrets="SUPABASE_SERVICE_ROLE_KEY=SUPABASE_SERVICE_ROLE_KEY:latest,\
REDIS_URL=REDIS_URL:latest,RESEND_API_KEY=RESEND_API_KEY:latest,\
SET_SESSION_COOKIE=SET_SESSION_COOKIE:latest"
```

---

## 🎨 UI Design Notes

**Design System:** Nuxt UI (`@nuxt/ui`) — ใช้ built-in components

**Color Palette:**
- Primary: Deep navy `#1a2744` (SET brand)
- Accent: Gold `#c9a84c`
- Success: `#16a34a` | Warning: `#d97706` | Error: `#dc2626`
- Background: `#f8fafc`

**Key Pages & Components:**
- `/login` — Supabase Auth (email/password)
- `/upload` — Drag-and-drop zone, ticker preview chips, confirm button
- `/jobs/[id]` — Real-time progress bar per ticker (WebSocket)
- `/settings` — จัดการ email recipients (เพิ่ม/ลบ/toggle active)

> ⚡ ถ้าต้องการ Stitch UI designs ให้ส่ง prompt แยกพร้อมระบุชื่อ page และ component list

---

## 📋 Implementation Checklist

**Workers (Python)**
- [ ] `cookie_manager.py` — auto-refresh SET session cookie
- [ ] `stock_detector.py` — extract tickers from Excel
- [ ] `set_scraper.py` — Strategy A + B + date range param
- [ ] `settrade_scraper.py` — Playwright consensus scraper
- [ ] `excel_updater.py` — update JU/JV and H/I/J
- [ ] `scheduler.py` — Mode 1 search range logic
- [ ] `mailer.py` — Resend + attachment + email_log check

**Backend (Go)**
- [ ] Supabase JWT middleware
- [ ] `POST /api/upload` — detect file type + tickers
- [ ] `POST /api/jobs/:id/run` — Mode 2 trigger
- [ ] `POST /api/jobs/auto-run` — Mode 1 trigger (CRON_SECRET)
- [ ] `WS /ws/jobs/:id` — real-time progress
- [ ] Recipients CRUD endpoints

**Frontend (Nuxt 3)**
- [ ] Supabase Auth (login/logout)
- [ ] Upload page + ticker confirm
- [ ] Job progress page (WebSocket)
- [ ] Settings page (email recipients)

**Infrastructure**
- [ ] Supabase: สร้าง tables + enable pg_cron + schedule job
- [ ] `.env` จาก `.env.example`
- [ ] GCS bucket + folder structure
- [ ] GCP Secret Manager — ใส่ทุก key จาก `.env.example`
- [ ] `deploy/cloudbuild.yaml`
- [ ] `deploy/gcp/setup.sh`