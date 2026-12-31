<div dir="rtl">

# پوشه‌ی deploy

هر چیزی که سرمیز را اجرا می‌کند، از محیط محلی تا `production`، در این پوشه و در Git است. اگر چیزی روی cluster هست و اینجا نیست، یعنی یک نفر دستی عوضش کرده و با استقرار بعدی گم می‌شود.

[صفحه‌ی اصلی](../README.md) | [فهرست مستندات](../docs/README.md)

## ۱. چه چیزی اینجاست

</div>

```text
deploy/
├── compose/   local infrastructure: PostgreSQL (3 databases and roles), Redis, NATS JetStream, S3-compatible object storage
├── helm/      the generic chart for Go services, values per service and environment, other charts and jobs
├── grafana/   dashboards as JSON
└── alerts/    Prometheus alert rules for Alertmanager
```

<div dir="rtl">

| پوشه | محتوا | کار | تحویل |
|---|---|---|---|
| <span dir="ltr">`compose/`</span> | محیط محلی با یک دستور، و <span dir="ltr">`.env.example`</span> فقط با نام متغیرها | `W1-PA-1` | [هفته‌ی ۱](../docs/handoffs/week-1/platform-ai.md) |
| <span dir="ltr">`helm/`</span> | chart عمومی سرویس‌های Go، valueهای `staging` و `production`، job migration از نوع pre-upgrade | `W1-PA-6` | [هفته‌ی ۱](../docs/handoffs/week-1/platform-ai.md) |
| <span dir="ltr">`helm/`</span> | bucketها و سیاست دسترسی object storage در `staging`، CDN | `W2-PA-2` | [هفته‌ی ۲](../docs/handoffs/week-2/platform-ai.md) |
| <span dir="ltr">`helm/`</span> | CronJob پشتیبان شبانه | `W4-PA-1` | [هفته‌ی ۴](../docs/handoffs/week-4/platform-ai.md) |
| <span dir="ltr">`helm/`</span> | NetworkPolicy، container غیر root، headerهای امنیتی | `W4-PA-2` | [هفته‌ی ۴](../docs/handoffs/week-4/platform-ai.md) |
| <span dir="ltr">`helm/`</span> | requests و limits، autoscaling، rollout بدون قطعی، استقرار `production` با تأیید دستی | `W5-PA-3` | [هفته‌ی ۵](../docs/handoffs/week-5/platform-ai.md) |
| <span dir="ltr">`grafana/`</span> | داشبوردهای overview، هر سرویس، کسب‌وکار و زیرساخت | `W3-PA-1` | [هفته‌ی ۳](../docs/handoffs/week-3/platform-ai.md) |
| <span dir="ltr">`alerts/`</span> | ده قاعده‌ی هشدار بخش ۱۲ مشخصات فنی | `W3-PA-2` | [هفته‌ی ۳](../docs/handoffs/week-3/platform-ai.md) |
| <span dir="ltr">`alerts/`</span> | هشدار شکست پشتیبان شبانه | `W4-PA-1` | [هفته‌ی ۴](../docs/handoffs/week-4/platform-ai.md) |

> [!NOTE]
> در طرح سه‌نفره ([سند تصمیم ۷](../docs/decisions/0007-three-person-team.md)) دیتابیس `ai` و Ollama لازم نیستند. برای محیط محلی، RustFS به‌عنوان object storage سازگار با S3 انتخاب و در `W1-PA-1` راه‌اندازی شده است. ستون «کار» بالا شناسه‌ی هر کار را دارد؛ صاحب و هفته‌ی اجرای هر کار در [تیم و تقسیم کار](../docs/team.md) است.

ساختار داخلی هر پوشه را همان کار تعیین می‌کند. در `W1-PA-6` تصمیم گرفته شد که سرویس `ai` (Python) و `web` (Nginx) هر کدام chart کوچک جدا دارند و chart عمومی فقط برای پنج سرویس Go است (بخش ۷). اینکه ابزارهای مشاهده‌پذیری با چه chartهایی نصب می‌شوند در `W3-PA-1` تصمیم گرفته و همین‌جا نوشته می‌شود.

