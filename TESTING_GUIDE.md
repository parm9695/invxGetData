# Testing Guide — Thai Stock Research Upload Flow

## Quick Start

```bash
# Terminal 1: Backend
cd backend && go run main.go

# Terminal 2: Frontend
cd frontend && npm run dev

# Terminal 3: Redis
redis-server
```

Visit http://localhost:3000

---

## Upload Flow Test

### ✅ Happy Path: Upload Excel File

1. **Login**
   - Email: your_email@example.com
   - Password: your_password

2. **Go to Upload**
   - Click "Upload" in navbar OR http://localhost:3000/upload

3. **Upload File**
   - Drag & drop Excel file (4Q25_Data_*.xlsx or INVX_*_Monthly_Stock_Report.xlsx)
   - Wait for scan: "Scanning workbook structure..."

4. **Confirm & Start**
   - Review detected tickers
   - Click "Start Processing"
   - Redirects to job progress page

5. **Monitor Progress**
   - Progress bar updates in real-time
   - Status shows: Pending → Running → Complete
   - Connection: "Live Stream" (WebSocket active)

6. **Download Result**
   - When status = Complete
   - Click "Download Updated Excel"
   - File has updated data in columns JU/JV (4Q25) or H/I/J (INVX)

**Expected:** ✅ All steps complete without errors

---

## ❌ Error Scenarios

### Token Expired (401 Unauthorized)

**When:** User idle > 60 min, tries to upload

**Flow:**
1. Upload request fails with 401
2. Error message: "Your session has expired. Please login again."
3. Auto-redirect to /login after 2 seconds
4. User must re-authenticate

**To Test:**
```bash
# Send request with invalid token
curl -X POST http://localhost:8080/api/upload \
  -H "Authorization: Bearer invalid_token" \
  -F "file=@test.xlsx"

# Response: 401 Unauthorized
```

**Expected:** ✅ Error message shown + redirect to login

---

### Invalid File Format

**When:** Upload .txt, .pdf, or non-Excel file

**Expected:** ❌ Error "Only .xlsx files supported"

---

### No Tickers Detected

**When:** Excel file has no ticker column or empty

**Expected:** ✅ Upload succeeds with "0 tickers detected"
- Worker will attempt to detect tickers during processing
- Job still proceeds normally

---

### Network Disconnect

**When:** WiFi drops during upload

**Expected:** ❌ Error "Network error. Please try again."
- User can retry upload after reconnecting

---

## Recipients Management

**Steps:**
1. Click Settings → "Manage Recipients" OR http://localhost:3000/recipients
2. Enter email: analyst@company.com
3. Click "Add Recipient"
4. Shows success message + appears in table
5. Shows "Active" badge
6. Click "Remove" to delete

**Expected:**
- ✅ Recipients appear/disappear in real-time
- ✅ Database updates (check `email_recipients` table)
- ✅ Status shows Active/Inactive

---

## Database Verification

### Check User Created
```sql
SELECT id, email, username FROM users WHERE email = 'testuser@example.com';
```

### Check Auto-Added to Recipients
```sql
SELECT * FROM email_recipients WHERE email = 'testuser@example.com';
```

### Check Job Created
```sql
SELECT id, file_type, status, done, total FROM jobs 
WHERE user_id = 'YOUR_USER_ID' 
ORDER BY created_at DESC LIMIT 1;
```

### Check Job Progress Updated
```sql
SELECT * FROM jobs WHERE id = 'JOB_ID';
-- Should show incrementing 'done' count
```

---

## Debugging

### Backend Logs
```
[INFO] POST /api/upload → 200 OK
[INFO] Job enqueued: {jobId}
[INFO] WebSocket connected: /ws/jobs/{jobId}
```

### Frontend Console
```js
// Check auth session
const { data } = await supabase.auth.getSession()
console.log(data.session?.access_token)

// Check API connection
fetch('http://localhost:8080/api/health')
  .then(r => r.json())
  .then(console.log)
```

### Redis Queue
```bash
redis-cli
KEYS job:*
GET job:{jobId}:progress
```

---

## Common Issues & Fixes

| Issue | Solution |
|-------|----------|
| 401 Unauthorized | Clear localStorage + re-login |
| Cannot POST /api/upload (404) | Backend not running or wrong API_BASE in .env |
| Progress doesn't update | Redis not running (`redis-server`) |
| No tickers detected | Excel: Column B must have tickers, starting row 6, uppercase |
| WebSocket fails | Redis required for real-time updates |

---

## Performance Baseline

- File Upload: < 2 sec
- Ticker Detection: < 1 sec
- Job Start: < 500ms
- Progress Update: Real-time (1-2 sec per ticker)
- Dashboard Load: < 1 sec

---

## Test Checklist

- [ ] Backend running (http://localhost:8080/api/health)
- [ ] Frontend running (http://localhost:3000)
- [ ] Redis running (localhost:6379)
- [ ] Supabase connected
- [ ] Can signup new user
- [ ] Can login
- [ ] Can upload Excel file
- [ ] Job progress updates in real-time
- [ ] Can download result when done
- [ ] Token expiration redirects to login
- [ ] Recipients can be added/removed

**All green? You're ready to go! 🚀**

---

Last Updated: 2026-04-01
