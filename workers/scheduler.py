"""
scheduler.py — Date range logic for Mode 1 (auto) and Mode 2 (manual)
"""
from datetime import date
from dateutil.relativedelta import relativedelta

from utils import to_set_date_format


def get_search_date_range(mode: str, run_date: date = None) -> tuple[str, str]:
    """
    mode='auto'   → ย้อนหลัง 1 เดือน  (Mode 1: monthly pg_cron)
    mode='manual' → ย้อนหลัง 3 เดือน  (Mode 2: user upload)

    return: (from_date, to_date) in DD/MM/YYYY format for SET API

    Examples:
      auto,   2026-03-01 → ("01/02/2026", "01/03/2026")
      auto,   2026-04-01 → ("01/03/2026", "01/04/2026")
      manual, 2026-03-15 → ("15/12/2025", "15/03/2026")
    """
    if run_date is None:
        run_date = date.today()

    months_back = 1 if mode == "auto" else 3
    from_date = run_date - relativedelta(months=months_back)

    return to_set_date_format(str(from_date)), to_set_date_format(str(run_date))
