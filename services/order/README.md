<div dir="rtl">

# سرویس `order`

سفارش‌ها، درخواست‌های سرویس (صدا زدن گارسون و درخواست صورت‌حساب)، امتیاز، پرداخت، تنظیم پرداخت کسب‌وکار و گزارش فروش.

[مشخصات فنی](../../docs/SPEC.md) | [فصل ۱۰: امنیت و پرداخت](../../docs/guide/10-security-and-payments.md) | [قواعد دستیار AI](../../AGENTS.md)

| | |
|---|---|
| زبان | Go، روی شاسی [`libs/go/kit`](../../libs/go/kit/README.md) |
| بخش مسئول | سفارش (`order`)؛ صاحبش نقش «سفارش و زیرساخت» است ([تیم و تقسیم کار](../../docs/team.md)) |
| دیتابیس | `orders` |
| ارتباط با بیرون | gRPC |

## ۱. یک‌خطی

`order` جایی است که پول و سفارش با هم ثبت می‌شوند. پرداخت هم مال همین سرویس است، چون «پرداخت تأیید شد» و «سفارش پرداخت‌شده است» باید در یک تراکنش دیتابیس اتفاق بیفتند ([سند تصمیم ۲](../../docs/decisions/0002-order-owns-payments.md)).

## ۲. مسئولیت‌ها

- ساخت سفارش: میز را با `catalog.ResolveTable` پیدا می‌کند، قیمت را با `catalog.PriceItems` می‌گیرد، جمع را روی سرور حساب می‌کند و snapshot نام، قیمت و گزینه‌ها را نگه می‌دارد.
- کد کوتاه سفارش که هر روز برای هر کسب‌وکار از نو شروع می‌شود، و order token تصادفی ۱۲۸ بیتی که در ساخت و در هر تکرار معتبر برگردانده می‌شود (توکن تازه، قبلی باطل) و hash آن ذخیره می‌شود.
- ماشین وضعیت سفارش و پرداخت، لغو خودکار سفارش آنلاین پرداخت‌نشده بعد از ۱۵ دقیقه.
- پرداخت آنلاین پشت interface `PaymentProvider` با یک provider جعلی برای تست و محیط محلی، پرداخت در صندوق، و کار reconciliation (تطبیق دوباره) هر ۵ دقیقه.
- درخواست سرویس، امتیاز بعد از سفارش، و گزارش فروش.
- انتشار رویدادهای سفارش از طریق outbox برای `realtime`.

## ۳. چه چیزی مالِ این سرویس است

| جدول | نکته |
|---|---|
| `orders` | `code`، `type` (فعلاً فقط `dine_in`)، `status`، `payment_method`، `payment_status`، `subtotal_rial`، `total_rial`، `order_token_hash`، `idempotency_key`، `expires_at` |
| `order_items` | snapshot: `name_snapshot`، `unit_price_rial`، `options_snapshot`، `line_total_rial` |
| `payments` | `mode` (`sandbox`، `live`)، `amount_rial`، `authority` یکتا، `status` (`initiated`، `verified`، `failed`) |
| `payment_configs` | کلید اصلی `venue_id`، `mode` (`off`، `sandbox`، `live`)، `credentials_enc` رمزشده با AES-256-GCM |
| `service_requests`، `ratings`، `daily_counters` | درخواست سرویس، امتیاز ۱ تا ۵، شمارنده‌ی کد روزانه |
| `outbox`، `processed_events`، `audit_log` | مثل `catalog` |

ماشین‌های وضعیت سفارش و پرداخت مطابق بخش ۷٫۳ مشخصات فنی هستند. تغییر وضعیت به همان وضعیت فعلی و وضعیت‌های ناشناخته رد می‌شود.

روز تجاری سفارش بر اساس منطقه‌ی زمانی `Asia/Tehran` محاسبه می‌شود. کد کوتاه هر کسب‌وکار برای هر روز تجاری از نو آغاز می‌شود.

