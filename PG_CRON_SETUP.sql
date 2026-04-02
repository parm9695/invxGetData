-- ⚠️ IMPORTANT: Before running this, replace [BACKEND_URL] and [CRON_SECRET] with real values

-- Schedule monthly auto-run job
-- Runs every 1st of month at 01:00 UTC
-- Use this command in Supabase SQL Editor after setting real values:

SELECT cron.schedule(
  'monthly-stock-update',
  '0 1 1 * *',
  $$SELECT net.http_post(
      url := 'https://[BACKEND_URL]/api/jobs/auto-run',
      headers := '{"Authorization": "Bearer [CRON_SECRET]"}'::jsonb
  )$$
);

-- ==========================================
-- To update the schedule with real values:
-- 1. Get your backend Cloud Run URL from GCP Console
-- 2. Get your CRON_SECRET from .env
-- 3. Replace [BACKEND_URL] and [CRON_SECRET] below
-- 4. Run in Supabase SQL Editor
-- ==========================================

-- Example (replace with your actual values):
/*
SELECT cron.schedule(
  'monthly-stock-update',
  '0 1 1 * *',
  $$SELECT net.http_post(
      url := 'https://backend-xyz.run.app/api/jobs/auto-run',
      headers := '{"Authorization": "Bearer abc123def456..."}'::jsonb
  )$$
);
*/

-- To check scheduled jobs:
-- SELECT * FROM cron.job;

-- To check recent runs and whether pg_cron actually fired:
-- SELECT jobid, status, return_message, start_time, end_time
-- FROM cron.job_run_details
-- ORDER BY start_time DESC
-- LIMIT 20;

-- To unschedule:
-- SELECT cron.unschedule('monthly-stock-update');
