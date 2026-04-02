-- Normalize stock_cache so each ticker/file_type pair has a single row.
-- Run this once on existing Supabase projects before relying on composite upserts.

ALTER TABLE stock_cache ADD COLUMN IF NOT EXISTS id UUID DEFAULT gen_random_uuid();
UPDATE stock_cache SET id = gen_random_uuid() WHERE id IS NULL;

ALTER TABLE stock_cache ALTER COLUMN ticker SET NOT NULL;
ALTER TABLE stock_cache ALTER COLUMN file_type SET NOT NULL;
ALTER TABLE stock_cache ALTER COLUMN id SET NOT NULL;

WITH ranked AS (
  SELECT
    ctid,
    ROW_NUMBER() OVER (
      PARTITION BY ticker, file_type
      ORDER BY COALESCE(last_scraped_at, TIMESTAMPTZ 'epoch') DESC, ctid DESC
    ) AS row_num
  FROM stock_cache
)
DELETE FROM stock_cache sc
USING ranked r
WHERE sc.ctid = r.ctid
  AND r.row_num > 1;

ALTER TABLE stock_cache DROP CONSTRAINT IF EXISTS stock_cache_pkey;
ALTER TABLE stock_cache ADD CONSTRAINT stock_cache_pkey PRIMARY KEY (id);

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint
    WHERE conrelid = 'public.stock_cache'::regclass
      AND conname = 'stock_cache_ticker_file_type_key'
  ) THEN
    ALTER TABLE stock_cache
      ADD CONSTRAINT stock_cache_ticker_file_type_key UNIQUE (ticker, file_type);
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_stock_cache_file_type ON stock_cache(file_type);