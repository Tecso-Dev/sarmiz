<div dir="rtl">

# ساختار شکست کار (WBS)

WBS کل کار پروژه را به بسته‌های کوچک می‌شکند تا هیچ کاری فراموش نشود و هر کار یک صاحب داشته باشد. هر بسته‌ی کار با issueهای GitHub همان کارها برابر است. دو بخش (۷ و ۸) کارهایی‌اند که کد نیستند و تا امروز issue ندارند.

[بسته‌ی مدیریت پروژه](README.md) | [محدوده](scope.md) | [برنامه‌ی زمانی](schedule.md) | [فهرست کارها](../backlog.md)

## ۱. قاعده‌ها

- **صد درصد:** هر چیزی که برای MVP لازم است در یکی از بخش‌های ۱ تا ۸ آمده؛ هر چیزی که نیامده در [محدوده](scope.md) نیست.
- **یک صاحب:** هر بسته‌ی کار یک مسئول دارد. «هر دو» یعنی کار مشترک با یک رهبر در issue.
- **برنامه‌ریزی موجی:** MVP تا سطح کار شکسته شده و برآورد دارد. فاز ۲ (بخش ۹) فقط تا سطح بسته است و در `M6` به خط مبنا می‌رسد.
- **اندازه:** نفر-روز، برآورد نسبی از [برنامه‌ی زمانی](schedule.md) بخش ۲. اعداد را بعد از سه هفته با واقعیت مقایسه کنید.
- **نام‌ها:** شناسه‌ی کارها همان [فهرست کارها](../backlog.md) است. <span dir="ltr">`PM-*`</span>، <span dir="ltr">`GL-*`</span> و <span dir="ltr">`COM-*`</span> کارهایی‌اند که پروژه‌ی مدیریتی، راه‌اندازی و تجاری اضافه کرده‌اند.

## ۲. شمار کارها

| | تعداد |
|---|---|
| **جمع کارهای ساخت انتشار ۱** (۳۶ + ۲۹ + ۲) | **۶۷** |
| کارهای MVP (بخش‌های ۲ تا ۶) | ۳۶ |
| کارهای فاز ۲ (بخش ۹) | ۲۹ |
| کارهای تمام‌شده پیش از خط مبنای ۲ | ۲ (`W1-ORD-1`، `W1-WEB-1`) |
| کارهای برش‌خورده به انتشار ۲ | ۱۶ (`release-2`) |
| کارهای ادغام‌شده | ۷ |
| بسته‌های بدون issue (بخش‌های ۱، ۷ و ۸) | ۱۲ |

از ۹۱ کار طرح اول ([سند ۷](../decisions/0007-three-person-team.md))، ۱۶ کار به انتشار ۲ رفته و ۷ کار در کار دیگری ادغام شده است؛ باقی ۶۸ کار شامل کار منتور `W0-M-1` و ۶۷ کار ساخت است. issueهای GitHub یک issue سنجاق‌شده‌ی وضعیت هم دارند که کار نیست.

## ۳. بخش‌های ۱ تا ۸