## ۲. قواعد

1. **هیچ رازی اینجا نیست.** نه رمز، نه کلید، نه توکن، نه DSN بک‌اند، نه حتی «فقط برای `staging`». valueها فقط **نام** Kubernetes secret را می‌آورند. gitleaks روی هر PR این را می‌سنجد.
2. **یک chart عمومی برای سرویس‌های Go.** `gateway`، `identity`، `catalog`، `order` و `realtime` همه با یک chart مستقر می‌شوند و فقط valueهایشان فرق دارد. chart را برای یک سرویس کپی نکن؛ اگر چیزی کم است، به chart عمومی اضافه‌اش کن تا همه از آن استفاده کنند.
3. **valueها برای هر محیط.** هر سرویس برای `staging` و `production` valueهای جدا دارد: `helm/values/<service>/staging.yaml` و `helm/values/<service>/production.yaml` (قطعی‌شده در `W1-PA-6`، بخش ۷).
4. **tag image فقط git SHA.** CI آن را هنگام استقرار می‌گذارد. `latest` در هیچ فایلی نمی‌آید.
5. **migration قبل از کد.** هر سرویس دیتابیس‌دار یک job از نوع `pre-upgrade` دارد. migrationها expand-then-contract هستند تا `helm rollback` بی‌خطر باشد.
6. **داشبورد و هشدار فایل‌اند.** داشبوردی که فقط در رابط Grafana ساخته شده، با رفتن سرور می‌رود. بعد از ساختن در Grafana، JSON را export کن و PR بده.
7. **تغییر دستی روی cluster ممنوع.** `kubectl edit`، `kubectl apply` از روی لپ‌تاپ یا `helm upgrade` دستی در `production` نداریم، مگر در rollback طبق [فصل ۱۴](../docs/guide/14-ci-cd-and-version-control.md).
8. **`staging` و `production` هیچ داده و رازی را با هم شریک نیستند.**

## ۳. نشانی محیط‌ها

دامنه تصمیم باز ۱ مشخصات فنی است. بعد از قطعی شدنش، بخش پلتفرم در `W1-PA-6` این جدول را پر می‌کند:

| محیط | نشانی وب و API | WebSocket | Grafana و GlitchTip |
|---|---|---|---|
| `local` | `localhost`، پورت‌ها در `W1-PA-1` | در `W1-PA-1` | در `W1-PA-1` |
| `staging` | در `W1-PA-6` پر می‌شود | در `W1-PA-6` پر می‌شود | فقط برای تیم، روش دسترسی در `W1-PA-6` |
| `production` | در `W1-PA-6` پر می‌شود | در `W1-PA-6` پر می‌شود | فقط برای تیم، روش دسترسی در `W1-PA-6` |

دستورهای محیط محلی در `W1-PA-1` اینجا و در بخش «Commands» فایل [AGENTS.md](../AGENTS.md) ثبت شده‌اند.

## ۴. پیشنهاد یک تغییر زیرساخت

1. **issue باز کن.** بگو چه مشکلی را حل می‌کند و با یک مثال واقعی نشانش بده.
2. **ابزار یا سرویس تازه؟** اگر تغییر چیزی اضافه می‌کند که در [مشخصات فنی](../docs/SPEC.md) نیست (پایگاه‌داده، صف، exporter، سرویس بیرونی)، اول با منتور حرف بزن و یک [سند تصمیم](../docs/decisions/README.md) بنویس.
3. **شاخه بساز:** <span dir="ltr">`platform/<task-id>-<slug>`</span>.
4. **خروجی را نشان بده.** در توضیح PR، تفاوت خروجی `helm template` قبل و بعد را بگذار تا بازبین ببیند دقیقاً چه چیزی روی cluster عوض می‌شود.
5. **بازبینی بگیر.** دست‌کم یک نفر. تغییر در NetworkPolicy، ingress، رازها یا هر چیزی که به پرداخت و ورود مربوط است، منتور را هم می‌خواهد.
6. **merge کن و `staging` را ببین.** استقرار خودکار است. داشبورد سرویس و هشدارها را نگاه کن.
7. **`production` با انتشار بعدی.** با tag `vX.Y.Z` و تأیید دستی، نه جدا و نه دستی.

