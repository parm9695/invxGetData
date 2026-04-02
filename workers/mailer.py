"""
mailer.py — Send monthly Excel report via Resend
Checks email_log before sending to prevent duplicates.
"""
import os
import base64
import resend
from supabase import create_client, Client

SUPABASE_URL = os.environ.get("SUPABASE_URL", "")
SUPABASE_SERVICE_ROLE_KEY = os.environ.get("SUPABASE_SERVICE_ROLE_KEY", "")
RESEND_API_KEY = os.environ.get("RESEND_API_KEY", "")
EMAIL_FROM = os.environ.get("EMAIL_FROM", "")

resend.api_key = RESEND_API_KEY


def _get_supabase() -> Client:
    return create_client(SUPABASE_URL, SUPABASE_SERVICE_ROLE_KEY)


def _get_active_recipients(sb: Client) -> list[dict]:
    resp = sb.table("email_recipients").select("*").eq("active", True).execute()
    return resp.data or []


def _already_sent(sb: Client, job_id: str, recipient: str) -> bool:
    resp = (
        sb.table("email_log")
        .select("id")
        .eq("job_id", job_id)
        .eq("recipient", recipient)
        .eq("status", "sent")
        .execute()
    )
    return bool(resp.data)


def _log_email(sb: Client, job_id: str, recipient: str, subject: str, status: str, error_msg: str = None):
    sb.table("email_log").insert({
        "job_id": job_id,
        "recipient": recipient,
        "subject": subject,
        "status": status,
        "error_msg": error_msg,
    }).execute()


def send_report(
    job_id: str,
    file_type: str,
    xlsx_path: str,
) -> dict:
    """
    ส่ง Excel report ไปยัง active recipients
    ป้องกันส่งซ้ำด้วย email_log
    คืนค่า: {"sent": int, "skipped": int, "failed": int}
    """
    sb = _get_supabase()
    recipients = _get_active_recipients(sb)

    subject = f"Thai Stock Research Report — {file_type.upper()}"
    sent = skipped = failed = 0

    with open(xlsx_path, "rb") as f:
        content_bytes = f.read()
    content_b64 = base64.b64encode(content_bytes).decode()
    filename = os.path.basename(xlsx_path)

    for r in recipients:
        email = r["email"]

        if _already_sent(sb, job_id, email):
            skipped += 1
            continue

        try:
            resend.Emails.send({
                "from": EMAIL_FROM,
                "to": [email],
                "subject": subject,
                "html": f"<p>กรุณาดูไฟล์ Excel ที่แนบมาด้วย</p>",
                "attachments": [
                    {
                        "filename": filename,
                        "content": content_b64,
                    }
                ],
            })
            _log_email(sb, job_id, email, subject, "sent")
            sent += 1
        except Exception as e:
            _log_email(sb, job_id, email, subject, "failed", str(e))
            failed += 1

    return {"sent": sent, "skipped": skipped, "failed": failed}
