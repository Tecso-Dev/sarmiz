<div dir="rtl">

# اپ وب (`web`)

اپ React سرمیز: منوی مهمان، پنل صاحب کسب‌وکار، صفحه‌ی آشپزخانه، صفحه‌ی معرفی و پنل ادمین Tecso، همه در یک اپ. مسئول این پوشه بخش فرانت (`web`) است.

[فهرست مستندات](../docs/README.md) | [فصل ۵: فرانت‌اند](../docs/guide/05-frontend.md)

## ۱. این اپ چیست

یک اپ Vite با React، TypeScript در حالت strict، Tailwind CSS، React Router و TanStack Query. خروجی build فایل‌های ثابت است که Nginx پشت CDN می‌دهد. مرورگر فقط با دو جا حرف می‌زند: `gateway` از راه REST روی <span dir="ltr">`/api/v1/*`</span> و `realtime` از راه WebSocket روی <span dir="ltr">`/ws`</span>.

## ۲. چهار گروه مسیر

هر گروه lazy بارگذاری می‌شود تا کد پنل و ادمین به گوشی مهمان نرسد.

| مسیر                                                                                                          | مخاطب                    | نکته                                                          |
| ------------------------------------------------------------------------------------------------------------- | ------------------------ | ------------------------------------------------------------- |
| <span dir="ltr">`/`</span> و <span dir="ltr">`/pricing`</span>                                                | بازدیدکننده              | از پیش به HTML ساخته می‌شود (prerender) برای موتورهای جست‌وجو |
| <span dir="ltr">`/t/:qrToken`</span>، <span dir="ltr">`/m/:slug`</span>، <span dir="ltr">`/o/:orderId`</span> | مهمان                    | بدون ورود؛ بودجه‌ی کارایی سخت                                 |
| <span dir="ltr">`/panel/*`</span>، از جمله <span dir="ltr">`/panel/kitchen`</span>                            | صاحب کسب‌وکار و آشپزخانه | ورود با کد یک‌بارمصرف                                         |
| <span dir="ltr">`/admin/*`</span>                                                                             | ادمین Tecso              | فقط با claim به نام `adm`                                     |

در وضعیت فعلی، مسیر <span dir="ltr">`/panel/*`</span> به `PanelPage` و مسیر <span dir="ltr">`/admin/*`</span> به `AdminPage` متصل است. مسیر <span dir="ltr">`/panel/kitchen`</span> در این مرحله زیرمسیری از پنل است و صفحه‌ی مستقل آشپزخانه هنوز پیاده‌سازی نشده است. تعیین و پیاده‌سازی زیرصفحه‌های مستقل پنل در تسک‌های بعدی انجام می‌شود.

مسیر <span dir="ltr">`/login`</span> صفحه‌ی ورود را نشان می‌دهد و <span dir="ltr">`/panel/*`</span> با `RequireAuth` محافظت می‌شود؛ کاربر واردنشده به صفحه‌ی ورود می‌رود و بعد از ورود به همان مسیر برمی‌گردد. در این مرحله جریان ورود و ساخت کسب‌وکار روی state محلی (لایه‌ی جعلی) است و اتصال واقعی به API، تازه‌سازی توکن و آزمون `staging` بعد از ادغام `W1-WEB-5` و قراردادهای `identity` و `catalog` انجام می‌شود.

## ۳. قاعده‌هایی که نباید بشکنند

از `AGENTS.md` و بخش ۱۹ [مشخصات فنی](../docs/SPEC.md):

