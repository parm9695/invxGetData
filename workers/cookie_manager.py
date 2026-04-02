"""
cookie_manager.py — Auto-refresh SET session cookies
TTL: 5 minutes (production verified)
"""
import asyncio
import time
import httpx

SET_NEWS_URL = "https://www.set.or.th/th/market/news-and-alert/news"
COOKIE_TTL = 5 * 60  # 5 minutes

_cached_cookies: str | None = None
_cookie_expiry: float = 0
_cookie_lock: asyncio.Lock | None = None
_cookie_lock_loop: asyncio.AbstractEventLoop | None = None

HEADERS = {
    "User-Agent": (
        "Mozilla/5.0 (Windows NT 10.0; Win64; x64) "
        "AppleWebKit/537.36 (KHTML, like Gecko) "
        "Chrome/131.0.0.0 Safari/537.36"
    ),
    "Accept": "text/html,application/xhtml+xml",
    "Accept-Language": "th-TH,th;q=0.9,en;q=0.8",
}


def _get_cookie_lock() -> asyncio.Lock:
    global _cookie_lock, _cookie_lock_loop

    loop = asyncio.get_running_loop()
    if _cookie_lock is None or _cookie_lock_loop is not loop:
        _cookie_lock = asyncio.Lock()
        _cookie_lock_loop = loop

    return _cookie_lock


async def get_set_cookies() -> str:
    global _cached_cookies, _cookie_expiry

    if _cached_cookies and time.time() < _cookie_expiry:
        return _cached_cookies

    async with _get_cookie_lock():
        if _cached_cookies and time.time() < _cookie_expiry:
            return _cached_cookies

        async with httpx.AsyncClient() as client:
            r = await client.get(
                SET_NEWS_URL,
                headers=HEADERS,
                timeout=15,
                follow_redirects=True,
            )

        _cached_cookies = "; ".join(f"{k}={v}" for k, v in r.cookies.items())
        _cookie_expiry = time.time() + COOKIE_TTL
        return _cached_cookies


def invalidate_cookies():
    global _cached_cookies, _cookie_expiry
    _cached_cookies = None
    _cookie_expiry = 0
