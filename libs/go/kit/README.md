<div dir="rtl">

# شاسی مشترک Go: `libs/go/kit`

کدی که همه‌ی سرویس‌های Go سرمیز لازم دارند و فقط یک بار نوشته می‌شود: تنظیمات، لاگ، سرور gRPC، health، دیتابیس، Redis و نگاشت خطا.

[مشخصات فنی](../../../docs/SPEC.md) | [فصل ۷: سرویس‌های بک‌اند](../../../docs/guide/07-backend-services.md) | [قواعد دستیار AI](../../../AGENTS.md)

| | |
|---|---|
| زبان | Go، یک module جدا در `go.work` |
| بخش مسئول | پلتفرم (`platform-ai`) و سفارش (`order`) در بسته‌ی رویدادها؛ صاحب هر دو نقش «سفارش و زیرساخت» است ([تیم و تقسیم کار](../../../docs/team.md)) |
| استفاده‌کننده‌ها | `gateway`، `identity`، `catalog`، `order`، `realtime` |
| بازبین‌ها | صاحب «ورود و منو»، چون اولین سرویس‌ها روی شاسی را او می‌سازد |

## ۱. چرا شاسی

شاسی (chassis) یعنی اسکلت مشترکی که هر سرویس رویش سوار می‌شود. پنج سرویس Go داریم. اگر هر کدام لاگ، خطا و راه‌اندازی سرور را خودش بنویسد، پنج شکل لاگ و پنج نگاشت خطا خواهیم داشت و یک باگ امنیتی باید پنج بار درست شود. با شاسی، `main.go` هر سرویس چند خط است و همه‌ی سرویس‌ها یک‌جور رفتار می‌کنند.

## ۲. بسته‌ها

| بسته | چه چیزی دارد | وضعیت |
|---|---|---|
| `config` | خواندن تنظیمات از متغیر محیطی، خطای روشن برای مقدار لازمیِ جاافتاده | موجود |
| `log` | `log/slog` با خروجی JSON و فیلدهای بخش ۱۲ مشخصات؛ پوشاندن شماره‌ی موبایل | موجود |
| `errors` | نگاشت خطاهای سرویس به کد gRPC در یک جا، بدون نشت جزئیات داخلی | موجود |
| `grpcserver` | سرور gRPC با interceptorهای request id، متریک، لاگ، recovery و اعتبارسنجی protovalidate، و خاموش شدن آرام | موجود |
| `health` | <span dir="ltr">`/healthz`</span>، <span dir="ltr">`/readyz`</span>، <span dir="ltr">`/metrics`</span> و سرویس health استاندارد gRPC | موجود |
| `db` | pool از pgx (پیش‌فرض ۱۰ اتصال برای هر pod) و کمک‌کننده‌ی تراکنش | موجود |
| `redis` | client ردیس با ping محدود به مهلت | موجود |
| `events` | envelope رویداد، outbox، relay، مصرف‌کننده‌ی idempotent و `NatsPublisher` برای NATS JetStream | موجود |
| `auth` | خواندن metadata مطمئن از context | بخش ۵ مشخصات |
| `testkit` | PostgreSQL، Redis و NATS واقعی برای تست یکپارچه | بخش ۵ مشخصات |

جدول `outbox` و `processed_events` در دیتابیس خود هر سرویس است و migrationش در پوشه‌ی همان سرویس. شاسی فقط کد خواندن و نوشتنشان را دارد. این جدول‌ها و ایندکس‌ها را عیناً در اولین migration سرویس خود کپی کنید:

</div>

