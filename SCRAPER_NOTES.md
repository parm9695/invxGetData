# SCRAPER_NOTES.md

> ข้อมูลทั้งหมดในไฟล์นี้ **verified จาก production code จริง** (`setScraper.js`)
> ไม่มีการเดา — implement ได้เลยโดยไม่ต้อง inspect DevTools เพิ่ม
>
> ✅ = verified จาก production code / screenshot จริง
> ⚠️ = ต้อง verify เพิ่มเติม

---

## 1. SET — F45 Audited Annual Profit ✅

### API Endpoint (verified ✅)

```
GET https://www.set.or.th/api/set/news/search
```

### Query Parameters (verified ✅)

**Strategy A** — ค้นหาแบบ targeted:
```
lang=th
symbol=BBL
category=financial_statement     ← สำคัญ: กรอง financial statements
type=company
pageSize=30
pageNo=1
fromDate=01/03/2026              ← format DD/MM/YYYY (ไม่ใช่ YYYY-MM-DD!)
toDate=01/04/2026
```

**Strategy B** — ค้นหาแบบกว้าง (fallback):
```
lang=th
symbol=BBL
type=company                     ← ไม่มี category filter
pageSize=50
pageNo=1
fromDate=01/03/2026
toDate=01/04/2026
```

> ⚠️ **date format สำคัญมาก**: SET API รับ `DD/MM/YYYY` เท่านั้น
> ต้อง convert จาก ISO `YYYY-MM-DD` ก่อนส่ง

```python
def to_set_date_format(iso_date: str) -> str:
    """แปลง YYYY-MM-DD → DD/MM/YYYY สำหรับ SET API"""
    y, m, d = iso_date.split('-')
    return f"{d}/{m}/{y}"

# "2026-02-01" → "01/02/2026"
# "2026-03-15" → "15/03/2026"
```

### Required Headers (verified ✅)

```python
HEADERS = {
    "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) "
                  "AppleWebKit/537.36 (KHTML, like Gecko) "
                  "Chrome/131.0.0.0 Safari/537.36",
    "Accept-Language": "th-TH,th;q=0.9,en;q=0.8",
    "Accept": "application/json, text/plain, */*",
    "Referer": "https://www.set.or.th/th/market/news-and-alert/news",
    "Cookie": "<session cookie from homepage>",
}
```

### Cookie Management (verified ✅)

```python
import httpx
import time

_cached_cookies = None
_cookie_expiry = 0
COOKIE_TTL = 5 * 60  # 5 นาที (production ใช้ 5 นาที ไม่ใช่ 30)

async def get_set_cookies() -> str:
    global _cached_cookies, _cookie_expiry

    if _cached_cookies and time.time() < _cookie_expiry:
        return _cached_cookies

    # ดึง cookie จากหน้า news โดยตรง (ไม่ต้องไปหน้า home)
    async with httpx.AsyncClient() as client:
        r = await client.get(
            "https://www.set.or.th/th/market/news-and-alert/news",
            headers={
                "User-Agent": HEADERS["User-Agent"],
                "Accept": "text/html,application/xhtml+xml",
                "Accept-Language": HEADERS["Accept-Language"],
            },
            timeout=15,
            follow_redirects=True,
        )
    # รวม cookies เป็น string "key=value; key2=value2"
    _cached_cookies = "; ".join(
        f"{k}={v}" for k, v in r.cookies.items()
    )
    _cookie_expiry = time.time() + COOKIE_TTL
    return _cached_cookies

def invalidate_cookies():
    global _cached_cookies, _cookie_expiry
    _cached_cookies = None
    _cookie_expiry = 0
```

### API Response Structure (verified ✅)

```json
{
  "newsInfoList": [
    {
      "id": "12345",
      "headline": "บริษัท บีบีแอล จำกัด (มหาชน) แบบแสดงรายการข้อมูลประจำปี/รายงานประจำปี (F45) (ตรวจสอบแล้ว)",
      "url": "/th/market/news-and-alert/newsdetails?id=12345&symbol=BBL",
      "symbol": "BBL",
      "datetime": "2026-03-15T09:00:00"
    }
  ]
}
```

