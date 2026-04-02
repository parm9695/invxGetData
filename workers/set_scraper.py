"""
set_scraper.py — SET F45 Audited Annual Net Profit scraper
Strategy A (targeted) → Strategy B (broad) → Strategy C (Playwright fallback)
"""
import re
import asyncio
import httpx
from bs4 import BeautifulSoup

from cookie_manager import get_set_cookies, invalidate_cookies
from utils import to_set_date_format, parse_thai_number, be_to_ce, polite_delay, is_valid_profit

SET_BASE = "https://www.set.or.th"

_HEADERS_BASE = {
    "User-Agent": (
        "Mozilla/5.0 (Windows NT 10.0; Win64; x64) "
        "AppleWebKit/537.36 (KHTML, like Gecko) "
        "Chrome/131.0.0.0 Safari/537.36"
    ),
    "Accept-Language": "th-TH,th;q=0.9,en;q=0.8",
    "Accept": "application/json, text/plain, */*",
    "Referer": f"{SET_BASE}/th/market/news-and-alert/news",
}

MAX_RETRIES = 3


# ─── Search ───────────────────────────────────────────────────────────────────

async def _search_news(
    ticker: str,
    cookies: str,
    from_date: str,
    to_date: str,
    strategy: str = "A",
) -> list:
    """
    Strategy A: category=financial_statement (targeted)
    Strategy B: no category filter (broad, fallback)
    from_date / to_date must be DD/MM/YYYY
    """
    url = f"{SET_BASE}/api/set/news/search"
    params: dict = {
        "symbol": ticker,
        "type": "company",
        "lang": "th",
        "pageSize": 50 if strategy == "B" else 30,
        "pageNo": 1,
        "fromDate": from_date,
        "toDate": to_date,
    }
    if strategy == "A":
        params["category"] = "financial_statement"

    headers = {**_HEADERS_BASE, "Cookie": cookies}

    async with httpx.AsyncClient() as client:
        r = await client.get(url, params=params, headers=headers, timeout=15)

    if r.status_code == 403:
        raise PermissionError("403 — cookie expired")

    data = r.json()
    return data.get("newsInfoList", [])


def _find_f45_entry(news_list: list) -> dict | None:
    """
    กรองหา F45 audited annual
    Prefer revised (แก้ไข) version; otherwise take first candidate
    """
    # require F45 + (ตรวจสอบแล้ว | ประจำปี)
    candidates = [
        item for item in news_list
        if "F45" in item.get("headline", "")
        and (
            "ตรวจสอบแล้ว" in item.get("headline", "")
            or "ประจำปี" in item.get("headline", "")
        )
    ]

    # fallback: any F45
    if not candidates:
        candidates = [
            item for item in news_list
            if "F45" in item.get("headline", "")
        ]

    if not candidates:
        return None

    revised = next(
        (item for item in candidates if "แก้ไข" in item.get("headline", "")),
        None,
    )
    return revised or candidates[0]


def _build_detail_url(item: dict, symbol: str) -> str:
    url = item.get("url", "")
    if not url:
        url = f"/th/market/news-and-alert/newsdetails?id={item['id']}&symbol={symbol}"
    if not url.startswith("http"):
        url = f"{SET_BASE}{url}"
    return url


# ─── Detail page extraction ────────────────────────────────────────────────────

