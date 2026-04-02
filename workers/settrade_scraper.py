"""
settrade_scraper.py — Settrade Analyst Consensus scraper
Uses httpx (SSR page) — no Playwright needed.
Methods: __NUXT__ → Thai text regex → analyst table
"""
import re
import json
import asyncio
import httpx
from bs4 import BeautifulSoup

from utils import parse_thai_number, is_valid_price, polite_delay

SETTRADE_BASE = "https://www.settrade.com"
MAX_RETRIES = 3

COMMON_HEADERS = {
    "User-Agent": (
        "Mozilla/5.0 (Windows NT 10.0; Win64; x64) "
        "AppleWebKit/537.36 (KHTML, like Gecko) "
        "Chrome/131.0.0.0 Safari/537.36"
    ),
    "Accept-Language": "th-TH,th;q=0.9,en;q=0.8",
    "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
}


# ─── Extraction methods ────────────────────────────────────────────────────────

def _extract_from_nuxt(html: str) -> dict | None:
    nuxt_match = re.search(
        r"window\.__NUXT__\s*=\s*({.+?});\s*</script>",
        html,
        re.DOTALL,
    )
    if not nuxt_match:
        return None
    try:
        data = json.loads(nuxt_match.group(1))
        for item in data.get("data") or []:
            if not isinstance(item, dict):
                continue
            ac = item.get("analystConsensus") or item
            high = ac.get("targetPriceHigh")
            avg = ac.get("targetPriceAvg") or ac.get("targetPriceAverage")
            low = ac.get("targetPriceLow")
            if any(x is not None for x in [high, avg, low]):
                return {
                    "high": float(high) if high is not None else None,
                    "avg": float(avg) if avg is not None else None,
                    "low": float(low) if low is not None else None,
                }
    except Exception:
        pass
    return None


def _extract_from_text(html: str) -> dict:
    soup = BeautifulSoup(html, "html.parser")
    text = soup.get_text()

    def match_price(label: str) -> float | None:
        m = re.search(rf"{label}\s+([0-9,]+(?:\.[0-9]+)?)", text)
        if not m:
            return None
        v = parse_thai_number(m.group(1))
        return v if v is not None and is_valid_price(v) else None

    return {
        "high": match_price("ราคาสูงสุด"),
        "avg": match_price("ราคาเฉลี่ย"),
        "low": match_price("ราคาต่ำสุด"),
    }


def _extract_from_table(html: str) -> dict:
    soup = BeautifulSoup(html, "html.parser")
    prices = []

    for table in soup.find_all("table"):
        headers = [
            th.get_text(strip=True)
            for th in table.select("thead th, tr:first-child th")
        ]
        if any(h in ("นักวิเคราะห์", "Analyst", "สถาบัน") for h in headers):
            for row in table.select("tbody tr"):
                cells = row.find_all("td")
                if len(cells) >= 3:
                    price = parse_thai_number(cells[2].get_text(strip=True))
                    if price and is_valid_price(price):
                        prices.append(price)

    if len(prices) >= 2:
        return {
            "high": max(prices),
            "avg": round(sum(prices) / len(prices), 2),
            "low": min(prices),
        }
    return {"high": None, "avg": None, "low": None}


# ─── Main scraper ─────────────────────────────────────────────────────────────

async def scrape_settrade_consensus(ticker: str) -> dict:
    """
    ดึง high/avg/low target price จาก Settrade analyst consensus
    คืนค่า: {"high": float|None, "avg": float|None, "low": float|None, "status": str}
    """
    url = f"{SETTRADE_BASE}/th/equities/quote/{ticker.lower()}/analyst-consensus"

    for attempt in range(MAX_RETRIES):
        try:
            async with httpx.AsyncClient() as client:
                r = await client.get(
                    url,
                    headers=COMMON_HEADERS,
                    timeout=20,
                    follow_redirects=True,
                )
            html = r.text

            # Method 1: __NUXT__
            result = _extract_from_nuxt(html)
            if result and any(v is not None for v in result.values()):
                await polite_delay()
                return {**result, "status": "found"}

            # Method 2: Thai text regex
            result = _extract_from_text(html)
            if any(v is not None for v in result.values()):
                await polite_delay()
                return {**result, "status": "found"}

            # Method 3: analyst table
            result = _extract_from_table(html)
            if any(v is not None for v in result.values()):
                await polite_delay()
                return {**result, "status": "found"}

            await polite_delay()
            return {"high": None, "avg": None, "low": None, "status": "not_found"}

        except Exception:
            if attempt < MAX_RETRIES - 1:
                await asyncio.sleep(2 ** attempt * 2)
            continue

    return {"high": None, "avg": None, "low": None, "status": "error"}
