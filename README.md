# namecheap-domain-monitor

ระบบตรวจสอบโดเมนที่กำลังหมดอายุจาก Namecheap และแจ้งเตือนอัตโนมัติผ่าน Telegram

## Features

- ดึงรายการโดเมนที่หมดอายุแล้ว หรือกำลังจะหมดอายุ จาก Namecheap API
- คำนวณจำนวนวันที่เหลือก่อนหมดอายุ
- แจ้งเตือนผ่าน Telegram Bot อัตโนมัติ วันละ 2 รอบ (10:00, 18:00)
- รองรับโดเมนหลายรายการพร้อมกัน

## Tech Stack

- **Go** — ภาษาหลัก
- **Namecheap API** — ดึงข้อมูลโดเมน
- **Telegram Bot API** — ส่งการแจ้งเตือน
- **godotenv** — จัดการ environment variables

## Setup

### 1. Clone repo

```bash
git clone https://github.com/yourusername/namecheap-domain-monitor.git
cd namecheap-domain-monitor
```

### 2. ติดตั้ง dependencies

```bash
go mod tidy
```

### 3. ตั้งค่า environment

```bash
cp .env.example .env.development
```

แก้ค่าใน `.env.development`

```env
NAME=your_namecheap_username
API_KEY=your_namecheap_api_key
IP_NCP=your_whitelisted_ip
TOKEN_TELEGRAM=bot123456:ABC-xxx
CHAT_ID_DOMAIN=-1234567890
```

> **หมายเหตุ:** IP ที่ใช้ต้อง whitelist ใน Namecheap API Access ก่อน

### 4. รัน

```bash
go run .
```

## ตัวอย่างการแจ้งเตือน

```
🔔 โดเมนกำลังจะหมดอายุ

โดเมน example.com
วันที่สร้างโดเมน 01/01/2020
วันที่หมดอายุ 01/01/2025
เหลือเวลา 7 วัน

เตือน: กรุณาต่ออายุภายในระยะเวลาที่กำหนดเพื่อหลีกเลี่ยงการสูญหายของโดเมน!
```

## Environment Variables

| ตัวแปร | คำอธิบาย |
|---|---|
| `NAME` | Namecheap username |
| `API_KEY` | Namecheap API key |
| `IP_NCP` | IP ที่ whitelist ใน Namecheap |
| `TOKEN_TELEGRAM` | Telegram Bot token |
| `CHAT_ID_DOMAIN` | Telegram chat/group ID |

## License

MIT