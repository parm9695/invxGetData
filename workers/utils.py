"""Shared utilities for Thai Stock Research workers."""
import asyncio
import os
import random
import re

SCRAPER_DELAY = float(os.environ.get("SCRAPER_DELAY_SECONDS", "1.5"))

# ─── Date helpers ──────────────────────────────────────────────────────────────

def to_set_date_format(iso_date: str) -> str:
    """แปลง YYYY-MM-DD → DD/MM/YYYY สำหรับ SET API"""
    y, m, d = iso_date.split("-")
    return f"{d}/{m}/{y}"


# ─── Number parsing ────────────────────────────────────────────────────────────

def parse_thai_number(text: str) -> float | None:
    """
    แปลงตัวเลขไทยที่อาจมี comma, วงเล็บ (ขาดทุน)
    "(1,234,567)" → -1234567.0
    "1,234,567"   → 1234567.0
    """
    if not text:
        return None
    text = str(text).strip().replace(",", "")
    negative = text.startswith("(") and text.endswith(")")
    text = text.strip("()")
    try:
        val = float(text)
        return -val if negative else val
    except ValueError:
        return None


# ─── Buddhist Era conversion ──────────────────────────────────────────────────

CE_OFFSET = 543  # พ.ศ. - ค.ศ.


def be_to_ce(be_year: int) -> int:
    return be_year - CE_OFFSET


TARGET_BE_YEARS = [2568, 2567]
TARGET_CE_YEARS = ["2025", "2024"]


# ─── Rate limiting ─────────────────────────────────────────────────────────────

async def polite_delay():
    await asyncio.sleep(SCRAPER_DELAY + random.uniform(0, 0.5))


# ─── Validation ────────────────────────────────────────────────────────────────

def is_valid_profit(value) -> bool:
    """กำไรต้องเป็น numeric และอยู่ใน range −1,000,000 ถึง 1,000,000 Bt mn"""
    if value is None:
        return False
    try:
        v = float(value)
        return -1_000_000 <= v <= 1_000_000
    except (TypeError, ValueError):
        return False


def is_valid_price(value) -> bool:
    try:
        v = float(str(value).replace(",", ""))
        return 0.01 <= v <= 100_000
    except (TypeError, ValueError):
        return False