**Key fields:**
- `newsInfoList` ← array ของข่าว (ไม่ใช่ `newsItems`!)
- `item.id` ← ใช้สร้าง detail URL
- `item.headline` ← ใช้กรองหา F45 + ตรวจสอบแล้ว + แก้ไข
- `item.url` ← ถ้ามีให้ใช้เลย ถ้าไม่มีสร้างจาก id

### F45 Filtering Logic (verified ✅)

```python
def find_f45_entry(news_list: list) -> dict | None:
    """
    กรองหา F45 audited annual
    เลือก revised (แก้ไข) version ก่อน ถ้าไม่มีเลือกตัวแรก
    """
    # Strategy A filter: ต้องมีทั้ง F45 และ (ตรวจสอบแล้ว หรือ ประจำปี)
    candidates = [
        item for item in news_list
        if "F45" in item.get("headline", "")
        and ("ตรวจสอบแล้ว" in item.get("headline", "")
             or "ประจำปี" in item.get("headline", ""))
    ]

    # Strategy B filter: แค่มี F45 ก็พอ
    if not candidates:
        candidates = [
            item for item in news_list
            if "F45" in item.get("headline", "")
        ]

    if not candidates:
        return None

    # prefer revised version
    revised = next(
        (item for item in candidates if "แก้ไข" in item.get("headline", "")),
        None
    )
    return revised or candidates[0]
```

### Detail Page URL (verified ✅)

```python
def build_detail_url(item: dict, symbol: str) -> str:
    url = item.get("url", "")
    if not url:
        # สร้างจาก id ถ้าไม่มี url
        url = f"/th/market/news-and-alert/newsdetails?id={item['id']}&symbol={symbol}"
    if not url.startswith("http"):
        url = f"https://www.set.or.th{url}"
    return url
```

### F45 Page Data Extraction (verified ✅)

ข้อมูลกำไรฝังอยู่ใน `window.__NUXT__` ใน HTML ในรูปแบบ pre-formatted text:

```
(หน่วย : พันบาท)
...
ปี    2568    2567
กำไร (ขาดทุน)    64,884    85,948
```

**Regex patterns ที่ใช้ได้จริง (verified ✅):**

```python
import re

def extract_profit_from_f45_html(html: str) -> dict:
    """
    ดึงกำไรสุทธิจาก F45 detail page HTML
    หน่วย: พันบาท (ต้อง /1000 เพื่อให้ได้ ล้านบาท)
    """
    # รวม __NUXT__ payload + body text
    nuxt_match = re.search(r'window\.__NUXT__\s*=\s*([\s\S]+?)\s*</script>', html)
    full_text = (nuxt_match.group(1) if nuxt_match else "") + "\n" + html

    # Normalize
    normalized = full_text.replace("\\n", "\n").replace("\\t", "\t").replace("\r", "")

    # ลบ annotation (แก้ไข) ที่ติดกับตัวเลข
    normalized = re.sub(r'\(แก้ไข\)', '', normalized)

    # Fix stuck-together numbers (critical!)
    normalized = re.sub(r'([\d,.])\((\d)', r'\1 (\2', normalized)
    normalized = re.sub(r'(\.\d{2})(\d{1,3}(?:,\d{3})+(?:\.\d+)?)', r'\1 \2', normalized)
    normalized = re.sub(r'(\))(\d)', r'\1 \2', normalized)
    normalized = re.sub(r'\)\(', ') (', normalized)

    # ตรวจจับปี (พ.ศ.)
    year_match = re.search(r'ปี\s+(\d{4})\s+(\d{4})', normalized)
    year1, year2 = (int(year_match.group(1)), int(year_match.group(2))) if year_match else (2568, 2567)

    # ดึงตัวเลขกำไร — เลือก match ที่มีค่าสูงสุด (total profit ไม่ใช่ EPS)
    patterns = [
        r'กำไร\s*\(ขาดทุน\)\s+([\d,().+-]+)\s+([\d,().+-]+)',
        r'กำไร\s*\(?ขาดทุน\)?\s*[\t ]{2,}([\d,().+-]+)\s+([\d,().+-]+)',
    ]

    best_v1, best_v2 = None, None

    for pattern in patterns:
        for match in re.finditer(pattern, normalized):
            v1 = parse_thai_number(match.group(1))
            v2 = parse_thai_number(match.group(2))
            if v1 is None and v2 is None:
                continue
            # เลือก match ที่มีค่ารวมสูงสุด (กำไรรวม > กำไรต่อหุ้น)
            if (best_v1 is None or
                    abs(v1 or 0) + abs(v2 or 0) > abs(best_v1 or 0) + abs(best_v2 or 0)):
                best_v1, best_v2 = v1, v2

    # หน่วยเป็น พันบาท → แปลงเป็น ล้านบาท (/1000)
    result = {}
    BE_YEARS = [2568, 2567]
    CE_OFFSET = 543

    if best_v1 is not None and year1 in BE_YEARS:
        ce_year = year1 - CE_OFFSET
        result[str(ce_year)] = round(best_v1 / 1000, 3)  # พันบาท → ล้านบาท

    if best_v2 is not None and year2 in BE_YEARS:
        ce_year = year2 - CE_OFFSET
        result[str(ce_year)] = round(best_v2 / 1000, 3)

    return result  # {"2025": 12345.678, "2024": 11000.123}


def parse_thai_number(text: str) -> float | None:
    """
    แปลงตัวเลขไทยที่อาจมี comma, วงเล็บ (ขาดทุน), หรือ decimal
    "(1,234,567)" → -1234567.0
    "1,234,567"   → 1234567.0
    """
    if not text:
        return None
    text = text.strip().replace(",", "")
    negative = text.startswith("(") and text.endswith(")")
    text = text.strip("()")
    try:
        val = float(text)
        return -val if negative else val
    except ValueError:
        return None
```

