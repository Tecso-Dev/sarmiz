<div dir="rtl">

# قراردادها: <span dir="ltr">`proto/`</span>

این پوشه مرجع همه‌ی قراردادهای بین سرویس‌هاست: فایل‌های Protobuf برای gRPC و REST، و JSON Schema رویدادها.

[مشخصات فنی، بخش ۶](../docs/SPEC.md) | [فصل ۶: API و قراردادها](../docs/guide/06-api-and-contracts.md) | [قواعد دستیار AI](../AGENTS.md)

## ۱. چه چیزی از اینجا ساخته می‌شود

از هر فایل proto با `buf` سه چیز ساخته می‌شود: کد Go برای سرور و client gRPC، کد grpc-gateway برای مسیرهای REST در `gateway`، و سند OpenAPI در `docs/api/openapi.yaml` که کلاینت TypeScript فرانت از آن ساخته می‌شود. پس یک تغییر کوچک اینجا به سه بخش تیم می‌رسد. stub پایتون برای سرویس `ai` دیگر ساخته نمی‌شود؛ `ai` فقط در انتشار ۲ است و طبق تصمیم `W1-PA-3` از برنامه حذف شد. کد تولیدی را هیچ‌وقت با دست ویرایش نکن.

خروجی تولیدی دو جا commit می‌شود: کد Go در <span dir="ltr">`libs/go/gen/`</span> (یک ماژول Go مستقل) و `docs/api/openapi.yaml`.

## ۲. ساختار پوشه

</div>

```text
proto/
├── buf.yaml                        # فضای کاری buf: وابستگی‌های BSR، lint و breaking
├── buf.gen.yaml                    # پلاگین‌های تولید و مسیر خروجی‌ها
├── buf.lock                        # نسخه‌ی قفل‌شده‌ی وابستگی‌های BSR - با دست ویرایش نکن
├── sarmiz/
│   ├── example/v1/example.proto    # نمونه‌ی مرجع ابزار (W1-PA-3)، قرارداد واقعی نیست
│   ├── identity/v1/*.proto         # W1-CORE-4
│   ├── catalog/v1/*.proto          # W1-CORE-4
│   └── order/v1/*.proto            # W1-ORD-2
└── events/*.schema.json
```

<div dir="rtl">

`sarmiz/example/v1/example.proto` فقط نمونه‌ی مرجع ابزار است: نشان می‌دهد annotation HTTP، قواعد `protovalidate`، متد داخلی و تولید OpenAPI چطور نوشته می‌شوند. آن را پیاده‌سازی نکن، از `gateway` به آن مسیر نده، و مسیرها یا شماره‌ی فیلدهایش را مبنای سرویس واقعی نکن. قرارداد واقعی‌ها را `W1-CORE-4` و `W1-ORD-2` می‌سازند.

فایل‌های Swagger میانی در <span dir="ltr">`proto/.gen/`</span> ساخته می‌شوند و commit نمی‌شوند؛ `scripts/build-openapi.py` آن‌ها را در `docs/api/openapi.yaml` می‌ریزد. عنوان و نسخه‌ی سند (`Sarmiz API`، `1.0.0`) در همین اسکریپت ثابت شده‌اند، نه در فایل‌های proto؛ پس همیشه در خروجی یکسان می‌مانند. نام فیلدها در OpenAPI با `json_names_for_fields=false` در `proto/buf.gen.yaml` به شکل `snake_case` بخش ۶ مشخصات می‌ماند.

`gateway` و `realtime` سرویس gRPC کسب‌وکاری ندارند و `ai` با HTTP داخلی کار می‌کند، پس پوشه‌ی proto ندارند.

## ۳. نام‌گذاری

