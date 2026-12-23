# سيميليتور نظام الأكاديمية

منصة تدريب تفاعلية: كل موضوع من دورة الـ System يتحول إلى سيميليتور تعليمي —
المتدرب يشاهد الشرح (ماوس يتحرك + تعليق صوتي)، ثم يطبّق نفس الخطوات بنفسه،
ويُحفظ تقدمه (شاهد الشرح / أتم التطبيق / عدد المحاولات والأخطاء).

> النسخة الحالية تحتوي **الموضوعات الـ25 الحقيقية** من دورة الـ System
> (153 خطوة) ومحرك السيميليتور الكامل: كروت موضوعات، شرح بماوس متحرك
> وصوت، اختبار تطبيقي على نفس الشاشات، وعلامة صح على الكارت المكتمل.

## الستاك

| الجزء | التقنية |
|---|---|
| Backend | Go 1.26 (`net/http`) |
| Frontend | React 19 + TypeScript + Vite 8 |
| Database | PostgreSQL 17 (`pgx/v5`) |
| API | HTTP + JSON |
| Authentication | Session Cookies (`HttpOnly`, `SameSite=Strict`) + scrypt |
| File Storage | Local filesystem (`/app/data/uploads`) |
| Deployment | Docker + Docker Compose (`compose.yaml` + `Dockerfile`) |
| Persistent Storage | Docker Volumes: `academy-postgres` لقاعدة البيانات، `academy-data` للملفات المرفوعة |

## التشغيل

المتطلبات: Docker مع Docker Compose.

```bash
# 1) (اختياري لكن مُوصى به) إعداد متغيرات البيئة
cp .env.example .env
# عدّل .env: غيّر ADMIN_PASSWORD وكلمة مرور قاعدة البيانات

# 2) البناء والتشغيل
docker compose up --build
```

ثم افتح المتصفح على: <http://localhost:8080>

بيانات الدخول الافتراضية (إن لم تعدّل `.env`):

- اسم المستخدم: `admin`
- كلمة المرور: `admin123`

> ⚠️ حساب المشرف يُنشأ من `ADMIN_USERNAME` / `ADMIN_PASSWORD` عند **أول تشغيل
> فقط**. تغيير القيم لاحقًا لا يغيّر كلمة المرور الحالية. غيّرها قبل أي
> استخدام حقيقي، ولا تستخدم الافتراضية خارج التجربة المحلية.

إيقاف:

```bash
docker compose down        # إيقاف مع الاحتفاظ بالبيانات
docker compose down -v     # إيقاف وحذف البيانات (قاعدة البيانات والملفات)
```

## ما الذي يعمل في هذه النسخة؟

- تسجيل دخول/خروج بجلسة (Cookie ‏`HttpOnly` + `SameSite=Strict`، وكلمات المرور
  مشفرة بـ scrypt، والجلسات مخزنة في قاعدة البيانات على شكل hash).
- حساب مشرف يُنشأ تلقائيًا من متغيرات البيئة عند أول تشغيل.
- جداول: `users`، `sessions`، `topics`، `steps`، `files`، `progress`
  (تقدم المتدرب لكل موضوع: شاهد الشرح، أتم التطبيق، المحاولات، الأخطاء،
  آخر خطوة).
- **25 موضوعًا حقيقيًا** (153 خطوة) تُبذر تلقائيًا عند كل تشغيل بشكل
  idempotent من `backend/seed/topics.json` (مستخرجة من النموذج المعتمد)،
  مجمّعة: الوردية والدخول، الصفحة الرئيسية، حركة البيع، الإرجاع.
- واجهة React عربية (RTL) مودرن تعليمية: هيرو بإحصائيات ونسبة إنجاز،
  بحث وفلاتر (الكل/المكتمل/غير المكتمل)، وكروت مدمجة شيك بأيقونة SVG
  وعنوان فقط، وعلامة صح متحركة على المكتمل، ولوجو درعه الحقيقي في
  الهيدر وشاشة الدخول والشاشات.
- محرك سيميليتور كامل (`frontend/src/components/SimulatorMount.tsx` +
  `frontend/src/simulator/screens.ts`): شرح بماوس متحرك وإبراز للهدف،
  ثم اختبار على نفس الشاشات بتحقق مرن (أي رقم وظيفي/كلمة مرور/مبلغ
  يعدي). شاشات السيستم داخل الشرح **بالنسخة الأصلية افتراضيًا** (بلاطات
  زرقاء مربعة وخلفية بيضاء زي سيستم الشركة)، وزر فوق يبدّل للنسخة
  المحسّنة الجلاسية، واختيار المستخدم يتحفظ في المتصفح.
- صوت الشرح: موضوع «فتح الوردية» له 8 كليبات AI Studio حقيقية مدمجة
  (`backend/seed/voice/`) تُنسخ عند التشغيل إلى مجلد الرفع وتُربط
  بخطواتها. باقي الموضوعات تستخدم صوت المتصفح مؤقتًا حتى تُسجَّل
  كليباتها — إضافتها إما برفعها عبر API الرفع وربطها بالخطوة، أو
  بوضعها في `backend/seed/voice/` وإضافتها إلى `seedVoiceClips` في
  `backend/seed.go`.
