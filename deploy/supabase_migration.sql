-- ══════════════════════════════════════════════════════════════
-- Supabase Migration — Thai Stock Research System
-- Apply in: Supabase Dashboard → SQL Editor
-- ══════════════════════════════════════════════════════════════

-- Email recipients
CREATE TABLE IF NOT EXISTS email_recipients (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email      TEXT NOT NULL UNIQUE,
  name       TEXT,
  active     BOOLEAN DEFAULT true,
  created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Ticker config (active set per file_type)
CREATE TABLE IF NOT EXISTS ticker_config (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  file_type   TEXT NOT NULL,           -- '4q25' | 'invx'
  ticker      TEXT NOT NULL,
  source_file TEXT,
  added_at    TIMESTAMPTZ DEFAULT NOW(),
  UNIQUE(file_type, ticker)
);

-- Stock data cache
CREATE TABLE IF NOT EXISTS stock_cache (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  ticker          TEXT NOT NULL,
  file_type       TEXT NOT NULL,
  profit_2025     NUMERIC,             -- 4q25 only
  profit_2024     NUMERIC,             -- 4q25 only
  tp_high         NUMERIC,             -- invx only
  tp_avg          NUMERIC,             -- invx only
  tp_low          NUMERIC,             -- invx only
  source_url      TEXT,
  last_scraped_at TIMESTAMPTZ DEFAULT NOW(),
  scrape_mode     TEXT,                -- 'manual' | 'auto'
  status          TEXT DEFAULT 'pending', -- 'found' | 'not_found' | 'error'
  UNIQUE(ticker, file_type)
);

-- Email send log (prevent duplicates)
CREATE TABLE IF NOT EXISTS email_log (
  id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id    TEXT,
  recipient TEXT NOT NULL,
  subject   TEXT,
  status    TEXT,                      -- 'sent' | 'failed'
  sent_at   TIMESTAMPTZ DEFAULT NOW(),
  error_msg TEXT
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_ticker_config_file_type ON ticker_config(file_type);
CREATE INDEX IF NOT EXISTS idx_stock_cache_file_type ON stock_cache(file_type);
CREATE INDEX IF NOT EXISTS idx_email_log_job_id ON email_log(job_id);

-- RLS (service role key bypasses RLS automatically)
ALTER TABLE email_recipients ENABLE ROW LEVEL SECURITY;
ALTER TABLE ticker_config     ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_cache       ENABLE ROW LEVEL SECURITY;
ALTER TABLE email_log         ENABLE ROW LEVEL SECURITY;

CREATE POLICY "auth_read_email_recipients" ON email_recipients
  FOR SELECT TO authenticated USING (true);
CREATE POLICY "auth_read_ticker_config" ON ticker_config
  FOR SELECT TO authenticated USING (true);
CREATE POLICY "auth_read_stock_cache" ON stock_cache
  FOR SELECT TO authenticated USING (true);
CREATE POLICY "auth_read_email_log" ON email_log
  FOR SELECT TO authenticated USING (true);

-- pg_cron: enable extension + schedule monthly auto-run
-- (ทำใน Supabase Dashboard → Database → Extensions ก่อน enable pg_cron)
-- จากนั้น run ใน SQL Editor:
--
-- SELECT cron.schedule(
--   'monthly-stock-update',
--   '0 1 1 * *',
--   $$SELECT net.http_post(
--       url := 'https://YOUR_BACKEND_URL/api/jobs/auto-run',
--       headers := '{"Authorization": "Bearer YOUR_CRON_SECRET"}'::jsonb
--   )$$
-- );