دامنه‌ی یکتایی کلید idempotency برابر با <span dir="ltr">`(venue_id, idempotency_key)`</span> است. کلید به مدت ۲۴ ساعت از زمان ایجاد سفارش نگه داشته می‌شود. استفاده‌ی دوباره از همان کلید با بدنه‌ی متفاوت باید تعارض ایجاد کند.

در سفارش آنلاین، انتقال `awaiting_payment` به `pending` فقط پس از تأیید پرداخت انجام می‌شود؛ این انتقال نباید از مسیر تغییر وضعیت دستی کارمند انجام شود. سفارش صندوقی از ابتدا با وضعیت `pending` ایجاد می‌شود.

</div>

```mermaid
stateDiagram-v2
    [*] --> awaiting_payment: online
    [*] --> pending: counter
    awaiting_payment --> pending: payment verified
    awaiting_payment --> cancelled
    pending --> accepted
    pending --> cancelled
    accepted --> preparing
    accepted --> cancelled
    preparing --> ready
    ready --> served
```

```mermaid
stateDiagram-v2
    [*] --> unpaid
    unpaid --> pending: online payment started
    pending --> paid: payment verified
    pending --> failed: payment failed
    failed --> pending: retry
    unpaid --> paid: counter payment
    paid --> refunded: manual refund
```

<div dir="rtl">

## ۴. قرارداد

gRPC در بسته‌ی `sarmiz.order.v1`: `OrderService` (`CreateOrder`، `GetOrder`، `ListOrders`، `UpdateOrderStatus`، `MarkPaidAtCounter`، `CancelOrder`، `ValidateOrderToken`)، `ServiceRequestService`، `PaymentService` (`GetPaymentConfig`، `SetPaymentConfig`، `StartPayment`، `HandleCallback`، `AdminSetPaymentMode`)، `RatingService` و `ReportService`.

مسیرهای REST از `gateway`: <span dir="ltr">`/venues/{venue_id}/orders*`</span>، <span dir="ltr">`/service-requests*`</span>، <span dir="ltr">`/reports/*`</span>، <span dir="ltr">`/payment-config`</span>، مسیرهای عمومی سفارش و <span dir="ltr">`/public/payments/zarinpal/callback`</span>. هدر `Idempotency-Key` روی `POST .../orders` و `POST .../pay` پذیرفته و ۲۴ ساعت نگه داشته می‌شود. رویدادهایی که منتشر می‌کند (همه را `realtime` مصرف می‌کند): `sarmiz.order.order.created`، `sarmiz.order.order.status_changed`، `sarmiz.order.order.paid`، `sarmiz.order.service_request.created` و `sarmiz.order.service_request.resolved`. در انتشار ۱ رویدادی مصرف نمی‌کند.

هدرهای مرورگر به metadata با نام کوچک تبدیل می‌شوند، نه به فیلد پیام یا query string: `Idempotency-Key` روی `CreateOrder` به `x-idempotency-key`، توکن سفارش روی `GetOrder` و `ValidateOrderToken` به `x-order-token`، و `X-Guest-Session` به `x-guest-session`. توکن خام سفارش در هدر پاسخ gRPC با نام `x-order-token` برمی‌گردد و `gateway` آن را به هدر پاسخ `X-Order-Token` برای مرورگر می‌دهد؛ در بدنه‌ی JSON یا URL نمی‌نشیند. این نام‌ها پیشنهاد قرارداد `W1-ORD-2` هستند و باید با بخش پلتفرم توافق و پس از آن ثابت شوند.