## ۵. بیشتر بخوان

- [فصل ۱۳: میزبانی و زیرساخت ابری](../docs/guide/13-hosting-and-cloud.md)
- [فصل ۱۴: CI/CD و کنترل نسخه](../docs/guide/14-ci-cd-and-version-control.md)
- [فصل ۱۵: لاگ و ردیابی خطا](../docs/guide/15-logs-and-error-tracking.md)
- [فصل ۱۶: مانیتورینگ و هشدار](../docs/guide/16-monitoring-and-alerts.md)
- [فصل ۲۱: پشتیبان‌گیری و بازیابی](../docs/guide/21-backup-and-recovery.md)
- [مشخصات فنی](../docs/SPEC.md): بخش‌های ۵، ۱۲، ۱۴، ۱۵ و ۱۷.



## ۶. محیط محلی (W1-PA-1)

### پیش‌نیازهای Windows

روش پیشنهادی در Windows 10/11، استفاده از WSL2 همراه با Docker Desktop است. Docker Desktop باید با WSL2 integration فعال و پشتیبانی از Linux containers تنظیم شده باشد. داخل توزیع Linux در WSL2 نیز باید Git، GNU Make، Bash و Docker CLI در دسترس باشند. دستورات زیر را از ترمینال WSL2 اجرا کنید، نه مستقیماً از PowerShell؛ زیرا `make setup` یک اسکریپت Bash را اجرا می‌کند.

روش جایگزین، استفاده از Git Bash به همراه GNU Make و Docker CLI نصب‌شده و قابل دسترس است. در این حالت نیز Docker باید بتواند به Docker Engine مربوط به Linux containers متصل شود.

### پیش‌نیازهای دسترسی به Docker Hub

اگر در کشوری هستید که Docker Hub را مسدود کرده یا با خطای `403 Forbidden` هنگام pull کردن image مواجه می‌شوید، باید یک registry mirror تنظیم کنید. این mirror ترافیک Docker Hub را از یک سرور میانی عبور می‌دهد.

**در Linux:**

فایل <span dir="ltr">`/etc/docker/daemon.json`</span> را باز کنید و آینه‌ای که برای شما کار می‌کند را اضافه کنید:

</div>

```json
{
  "registry-mirrors": ["https://your-mirror-url.com"]
}
```

<div dir="rtl">

سپس Docker را ری‌استارت کنید:

</div>

```bash
sudo systemctl restart docker
```

<div dir="rtl">

**در Docker Desktop (macOS یا Windows):**

به `Settings > Docker Engine` بروید و mirror را در بخش `registry-mirrors` اضافه کنید.

**یادداشت:** آینه‌های عمومی Docker Hub در ایران ممکن است همیشه در دسترس نباشند. اگر آینه‌ای کار نکرد، می‌توانید از VPN استفاده کنید یا از یک آینه شخصی روی سرور خودتان استفاده کنید.

### راه‌اندازی

از ریشه مخزن اجرا کنید:

</div>

```bash
make setup
make config
make up
make ps
```

<div dir="rtl">

`make setup` فایل محلی <span dir="ltr">`.env`</span> را فقط در صورت نبودن آن می‌سازد. این فایل شامل اعتبارنامه‌های محلی است و نباید commit شود.

برای توقف محیط از `make down`، مشاهده گزارش‌ها از `make logs` و بررسی جداسازی دسترسی دیتابیس‌ها از `make isolation` استفاده کنید.

### سرویس‌ها و پورت‌های پیش‌فرض