| کد WBS | بسته‌ی کار | شناسه‌ها | مسئول | برآورد (نفر-روز) | یادداشت |
|---|---|---|---|---|---|
| **۱** | **مدیریت پروژه** | | | | |
| ۱٫۱ | منشور، دامنه، خط مبنا و برنامه‌ی ارتباطات | `PM-1` | حامی (منتور) |  | این بسته‌ی مستندات |
| ۱٫۲ | جلسه‌ی شروع نسخه‌ی ۲ و ریتم هفتگی (برنامه‌ریزی، دمو) | `PM-2` | حامی (منتور) |  |  |
| ۱٫۳ | کنترل تغییر، دفتر تصمیم و ثبت ریسک | `PM-3` | حامی (منتور) |  |  |
| **۲** | **پایه‌ی فنی** | | | | |
| ۲٫۱ | محیط محلی، شاسی Go، ابزار proto، CI | `W1-PA-1` ([#15](https://github.com/Tecso-Dev/sarmiz/issues/15))، `W1-PA-2` ([#16](https://github.com/Tecso-Dev/sarmiz/issues/16))، `W1-PA-3` ([#17](https://github.com/Tecso-Dev/sarmiz/issues/17))، `W1-PA-5` ([#19](https://github.com/Tecso-Dev/sarmiz/issues/19)) | `Moh4mmadNSZ` | ۱۰٫۵ |  |
| ۲٫۲ | طرح داده و قراردادها | `W1-CORE-1` ([#2](https://github.com/Tecso-Dev/sarmiz/issues/2))، `W1-CORE-4` ([#5](https://github.com/Tecso-Dev/sarmiz/issues/5))، `W1-ORD-2` ([#7](https://github.com/Tecso-Dev/sarmiz/issues/7))، `W1-ORD-4` ([#9](https://github.com/Tecso-Dev/sarmiz/issues/9)) | هر دو | ۱۱٫۵ |  |
| ۲٫۳ | cluster و استقرار staging | `W1-PA-6` ([#20](https://github.com/Tecso-Dev/sarmiz/issues/20)) | `Moh4mmadNSZ` | ۵٫۰ |  |
| **۳** | **ورود و دسترسی** | | | | |
| ۳٫۱ | سرویس identity و ورود با کد پیامکی | `W1-CORE-2` ([#3](https://github.com/Tecso-Dev/sarmiz/issues/3)) | `elshan85-mhz` | ۴٫۰ | نیاز به بازبینی منتور |
| ۳٫۲ | gateway: اسکلت و مسیرها، نقش‌ها، محدودیت نرخ | `W1-PA-4` ([#18](https://github.com/Tecso-Dev/sarmiz/issues/18))، `W2-PA-1` ([#37](https://github.com/Tecso-Dev/sarmiz/issues/37)) | `Moh4mmadNSZ` | ۸٫۰ | از E به M منتقل شد (CR-001) |
| **۴** | **منو و کسب‌وکار** | | | | |
| ۴٫۱ | سرویس catalog: اسکلت، منو، میز و QR، منوی عمومی، قرارداد قیمت‌گذاری | `W1-CORE-3` ([#4](https://github.com/Tecso-Dev/sarmiz/issues/4))، `W2-CORE-1` ([#22](https://github.com/Tecso-Dev/sarmiz/issues/22))، `W2-CORE-4` ([#25](https://github.com/Tecso-Dev/sarmiz/issues/25))، `W2-CORE-5` ([#26](https://github.com/Tecso-Dev/sarmiz/issues/26))، `W2-CORE-6` ([#27](https://github.com/Tecso-Dev/sarmiz/issues/27)) | `elshan85-mhz` | ۱۳٫۰ |  |
| ۴٫۲ | پنل: ورود، ویرایشگر منو، میزها و طراح QR | `W1-WEB-4` ([#13](https://github.com/Tecso-Dev/sarmiz/issues/13))، `W2-WEB-1` ([#32](https://github.com/Tecso-Dev/sarmiz/issues/32))، `W2-WEB-3` ([#34](https://github.com/Tecso-Dev/sarmiz/issues/34)) | `elshan85-mhz` | ۹٫۰ |  |
| ۴٫۳ | طراحی و پایه‌ی وب | `W1-WEB-2` ([#11](https://github.com/Tecso-Dev/sarmiz/issues/11))، `W1-WEB-3` ([#12](https://github.com/Tecso-Dev/sarmiz/issues/12))، `W1-WEB-5` ([#14](https://github.com/Tecso-Dev/sarmiz/issues/14)) | `elshan85-mhz` | ۵٫۵ |  |
| ۴٫۴ | منوی مهمان | `W2-WEB-4` ([#35](https://github.com/Tecso-Dev/sarmiz/issues/35)) | `elshan85-mhz` | ۲٫۵ |  |
| **۵** | **سفارش** | | | | |
| ۵٫۱ | سرویس order: ساخت سفارش، ماشین وضعیت، رویدادها | `W2-ORD-1` ([#28](https://github.com/Tecso-Dev/sarmiz/issues/28))، `W2-ORD-2` ([#29](https://github.com/Tecso-Dev/sarmiz/issues/29))، `W2-ORD-3` ([#30](https://github.com/Tecso-Dev/sarmiz/issues/30)) | `Moh4mmadNSZ` | ۸٫۵ | W2-ORD-1 در PR شماره‌ی ۱۰۱ در بازبینی است |
| ۵٫۲ | realtime | `W2-ORD-4` ([#31](https://github.com/Tecso-Dev/sarmiz/issues/31)) | `Moh4mmadNSZ` | ۴٫۰ |  |
| ۵٫۳ | پرداخت پای صندوق | `W3-ORD-3` ([#48](https://github.com/Tecso-Dev/sarmiz/issues/48)) | `Moh4mmadNSZ` | ۲٫۵ | نیاز به بازبینی منتور |
| ۵٫۴ | وب مهمان و آشپزخانه: سبد، وضعیت زنده، صفحه‌ی آشپزخانه | `W3-WEB-1` ([#50](https://github.com/Tecso-Dev/sarmiz/issues/50))، `W3-WEB-2` ([#51](https://github.com/Tecso-Dev/sarmiz/issues/51))، `W3-WEB-3` ([#52](https://github.com/Tecso-Dev/sarmiz/issues/52)) | `elshan85-mhz` | ۹٫۰ |  |
| **۶** | **دروازه‌های آمادگی برای داده‌ی واقعی** | | | | |
| ۶٫۱ | پشتیبان‌گیری و آزمون بازیابی | `W4-PA-1` ([#69](https://github.com/Tecso-Dev/sarmiz/issues/69)) | `Moh4mmadNSZ` | ۲٫۵ | از E به M منتقل شد (CR-001) |
| ۶٫۲ | تست جداسازی کسب‌وکارها | `W4-PA-3` ([#71](https://github.com/Tecso-Dev/sarmiz/issues/71)) | `elshan85-mhz` | ۲٫۵ |  |
| ۶٫۳ | بازبینی امنیتی و روز شکار باگ (نسخه‌ی MVP) | `W6-ALL-1` ([#86](https://github.com/Tecso-Dev/sarmiz/issues/86))، `W6-ALL-2` ([#87](https://github.com/Tecso-Dev/sarmiz/issues/87)) | هر دو | ۶٫۵ | نیاز به بازبینی منتور |
| **۷** | **بسته‌ی راه‌اندازی عمومی (بدون issue؛ باید ساخته شود)** | | | | |
| ۷٫۱ | دامنه‌ی نهایی و DNS | `GL-1` | حامی (منتور) |  | طول مدت: نامعلوم |
| ۷٫۲ | انتخاب شرکت میزبانی و اجاره‌ی سرور در ایران؛ جابه‌جایی cluster | `GL-2` | حامی و `Moh4mmadNSZ` |  | سند تصمیم تازه؛ طول مدت: نامعلوم |
| ۷٫۳ | حساب سرویس پیامک، خط ارسال و متن تأییدشده‌ی کد ورود | `GL-3` | حامی (منتور) |  | طول مدت تأیید خط: نامعلوم؛ باید از همین حالا پرسیده شود |
| ۷٫۴ | صفحه‌های «قوانین» و «حریم خصوصی» پس از مشورت با فرد صاحب‌صلاحیت | `GL-4` | حامی (منتور) |  | سؤال‌های بخش ۶ فصل ۲۳ راهنما |
| ۷٫۵ | چاپ QR و پایه‌ی میز، و آموزش کافه‌ی آزمایشی | `GL-5` | حامی و `elshan85-mhz` |  |  |
| **۸** | **بسته‌ی تجاری (بدون issue)** | | | | |
| ۸٫۱ | توافق با ۱ تا ۳ کافه‌ی آزمایشی (دوره‌ی رایگان و شرط تبدیل) | `COM-1` | حامی (منتور) |  |  |
| ۸٫۲ | تصمیم قیمت و روش دریافت اشتراک (تصمیم باز ۵) | `COM-2` | حامی (منتور) |  |  |
| ۸٫۳ | بازخورد هفتگی از کافه‌های آزمایشی | `COM-3` | حامی (منتور) |  |  |
| ۸٫۴ | تبدیل به مشتری پولی (هدف: ۳ کافه‌ی پولی ظرف ۸ هفته‌ی بعد از راه‌اندازی) | `COM-4` | حامی (منتور) |  |  |

## ۴. شناسه‌های بدون issue

بخش‌های ۱، ۷ و ۸ هنوز issue ندارند. بعد از تأیید این بسته، برای هر کدام یک issue با برچسب `type:task` و milestone مناسب ساخته می‌شود (با تأیید حامی). تا آن موقع همین صفحه مرجع است.

## ۵. بخش ۹: فاز ۲ (انتشار ۱ بعد از MVP)

| کد WBS | بسته‌ی کار | شناسه‌ها |
|---|---|---|
| ۹٫۱ | گزینه‌های آیتم، عکس و برند، ذخیره‌ی اشیا، داده‌ی نمونه، کلید «تمام شد» | `W2-CORE-2` ([#23](https://github.com/Tecso-Dev/sarmiz/issues/23))، `W2-WEB-2` ([#33](https://github.com/Tecso-Dev/sarmiz/issues/33))، `W2-CORE-3` ([#24](https://github.com/Tecso-Dev/sarmiz/issues/24))، `W2-PA-2` ([#38](https://github.com/Tecso-Dev/sarmiz/issues/38))، `W2-PA-5` ([#41](https://github.com/Tecso-Dev/sarmiz/issues/41))، `W3-CORE-2` ([#43](https://github.com/Tecso-Dev/sarmiz/issues/43)) |
| ۹٫۲ | درخواست خدمت و محکم‌کاری قواعد سفارش | `W3-ORD-1` ([#46](https://github.com/Tecso-Dev/sarmiz/issues/46))، `W3-ORD-2` ([#47](https://github.com/Tecso-Dev/sarmiz/issues/47)) |
| ۹٫۳ | پرداخت آنلاین (طرح ماژول، تنظیمات، sandbox، جریان مهمان) و تنظیمات پنل | `W3-ORD-4` ([#49](https://github.com/Tecso-Dev/sarmiz/issues/49))، `W4-ORD-1` ([#61](https://github.com/Tecso-Dev/sarmiz/issues/61))، `W4-ORD-2` ([#62](https://github.com/Tecso-Dev/sarmiz/issues/62))، `W4-WEB-1` ([#65](https://github.com/Tecso-Dev/sarmiz/issues/65))، `W4-WEB-2` ([#66](https://github.com/Tecso-Dev/sarmiz/issues/66)) |
| ۹٫۴ | API ادمین Tecso و لینک عمومی منو | `W4-CORE-2` ([#59](https://github.com/Tecso-Dev/sarmiz/issues/59))، `W4-CORE-3` ([#60](https://github.com/Tecso-Dev/sarmiz/issues/60)) |
| ۹٫۵ | لاگ مرکزی، metric و داشبورد | `W2-PA-3` ([#39](https://github.com/Tecso-Dev/sarmiz/issues/39))، `W3-PA-1` ([#54](https://github.com/Tecso-Dev/sarmiz/issues/54)) |
| ۹٫۶ | دموها، صفحه‌ی معرفی و قیمت، تست‌های سرتاسری، تاب‌آوری، تست بار، آمادگی production، تمرین بازیابی | `W5-CORE-2` ([#74](https://github.com/Tecso-Dev/sarmiz/issues/74))، `W5-WEB-1` ([#77](https://github.com/Tecso-Dev/sarmiz/issues/77))، `W5-WEB-4` ([#80](https://github.com/Tecso-Dev/sarmiz/issues/80))، `W5-WEB-5` ([#81](https://github.com/Tecso-Dev/sarmiz/issues/81))، `W5-ORD-1` ([#75](https://github.com/Tecso-Dev/sarmiz/issues/75))، `W5-ORD-2` ([#76](https://github.com/Tecso-Dev/sarmiz/issues/76))، `W5-PA-2` ([#83](https://github.com/Tecso-Dev/sarmiz/issues/83))، `W5-PA-3` ([#84](https://github.com/Tecso-Dev/sarmiz/issues/84)) |
| ۹٫۷ | اولین پرداخت واقعی، مستندات، سنجش معیارها، روز دمو و تحویل | `W6-ALL-3` ([#88](https://github.com/Tecso-Dev/sarmiz/issues/88))، `W6-ALL-4` ([#89](https://github.com/Tecso-Dev/sarmiz/issues/89))، `W6-ALL-5` ([#90](https://github.com/Tecso-Dev/sarmiz/issues/90))، `W6-ALL-6` ([#91](https://github.com/Tecso-Dev/sarmiz/issues/91)) |

## ۶. فرهنگ‌نامه‌ی کوتاه بسته‌ها

| بسته | یعنی چه و کی تمام است |
|---|---|
| ۲٫۱ پایه‌ی محلی | یک دستور زیرساخت محلی را بالا می‌آورد، شاسی Go و ابزار proto آماده، CI روی هر PR اجرا می‌شود |
| ۲٫۳ staging | یک cluster روی سرور شبکه‌ی سازمان با TLS دستی؛ استقرار از ریپو؛ بالا آمدن سرویس‌ها با یک دستور |
| ۳٫۱ identity | درخواست و تأیید کد، توکن، چرخش refresh، قفل پس از ۵ تلاش؛ بازبینی منتور |
| ۴٫۱ catalog | منو، میز، QR و منوی عمومی با کش؛ هر پرسش با `venue_id` |
| ۵٫۱ order | ساخت سفارش idempotent، ماشین وضعیت، رویدادهای outbox |
| ۵٫۲ realtime | WebSocket با بلیت؛ پنل در اتصال دوباره فهرست را از سرور می‌گیرد |
| ۶٫۱ پشتیبان | شبانه روی ماشین جدا؛ یک بازیابی واقعی امتحان شده |
| ۶٫۲ جداسازی | دو کسب‌وکار، هر endpoint پنل با منبع کسب‌وکار دیگر `not_found` می‌دهد |
| ۷ راه‌اندازی | آدرس عمومی با TLS، پیامک واقعی، صفحه‌های حقوقی، QR چاپ‌شده |
| ۸ تجاری | کافه‌ی آزمایشی، قیمت، روش دریافت، بازخورد، تبدیل به پولی |

</div>
