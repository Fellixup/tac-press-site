# TAC Press — сайт

Статический сайт TAC Press (Turbo Air Compressor): промышленные ёмкости и баки, прайс-лист, контакты.

- `index.html` — вся страница (HTML, CSS, JS в одном файле)
- `img/` — логотип и фото продукции
- Сертификаты (секция `#certs` в `index.html`): страницы PDF заранее отрендерены в водяные webp в `img/cert/<группа>/`, список в массиве `CERTS`. Сами PDF в репозиторий не кладём.
- `galereya.html` — отдельная страница галереи (2 ряда видео в формате reels), список файлов в массиве `MEDIA`
- `video/` — реальные видео для галереи
- `Dockerfile` + `Caddyfile` — раздача через Caddy на порту `$PORT` (Railway); в `Caddyfile` заголовки безопасности (HSTS и др.). Все ссылки и ресурсы — только `https://` или относительные.
- Домены `stalfort.uz` и `evrokanat.uz` (и их `www`), а также `www.tacpress.uz` подключены к тому же сервису Railway; `Caddyfile` отдаёт с них 301 на `https://tacpress.uz` с сохранением пути.

Локально: `python3 -m http.server` и открыть http://localhost:8000

## Аналитика и реклама

- В `<head>` обеих страниц скрипт аналитики: константа `GTM_ID` (Google Tag Manager, сейчас `GTM-5NXNQ89Q`; GA4 `G-V26V50B8G4` настроен внутри GTM). Если её очистить, GTM не грузится. GTM подключается после события `load`, чтобы не тормозить первый экран.
- В GTM живут теги GA4, Meta Pixel и Яндекс Метрики. Сайт сам кладёт в `dataLayer` события:
  - `click_phone`, `click_telegram`, `click_whatsapp` (параметры `click_location`: `sticky_bar`, `header`, `contacts`, id секции…, и `link_url`)
  - `form_start`, `generate_lead` (`form_name`, `tank_type`), `copy_lead_text`, `copy_phone`
- Картинки товаров: рядом с оригиналом лежит `*-700.webp` для телефонов (через `srcset`). Видео пережаты до 540px по ширине.