1. TypeScript strict و بدون `any`. نوع‌های API فقط از کلاینت ساخته‌شده از `docs/api/openapi.yaml` می‌آیند.
2. داده‌ی سرور با TanStack Query، با `staleTime` جدا برای هر منبع و کلید query که شناسه‌ی کسب‌وکار را دارد.
3. فقط utilityهای منطقی Tailwind: <span dir="ltr">`ms-`</span>، <span dir="ltr">`me-`</span>، <span dir="ltr">`ps-`</span>، <span dir="ltr">`pe-`</span>، `text-start`. هرگز چپ و راست. رابط اول راست‌به‌چپ است.
4. همه‌ی متن‌های دیدنی از لایه‌ی i18n می‌آیند. زبان رابط `fa` (پیش‌فرض) و `en`؛ جهت از زبان می‌آید (`fa`، `ar`، `ckb`، `azb` راست‌به‌چپ).
5. عدد و قیمت با `Intl.NumberFormat`؛ قیمت به تومان نشان داده می‌شود ولی API همیشه ریال است.
6. توکن‌ها فقط در کوکی‌های `HttpOnly` هستند. هیچ توکنی در `localStorage` یا state اپ نیست.
7. سبد مهمان در `localStorage` با کلید میز. جمع سفارش را سرور حساب می‌کند.
8. ناحیه‌ی لمس دست‌کم ۴۴ پیکسل، focus دیدنی، تضاد WCAG AA. متن زعفرانی روی زمینه‌ی کرم ممنوع.
9. متن منو و جواب گارسون هوشمند همیشه متن ساده‌اند، هرگز HTML.
10. error boundaryها خطا را به GlitchTip گزارش می‌دهند، بدون داده‌ی شخصی.
11. JavaScript مسیر مهمان حداکثر ۱۵۰ کیلوبایت gzip و LCP زیر ۲ ثانیه روی 4G.

### نسبت کنتراست رنگ‌های معنایی

نسبت کنتراست رنگ‌های معنایی در برابر پس‌زمینه‌های کرم و سفید:

| رنگ معنایی | مقدار رنگ                        | روی کرم <span dir="ltr">`#FBF6EC`</span> | روی سفید <span dir="ltr">`#FFFFFF`</span> |
| ---------- | -------------------------------- | ---------------------------------------: | ----------------------------------------: |
| موفقیت     | <span dir="ltr">`#166534`</span> |                                   6.62:1 |                                    7.13:1 |
| خطا        | <span dir="ltr">`#B42318`</span> |                                   6.10:1 |                                    6.57:1 |
| هشدار      | <span dir="ltr">`#92400E`</span> |                                   6.58:1 |                                    7.09:1 |

تمام نسبت‌ها از حداقل 4.5:1 موردنیاز WCAG AA برای متن معمولی بیشتر هستند. این نسبت‌ها فقط برای متن روی پس‌زمینه‌های مشخص‌شده معتبرند.

رنگ‌ها و فونت از [راهنمای برند](../docs/brand/README.md) می‌آیند. لوگو و favicon آماده‌اند: محتوای <span dir="ltr">`docs/brand/logo/web/`</span> را در <span dir="ltr">`public/`</span> کپی کن ([راهنمای لوگو](../docs/brand/logo/README.md)).

## ۴. ساختار فعلی پوشه‌ها

</div>

```text
web/
├── src/
│   ├── api/
│   │   ├── ApiError.ts
│   │   ├── client.ts
│   │   ├── generated/schema.d.ts
│   │   ├── queryClient.ts
│   │   └── toApiError.ts
│   ├── app/
│   │   ├── ErrorBoundary.tsx
│   │   ├── LanguageSwitcher.tsx
│   │   ├── LanguageSwitcher.test.tsx
│   │   ├── RouteElement.tsx
│   │   ├── routeComponents.tsx
│   │   ├── routeComponents.test.tsx
│   │   └── router.tsx
│   ├── assets/fonts/
│   │   ├── OFL.txt
│   │   ├── Vazirmatn-Regular.woff2
│   │   └── Vazirmatn-Bold.woff2
│   ├── auth/
│   │   ├── AuthContext.tsx, AuthStateContext.ts, RequireAuth.tsx, useAuth.ts
│   │   ├── phone.ts
│   │   └── returnTo.ts
│   ├── components/ui/  Button, Card, EmptyState, Input, Modal, Sheet, Skeleton, Toast
│   ├── i18n/
│   │   ├── config.ts
│   │   ├── config.test.ts
│   │   ├── fa.json
│   │   └── en.json
│   ├── lib/            reportError.ts
│   ├── routes/
│   │   ├── admin/      AdminPage.tsx
│   │   ├── auth/       LoginPage.tsx, PhonePage.tsx, OtpPage.tsx
│   │   ├── dev/        ComponentShowcase.tsx
│   │   ├── guest/      GuestPage.tsx, MenuPage.tsx, OrderPage.tsx
│   │   ├── landing/    HomePage.tsx, PricingPage.tsx
│   │   ├── panel/      PanelPage.tsx, CreateVenueForm.tsx
│   │   └── pages.test.tsx
│   ├── styles/         tokens.css
│   ├── test/           setup.ts
│   ├── index.css
│   └── main.tsx
├── public/
│   ├── apple-touch-icon.png
│   ├── favicon.ico
│   ├── favicon.svg
│   ├── icon-192.png
│   ├── icon-512.png
│   ├── icon-maskable-512.png
│   └── og-image.png
├── index.html, package.json, vite.config.ts, eslint.config.js, tsconfig*.json
├── Dockerfile
├── nginx.conf
├── .dockerignore
└── README.md
```