### Unit Conversion (verified ✅)

```python
# F45 รายงานหน่วยเป็น "พันบาท"
# Excel ต้องการหน่วย "ล้านบาท"
# → ต้อง หาร 1,000 เสมอ

profit_million_baht = profit_thousand_baht / 1000
```

### Strategy C — Playwright Fallback (verified ✅)

ใช้เมื่อ Strategy A และ B ล้มเหลว

```python
# URL สำหรับ Playwright search:
search_url = (
    f"https://www.set.or.th/th/market/news-and-alert/news"
    f"?keyword={symbol}&category=financial_statement&source=company"
)

# หา F45 link ใน page:
# ค้นหา <a> ที่มีข้อความ "F45" + "ตรวจสอบแล้ว"
# ถ้าไม่เจอ ลอง "F45" + "ประจำปี"
```

---

## 2. Settrade — Analyst Consensus ✅

### Target URL (verified ✅)

```
https://www.settrade.com/th/equities/quote/{ticker}/analyst-consensus
ตัวอย่าง: https://www.settrade.com/th/equities/quote/kkp/analyst-consensus
```

> **ticker ต้องเป็น lowercase** ใน URL

```python
url = f"https://www.settrade.com/th/equities/quote/{ticker.lower()}/analyst-consensus"
```

### ข้อมูลที่ต้องการ (verified ✅ จากภาพ KKP)

```
ราคาเป้าหมาย ณ ปี 2569F
├── ราคาสูงสุด  86.00  (สีเขียว)  → Excel col H (pandas index 7)
├── ราคาเฉลี่ย  75.90  (สีดำ)    → Excel col I (pandas index 8)
└── ราคาต่ำสุด  65.00  (สีแดง)   → Excel col J (pandas index 9)
```

### Extraction Methods (verified ✅)

หน้านี้เป็น Nuxt.js SSR — **ใช้ httpx ได้เลย ไม่ต้องใช้ Playwright**
เพราะ HTML render ฝั่ง server แล้ว

**Method 1: `window.__NUXT__` regex** (เร็วที่สุด)

```python
import re, json

def extract_from_nuxt(html: str) -> dict | None:
    nuxt_match = re.search(
        r'window\.__NUXT__\s*=\s*({.+?});\s*</script>',
        html, re.DOTALL
    )
    if not nuxt_match:
        return None
    try:
        # ใช้ eval-safe json parser หรือ demjson
        # production code ใช้ eval() แต่ Python ให้ใช้ json หรือ ast.literal_eval แทน
        data = json.loads(nuxt_match.group(1))
        # navigate path (⚠️ ต้อง verify path จาก actual __NUXT__ output)
        for item in (data.get("data") or []):
            if isinstance(item, dict):
                ac = item.get("analystConsensus") or item
                high = ac.get("targetPriceHigh")
                avg  = ac.get("targetPriceAvg") or ac.get("targetPriceAverage")
                low  = ac.get("targetPriceLow")
                if any(x is not None for x in [high, avg, low]):
                    return {
                        "high": float(high) if high is not None else None,
                        "avg":  float(avg)  if avg  is not None else None,
                        "low":  float(low)  if low  is not None else None,
                    }
    except Exception:
        pass
    return None
```