```sql
CREATE TABLE outbox (
    event_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_id UUID NOT NULL,
    subject TEXT NOT NULL,
    payload JSONB NOT NULL,
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_outbox_venue_created_at
    ON outbox (venue_id, created_at);

CREATE INDEX idx_outbox_unsent
    ON outbox (created_at)
    WHERE sent_at IS NULL;

CREATE TABLE processed_events (
    event_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

<div dir="rtl">

رویداد با `events.New` ساخته و با `events.AddToOutbox` در همان تراکنشِ تغییر کسب‌وکار نوشته می‌شود. `Relay` ردیف‌های outbox را منتشر می‌کند و مصرف‌کننده اثر رویداد را داخل `events.ProcessOnce` می‌گذارد. تحویل «دست‌کم یک بار» است و با چند replica ترتیب رسیدن تضمین نمی‌شود. `Relay` یک `Publisher` می‌گیرد و `NatsPublisher` پیاده‌سازی واقعی آن روی NATS JetStream است. شکل envelope و `data` هر رویداد در JSON Schemaهای <span dir="ltr">`proto/events/`</span> قرارداد شده است (بخش ۷ README همان پوشه) و `schemas_test.go` نمونه‌ی هر نُه رویداد را با همان schemaها می‌سنجد.

`AddToOutbox` نوع، id و venue را می‌سنجد، پس یک envelope دست‌ساز نامعتبر به دیتابیس نمی‌رسد. `Relay` از یک ردیف که منتشر نمی‌شود می‌گذرد تا بقیه ردیف‌ها منتظر نمانند؛ همان ردیف در tick بعد دوباره تلاش می‌کند. ولی اگر انتشار به timeout برسد، کل batch متوقف می‌شود: broker که جواب نمی‌دهد باعث می‌شود هر ردیف دیگر هم فقط معطل بماند. حلقه‌ی relay هنگام قطعی broker هشدار می‌زند و تا وقتی مشکل هست هر ۵ دقیقه همان هشدار را تکرار می‌کند (روزی حداکثر ۲۸۸ خط به‌جای ۸۶ هزار) و هنگام برگشت یک بار «resumed» لاگ می‌کند. `ProcessOnce` خطای id غیر UUID را با `ErrPermanent` برمی‌گرداند (با `errors.Is` بررسی شود) تا مصرف‌کننده آن را برای همیشه redeliver نکند؛ خطای اثر (effect) ماندنی است و دوباره تلاش می‌شود.

متریک `outbox_lag_seconds` موقع ساخت اولین `Relay` ثبت می‌شود، نه هنگام import؛ پس سرویسی که فقط رویداد مصرف می‌کند این متریک را صادر نمی‌کند و صفر ساختگی نمی‌دهد. هشدار outbox باید وقتی metric غایب است هم آتش بگیرد (<span dir="ltr">`absent()`</span>) تا relay مرده هم دیده شود، نه فقط وقتی lag بالای ۶۰ برود.

`NatsPublisher` با <span dir="ltr">`NewNatsPublisher(url, logger)`</span> ساخته می‌شود؛ `url` را از تنظیمات `NATS_URL` بخوانید (لازم است و پیش‌فرض ندارد) و هرگز لاگش نکنید چون ممکن است رمز داشته باشد. `Start` اتصال و آماده‌سازی stream را در پس‌زمینه و با backoff تکرار می‌کند، پس سرویس با NATS خاموش هم بالا می‌آید و سفارش می‌گیرد؛ رویدادها در outbox می‌مانند و `outbox_lag_seconds` زنگ خطر این حالت است. NATS عمداً بخشی از <span dir="ltr">`/readyz`</span> نیست: بیرون کشیدن pod از سرویس، سفارش‌گیری را متوقف می‌کند. `Publish` فقط بعد از ack شدن broker مقدار nil برمی‌گرداند تا relay بتواند ردیف را sent بزند؛ msg id همان id رویداد است و stream تکرار را در پنجره‌ی ۵ دقیقه‌ای می‌اندازد. `Close` همه‌ی این‌ها را آرام متوقف می‌کند.

Stream واحد همه‌ی رویدادها `SARMIZ` است (تصمیم ۰۰۰۴) و `EnsureStream` آن را با `CreateStream` می‌سازد: subjectها <span dir="ltr">`sarmiz.>`</span> (همه‌ی رویدادها)، retention `limits` و storage `file` (انتخاب منتور در #۹)، `duplicate_window` ۵ دقیقه (پنجره‌ی تکرار)، `max_age` ۷ روز و `max_bytes` ۱ گیگابایت (دیسک تنها سرور ما پر نشود؛ ردیف‌ها در PostgreSQL می‌مانند و پنل وضعیت واقعی را از API می‌خواند، پس پیام‌های قدیم برای ما ارزشی ندارند). با تنظیم یکسان `CreateStream` no-op است؛ با تنظیم متفاوت `ErrStreamNameAlreadyInUse` برمی‌گرداند که لاگ warn می‌شود و ادامه می‌رویم، تا pod قدیمی بی‌صدا تنظیم جدید را برنگرداند. تست‌ها با `TEST_NATS_URL` NATS را اجرا می‌کنند و بدون آن skip می‌شوند.

فیلدهای `request_id`، `trace_id`، `user_id` و `venue_id` را interceptorهای `grpcserver` از context و metadata به خطوط لاگ اضافه می‌کنند، نه بسته‌ی `log` به‌تنهایی. `trace_id` فقط وقتی پر می‌شود که فراخوان هدر W3C `traceparent` را فرستاده باشد. `user_id` و `venue_id` از metadata مطمئن `x-user-id` و `x-venue-id` خوانده می‌شوند و برای مهمان خالی‌اند.

سطح لاگ هر RPC از کد gRPC می‌آید: `OK` با `INFO`؛ خطای سمت سرور (`Unknown`، `DeadlineExceeded`، `Unimplemented`، `Internal`، `Unavailable`، `DataLoss`) با `ERROR`؛ بقیه‌ی خطاها با `WARN`. سرور شناسه‌ی درخواست را در header پاسخ (`x-request-id`) برمی‌گرداند.

interceptor اعتبارسنجی هر پیام ورودی (unary و stream) را پیش از handler با قاعده‌های `protovalidate` همان proto می‌سنجد. ورودی نامعتبر با `InvalidArgument` و جزئیات `buf.validate.Violations` در status details برمی‌گردد و به handler نمی‌رسد؛ لاگ و متریک آن هم با کد `InvalidArgument` ثبت می‌شود. این کار جای بررسی قاعده‌های کسب‌وکار در `service` را نمی‌گیرد (بخش ۱۷ SPEC). `protovalidate` خودش interceptor gRPC ندارد، پس کیت میان‌افزار رسمی `go-grpc-middleware/v2/interceptors/protovalidate` را با `protovalidate.GlobalValidator` به کار می‌برد. نسخه‌ی `protovalidate` روی `v1.3.0` قفل است، چون `v1.4.0` به Go 1.26 نیاز دارد و استاندارد مخزن `go 1.25.0` است.

بسته‌ی `config` تگ مقدار پیش‌فرض ندارد: فیلد اختیاریِ تنظیم‌نشده مقدار صفر می‌گیرد. مقدار `time.Duration` باید واحد داشته باشد، مثلاً `5s`.

## ۳. قالب «سرویس تازه»

هفت قدم زیر نشان می‌دهد چطور یک سرویس Go تازه روی شاسی ساخته می‌شود. پوشه‌ی `services/order` همین چیدمان را دارد. قدم‌ها را به‌ترتیب بردارید؛ کد قدم ۴ یک `main.go` کامل است که قدم‌های ۱ تا ۳ را به هم وصل می‌کند.

### قدم ۱ — چیدمان پوشه‌ها

</div>

```
services/<name>/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── config/
│   ├── handler/
│   ├── service/
│   ├── repository/
│   └── model/
├── migrations/
├── go.mod
└── README.md
```

<div dir="rtl">

Handlerها فقط ترجمه و اعتبارسنجی‌اند؛ قاعده‌ی کسب‌وکار در `service` می‌نشیند و SQL در `repository`.

### قدم ۲ — ماژول و workspace

ماژول سرویس را بسازید و در فهرست `use` فایل `go.work` در ریشه‌ی ریپو اضافه کنید. داخل workspace، import کردن شاسی نیاز به `require` ندارد:

</div>

```
module github.com/Tecso-Dev/sarmiz/services/<name>