| سرویس | پورت میزبان | کاربرد |
|---|---:|---|
| PostgreSQL | 55432 | دیتابیس‌های `identity`، `catalog` و `orders` |
| Redis | 6379 | cache محلی |
| NATS | 4222 | پیام‌رسانی و JetStream |
| NATS monitoring | 8222 | مانیتورینگ NATS |
| RustFS S3 API | 9000 | ذخیره‌سازی سازگار با S3 |
| RustFS Console | 9001 | رابط مدیریتی RustFS |

پورت PostgreSQL به‌صورت پیش‌فرض 55432 است تا با PostgreSQL میزبان روی 5432 تداخل نکند. پورت‌های سرویس‌ها فقط روی loopback میزبان منتشر می‌شوند.

### Object storage

سرویس `bucket-init` دو bucket با نام‌های `sarmiz-media` و `sarmiz-imports` را در RustFS ایجاد می‌کند. این تنظیم برای توسعه محلی است؛ نسخه imageها و تنظیمات امنیتی محیط‌های استقرار باید جداگانه تعیین شوند.


## ۷. chart عمومی سرویس‌های Go (W1-PA-6)


یک chart در <span dir="ltr">`helm/sarmiz/`</span> است و هر پنج سرویس Go (`gateway`، `identity`، `catalog`، `order`، `realtime`) با آن مستقر می‌شوند؛ فقط valueهایشان فرق دارد. سرویس‌های `web` و `ai` شکل دیگری دارند و هر کدام chart کوچک جدا دارند؛ chartهایشان در PRهای بعدی همین کار ساخته می‌شوند. cluster، ingress و TLS واقعی هم در PRهای بعدی می‌آیند.

### ساختار

</div>

```text
deploy/helm/
├── sarmiz/                       chart عمومی
│   ├── Chart.yaml
│   ├── values.yaml               پیش‌فرض‌های عمومی؛ serviceName و image عمداً خالی‌اند
│   └── templates/                deployment، service، serviceaccount، job مهاجرت
└── values/
    ├── gateway/                  staging.yaml و production.yaml
    ├── identity/                 staging.yaml و production.yaml
    ├── catalog/                  staging.yaml و production.yaml
    ├── order/                    staging.yaml و production.yaml
    └── realtime/                 staging.yaml و production.yaml
```

<div dir="rtl">

### نگاشت و استقرار

هر استقرار یک release جدا به نام <span dir="ltr">`<service>-<environment>`</span> است، مثل `order-staging`. شکل دستور استقرار (که CI در PRهای بعدی این کار خودکار می‌کند):

</div>

```bash
helm upgrade --install order-staging deploy/helm/sarmiz \
  -f deploy/helm/values/order/staging.yaml \
  --set image.tag=<git-sha> \
  --namespace staging
```

<div dir="rtl">

chart این متغیرهای محیطی را برای هر سرویس می‌سازد: `SERVICE` (از value)، `ENV` (برابر namespace استقرار)، `GRPC_ADDR` (پیش‌فرض <span dir="ltr">`:50051`</span>)، `HTTP_ADDR` (پیش‌فرض <span dir="ltr">`:8080`</span>) و `DATABASE_URL` (از secret، فقط برای سرویس‌های دیتابیس‌دار). پورت‌ها، replicas و resources با value قابل تغییرند. name و image خالی بودن یعنی بدون value سرویس، chart رندر نمی‌شود؛ tag هم فقط git SHA است.

### رازها

مقدار هیچ رازی در Git نیست؛ valueها فقط **نام** secret را می‌آورند:

| secret | کلید | سرویس‌ها |
|---|---|---|
| `identity-db` | `DATABASE_URL` | `identity` |
| `catalog-db` | `DATABASE_URL` | `catalog` |
| `order-db` | `DATABASE_URL` | `order` |

این secretها روی cluster ساخته می‌شوند؛ در namespace هر محیط با نام یکسان ولی داده جدا (قاعده ۸). روش ساختشان همراه استقرار خودکار در PRهای بعدی همین کار نوشته می‌شود.

### job مهاجرت