قرارداد `W1-ORD-2` در `proto/sarmiz/order/v1/order.proto` این پنج متد را دارد: `POST /api/v1/public/t/{qr_token}/orders`، <span dir="ltr">`GET /api/v1/public/orders/{order_id}`</span>، `GET /api/v1/venues/{venue_id}/orders`، مسیر پیشنهادی `PATCH /api/v1/venues/{venue_id}/orders/{order_id}/status` و متد داخلی `ValidateOrderToken` بدون مسیر HTTP. مسیر `GetOrder` در بخش عمومی `venue_id` ندارد؛ دسترسی مهمان با شناسه‌ی سفارش و توکن است و متدهای پنل با metadata مطمئن `x-venue-id` محدود می‌شوند.

## ۵. به چه کسی وابسته است

فقط `catalog` از طریق gRPC، برای `ResolveTable` و `PriceItems`، با deadline، retry فقط برای خواندن، و circuit breaker. بیرون از سرمیز: درگاه پرداخت، پشت `PaymentProvider`. چه کسی صدایش می‌زند: فقط `gateway`.

## ۶. قاعده‌هایی که نباید بشکنند

1. پول عدد صحیح ریال است. مبلغ از سفارش ذخیره‌شده حساب می‌شود؛ هیچ مبلغ یا وضعیتی از مرورگر یا پارامترهای callback پذیرفته نمی‌شود.
2. `HandleCallback` ردیف پرداخت را با `authority` پیدا و قفل می‌کند، با مبلغ ذخیره‌شده verify می‌کند و پرداخت، سفارش و ردیف `order.paid` را در یک تراکنش می‌نویسد. فراخوانی دوباره همان نتیجه را می‌دهد.
3. آشپزخانه هیچ‌وقت سفارش `awaiting_payment` را نمی‌بیند.
4. ویرایش بعدی منو سفارش قدیمی را عوض نمی‌کند؛ همیشه از snapshot بخوان.
5. حالت `live` را فقط ادمین پلتفرم روشن می‌کند؛ تا بازبینی امنیتی هفته‌ی ۶ همه چیز `sandbox` است.
6. اطلاعات حساب درگاه رمزشده ذخیره می‌شود، لاگ نمی‌شود و کامل از هیچ API برنمی‌گردد. هر تغییر تنظیم پرداخت audit log می‌نویسد.
7. نشانی‌ها و فیلدهای Zarinpal از مستندات رسمی خودش در هفته‌ی ۴ برداشته می‌شوند، نه از حافظه یا دستیار AI.
8. همه‌ی کد پرداخت بازبینی منتور می‌خواهد.

## ۷. ساختار پوشه

</div>

```text
services/order/
├── cmd/server/main.go
├── internal/
│   ├── config/
│   ├── handler/      gRPC handlers, no business rules
│   ├── service/      state machines, totals, payments (unit tested)
│   ├── repository/   SQL with pgx, venue_id on every method
│   └── model/
├── migrations/       goose SQL files
├── Dockerfile
└── README.md
```

<div dir="rtl">

## ۸. اجرا و تست

پیش‌فرض‌های محلی از <span dir="ltr">`.env`</span> و `deploy/compose` می‌آیند. سرویس با `SERVICE`، `ENV`، `GRPC_ADDR`، `HTTP_ADDR`، `DATABASE_URL` و `NATS_URL` بالا می‌آید؛ بعد از اتصال PostgreSQL، <span dir="ltr">`/healthz`</span>، <span dir="ltr">`/readyz`</span>، <span dir="ltr">`/metrics`</span> روی `HTTP_ADDR` و سرویس health استاندارد gRPC روی `GRPC_ADDR` جواب می‌دهند. interceptor اعتبارسنجی شاسی ورودی نامعتبر را پیش از handler با `InvalidArgument` و جزئیات فیلد برمی‌گرداند. `CreateOrder` تا بازطراحی `W2-ORD-1` هنوز برای ورودی معتبر `Unimplemented` برمی‌گرداند و چهار متد دیگر پیاده شده‌اند:

