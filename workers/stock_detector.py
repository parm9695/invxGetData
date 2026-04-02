"""
stock_detector.py — Extract stock tickers from Excel files
Detects file type (4q25 vs invx) and extracts tickers from col B.
"""
import os
import openpyxl


def is_stock_ticker(value) -> bool:
    if not isinstance(value, str):
        return False
    v = value.strip()
    if not v or " " in v or "&" in v:
        return False
    if len(v) < 2 or len(v) > 6:
        return False
    return v.isupper()


def is_ticker_data_row(row: tuple) -> bool:
    if not row:
        return False
    return row[0] not in (None, "")


def detect_file_type(filename: str) -> str | None:
    """
    คืนค่า '4q25' หรือ 'invx' หรือ None ถ้าไม่รู้จัก
    """
    name = filename.upper()
    if "4Q" in name or ("DATA" in name and "INVX" not in name):
        return "4q25"
    if "INVX" in name or "MONTHLY" in name or "REPORT" in name:
        return "invx"
    return None


def extract_tickers(xlsx_path: str, file_type: str) -> list[str]:
    """
    ดึง ticker จาก col B (index 1) เริ่มที่ row index 5 (Excel row 6)
    """
    wb = openpyxl.load_workbook(xlsx_path, read_only=True, data_only=True)

    if file_type == "4q25":
        sheet_name = "stock"
    elif file_type == "invx":
        sheet_name = "Report"
    else:
        wb.close()
        raise ValueError(f"Unknown file_type: {file_type}")

    ws = wb[sheet_name]
    tickers = []
    seen = set()

    for row_idx, row in enumerate(ws.iter_rows(min_row=1, values_only=True)):
        if row_idx < 5:  # skip header rows (index 0-4)
            continue
        if not is_ticker_data_row(row):
            continue
        if len(row) < 2:
            continue
        ticker = row[1]  # col B = index 1
        if is_stock_ticker(ticker):
            value = ticker.strip()
            if value in seen:
                continue
            seen.add(value)
            tickers.append(value)

    wb.close()
    return tickers


def detect_and_extract(xlsx_path: str) -> dict:
    """
    Detect file type แล้ว extract tickers ในครั้งเดียว
    คืนค่า: {"file_type": str, "tickers": list[str], "filename": str}
    """
    filename = os.path.basename(xlsx_path)
    file_type = detect_file_type(filename)
    if file_type is None:
        raise ValueError(f"Cannot determine file type from filename: {filename}")

    tickers = extract_tickers(xlsx_path, file_type)
    return {
        "file_type": file_type,
        "tickers": tickers,
        "filename": filename,
    }