<div dir="rtl">

هیچ فایلی در `routes/guest` از `routes/panel` یا `routes/admin` import نمی‌کند.

## ۵. ساختن کلاینت API

1. بخش پلتفرم `docs/api/openapi.yaml` را از protoها می‌سازد (`W1-PA-3`).
2. ابزار ساخت typeهای TypeScript در `W1-WEB-5` انتخاب شده است: <span dir="ltr">`openapi-typescript`</span>. دستورش <span dir="ltr">`npm run generate:api`</span> است و در جدول بخش ۶ هم آمده است. این ابزار هنوز TypeScript 5 را به‌عنوان peer dependency اعلام می‌کند؛ چون اپ روی TypeScript 6 است، در `package.json` با `overrides` نسخه‌ی TypeScript ریشه به آن پاس داده می‌شود تا <span dir="ltr">`npm ci`</span> بدون پرچم اضافه کار کند.
3. خروجی در <span dir="ltr">`src/api/generated/schema.d.ts`</span> می‌نشیند و دستی ویرایش نمی‌شود. اگر نوعی اشتباه است، proto را درست کن. این پوشه در <span dir="ltr">`.prettierignore`</span> و <span dir="ltr">`eslint.config.js`</span> نادیده گرفته می‌شود.
4. هر PR که `openapi.yaml` را عوض می‌کند، کلاینت را هم با <span dir="ltr">`npm run generate:api`</span> دوباره می‌سازد. CI در <span dir="ltr">`.github/workflows/web.yml`</span> اگر خروجی تولیدشده با نسخه‌ی commit‌شده فرق داشته باشد شکست می‌خورد.

لایه‌ی fetch در <span dir="ltr">`src/api/client.ts`</span> است و typeهای مسیر، پارامترها، بدنه و پاسخ را از <span dir="ltr">`src/api/generated/schema.d.ts`</span> می‌گیرد. پارامترهای مسیر و بدنه‌ی لازم در سطح type اجباری‌اند و درخواست‌ها همیشه با <span dir="ltr">`credentials: "include"`</span> فرستاده می‌شوند تا کوکی‌های <span dir="ltr">`HttpOnly`</span> همراهشان بروند. خطاهای پاسخ با <span dir="ltr">`toApiError`</span> به <span dir="ltr">`ApiError`</span> تبدیل می‌شوند؛ <span dir="ltr">`apiErrorMessageKey`</span> کلید ترجمه‌ی پیام را برمی‌گرداند و <span dir="ltr">`fieldError`</span> خطای هر فیلد فرم را از <span dir="ltr">`fields`</span> بیرون می‌کشد. خطاهای رندر در <span dir="ltr">`src/app/ErrorBoundary.tsx`</span> گرفته می‌شوند و گزارش خطاهای غیرمنتظره فعلاً از <span dir="ltr">`src/lib/reportError.ts`</span> فقط در کنسول توسعه می‌نویسد و اتصال GlitchTip در <span dir="ltr">`W2-PA-3`</span> انجام می‌شود.

## ۶. اجرا و تست

تمام دستورها را از پوشه‌ی <span dir="ltr">`web/`</span> اجرا کن.