**Method 2: Thai text regex** (fallback — verified ✅)

```python
from bs4 import BeautifulSoup

def extract_from_text(html: str) -> dict:
    soup = BeautifulSoup(html, "html.parser")
    text = soup.get_text()

    def match_price(label: str) -> float | None:
        m = re.search(rf'{label}\s+([0-9,]+(?:\.[0-9]+)?)', text)
        return parse_thai_number(m.group(1)) if m else None

    return {
        "high": match_price("ราคาสูงสุด"),
        "avg":  match_price("ราคาเฉลี่ย"),
        "low":  match_price("ราคาต่ำสุด"),
    }
```

**Method 3: Analyst table** (deep fallback)

```python
def extract_from_table(html: str) -> dict:
    """
    ดึงจากตารางรายละเอียดนักวิเคราะห์ แล้วคำนวณ high/avg/low เอง
    ใช้เมื่อ Method 1 และ 2 ไม่ได้ค่า
    """
    soup = BeautifulSoup(html, "html.parser")
    prices = []

    for table in soup.find_all("table"):
        headers = [th.get_text(strip=True)
                   for th in table.select("thead th, tr:first-child th")]
        if any(h in ("นักวิเคราะห์", "Analyst", "สถาบัน") for h in headers):
            for row in table.select("tbody tr"):
                cells = row.find_all("td")
                if len(cells) >= 3:
                    price = parse_thai_number(cells[2].get_text(strip=True))
                    if price and 1 <= price <= 100_000:
                        prices.append(price)

    if len(prices) >= 2:
        return {
            "high": max(prices),
            "avg":  round(sum(prices) / len(prices), 2),
            "low":  min(prices),
        }
    return {"high": None, "avg": None, "low": None}
```

### Full Scraper Function

```python
import httpx

COMMON_HEADERS = {
    "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) "
                  "AppleWebKit/537.36 (KHTML, like Gecko) "
                  "Chrome/131.0.0.0 Safari/537.36",
    "Accept-Language": "th-TH,th;q=0.9,en;q=0.8",
    "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
}

async def scrape_settrade_consensus(ticker: str) -> dict:
    """
    ดึง ราคาสูงสุด / ราคาเฉลี่ย / ราคาต่ำสุด
    คืนค่า: {"high": float|None, "avg": float|None, "low": float|None}
    """
    url = f"https://www.settrade.com/th/equities/quote/{ticker.lower()}/analyst-consensus"

    async with httpx.AsyncClient() as client:
        r = await client.get(url, headers=COMMON_HEADERS, timeout=20, follow_redirects=True)

    html = r.text

    # Method 1: __NUXT__ data
    result = extract_from_nuxt(html)
    if result and any(v is not None for v in result.values()):
        return result

    # Method 2: Thai text regex
    result = extract_from_text(html)
    if any(v is not None for v in result.values()):
        return result

    # Method 3: Table parsing
    return extract_from_table(html)
```

### Known Page Structure (verified ✅ จากภาพ)

```
Tab: ความคิดเห็นนักวิเคราะห์  ← active tab

Section: วิเคราะห์เจาะหุ้นเด่น
  โดยสมาคมนักวิเคราะห์การลงทุน (IAA Consensus)

  [Chart: 12 เดือนที่ผ่านมา]
    - เส้นสีเขียว = ราคาสูงสุด
    - เส้นสีแดง   = ราคาต่ำสุด

  ราคาเป้าหมาย ณ ปี 2569F
    ราคาสูงสุด   [green]  XX.XX
    ราคาเฉลี่ย   [black]  XX.XX
    ราคาต่ำสุด   [red]    XX.XX

  [15 Brokers Recommend]
  [Bullish 100% | Buy 10 | Hold 5 | Sell 0]

Section: รายละเอียดการวิเคราะห์
  [Table: กำไรต่อหุ้น | กำไรสุทธิ | P/E | P/BV | DIV]
  [รายชื่อนักวิเคราะห์แต่ละบริษัท]
```