- رفع ملفات صوت/صور للموضوعات وخطواتها إلى `/app/data/uploads`
  (داخل volume ‏`academy-data`) وتقديمها للمستخدمين المسجلين.

## الـ API

كل المسارات تحت `/api` وتتطلب تسجيل الدخول ما عدا `health` و`login`.

| المسار | الوصف |
|---|---|
| `GET /api/health` | فحص سلامة الخدمة وقاعدة البيانات |
| `POST /api/auth/login` | تسجيل الدخول `{username, password}` |
| `POST /api/auth/logout` | تسجيل الخروج |
| `GET /api/auth/me` | المستخدم الحالي |
| `GET /api/topics` | الموضوعات المنشورة + تقدم المستخدم الحالي |
| `GET /api/topics/{id}` | موضوع + خطواته مرتبة + التقدم |
| `PATCH /api/topics/{id}/progress` | حفظ التقدم: `{watchedDemo, completedPractice, attemptsDelta, errorsDelta, lastStep}` (المحاولات/الأخطاء تُرسل كفروق وتتراكم) |
| `POST /api/topics` | (مشرف) إنشاء موضوع |
| `PUT /api/topics/{id}` | (مشرف) تعديل موضوع |
| `POST /api/topics/{id}/steps` | (مشرف) إضافة خطوة لموضوع |
| `POST /api/topics/{id}/uploads` | (مشرف) رفع ملف `multipart`: الحقول `file`، `kind=audio\|image`، و`stepId` اختياري لربط الملف بخطوة |
| `GET /api/files/{id}` | تنزيل/عرض ملف مرفوع (صوت أو صورة) |

مثال رفع تعليق صوتي لخطوة:

```bash
curl -b cookies.txt -X POST http://localhost:8080/api/topics/1/uploads \
  -F kind=audio -F stepId=1 -F file=@narration-step1.mp3
```

الامتدادات المسموحة: صوت `mp3/wav/ogg/m4a`، صور `png/jpg/jpeg/webp`،
والحد الأقصى 50MB للملف.

## بنية المشروع

```
project/
├── compose.yaml          # خدمتا app + postgres والـ volumes
├── Dockerfile            # بناء الفرونت + الباك إند في صورة واحدة
├── .env.example          # متغيرات البيئة
├── backend/              # Go 1.26
│   ├── main.go           # الإعدادات، التشغيل، تقديم الفرونت
│   ├── db.go             # الاتصال، إنشاء الجداول، بذر المشرف
│   ├── seed.go           # بذر الموضوعات الـ25 وخطواتها وكليبات الصوت
│   ├── seed/topics.json  # بيانات الموضوعات والخطوات
│   ├── seed/voice/       # كليبات صوت موضوع فتح الوردية (AI Studio)
│   ├── auth.go           # scrypt + جلسات الكوكيز
│   ├── handlers.go       # مسارات الـ API
│   └── auth_test.go
└── frontend/             # React 19 + TypeScript + Vite 8
    └── src/
        ├── App.tsx           # الهيرو والكروت والبحث والفلاتر
        ├── api.ts
        ├── assets/deraah-logo.webp
        ├── simulator/screens.ts   # محرك رسم شاشات السيستم
        └── components/
            ├── SimulatorMount.tsx # الشرح والاختبار وحفظ التقدم
            └── TopicIcon.tsx      # أيقونات SVG لكل موضوع
```

## التطوير المحلي (بدون Docker للتطبيق)

```bash
# قاعدة البيانات فقط
docker compose up postgres -d   # ملاحظة: المنفذ غير مكشوف افتراضيًا، فعّله في compose.yaml

# الباك إند
cd backend && DATABASE_URL=postgres://academy:academy@localhost:5432/academy?sslmode=disable \
  ADMIN_USERNAME=admin ADMIN_PASSWORD=admin123 UPLOAD_DIR=./uploads go run .

# الفرونت (يحوّل /api إلى localhost:8080)
cd frontend && npm install && npm run dev
```

## ملاحظات

- `COOKIE_SECURE=true` تُفعَّل فقط عند التشغيل خلف HTTPS.
- خطوات السيميليتور تحمل حقل `target` (JSON): `{scr, act, type, state}`
  — نوع الشاشة، العنصر المطلوب ضغطه/الكتابة فيه، قيمة مثال للشرح،
  وحالة الشاشة (بنود الفاتورة، الأزرار، إلخ).
- تعديل محتوى موضوع: عدّل `backend/seed/topics.json` وأعد التشغيل؛
  الـ seed يحدّث الموضوعات والخطوات في مكانها دون مساس بتقدم المتدربين.
- لا توجد بعد شاشة إدارة لإنشاء حسابات المتدربين أو الموضوعات من الواجهة؛
  الإنشاء حاليًا عبر الـ API بحساب المشرف.
