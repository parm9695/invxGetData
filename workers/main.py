"""
main.py — Celery worker entry point
Tasks: scrape_ticker, run_job
"""
import os
import asyncio
import json
import shutil
import tempfile
from decimal import Decimal, InvalidOperation
from datetime import datetime, timezone
from pathlib import Path

from dotenv import load_dotenv

WORKERS_DIR = Path(__file__).resolve().parent
ROOT_DIR = WORKERS_DIR.parent

load_dotenv(ROOT_DIR / ".env", override=False)
load_dotenv(ROOT_DIR / "backend" / ".env", override=False)
load_dotenv(WORKERS_DIR / ".env", override=False)

from celery import Celery
from celery.utils.log import get_task_logger
from supabase import create_client

from set_scraper import scrape_set_f45
from settrade_scraper import scrape_settrade_consensus
from excel_updater import update_excel
from scheduler import get_search_date_range
from mailer import send_report
from utils import to_set_date_format

REDIS_URL = os.environ.get("REDIS_URL", "redis://localhost:6379/0")
CELERY_BROKER_URL = os.environ.get("CELERY_BROKER_URL", REDIS_URL)
CELERY_RESULT_BACKEND = os.environ.get("CELERY_RESULT_BACKEND", REDIS_URL)
SUPABASE_URL = os.environ.get("SUPABASE_URL", "")
SUPABASE_SERVICE_ROLE_KEY = os.environ.get("SUPABASE_SERVICE_ROLE_KEY", "")
GCS_BUCKET_NAME = os.environ.get("GCS_BUCKET_NAME", "")
MAX_CONCURRENT = int(os.environ.get("MAX_CONCURRENT_SCRAPERS", "5"))
LOCAL_STORAGE_DIR = Path(os.environ.get("LOCAL_STORAGE_DIR", ROOT_DIR / ".localdata"))

app = Celery("workers", broker=CELERY_BROKER_URL, backend=CELERY_RESULT_BACKEND)
app.conf.update(
    task_serializer="json",
    result_serializer="json",
    accept_content=["json"],
    timezone="Asia/Bangkok",
    enable_utc=True,
    worker_concurrency=MAX_CONCURRENT,
)

logger = get_task_logger(__name__)

STOCK_CACHE_SELECT_FIELDS = (
    "ticker,file_type,source_url,scrape_mode,status,profit_2025,profit_2024,tp_high,tp_avg,tp_low"
)
_STOCK_CACHE_SUPPORTS_COMPOSITE_UPSERT = True
_STOCK_CACHE_LEGACY_WARNING_EMITTED = False
_STOCK_CACHE_LEGACY_SKIP_WARNING_EMITTED = False


async def _scrape_single_ticker(file_type: str, ticker: str, from_date: str, to_date: str) -> dict:
    if file_type == "4q25":
        return await scrape_set_f45(ticker, from_date, to_date)
    return await scrape_settrade_consensus(ticker)


def _get_job_state(job_id: str) -> dict | None:
    r = _get_redis_client()
    data = r.get(f"job:{job_id}")
    if not data:
        return None
    try:
        return json.loads(data)
    except json.JSONDecodeError:
        return None


def _job_is_cancelled(job_id: str) -> bool:
    job = _get_job_state(job_id)
    return bool(job and job.get("status") == "cancelled")


def _resolve_job_search_range(job: dict | None, file_type: str, mode: str) -> tuple[str, str]:
    if file_type != "4q25":
        return "", ""

    search_from = job.get("search_from") if job else None
    search_to = job.get("search_to") if job else None
    if search_from and search_to:
        return to_set_date_format(search_from), to_set_date_format(search_to)

    return get_search_date_range(mode)


def _apply_output_filename(local_output: str, output_filename: str | None) -> str:
    if not output_filename:
        return local_output

    source = Path(local_output)
    destination = source.with_name(output_filename)
    if destination == source:
        return local_output

    if destination.exists():
        destination.unlink()

    shutil.move(str(source), destination)
    return str(destination)