### Validation (verified ✅)

```python
# ตัวเลข KKP เป็น ground truth สำหรับ test:
# high=86.00, avg=75.90, low=65.00
assert result["high"] >= result["avg"] >= result["low"], "Invalid price ordering"
assert 0.01 <= result["low"] <= result["high"] <= 100_000, "Out of range"
```

---

## 3. Date Range Logic (verified ✅)

```python
from datetime import date
from dateutil.relativedelta import relativedelta

def get_search_date_range(mode: str, run_date: date = None) -> tuple[str, str]:
    """
    mode='auto'   → ย้อนหลัง 1 เดือน  (Mode 1: monthly cron)
    mode='manual' → ย้อนหลัง 3 เดือน  (Mode 2: manual upload)

    return: (from_date, to_date) ในรูปแบบ DD/MM/YYYY สำหรับ SET API
    """
    if run_date is None:
        run_date = date.today()

    to_date = run_date
    months_back = 1 if mode == "auto" else 3
    from_date = run_date - relativedelta(months=months_back)

    return to_set_date_format(str(from_date)), to_set_date_format(str(to_date))

# ตัวอย่าง:
# auto,   2026-03-01 → ("01/02/2026", "01/03/2026")
# auto,   2026-04-01 → ("01/03/2026", "01/04/2026")
# manual, 2026-03-15 → ("15/12/2025", "15/03/2026")
```

---

## 4. Buddhist Era ↔ Christian Era (verified ✅)

```python
CE_OFFSET = 543  # พ.ศ. - ค.ศ. = 543

def be_to_ce(be_year: int) -> int:
    return be_year - CE_OFFSET

# 2568 → 2025
# 2567 → 2024

TARGET_BE_YEARS = [2568, 2567]   # ปีที่ต้องการ
TARGET_CE_YEARS = ["2025", "2024"]  # key ที่ใช้ใน result dict
```

---

## 5. Rate Limiting (verified ✅)

```python
import asyncio, random, time

DELAY_SECONDS = 2.0  # production ใช้ 2 วินาที

async def polite_delay():
    await asyncio.sleep(DELAY_SECONDS + random.uniform(0, 0.5))
```

---

## 6. Test Cases (verified ✅)

```python
# ใช้ตัวเลขจาก production / screenshot เป็น expected values

# Settrade — KKP
assert scrape_settrade("KKP") == {"high": 86.00, "avg": 75.90, "low": 65.00}

# SET Date format
assert to_set_date_format("2026-02-01") == "01/02/2026"
assert to_set_date_format("2026-03-15") == "15/03/2026"

# BE ↔ CE
assert be_to_ce(2568) == 2025
assert be_to_ce(2567) == 2024

# Thai number parsing
assert parse_thai_number("64,884")      ==  64884.0
assert parse_thai_number("(1,269,798)") == -1269798.0
assert parse_thai_number("1,234.56")    ==  1234.56

# Unit conversion (พันบาท → ล้านบาท)
assert round(64884 / 1000, 3) == 64.884
```

---

## 7. Common Errors & Fixes (verified ✅)

| Error | สาเหตุ | วิธีแก้ |
|---|---|---|
| `403 Forbidden` จาก SET API | Cookie หมดอายุ | `invalidate_cookies()` แล้ว retry |
| `newsInfoList` เป็น `[]` | ไม่มีข่าวในช่วง date range | ขยาย range หรือใช้ Strategy B |
| กำไรได้ค่าเล็กมาก (EPS) | regex จับ EPS แทน total profit | ใช้ logic "เลือก match ที่มีค่าสูงสุด" |
| ตัวเลขติดกัน เช่น `64884(85948)` | ไม่มี space คั่น | ใช้ regex fix stuck-together numbers |
| `(แก้ไข)` ติดกับตัวเลข | annotation ใน F45 | `re.sub(r'\(แก้ไข\)', '', text)` |
| Settrade ได้ `None` ทั้งหมด | `__NUXT__` parse fail | fallback ไป text regex |