| کار                         | دستور                                                 |
| --------------------------- | ----------------------------------------------------- |
| نصب وابستگی‌ها              | `npm ci`                                              |
| ساخت typeهای API            | `npm run generate:api`                                |
| اجرای سرور توسعه            | `npm run dev`                                         |
| بررسی کد با ESLint          | `npm run lint`                                        |
| بررسی قالب‌بندی فایل‌ها     | `npm run format:check`                                |
| اصلاح قالب‌بندی فایل‌ها     | `npm run format`                                      |
| اجرای تست‌ها                | `npm run test:run`                                    |
| اجرای تست‌ها در حالت تعاملی | `npm run test`                                        |
| ساخت نسخه‌ی تولید           | `npm run build`                                       |
| مشاهده‌ی نسخه‌ی تولید       | `npm run preview`                                     |
| ساخت تصویر Docker           | <span dir="ltr">`docker build -t sarmiz-web .`</span> |
| اجرای تصویر Docker          | `docker run --rm -p 8080:8080 sarmiz-web`             |

تست‌های واحد و رابط کاربری با Vitest و Testing Library اجرا می‌شوند.

**تصویر Docker.** `web/Dockerfile` اپ را با Node ۲۴ می‌سازد و فقط فایل‌های ثابت را در تصویر نهایی Nginx می‌گذارد. این تصویر با کاربر غیر root کار می‌کند و روی پورت ۸۰۸۰ گوش می‌دهد (نه ۸۰)؛ پس برای دیدن اپ در `http://localhost:8080` از <span dir="ltr">`-p 8080:8080`</span> استفاده کن. تنظیم Nginx در `web/nginx.conf` است:

- متن‌های فشرده‌پذیر (JavaScript، CSS، JSON، SVG) با gzip فرستاده می‌شوند.
- `index.html` کش نمی‌شود (`no-cache`) تا نسخه‌ی تازه فوراً دیده شود.
- فایل‌های <span dir="ltr">`/assets/`</span> نام هش‌دار دارند و یک سال کش می‌شوند (`immutable`). اگر فایلی نباشد، جواب ۴۰۴ است، نه صفحه‌ی اپ.
- هر مسیر دیگر (مثل <span dir="ltr">`/t/abc`</span>) به `index.html` برمی‌گردد تا لینک مستقیم و رفرش کار کنند.

همین ساخت و اجرا در CI هم امتحان می‌شود (<span dir="ltr">`.github/workflows/web.yml`</span>).

تست سرتاسری (Playwright، در <span dir="ltr">`tests/e2e/`</span>) در هفته‌ی پنجم اضافه می‌شود.

## ۷. کارهای فرانت در هر هفته

| هفته | کارها                                                      | تحویل                                                 |
| ---- | ---------------------------------------------------------- | ----------------------------------------------------- |
| ۱    | `W1-WEB-1`، `W1-WEB-2`، `W1-WEB-3`، `W1-WEB-4`، `W1-WEB-5` | [week-1/web.md](../docs/handoffs/week-1/web.md)       |
| ۲    | `W2-WEB-1`، `W2-WEB-2`، `W2-WEB-3`، `W2-WEB-4`، `W2-WEB-5` | [week-2/web.md](../docs/handoffs/week-2/web.md)       |
| ۳    | `W3-WEB-1`، `W3-WEB-2`، `W3-WEB-3`، `W3-WEB-4`             | [week-3/web.md](../docs/handoffs/week-3/web.md)       |
| ۴    | `W4-WEB-1`، `W4-WEB-2`، `W4-WEB-3`، `W4-WEB-4`             | [week-4/web.md](../docs/handoffs/week-4/web.md)       |
| ۵    | `W5-WEB-1`، `W5-WEB-2`، `W5-WEB-3`، `W5-WEB-4`، `W5-WEB-5` | [week-5/web.md](../docs/handoffs/week-5/web.md)       |
| ۶    | کارهای مشترک `W6-ALL-1` تا `W6-ALL-6`                      | [week-6/README.md](../docs/handoffs/week-6/README.md) |

`W1-WEB-3` بازبینی منتور می‌خواهد. `W4-WEB-3` (بخش داشبورد) و `W5-WEB-2` اختیاری‌اند.

## ۸. بیشتر بخوان

- [فصل ۵: فرانت‌اند](../docs/guide/05-frontend.md) و [فصل ۲۲: چندزبانگی، راست‌به‌چپ و دسترس‌پذیری](../docs/guide/22-i18n-rtl-accessibility.md).
- [فصل ۱۷: تست](../docs/guide/17-testing.md) و [پوشه‌ی طراحی](../docs/design/README.md).
- [قواعد دستیارهای AI](../AGENTS.md) و [راهنمای مشارکت](../CONTRIBUTING.md).

</div>