- `GetOrder` و `ValidateOrderToken` توکن خام را از metadata با کلید `x-order-token` می‌خوانند. hash ذخیره‌شده SHA-256 با حروف کوچک hex از توکن خام است و مقایسه با `subtle.ConstantTimeCompare` انجام می‌شود. `GetOrder` برای سفارش ناموجود، توکن غلط یا توکن خالی `not_found` می‌دهد؛ `ValidateOrderToken` در همین سه حالت `OK` با `valid=false` برمی‌گرداند (UUID نامعتبر را اعتبارسنجی proto پیش از handler با `InvalidArgument` رد می‌کند).
- `ListOrders` فقط سفارش‌های `venue_id` گرفته‌شده از metadata مطمئن `x-venue-id` را برمی‌گرداند؛ اگر این metadata نباشد `unauthenticated` و اگر با `venue_id` درخواست یکی نباشد `not_found` است. سفارش‌های `awaiting_payment` هرگز برنمی‌گردند (حتی اگر در فیلتر `status` خواسته شوند)، فیلتر `status` اختیاری است، `limit` پیش‌فرض ۲۰ و حداکثر ۱۰۰ است، ترتیب جدیدترین اول (`created_at DESC, id DESC`) است و `next_cursor` مبهم از <span dir="ltr">`(created_at, id)`</span> ساخته می‌شود (کدگذاری base64url از <span dir="ltr">`<RFC3339Nano>|<order_id>`</span>؛ کلاینت فقط آن را بدون تغییر پس می‌فرستد). صفحه‌بندی داخل همان `venue_id` انجام می‌شود.
- `UpdateOrderStatus` فقط زنجیره‌ی کارمندان `pending → accepted → preparing → ready → served` را می‌پذیرد؛ هر انتقال دیگر (از جمله `awaiting_payment → pending` که مال پرداخت تأییدشده است و لغو که مال `CancelOrder` است) `failed_precondition` می‌دهد. به‌روزرسانی شرطی بر اساس وضعیت فعلی انجام می‌شود تا از دو تغییر هم‌زمان فقط یکی موفق شود و دیگری `conflict` بگیرد. `x-venue-id` همان قاعده‌ی `ListOrders` را دارد و سفارش کسب‌وکار دیگر `not_found` است.
- `options_snapshot` در `order_items` آرایه‌ی JSONB هم‌شکل `OrderItemOption` است (`option_id`، `name_snapshot`، `price_delta_rial`). مقدار قدیمی <span dir="ltr">`{}`</span> یا تهی به فهرست خالی خوانده می‌شود؛ این قرارداد برای `W2-ORD-1` ثبت شده است.
- `UpdateOrderStatus` تغییر وضعیت و نوشتن رویداد `sarmiz.order.order.status_changed` در `outbox` را در یک تراکنش انجام می‌دهد؛ اگر به‌روزرسانی شرطی تعارض بخورد هیچ رویدادی نوشته نمی‌شود. `traceparent` از metadata ورودی (که شاسی در context می‌گذارد) در envelope می‌نشیند. ساخت envelope رویداد `sarmiz.order.order.created` هم آماده و با JSON Schema تست شده، ولی `CreateOrder` تا `W2-ORD-1` آن را در outbox نمی‌نویسد.
- relay در `main` ردیف‌های `outbox` را بعد از ack به NATS منتشر می‌کند (`NATS_URL`؛ مقدارش هرگز لاگ نمی‌شود) و `outbox_lag_seconds` را روی <span dir="ltr">`/metrics`</span> می‌گذارد. اتصال NATS برای بالا آمدن سرویس لازم نیست؛ relay اتصال و stream را در پس‌زمینه با backoff دوباره تلاش می‌کند و تا آماده شدن آن، رویدادها در `outbox` می‌مانند. تحویل at-least-once است و مصرف‌کننده باید `ProcessOnce` داشته باشد. `NATS_URL` در `readyz` نیست تا قطعی NATS سرویس را از چرخه‌ی ترافیک خارج نکند.

</div>