async def _scrape_job_batch(
    job_id: str,
    sb,
    tickers: list[str],
    file_type: str,
    mode: str,
    from_date: str,
    to_date: str,
) -> tuple[dict, int, int, bool]:
    results: dict[str, dict] = {}
    done = 0
    errors = 0
    ticker_iter = iter(tickers)
    active_tasks: set[asyncio.Task[tuple[str, dict]]] = set()
    cancelled = False

    async def scrape_one(ticker: str) -> tuple[str, dict]:
        if await asyncio.to_thread(_job_is_cancelled, job_id):
            return ticker, {"status": "cancelled"}

        try:
            data = await _scrape_single_ticker(file_type, ticker, from_date, to_date)
        except asyncio.CancelledError:
            raise
        except Exception as exc:
            logger.error(f"[{job_id}] Error scraping {ticker}: {exc}")
            data = {"status": "error"}

        return ticker, data

    def launch_next_task() -> bool:
        try:
            ticker = next(ticker_iter)
        except StopIteration:
            return False

        active_tasks.add(asyncio.create_task(scrape_one(ticker)))
        return True

    async def cancel_active_tasks():
        if not active_tasks:
            return

        for task in active_tasks:
            task.cancel()

        await asyncio.gather(*active_tasks, return_exceptions=True)
        active_tasks.clear()

    for _ in range(min(MAX_CONCURRENT, len(tickers))):
        if not launch_next_task():
            break

    while active_tasks:
        if await asyncio.to_thread(_job_is_cancelled, job_id):
            cancelled = True
            await cancel_active_tasks()
            break

        completed, _ = await asyncio.wait(
            active_tasks,
            timeout=1,
            return_when=asyncio.FIRST_COMPLETED,
        )
        if not completed:
            continue

        for task in completed:
            active_tasks.discard(task)

            if task.cancelled():
                continue

            ticker, data = await task

            if data.get("status") == "cancelled":
                cancelled = True
                await cancel_active_tasks()
                break

            results[ticker] = data

            try:
                await asyncio.to_thread(_update_stock_cache, sb, ticker, file_type, data, mode)
            except Exception as exc:
                logger.error(f"[{job_id}] Error updating stock cache for {ticker}: {exc}")

            if data.get("status") == "found":
                done += 1
            else:
                errors += 1

            _update_job_progress(job_id, done, errors)

            if await asyncio.to_thread(_job_is_cancelled, job_id):
                cancelled = True
                await cancel_active_tasks()
                break

            launch_next_task()

        if cancelled:
            break

    return results, done, errors, cancelled


def _get_redis_client():
    import redis

    return redis.from_url(REDIS_URL)


def _persist_job_update(job_id: str, **changes):
    r = _get_redis_client()
    key = f"job:{job_id}"
    data = r.get(key)
    if not data:
        return

    job = json.loads(data)
    job.update(changes)
    ttl = r.ttl(key)
    r.setex(key, max(ttl, 60) if ttl and ttl > 0 else 86400, json.dumps(job))
    r.publish(f"job-progress:{job_id}", json.dumps(job))


def _get_supabase():
    return create_client(SUPABASE_URL, SUPABASE_SERVICE_ROLE_KEY)


def _get_gcs_client():
    from google.cloud import storage
    return storage.Client()


def _is_local_artifact(path: str) -> bool:
    return path.startswith("local://")


def _resolve_local_artifact(path: str) -> Path:
    relative = path.removeprefix("local://")
    return LOCAL_STORAGE_DIR / Path(relative)


def _download_from_gcs(bucket_name: str, gcs_path: str, local_path: str):
    if _is_local_artifact(gcs_path):
        source = _resolve_local_artifact(gcs_path)
        source.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source, local_path)
        return

    client = _get_gcs_client()
    bucket = client.bucket(bucket_name)
    blob = bucket.blob(gcs_path)
    blob.download_to_filename(local_path)


def _upload_to_gcs(bucket_name: str, gcs_path: str, local_path: str):
    if _is_local_artifact(gcs_path):
        destination = _resolve_local_artifact(gcs_path)
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(local_path, destination)
        return

    client = _get_gcs_client()
    bucket = client.bucket(bucket_name)
    blob = bucket.blob(gcs_path)
    blob.upload_from_filename(local_path)


def _update_job_progress(job_id: str, done: int, errors: int, status: str = "running"):
    """Update job progress in Redis and push a realtime event for SSE clients."""
    _persist_job_update(job_id, done=done, errors=errors, status=status)


def _normalize_cache_value(value):
    if value is None:
        return None
    if isinstance(value, bool):
        return value
    try:
        return str(Decimal(str(value)).normalize())
    except (InvalidOperation, ValueError):
        return str(value)


def _stock_cache_error_text(exc: Exception) -> str:
    return str(getattr(exc, "message", exc)).lower()


def _is_missing_stock_cache_composite_constraint(exc: Exception) -> bool:
    text = _stock_cache_error_text(exc)
    return (
        "42p10" in text
        or "no unique or exclusion constraint matching the on conflict specification" in text
    )


def _is_duplicate_stock_cache_insert(exc: Exception) -> bool:
    text = _stock_cache_error_text(exc)
    return "23505" in text or "duplicate key" in text or "409" in text