| چیز | قاعده | منبع |
|---|---|---|
| بسته | `sarmiz.<service>.v1` | مشخصات فنی ۶٫۲ |
| سرویس و متد | همان نام‌های جدول بخش ۶٫۲، مثل `OrderService.CreateOrder` | مشخصات فنی ۶٫۲ |
| فیلد | `snake_case`؛ پول `int64` با پسوند `_rial`؛ شناسه رشته‌ی UUID | مشخصات فنی ۶٫۱ |
| مسیر HTTP | annotation `google.api.http` با مسیرهای <span dir="ltr">`/api/v1`</span> جدول بخش ۶٫۱ | مشخصات فنی ۶٫۱ |
| اعتبارسنجی | قواعد `protovalidate` روی هر فیلد ورودی | مشخصات فنی ۶٫۲ |
| نام فایل | یک فایل به ازای هر سرویس gRPC؛ نام فایل، نام سرویس با snake_case و بدون پسوند `Service` است؛ مثل `example.proto` برای `ExampleService` و در آینده `auth.proto` و `venue.proto` | `W1-PA-3` |

متدهای داخلی، مثل `PriceItems` و `GetMenuSnapshot`، annotation HTTP ندارند تا از بیرون در دسترس نباشند و در `openapi.yaml` هم دیده نشوند.

## ۴. ابزارها و نصب

نسخه‌ی همه‌ی ابزارها قفل شده است. هر کدام را یک بار نصب کن؛ فایل‌های اجرایی در <span dir="ltr">`$(go env GOPATH)/bin`</span> می‌نشینند، پس آن پوشه باید در `PATH` تو باشد:

</div>

```bash
GOTOOLCHAIN=go1.25.11 go install github.com/bufbuild/buf/cmd/buf@v1.72.0
GOTOOLCHAIN=go1.25.11 go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
GOTOOLCHAIN=go1.25.11 go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2
GOTOOLCHAIN=go1.25.11 go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.30.0
GOTOOLCHAIN=go1.25.11 go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.30.0
```

<div dir="rtl">

استاندارد Go مخزن `go 1.25.0` است و `go1.25.11` نسخه‌ی cached برای اجرای قابل تکرار است. مبدل OpenAPI (`swagger2openapi` نسخه‌ی `7.0.8`) با `npx` اجرا می‌شود و نصب جداگانه نمی‌خواهد؛ فقط Node.js لازم است، همان toolchain بخش `web`.

برای اولین بار باید دسترسی به `buf.build` داشته باشی تا وابستگی‌های BSR (`protovalidate` و `googleapis`) دانلود شوند؛ بعد از آن `buf.lock` و کش محلی کافی است. اولین اجرای `npx` هم باید به `registry.npmjs.org` برسد تا `swagger2openapi` دانلود شود؛ بعد از آن کش npm کافی است. `W1-PA-5` دسترسی CI به هر دو را بررسی می‌کند. با همین نسخه‌های قفل‌شده، تولید از یک مخزن تازه عیناً تکرارپذیر است و `check-openapi.py` (بخش ۵) درستی‌اش را می‌سنجد.

رابطه‌ی سه نسخه با هم: `buf.lock` کامیت ماژول `protovalidate` در BSR را قفل می‌کند (الان `474a40234d2e4b0b8fb926d19160f307`)؛ نسخه‌ی ماژول Go در `libs/go/gen/go.mod` (`v1.36.12-20261204210525-474a40234d2e.2`) همان کامیت را در دنباله‌ی pseudo-version حمل می‌کند؛ و کد تولیدی با blank import از همین ماژول، runtime قواعد `protovalidate` را می‌گیرد. برای تازه‌کردن وابستگی: `cd proto && buf dep update` را اجرا کن و `buf.lock` را در همان PR commit کن؛ بعد در `libs/go/gen` این دستور را بزن:

</div>

```bash
go get buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go@<COMMIT>
```

<div dir="rtl">

به‌جای <span dir="ltr">`<COMMIT>`</span> کامیت تازه‌ی `protovalidate` در `buf.lock` را بگذار و بررسی کن دنباله‌ی pseudo-version نسخه‌ی تازه با همان کامیت یکی است.

## ۵. گردش کار `buf`

دستورهای `buf` را از داخل پوشه‌ی <span dir="ltr">`proto/`</span> و بقیه را از ریشه‌ی مخزن اجرا کن:

