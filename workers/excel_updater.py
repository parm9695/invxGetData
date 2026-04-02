"""
excel_updater.py — Write scraping results into Excel files
Rules:
  - 4Q25: overwrite col JU (281) / JV (282) only when Audited F45 found
  - INVX: overwrite col H (8) / I (9) / J (10) with consensus prices
  - Never overwrite with None — keep existing cell value
"""
import os
import openpyxl


def update_4q25_excel(xlsx_path: str, results: dict) -> str:
    """
    results = { "BBL": {"2025": 12345.6, "2024": 11000.0} }
    Writes to col JU (column 281) and JV (column 282).
    Returns path to output file.
    """
    wb = openpyxl.load_workbook(xlsx_path)
    ws = wb["stock"]

    for row in ws.iter_rows(min_row=6, max_row=ws.max_row):
        ticker_cell = row[1]  # col B = index 1
        ticker = ticker_cell.value
        if not ticker or str(ticker).strip() not in results:
            continue

        data = results[str(ticker).strip()]
        r = ticker_cell.row

        if data.get("2025") is not None:
            ws.cell(row=r, column=281).value = data["2025"]
        if data.get("2024") is not None:
            ws.cell(row=r, column=282).value = data["2024"]

    out = xlsx_path.replace(".xlsx", "_updated.xlsx")
    wb.save(out)
    wb.close()
    return out


def update_invx_excel(xlsx_path: str, results: dict) -> str:
    """
    results = { "BBL": {"high": 200.0, "avg": 185.0, "low": 170.0} }
    Writes to col H (8), I (9), J (10).
    Returns path to output file.
    """
    wb = openpyxl.load_workbook(xlsx_path)
    ws = wb["Report"]

    for row in ws.iter_rows(min_row=6, max_row=ws.max_row):
        ticker_cell = row[1]
        ticker = ticker_cell.value
        if not ticker or str(ticker).strip() not in results:
            continue

        data = results[str(ticker).strip()]
        r = ticker_cell.row

        if data.get("high") is not None:
            ws.cell(row=r, column=8).value = data["high"]
        if data.get("avg") is not None:
            ws.cell(row=r, column=9).value = data["avg"]
        if data.get("low") is not None:
            ws.cell(row=r, column=10).value = data["low"]

    out = xlsx_path.replace(".xlsx", "_updated.xlsx")
    wb.save(out)
    wb.close()
    return out


def update_excel(xlsx_path: str, file_type: str, results: dict) -> str:
    if file_type == "4q25":
        return update_4q25_excel(xlsx_path, results)
    elif file_type == "invx":
        return update_invx_excel(xlsx_path, results)
    else:
        raise ValueError(f"Unknown file_type: {file_type}")