go 1.25.0
```

<div dir="rtl">

### قدم ۳ — تنظیمات

نام هر فیلد به‌طور خودکار به نام متغیر محیطی تبدیل می‌شود (`DatabaseURL` می‌شود `DATABASE_URL`)؛ تگ `env` نام را عوض می‌کند و تگ <span dir="ltr">`required:"true"`</span> باعث می‌شود سرویس با پیام روشن بالا نیاید اگر متغیر جا افتاده باشد:

</div>

```go
// Package config loads the service configuration from environment
// variables.
package config

// Config holds everything the service needs at startup.
type Config struct {
	Service     string `required:"true"`
	Env         string `required:"true"`
	GRPCAddr    string `required:"true"`
	HTTPAddr    string
	DatabaseURL string `required:"true"`
	RedisAddr   string
}
```

<div dir="rtl">

### قدم ۴ — `main.go` کامل

این الگو همان معیار پذیرش `W1-PA-2` است: سیگنال `SIGTERM` زمینه‌ی کانسل را می‌دهد، `Run` بعد از آن درخواست تازه نمی‌گیرد و درخواست‌های در جریان را تا مهلت تمام می‌کند، و health و متریک‌ها روی `HTTPAddr` بالا می‌آیند. بعد از تولید کد proto (کار `W1-PA-3`) سرویس خودتان را با `RegisterService` روی `srv` ثبت کنید:

</div>

```go
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	kitconfig "github.com/Tecso-Dev/sarmiz/libs/go/kit/config"
	"github.com/Tecso-Dev/sarmiz/libs/go/kit/db"
	"github.com/Tecso-Dev/sarmiz/libs/go/kit/grpcserver"
	"github.com/Tecso-Dev/sarmiz/libs/go/kit/log"
	"github.com/Tecso-Dev/sarmiz/libs/go/kit/redis"
	"github.com/Tecso-Dev/sarmiz/services/<name>/internal/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	cfg := kitconfig.MustLoad[config.Config]()
	logger := log.New(cfg.Service, cfg.Env)

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database connection failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	srv := grpcserver.New(logger)
	srv.Health().Register("postgres", func(ctx context.Context) error {
		return pool.Ping(ctx)
	})

	if cfg.RedisAddr != "" {
		client, err := redis.New(ctx, cfg.RedisAddr)
		if err != nil {
			logger.Error("redis connection failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
		defer client.Close()
		srv.Health().Register("redis", func(ctx context.Context) error {
			return client.Ping(ctx).Err()
		})
	}

	// Register the generated service here, for example:
	// sarmizv1.RegisterVenueServiceServer(srv, handler.NewVenue(...))

	if err := srv.Run(ctx, cfg.GRPCAddr, cfg.HTTPAddr); err != nil {
		logger.Error("server error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
```

<div dir="rtl">

اگر `HTTPAddr` خالی باشد، فقط سرور gRPC بالا می‌آید. بررسی‌های ثبت‌شده روی <span dir="ltr">`srv.Health()`</span> هم در <span dir="ltr">`/readyz`</span> اثر می‌کنند هم در سرویس health خود gRPC: سرویس آماده نیست یعنی `NOT_SERVING`.

### قدم ۵ — Handler و نگاشت خطا

خطاهای دامنه را با کد gRPC در لایه‌ی سرویس بسازید و در handler فقط با `ToGRPC` عبور دهید. `ToGRPC` کد را نگه می‌دارد ولی پیام را به پیام امن و عمومی تبدیل می‌کند؛ خطای ساده به `Internal` با پیام `internal error` می‌رسد و جزئیات داخلی هرگز به بیرون نمی‌رود:

</div>

```go
import kiterrors "github.com/Tecso-Dev/sarmiz/libs/go/kit/errors"

func (h *Handler) GetMenu(ctx context.Context, req *sarmizv1.GetMenuRequest) (*sarmizv1.GetMenuResponse, error) {
	menu, err := h.service.GetMenu(ctx, req.GetVenueId())
	if err != nil {
		return nil, kiterrors.ToGRPC(err)
	}
	return &sarmizv1.GetMenuResponse{Menu: menu}, nil
}
```

<div dir="rtl">

### قدم ۶ — تراکنش

همه‌ی نوشتن‌های یک عملیات در یک تراکنش با `InTx` انجام می‌شود؛ اگر تابع خطا بدهد rollback و وگرنه commit می‌شود:

</div>

```go
err := db.InTx(ctx, pool, func(tx pgx.Tx) error {
	if err := repo.InsertOrder(ctx, tx, order); err != nil {
		return err
	}
	return repo.InsertOrderItems(ctx, tx, order.Items)
})
if err != nil {
	return kiterrors.ToGRPC(err)
}
```

<div dir="rtl">

### قدم ۷ — تست

تست‌ها table-driven با <span dir="ltr">`-race`</span> هستند. تست یکپارچه که به دیتابیس یا Redis واقعی نیاز دارد با متغیر محیطی gate می‌شود و بدون آن skip می‌شود، تا CI بدون زیرساخت هم سبز بماند:

</div>

```bash
# یکپارچه‌سازی با PostgreSQL، Redis و NATS محلی (متغیرها را از .env بردارید):
TEST_DATABASE_URL="postgres://user:pass@host:port/dbname?sslmode=disable" \
REDIS_ADDR="host:port" \
TEST_NATS_URL="nats://127.0.0.1:4222" \
go test -race ./...
```

<div dir="rtl">

## ۴. قاعده‌ها

1. **کپی ممنوع.** هیچ سرویسی کد شاسی را داخل خودش کپی یا بازنویسی نمی‌کند. اگر چیزی کم است، به شاسی اضافه‌اش کن.
2. **منطق کسب‌وکار ممنوع.** شاسی از قیمت، سفارش یا منو چیزی نمی‌داند و هیچ سرویسی را import نمی‌کند.
3. **سازگاری.** همه‌ی سرویس‌ها به شاسی وابسته‌اند. تغییری که امضای یک تابع را عوض می‌کند، در همان PR همه‌ی استفاده‌ها را هم درست می‌کند و CI همه‌ی سرویس‌ها باید سبز باشد.
4. **تست.** هر بسته تست دارد و با <span dir="ltr">`-race`</span> اجرا می‌شود؛ `events` تست یکپارچه با NATS واقعی.
5. **امنیت.** شاسی هیچ‌وقت کد، توکن، credential یا شماره‌ی کامل را لاگ نمی‌کند. چون interceptor مقدار panic را در فیلد `panic_value` لاگ می‌کند و این متن آزاد است، هرگز داده‌ی کاربر (توکن، OTP، رمز، داده‌ی کارت یا شماره‌ی کامل) را در پیام panic نگذارید — بخش ۱۲ مشخصات لاگ کردن این‌ها را ممنوع کرده است. تغییر در `auth` بازبینی منتور می‌خواهد.
6. **نسخه‌ی Go.** نسخه‌ی `go` در `go.mod` و `go.work` با استاندارد ریپو (فعلی ۱.۲۵) یکی است. وابستگی‌ای که نسخه‌ی بالاتر بخواهد، فقط با تصمیم تیم و در PR جداگانه بالا می‌رود.

## ۵. چطور چیزی اضافه کنی

1. یک issue باز کن: چه چیزی کم است، کدام سرویس‌ها لازمش دارند و چرا جای آن در شاسی است، نه در یک سرویس.
2. اگر فقط یک سرویس لازمش دارد، فعلاً در همان سرویس بماند. وقتی سرویس دوم هم خواست، به شاسی منتقلش کن.
3. PR کوچک با تست بفرست. بخش پلتفرم و دست‌کم یکی از بخش‌های هسته یا سفارش بازبینی می‌کنند.
4. همین README را در همان PR به‌روز کن.

## ۶. در کدام هفته چه چیزی ساخته می‌شود

| هفته | کار | چه چیزی | تحویل |
|---|---|---|---|
| ۱ | `W1-PA-2` | بسته‌های پایه و قالب سرویس تازه | [platform-ai](../../../docs/handoffs/week-1/platform-ai.md) |
| ۱ | `W1-ORD-4` | بسته‌ی `events`، با بخش پلتفرم | [order](../../../docs/handoffs/week-1/order.md) |
| ۲ | `W2-PA-3` | اتصال GlitchTip و request id و trace id در هر خط لاگ | [platform-ai](../../../docs/handoffs/week-2/platform-ai.md) |
| ۳ | `W3-PA-1` | متریک‌ها و OpenTelemetry به Tempo | [platform-ai](../../../docs/handoffs/week-3/platform-ai.md) |
| ۵ | `W5-ORD-1` | پیشنهاد اولیه: deadline، retry با jitter و circuit breaker برای clientهای gRPC، اگر بیش از یک سرویس لازمش داشت | [order](../../../docs/handoffs/week-5/order.md) |

دستورهای اجرا و تست را تیم در هفته‌ی ۱ می‌سازد و در بخش Commands فایل [AGENTS.md](../../../AGENTS.md) می‌نویسد.

## ۷. سؤال‌های باز

- بسته‌های `auth` و `testkit` در بخش ۵ مشخصات فنی آمده‌اند ولی در فهرست `W1-PA-2` نیستند. پیشنهاد اولیه: بخش پلتفرم در همان کار بسازد. تابع کمکی scope کسب‌وکار در `W1-CORE-3` هم در صورت نیاز سرویس‌های دیگر به `auth` منتقل شود.

</div>