1. فایل proto را عوض کن.
2. `cd proto && buf lint`
3. `buf breaking` را در برابر `main` اجرا کن (دستورش پایین‌است). تا وقتی این PR merge نشده، `main` پوشه‌ی <span dir="ltr">`proto/`</span> ندارد، پس این قدم از اولین PR بعدی معنا پیدا می‌کند.
4. `cd proto && buf generate` — کد Go را در <span dir="ltr">`libs/go/gen/`</span> و فایل‌های Swagger میانی را در <span dir="ltr">`proto/.gen/`</span> می‌سازد.
5. `python3 scripts/build-openapi.py` — `docs/api/openapi.yaml` را از فایل‌های میانی می‌نویسد.
6. `python3 scripts/check-openapi.py` را اجرا کن؛ باید بنویسد «up to date». این اسکریپت همه‌چیز را از نو می‌سازد و با نسخه‌ی commit‌شده مقایسه می‌کند.
7. proto، کد تولیدی و `openapi.yaml` را با هم در همان PR commit کن.

دستور قدم ۳، از ریشه‌ی مخزن:

</div>

```bash
tmp=$(mktemp -d) && git archive origin/main proto | tar -x -C "$tmp" \
  && (cd proto && buf breaking --against "$tmp/proto"); rm -rf "$tmp"
```

<div dir="rtl">

CI (<span dir="ltr">`.github/workflows/ci.yml`</span>) همین بررسی‌ها را روی هر PR اجرا می‌کند؛ با این حال قبل از push خودت `check-openapi.py` را اجرا کن. اگر فایل proto را حذف کردی، <span dir="ltr">`proto/.gen/`</span> را هم پاک کن و از نو بساز، وگرنه فایل‌های کهنه در `openapi.yaml` می‌مانند.

## ۶. افزودن سرویس تازه

1. پوشه‌ی <span dir="ltr">`proto/sarmiz/<service>/v1/`</span> را بساز و فایلش را به نام سرویس gRPC بگذار (بخش ۳).
2. سر فایل، بسته و مسیر ماژول Go را بنویس:

</div>

```protobuf
package sarmiz.order.v1;

option go_package = "github.com/Tecso-Dev/sarmiz/libs/go/gen/sarmiz/order/v1;v1";
```

<div dir="rtl">

3. گردش کار بخش ۵ را کامل اجرا کن (`lint`، `breaking`، `generate`، `build-openapi`، `check-openapi`).
4. سرویس مصرف‌کننده کد تولیدی را با این importpath می‌گیرد: `github.com/Tecso-Dev/sarmiz/libs/go/gen/sarmiz/<service>/v1`. بعد از merge شدن `W1-PA-2`، پوشه‌ی `use ./libs/go/gen` به `go.work` ریشه اضافه می‌شود تا ماژول خودکار لینک شود؛ تا آن موقع مصرف‌کننده `require` و `replace` به سمت ریشه‌ی مخزن می‌زند.

## ۷. JSON Schema رویدادها

برای هر subject جدول بخش ۶٫۳ یک فایل در <span dir="ltr">`proto/events/`</span> هست. نام فایل خود subject است، مثل `sarmiz.order.order.created.schema.json`. هر schema دو چیز را می‌سنجد: envelope مشترک (`id`، `type`، `version`، `time`، `venue_id`، `traceparent`، `data`) و فیلدهای `data` همان رویداد. schemaها draft 2020-12 هستند و `version` در همه روی ۱ قفل شده است؛ تغییر ناسازگار `data` یعنی نسخه‌ی تازه و schema به‌روز (بخش ۸). دو schema مربوط به import هم از الان هستند چون جدول بخش ۶٫۳ نُه رویداد را برمی‌شمارد؛ کار `ai` اما انتشار ۲ است. سرویسی که رویداد را منتشر می‌کند صاحب schema آن است؛ تست `schemas_test.go` در `libs/go/kit/events` نمونه‌ی هر نُه رویداد را با `events.New` می‌سازد و معتبرها را می‌پذیرد و شکسته‌ها را رد می‌کند.

دو قاعده را JSON Schema نمی‌تواند بسنجد، پس اینجا نوشته شده‌اند و انتشاردهنده مسئول آن‌ها است:

