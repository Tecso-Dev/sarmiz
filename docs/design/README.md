<div dir="rtl">

# طراحی

این پوشه جای wireframeها (طرح ساده‌ی چیدمان صفحه، بدون رنگ و جزئیات نهایی) و بعداً تصویر صفحه‌های نهایی سرمیز است.

[فهرست مستندات](../README.md) | [فصل ۵: فرانت‌اند](../guide/05-frontend.md) | [راهنمای برند](../brand/README.md)

## ۱. چه چیزی اینجا می‌آید

| چه                                         | کی                                            | چه کسی    |
| ------------------------------------------ | --------------------------------------------- | --------- |
| wireframe صفحه‌های اصلی                    | هفته‌ی ۱، کار `W1-WEB-3`                      | بخش فرانت |
| wireframe صفحه‌هایی که بعداً اضافه می‌شوند | پیش از شروع کار همان صفحه                     | بخش فرانت |
| تصویر صفحه‌های نهایی، روی گوشی و تبلت      | بعد از merge هر صفحه، و آخرین بار در هفته‌ی ۶ | بخش فرانت |

فایل منبع ابزار طراحی را هم، اگر داری، کنار تصویر بگذار. تصویر باید بدون آن ابزار هم دیده شود (PNG یا SVG).

## ۲. نام‌گذاری فایل‌ها

</div>

```text
<kind>-<screen>-<device>-v<N>.<ext>
wireframe-guest-menu-phone-v1.png
wireframe-kitchen-screen-tablet-v2.png
final-guest-menu-phone-v1.png
```

<div dir="rtl">

- `kind`: `wireframe` یا `final`. `device`: `phone`، `tablet` یا `desktop`.
- نسخه‌ی تازه فایل تازه است؛ نسخه‌ی قبلی را پاک نکن تا تاریخچه بماند.
- نام‌ها انگلیسی، با حروف کوچک و خط تیره.

## ۳. صفحه‌هایی که wireframe لازم دارند

وایرفریم‌های محدوده‌ی `W1-WEB-3`، `W2-WEB-3` و پیش‌نویس‌های `W2-WEB-4` و `W3-WEB-1` ساخته شده‌اند:

- [x] منوی مهمان (<span dir="ltr">`/t/:qrToken`</span>)
  - [wireframe-guest-menu-phone-v1.svg](wireframe-guest-menu-phone-v1.svg) — تأییدشده در هفته‌ی ۱
  - [wireframe-guest-menu-phone-v2.svg](wireframe-guest-menu-phone-v2.svg) — پیش‌نویس بررسی برای `W2-WEB-4`
- [x] برگه‌ی آیتم با گزینه‌ها
  - [wireframe-item-sheet-phone-v1.svg](wireframe-item-sheet-phone-v1.svg) — تأییدشده در هفته‌ی ۱
  - [wireframe-item-sheet-phone-v2.svg](wireframe-item-sheet-phone-v2.svg) — پیش‌نویس بررسی برای `W2-WEB-4`
- [x] سبد و ثبت سفارش
  - [wireframe-cart-checkout-phone-v1.svg](wireframe-cart-checkout-phone-v1.svg) — تأییدشده در هفته‌ی ۱
  - [wireframe-cart-checkout-phone-v2.svg](wireframe-cart-checkout-phone-v2.svg) — پیش‌نویس بررسی برای `W3-WEB-1`
- [x] صفحه‌ی وضعیت سفارش (<span dir="ltr">`/o/:orderId`</span>)
  - [wireframe-order-status-phone-v1.svg](wireframe-order-status-phone-v1.svg)
- [x] ویرایشگر منو در پنل
  - [wireframe-menu-editor-desktop-v1.svg](wireframe-menu-editor-desktop-v1.svg)
- [x] صفحه‌ی آشپزخانه (<span dir="ltr">`/panel/kitchen`</span>)
  - [wireframe-kitchen-tablet-v1.svg](wireframe-kitchen-tablet-v1.svg)
- [x] صفحه‌ی میزها و QR در پنل
  - [wireframe-tables-qr-desktop-v1.svg](wireframe-tables-qr-desktop-v1.svg)
- [x] برگه‌ی چاپ QR روی کاغذ A4
  - [wireframe-qr-print-desktop-v1.svg](wireframe-qr-print-desktop-v1.svg)

وایرفریم‌ها شامل حالت‌های اصلی، بارگذاری، خالی و خطا هستند؛ برای صفحه‌ی میزها پنجره‌ی تأیید ساخت دوباره‌ی QR و برای برگه‌ی چاپ حالت خطای تصویر QR هم کشیده شده است. نسخه‌ی ۲ منوی مهمان و برگه‌ی آیتم برای `W2-WEB-4` حالت‌های جست‌وجو، فیلتر رژیم و حساسیت، «چیزی پیدا نشد»، QR نامعتبر، آیتم تمام‌شده و خطای گروه اجباری را اضافه می‌کند و دکمه‌ی سبد خرید هفته‌ی ۳ را کنار می‌گذارد. منوی مهمان در دو زبان فارسی (RTL) و انگلیسی (LTR) طراحی شده و پیش‌نویس محتوای عربی با برچسب‌های رابط فارسی هم آمده است. نسخه‌ی ۲ سبد خرید و ثبت سفارش برای `W3-WEB-1` حالت اصلی فارسی (RTL) و انگلیسی (LTR)، بارگذاری، سبد خالی، قلم ناموجود یا خارج از زمان سرویس، محدودیت نرخ با `Retry-After` و خطای شبکه با تلاش دوباره‌ی idempotent را با کنترل‌های ۴۴px پوشش می‌دهد و فقط پرداخت پای صندوق را نشان می‌دهد.

**وضعیت تأیید:** وایرفریم‌های هفته‌ی ۱ تأیید شده‌اند. وایرفریم‌های `W2-WEB-3`، نسخه‌ی ۲ منوی مهمان و برگه‌ی آیتم و نسخه‌ی ۲ سبد خرید و ثبت سفارش آماده‌ی بررسی و تأیید منتور هستند. تیک‌های بالا به معنی تکمیل طراحی هستند، نه تأیید منتور. صفحه‌ی میزها و QR، برگه‌ی چاپ، پیاده‌سازی `W2-WEB-4` و پیاده‌سازی `W3-WEB-1` تا تأیید منتور ساخته نمی‌شوند.

## ۴. تأیید منتور

> [!IMPORTANT]
> هیچ صفحه‌ای پیش از تأیید wireframeش ساخته نمی‌شود. wireframeها با یک PR به این پوشه می‌آیند و منتور همان PR را تأیید می‌کند. اگر بعداً چیدمان یک صفحه عوض شد، wireframe تازه دوباره تأیید می‌خواهد.

در توضیح PR بنویس هر wireframe کدام قاعده‌های [راهنمای برند](../brand/README.md) و [فصل ۲۲](../guide/22-i18n-rtl-accessibility.md) را رعایت کرده است: ناحیه‌ی لمس، تضاد رنگ، و اینکه در منوی مهمان هویت کسب‌وکار جلوتر از سرمیز است.

</div>