```bash
cd services/order
go test -race ./...

set -a
. ../../.env
set +a

TEST_DATABASE_URL="postgres://postgres:${POSTGRES_ADMIN_PASSWORD}@localhost:${POSTGRES_PORT:-55432}/postgres?sslmode=disable" \
TEST_NATS_URL="nats://localhost:${NATS_PORT:-4222}" \
  go test -race ./internal/repository

SERVICE=order ENV=local \
GRPC_ADDR=:50051 HTTP_ADDR=:8080 \
DATABASE_URL="postgres://orders_app:${ORDERS_DB_PASSWORD}@localhost:${POSTGRES_PORT:-55432}/orders?sslmode=disable" \
NATS_URL="nats://localhost:${NATS_PORT:-4222}" \
go run ./cmd/server

curl -s http://localhost:8080/readyz
curl -s http://localhost:8080/metrics | head
```

<div dir="rtl">

ماشین‌های وضعیت و محاسبه‌ی جمع تست جدولی دارند؛ idempotency و callback تکراری در هفته‌های بعد تست هم‌زمانی با دیتابیس واقعی می‌گیرند. تست‌های integration مخزن روی PostgreSQL واقعی با یک schema موقت برای هر تست اجرا می‌شوند و اگر `TEST_DATABASE_URL` تنظیم نشده باشد رد (skip) می‌شوند. تست انتشار رویداد با relay روی NATS واقعی (با JetStream) اجرا می‌شود و به `TEST_NATS_URL` نیاز دارد؛ بدون آن skip می‌شود. ساخت هر دو رویداد سفارش در `internal/service` با JSON Schemaهای <span dir="ltr">`proto/events/`</span> سنجیده می‌شود.

## ۹. در کدام هفته چه چیزی ساخته می‌شود

| هفته | کارها | چه چیزی | تحویل |
|---|---|---|---|
| ۱ | `W1-ORD-1`، `W1-ORD-2`، `W1-ORD-4` | طرح داده و ماشین‌های وضعیت، اسکلت و قرارداد proto، outbox در شاسی | [order](../../docs/handoffs/week-1/order.md) |
| ۲ | `W2-ORD-1` تا `W2-ORD-3` | ساخت سفارش، وضعیت و APIهای پنل، رویدادهای سفارش | [order](../../docs/handoffs/week-2/order.md) |
| ۳ | `W3-ORD-1` تا `W3-ORD-4` | درخواست سرویس، قواعد لغو و انقضا، پرداخت در صندوق، طراحی ماژول پرداخت | [order](../../docs/handoffs/week-3/order.md) |
| ۴ | `W4-ORD-1` تا `W4-ORD-4` | تنظیم پرداخت، پرداخت آنلاین sandbox، گزارش فروش (اختیاری)، امتیاز | [order](../../docs/handoffs/week-4/order.md) |
| ۵ | `W5-ORD-1`، `W5-ORD-2` | تاب‌آوری در برابر قطعی `catalog`، کارایی بعد از load test | [order](../../docs/handoffs/week-5/order.md) |
| ۶ | `W6-ALL-1`، `W6-ALL-3` | بازبینی امنیتی، یک پرداخت واقعی در حالت `live` | [هفته‌ی ۶](../../docs/handoffs/week-6/README.md) |

## ۱۰. سؤال‌های باز

- مدل تسویه (A یا B) باز است و منتور تا قبل از هفته‌ی ۴ با Zarinpal روشنش می‌کند ([سند تصمیم ۶](../../docs/decisions/0006-payment-settlement-model.md)). کد پشت `PaymentProvider` است تا هر دو جا بشوند.
- شکل دقیق `settlement` در `payment_configs` به همان تصمیم بستگی دارد؛ تیم در `W3-ORD-4` می‌نویسد.
- کد کوتاه روزانه بر اساس روز تجاری در منطقه‌ی زمانی `Asia/Tehran` از نو آغاز می‌شود.

</div>