- `venue_id` envelope ملاک است: مصرف‌کننده با همان فیلتر و مسیریابی می‌کند و `data.venue_id` باید با آن برابر باشد. schema نمی‌تواند دو مقدار را با هم مقایسه کند (دو شناسه‌ی متفاوت را می‌پذیرد)، پس برابر بودن را انتشاردهنده تضمین می‌کند.
- پول در رویدادها **عدد** JSON است (kit عدد صحیح Go را به‌شکل عدد serializes می‌کند)، ولی در REST **رشته** است (<span dir="ltr">`"2400000"`</span>). مرورگر هر دو را می‌بیند چون بخش ۶٫۴ SPEC همان envelope رویداد را روی WebSocket می‌فرستد؛ کلاینت وب قبل از حساب‌وکتاب با <span dir="ltr">`Number(...)`</span> تبدیل کند (یادداشت راهنمای ۰۶). `time` هم باید به `Z` ختم شود (UTC، بخش ۶٫۱) و در همه‌ی schemaها با pattern قفل شده است.

## ۸. تغییر امن قرارداد

| می‌خواهی | درست | غلط |
|---|---|---|
| فیلد اضافه کنی | شماره‌ی تازه، اختیاری برای clientهای قدیمی | استفاده از شماره‌ی یک فیلد حذف‌شده |
| فیلد حذف کنی | اول مصرف‌کننده‌ها را عوض کن، بعد حذف کن و شماره و نام را `reserved` کن | حذف یک‌باره در حالی که کسی هنوز می‌خواندش |
| نام یا نوع عوض کنی | فیلد تازه بساز، هر دو را مدتی پر کن، بعد قدیمی را حذف کن | تغییر درجا |
| شکل `data` رویداد را عوض کنی | افزودن فیلد آزاد است؛ تغییر ناسازگار یعنی `version` تازه و مصرف‌کننده‌ای که هر دو را می‌فهمد | تغییر معنی یک فیلد بدون نسخه‌ی تازه |

هیچ‌وقت شماره‌ی فیلد را دوباره استفاده یا عوض نکن. اگر واقعاً لازم است `buf breaking` را نادیده بگیری، اول با منتور حرف بزن. هر تغییری که با بخش ۶ مشخصات فنی فرق کند، سند تصمیم در <span dir="ltr">`docs/decisions/`</span> می‌خواهد.

## ۹. چه کسی بازبینی می‌کند

| مسیر | نویسنده | بازبین |
|---|---|---|
| <span dir="ltr">`sarmiz/identity/v1/`</span>، <span dir="ltr">`sarmiz/catalog/v1/`</span> | هسته | فرانت، سفارش، پلتفرم |
| <span dir="ltr">`sarmiz/order/v1/`</span> | سفارش | هسته، فرانت، پلتفرم |
| <span dir="ltr">`events/`</span> | بخشِ منتشرکننده | بخش‌های مصرف‌کننده |
| `buf.yaml` و تنظیمات تولید کد | پلتفرم | یک بخش دیگر |
| هر چیزی درباره‌ی ورود یا پرداخت | بخش صاحب آن | منتور هم |

## ۱۰. در کدام هفته چه چیزی ساخته می‌شود

| هفته | کار | چه چیزی | تحویل |
|---|---|---|---|
| ۱ | `W1-PA-3` | ابزار `buf`، ساختار پوشه، تولید کد و OpenAPI | [platform-ai](../docs/handoffs/week-1/platform-ai.md) |
| ۱ | `W1-CORE-4` | proto سرویس‌های `identity` و `catalog` برای هفته‌های ۱ و ۲ | [core](../docs/handoffs/week-1/core.md) |
| ۱ | `W1-ORD-2` | proto ساخت و خواندن سفارش | [order](../docs/handoffs/week-1/order.md) |
| ۱ | `W1-ORD-4` | JSON Schema رویدادها در <span dir="ltr">`events/`</span> | [order](../docs/handoffs/week-1/order.md) |

بعد از هفته‌ی ۱، هر کاری که متد یا رویداد تازه لازم دارد، تغییر proto یا schema را در PR جدای قرارداد می‌فرستد.

</div>