def _warn_stock_cache_legacy_schema_once():
    global _STOCK_CACHE_LEGACY_WARNING_EMITTED
    if _STOCK_CACHE_LEGACY_WARNING_EMITTED:
        return

    logger.warning(
        "stock_cache is still using the legacy schema. Composite cache writes are disabled until "
        "deploy/stock_cache_dedupe_and_key_fix.sql is applied."
    )
    _STOCK_CACHE_LEGACY_WARNING_EMITTED = True


def _warn_stock_cache_legacy_skip_once(ticker: str, existing_file_type: str, next_file_type: str):
    global _STOCK_CACHE_LEGACY_SKIP_WARNING_EMITTED
    if _STOCK_CACHE_LEGACY_SKIP_WARNING_EMITTED:
        return

    logger.warning(
        "stock_cache legacy schema can only hold one row per ticker. Skipping cache writes when the "
        "existing row belongs to a different file_type until the migration is applied. "
        "example ticker=%s existing=%s requested=%s",
        ticker,
        existing_file_type,
        next_file_type,
    )
    _STOCK_CACHE_LEGACY_SKIP_WARNING_EMITTED = True


def _set_stock_cache_legacy_mode(exc: Exception) -> bool:
    global _STOCK_CACHE_SUPPORTS_COMPOSITE_UPSERT
    if not _is_missing_stock_cache_composite_constraint(exc):
        return False

    _STOCK_CACHE_SUPPORTS_COMPOSITE_UPSERT = False
    _warn_stock_cache_legacy_schema_once()
    return True


def _stock_cache_rows_match(existing: dict, candidate: dict) -> bool:
    compare_fields = (
        "ticker",
        "file_type",
        "source_url",
        "scrape_mode",
        "status",
        "profit_2025",
        "profit_2024",
        "tp_high",
        "tp_avg",
        "tp_low",
    )
    return all(
        _normalize_cache_value(existing.get(field)) == _normalize_cache_value(candidate.get(field))
        for field in compare_fields
    )


def _get_existing_stock_cache_row(sb, ticker: str, file_type: str) -> dict | None:
    response = (
        sb.table("stock_cache")
        .select(STOCK_CACHE_SELECT_FIELDS)
        .eq("ticker", ticker)
        .eq("file_type", file_type)
        .limit(1)
        .execute()
    )
    if not response.data:
        return None
    return response.data[0]


def _get_existing_stock_cache_row_by_ticker(sb, ticker: str) -> dict | None:
    response = (
        sb.table("stock_cache")
        .select(STOCK_CACHE_SELECT_FIELDS)
        .eq("ticker", ticker)
        .limit(1)
        .execute()
    )
    if not response.data:
        return None
    return response.data[0]


def _update_stock_cache_row_by_ticker(sb, row: dict):
    (
        sb.table("stock_cache")
        .update(row)
        .eq("ticker", row["ticker"])
        .execute()
    )


def _handle_legacy_stock_cache_collision(sb, row: dict, legacy_row: dict | None) -> bool:
    if not legacy_row:
        return False

    if legacy_row.get("file_type") == row["file_type"]:
        _update_stock_cache_row_by_ticker(sb, row)
        return True

    _warn_stock_cache_legacy_skip_once(
        row["ticker"],
        str(legacy_row.get("file_type") or "unknown"),
        row["file_type"],
    )
    return True


def _persist_stock_cache_row_legacy(sb, row: dict, existing: dict | None):
    if existing:
        (
            sb.table("stock_cache")
            .update(row)
            .eq("ticker", row["ticker"])
            .eq("file_type", row["file_type"])
            .execute()
        )
        return

    if _handle_legacy_stock_cache_collision(
        sb,
        row,
        _get_existing_stock_cache_row_by_ticker(sb, row["ticker"]),
    ):
        return

    try:
        sb.table("stock_cache").insert(row).execute()
    except Exception as exc:
        if _is_duplicate_stock_cache_insert(exc) and _handle_legacy_stock_cache_collision(
            sb,
            row,
            _get_existing_stock_cache_row_by_ticker(sb, row["ticker"]),
        ):
            return

        raise RuntimeError("failed to persist stock_cache row") from exc