def extract_profit_from_f45_html(html: str) -> dict:
    """
    ดึงกำไรสุทธิจาก F45 HTML
    หน่วย: พันบาท → หาร 1000 → ล้านบาท
    คืนค่า: {"2025": float, "2024": float}
    """
    nuxt_match = re.search(r"window\.__NUXT__\s*=\s*([\s\S]+?)\s*</script>", html)
    full_text = (nuxt_match.group(1) if nuxt_match else "") + "\n" + html

    normalized = full_text.replace("\\n", "\n").replace("\\t", "\t").replace("\r", "")
    normalized = re.sub(r"\(แก้ไข\)", "", normalized)
    normalized = re.sub(r"([\d,.])\((\d)", r"\1 (\2", normalized)
    normalized = re.sub(r"(\.\d{2})(\d{1,3}(?:,\d{3})+(?:\.\d+)?)", r"\1 \2", normalized)
    normalized = re.sub(r"(\))(\d)", r"\1 \2", normalized)
    normalized = re.sub(r"\)\(", ") (", normalized)

    year_match = re.search(r"ปี\s+(\d{4})\s+(\d{4})", normalized)
    year1 = int(year_match.group(1)) if year_match else 2568
    year2 = int(year_match.group(2)) if year_match else 2567

    patterns = [
        r"กำไร\s*\(ขาดทุน\)\s+([\d,().+\-]+)\s+([\d,().+\-]+)",
        r"กำไร\s*\(?ขาดทุน\)?\s*[\t ]{2,}([\d,().+\-]+)\s+([\d,().+\-]+)",
    ]

    best_v1, best_v2 = None, None
    for pattern in patterns:
        for match in re.finditer(pattern, normalized):
            v1 = parse_thai_number(match.group(1))
            v2 = parse_thai_number(match.group(2))
            if v1 is None and v2 is None:
                continue
            if best_v1 is None or (
                abs(v1 or 0) + abs(v2 or 0) > abs(best_v1 or 0) + abs(best_v2 or 0)
            ):
                best_v1, best_v2 = v1, v2

    result = {}
    BE_YEARS = [2568, 2567]

    if best_v1 is not None and year1 in BE_YEARS:
        ce = str(be_to_ce(year1))
        val = round(best_v1 / 1000, 3)
        if is_valid_profit(val):
            result[ce] = val

    if best_v2 is not None and year2 in BE_YEARS:
        ce = str(be_to_ce(year2))
        val = round(best_v2 / 1000, 3)
        if is_valid_profit(val):
            result[ce] = val

    return result


async def _fetch_f45_detail(item: dict, symbol: str, cookies: str) -> dict:
    url = _build_detail_url(item, symbol)
    headers = {**_HEADERS_BASE, "Cookie": cookies, "Accept": "text/html,*/*"}
    async with httpx.AsyncClient() as client:
        r = await client.get(url, headers=headers, timeout=20, follow_redirects=True)
    return extract_profit_from_f45_html(r.text)


# ─── Main scraper ─────────────────────────────────────────────────────────────

async def scrape_set_f45(
    ticker: str,
    from_date: str,
    to_date: str,
) -> dict:
    """
    ดึงกำไรสุทธิ Audited Annual จาก SET F45
    from_date / to_date: DD/MM/YYYY
    คืนค่า: {"2025": float|None, "2024": float|None, "source_url": str|None}
    """
    for attempt in range(MAX_RETRIES):
        try:
            cookies = await get_set_cookies()

            # Strategy A
            news_list = await _search_news(ticker, cookies, from_date, to_date, strategy="A")
            entry = _find_f45_entry(news_list)

            # Strategy B fallback
            if not entry:
                news_list = await _search_news(ticker, cookies, from_date, to_date, strategy="B")
                entry = _find_f45_entry(news_list)

            if not entry:
                return {"2025": None, "2024": None, "source_url": None, "status": "not_found"}

            source_url = _build_detail_url(entry, ticker)
            profit_data = await _fetch_f45_detail(entry, ticker, cookies)
            await polite_delay()

            return {
                "2025": profit_data.get("2025"),
                "2024": profit_data.get("2024"),
                "source_url": source_url,
                "status": "found" if profit_data else "not_found",
            }

        except PermissionError:
            invalidate_cookies()
            if attempt < MAX_RETRIES - 1:
                await asyncio.sleep(2 ** attempt * 2)
            continue

        except Exception:
            if attempt < MAX_RETRIES - 1:
                await asyncio.sleep(2 ** attempt * 2)
            continue

    return {"2025": None, "2024": None, "source_url": None, "status": "error"}