هر سرویس دیتابیس‌دار یک job از نوع `pre-upgrade` دارد که goose را با همان image اجرا می‌کند: `goose -dir /migrations postgres $DATABASE_URL up`. یعنی image هر سرویس دیتابیس‌دار باید goose و migrationها را در مسیر <span dir="ltr">`/migrations`</span> داشته باشد؛ Dockerfile سرویس `order` در بخش ۸ آمده و سرویس‌های دیگر Dockerfile را همراه اسکلت سرورشان می‌گیرند. job موفق خودش حذف می‌شود و job ناموفق نگه داشته می‌شود تا لاگش برای بررسی بماند. migrationها expand-then-contract هستند تا `helm rollback` بی‌خطر باشد (فصل ۱۴، بخش ۱۰).

### بررسی در CI

هر تغییر در <span dir="ltr">`deploy/**`</span> job `helm` را در CI روشن می‌کند: `helm lint --strict` روی chart و `helm template` برای همه فایل‌های value. helm در CI از نسخه پین‌شده `3.22.2` با checksum نصب می‌شود. چون name و image در پیش‌فرض خالی‌اند، lint با valueهای ساختگی برای این دو فیلد اجرا می‌شود.

## ۸. Dockerfile و imageها (W1-PA-6)

</div>

```text
services/<service>/Dockerfile   image هر سرویس Go؛ فعلاً order
.dockerignore                   .env، .git و web/node_modules در context نمی‌آیند
```

<div dir="rtl">

Dockerfile هر سرویس Go در `services/<service>/Dockerfile` است و **context ساخت ریشه‌ی مخزن است**، چون سرویس از شاسی `libs/go/kit` و کد تولیدشده‌ی `libs/go/gen` استفاده می‌کند:

</div>

```bash
docker build -f services/order/Dockerfile -t sarmiz-order .
```

<div dir="rtl">

image چندمرحله‌ای است: مرحله‌ی ساخت با `golang:1.25-alpine` binary سرور را می‌سازد و `goose` نسخه‌ی `v3.27.3` (آخرین نسخه‌ای که با Go 1.25 ساخته می‌شود؛ فقط درایور postgres با build tagهای بقیه حذف شده) را نصب می‌کند. image نهایی `alpine:3.25` است با کاربر غیر root (`USER 65532:65532`)، `ca-certificates` و `tzdata` (برای `Asia/Tehran`)، binary در <span dir="ltr">`/usr/local/bin/server`</span>، `goose` در <span dir="ltr">`/usr/local/bin/goose`</span> و migrationها در <span dir="ltr">`/migrations`</span>. همان image هم سرور را اجرا می‌کند و هم job مهاجرت را؛ پیش‌فرض entrypoint سرور است و job مهاجرت `command` را عوض می‌کند.

فعلاً فقط `order` کد سرور دارد و Dockerfile دارد. چهار سرویس دیگر Dockerfile را همراه اسکلت سرورشان می‌گیرند؛ CI خودش هر سرویسی را که `services/*/go.mod` و `services/*/Dockerfile` داشته باشد و تغییر کرده باشد پیدا می‌کند، پس اضافه شدن‌شان تغییر دیگری در CI لازم ندارد.

### ساخت و push در CI

- **روی هر PR:** برای هر سرویس Go تغییرکرده، image با tag همان commit ساخته می‌شود ولی push نمی‌شود (فصل ۱۴، بخش ۷).
- **روی push به `main`:** همان image با tag برابر git SHA به GHCR می‌رود: <span dir="ltr">`ghcr.io/tecso-dev/sarmiz/<service>:<git-sha>`</span>. `latest` هرگز (قاعده ۴).
- تغییر در شاسی، `go.work` یا <span dir="ltr">`.github/workflows/ci.yml`</span> همه‌ی imageها را بازمی‌سازد.
- login با `secrets.GITHUB_TOKEN` و `packages: write` انجام می‌شود؛ هیچ رازی در فایل workflow نیست. اینکه سرور چطور این image را از GHCR pull می‌کند و بررسی دسترسی سرور به registry همچنان همراه آماده شدن سرور است (فصل ۱۳، بخش ۱۰).

</div>