def _persist_stock_cache_row(sb, row: dict):
    existing = _get_existing_stock_cache_row(sb, row["ticker"], row["file_type"])
    if existing and _stock_cache_rows_match(existing, row):
        logger.info(
            "stock_cache unchanged for %s/%s, skipping write",
            row["ticker"],
            row["file_type"],
        )
        return

    if _STOCK_CACHE_SUPPORTS_COMPOSITE_UPSERT:
        try:
            sb.table("stock_cache").upsert(
                row,
                on_conflict="ticker,file_type",
                ignore_duplicates=False,
            ).execute()
            return
        except Exception as exc:
            if not _set_stock_cache_legacy_mode(exc):
                logger.warning(
                    "stock_cache composite upsert failed for %s/%s, falling back to update/insert: %s",
                    row["ticker"],
                    row["file_type"],
                    exc,
                )

    _persist_stock_cache_row_legacy(sb, row, existing)


def _update_stock_cache(sb, ticker: str, file_type: str, data: dict, mode: str):
    row = {
        "ticker": ticker,
        "file_type": file_type,
        "source_url": data.get("source_url"),
        "scrape_mode": mode,
        "status": data.get("status", "not_found"),
        "last_scraped_at": datetime.now(timezone.utc).isoformat(),
    }
    if file_type == "4q25":
        row["profit_2025"] = data.get("2025")
        row["profit_2024"] = data.get("2024")
    elif file_type == "invx":
        row["tp_high"] = data.get("high")
        row["tp_avg"] = data.get("avg")
        row["tp_low"] = data.get("low")

    _persist_stock_cache_row(sb, row)


@app.task(bind=True, name="workers.run_job")
def run_job(self, job_id: str, file_type: str, mode: str, gcs_input_path: str):
    """
    Main Celery task — scrapes all tickers for a job and updates Excel.
    job_id: unique job ID (stored in Redis)
    file_type: '4q25' | 'invx'
    mode: 'manual' | 'auto'
    gcs_input_path: GCS path to input Excel file
    """
    local_input = None
    local_output = None

    try:
        sb = _get_supabase()
        job_state = _get_job_state(job_id) or {}

        if _job_is_cancelled(job_id):
            logger.info(f"[{job_id}] Job cancelled before start")
            _persist_job_update(job_id, status="cancelled")
            return

        # 1. Get tickers from ticker_config
        resp = sb.table("ticker_config").select("ticker").eq("file_type", file_type).execute()
        tickers = [row["ticker"] for row in (resp.data or [])]
        total = len(tickers)
        _persist_job_update(job_id, total=total, done=0, errors=0, status="running")

        if not tickers:
            logger.warning(f"[{job_id}] No tickers found for file_type={file_type}")
            _persist_job_update(job_id, total=0, done=0, errors=0, status="done")
            return

        if _job_is_cancelled(job_id):
            logger.info(f"[{job_id}] Job cancelled before scrape started")
            _persist_job_update(job_id, total=total, done=0, errors=0, status="cancelled")
            return

        # 2. Calculate date range
        from_date, to_date = _resolve_job_search_range(job_state, file_type, mode)

        # 3. Download input file from GCS
        with tempfile.NamedTemporaryFile(suffix=".xlsx", delete=False) as tmp:
            local_input = tmp.name
        _download_from_gcs(GCS_BUCKET_NAME, gcs_input_path, local_input)

        # 4. Scrape tickers concurrently within this job.
        results, done, errors, cancelled = asyncio.run(
            _scrape_job_batch(job_id, sb, tickers, file_type, mode, from_date, to_date)
        )
        if cancelled or _job_is_cancelled(job_id):
            logger.info(f"[{job_id}] Job cancelled during scrape: {done}/{total} completed")
            _persist_job_update(job_id, status="cancelled", done=done, errors=errors, total=total)
            return

        # 5. Update Excel
        local_output = update_excel(local_input, file_type, results)
        local_output = _apply_output_filename(local_output, job_state.get("output_filename"))

        # 6. Upload to GCS latest/
        gcs_output = f"latest/{file_type}_updated.xlsx"
        if _is_local_artifact(gcs_input_path):
            gcs_output = f"local://latest/{file_type}_updated.xlsx"
        _upload_to_gcs(GCS_BUCKET_NAME, gcs_output, local_output)

        # 7. Update job state
        _persist_job_update(
            job_id,
            gcs_output=gcs_output,
            status="done",
            done=done,
            errors=errors,
            total=total,
        )

        # 8. Send email
        send_report(job_id, file_type, local_output)
        logger.info(f"[{job_id}] Job complete: {done}/{total} tickers, {errors} errors")
    except Exception as e:
        logger.exception(f"[{job_id}] Job failed: {e}")
        _persist_job_update(job_id, status="error")
        raise
    finally:
        for path in [local_input, local_output]:
            if path and os.path.exists(path):
                try:
                    os.unlink(path)
                except Exception:
                    pass
