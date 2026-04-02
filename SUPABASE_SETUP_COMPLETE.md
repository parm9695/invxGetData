# ✅ Supabase Schema Setup Complete

## Tables Created

### 1. `email_recipients`
```
id          UUID PRIMARY KEY (auto-generated)
email       TEXT (UNIQUE, indexed)
name        TEXT
active      BOOLEAN (default: true)
created_at  TIMESTAMPTZ (auto: NOW())
```
**Purpose:** Store email addresses for monthly report distribution

### 2. `ticker_config`
```
id          UUID PRIMARY KEY (auto-generated)
file_type   TEXT ('4q25' | 'invx')
ticker      TEXT (stock ticker)
source_file TEXT (filename uploaded)
added_at    TIMESTAMPTZ (auto: NOW())
UNIQUE(file_type, ticker)
```
**Purpose:** Store active ticker lists per file type (replaced on each new upload)

### 3. `stock_cache`
```
id              UUID PRIMARY KEY (auto-generated)
ticker          TEXT (stock symbol)
file_type       TEXT ('4q25' | 'invx')
profit_2025     NUMERIC (4Q25 only)
profit_2024     NUMERIC (4Q25 only)
tp_high         NUMERIC (INVX only)
tp_avg          NUMERIC (INVX only)
tp_low          NUMERIC (INVX only)
source_url      TEXT (news article URL)
last_scraped_at TIMESTAMPTZ
scrape_mode     TEXT ('manual' | 'auto')
status          TEXT ('pending' | 'found' | 'not_found' | 'error')
updated_at      TIMESTAMPTZ (auto: NOW())
UNIQUE(ticker, file_type)
```
**Purpose:** Cache latest scraped data for each ticker

### 4. `email_log`
```
id          UUID PRIMARY KEY (auto-generated)
job_id      TEXT (job identifier)
recipient   TEXT (email address)
subject     TEXT (email subject)
status      TEXT ('sent' | 'failed')
sent_at     TIMESTAMPTZ (auto: NOW())
error_msg   TEXT (error details if failed)
```
**Purpose:** Prevent duplicate emails and track delivery

---

## Extensions Enabled

✅ **pg_cron** — For scheduling monthly auto-run jobs

---

## Security Features

✅ **Row Level Security (RLS)** enabled on all tables
✅ **Indexes created** on frequently queried columns:
- `ticker_config.file_type`
- `ticker_config.ticker`
- `stock_cache.file_type`
- `email_log.job_id`
- `email_log.recipient`
- `email_recipients.email`

---

## 📋 Next Steps: Schedule pg_cron Job

To schedule the monthly auto-run, you need to:

1. **Get your backend URL** from Cloud Run deployment
   - Format: `https://backend-xyz.run.app`

2. **Get your CRON_SECRET** from `.env`

3. **Run in Supabase SQL Editor:**
   ```sql
   SELECT cron.schedule(
     'monthly-stock-update',
     '0 1 1 * *',
     $$SELECT net.http_post(
         url := 'https://[BACKEND_URL]/api/jobs/auto-run',
         headers := '{"Authorization": "Bearer [CRON_SECRET]"}'::jsonb
     )$$
   );
   ```

4. **Verify it's scheduled:**
   ```sql
   SELECT * FROM cron.job;
   ```

---

## 🔄 How the System Works

### Mode 1: Auto Monthly (pg_cron)
1. pg_cron fires on 1st of every month at 01:00 UTC
2. Calls `POST /api/jobs/auto-run` with `CRON_SECRET`
3. Backend fetches tickers from `ticker_config` (latest)
4. Python worker scrapes with 1-month search range
5. Updates `stock_cache` with results
6. Sends emails to `email_recipients` (active=true)
7. Logs to `email_log`

### Mode 2: Manual Upload (user triggered)
1. User uploads Excel → backend detects tickers
2. Saves to `ticker_config` (replaces old for that file_type)
3. User clicks "Confirm & Start"
4. Backend enqueues Celery task
5. Python worker scrapes with 3-month search range
6. Updates `stock_cache` + Excel
7. Sends emails immediately
8. Future auto-runs (Mode 1) use new ticker list

---

## Database Connection

From the code, Supabase is accessed via:
- **Frontend:** `SUPABASE_ANON_KEY` (RLS protected)
- **Backend/Workers:** `SUPABASE_SERVICE_ROLE_KEY` (bypasses RLS)

All three components are ready to use the database.
