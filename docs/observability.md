# Наблюдаемость

Локальный стек: Prometheus `http://localhost:9090`, Grafana `http://localhost:3000`,
Mailpit `http://localhost:8025`. Запуск: `mise run local-up`. Prometheus опрашивает
API-сервисы, gateway, message-handler процессы и RabbitMQ внутри сети Compose.
Дашборды и правила находятся в `observability/grafana/`. Помимо общего обзора,
есть отдельные экраны для внешнего API через gateway, исходящих зависимостей и
RabbitMQ. RPS внутренних вызовов не
суммируется с внешним трафиком. Grafana получает трассы из Tempo; отдельный
публичный порт Tempo не нужен.

## Контракт метрик

* `aura_http_requests_total{method,route,status,surface}` и
  `aura_http_request_duration_seconds{method,route,surface,status_class}` измеряют входящий HTTP.
  `route` — шаблон маршрута, для неизвестного маршрута — `unmatched`.
  `surface` равен `api` для исходного пути `/api/*` и `other` иначе; `status_class`
  равен `error` для 5xx и `success` иначе. Гистограмма включает bucket `2s`.
* `aura_grpc_requests_total{method,code}` и
  `aura_grpc_request_duration_seconds{method}` измеряют входящий gRPC.
* `aura_grpc_client_requests_total{target,method,code}` и
  `aura_http_client_requests_total{target,method,status}` измеряют исходящие вызовы;
  для них также записываются гистограммы длительности. `target` берётся из
  конфигурации внутреннего клиента, а не из URL пользовательского запроса.
* `aura_event_operations_total{operation,outcome}` измеряет попытки отправки
  и обработки сообщения. `success` при обработке может включать повторную
  доставку, которую inbox признал уже обработанной.
* `aura_outbox_batches_total{outcome}` и `aura_outbox_published_total`
  измеряют работу relay. `aura_outbox_oldest_age_seconds` показывает возраст
  первого ожидающего события по порядку вставки: 0 при пустом outbox, -1 при
  ошибке запроса к БД. Запрос ограничен одной записью и таймаутом в 1 секунду.
  Эти метрики остаются доступными для Explore, но не используются в дашбордах
  и алертах.
* `aura_scenario_operations_total{scenario,outcome}` и
  `aura_scenario_duration_seconds{scenario,outcome}` измеряют завершение
  `registration`, `login`, `shortlink_resolve`, `notification_realtime` и
  `notification_email`. `rejected` — ожидаемый отказ (например, неверные credentials или отсутствующая ссылка),
  `error` —
  технический сбой.

Нельзя добавлять в метки ID пользователя, email, request ID, полный URL или текст
ошибки. Новые имена сценариев и метки должны иметь ограниченный набор значений.

## Трассировка

В локальном Compose трассировка включена для Go-сервисов, gateway, worker и
message-handler процессов. Они передают W3C `traceparent` по HTTP и gRPC и
отправляют spans в Tempo по OTLP gRPC. В Grafana откройте Explore → Tempo и
найдите трассу по имени сервиса или операции.

Для отдельного процесса задайте `OTEL_TRACES_ENABLED=true`,
`OTEL_EXPORTER_OTLP_ENDPOINT=tempo:4317` (или адрес своего OTLP приёмника) и
`OTEL_TRACES_SAMPLE_RATIO` от 0 до 1. Без включения экспорта сервис продолжает
работать с метриками. Завершение процесса сбрасывает накопленные spans с
таймаутом 5 секунд.

Отправка сообщения relay и его обработка consumer связаны одной трассой через
AMQP headers. Сейчас outbox сохраняет envelope без trace context, поэтому
запись события в рамках исходного HTTP/gRPC запроса и последующая публикация
relay находятся в разных трассах. Это ограничение останется, пока формат
envelope в go-sdk не будет расширен. Не записывайте payload, идентификаторы
пользователей и секреты в span attributes.

## RabbitMQ и SLO

Обзор показывает общее число сообщений брокера (`ready + unacked`), а экран
RabbitMQ разбивает глубину по очередям и показывает очереди без consumers.
Отдельный scrape
`/metrics/detailed` запрашивает только `queue_coarse_metrics`,
`queue_consumer_count` и `queue_delivery_metrics`. Очереди с суффиксом `.dead`
отображаются отдельно; отсутствие consumers у них ожидаемо.

Для внешнего API действуют стартовые SLO за 30 дней: не менее 99,9% ответов
без 5xx и не менее 99% таких ответов не дольше 2 секунд. Сценарии не имеют
отдельных SLO или панелей на дашбордах. Prometheus хранит данные 35 дней;
после обновления метрик полное 30-дневное окно накопится постепенно.

## Алерты и проверка

Grafana оповещает о доле HTTP 5xx внешнего API выше 5% за 5 минут и p99
успешных ответов выше 2 секунд при объёме не менее 20 запросов за 5 минут.
Оба сигнала должны сохраняться 3 минуты. Для RabbitMQ остаются алерты на
сообщения в dead letter очередях и готовые сообщения без consumers. Дополнительно
проверяются рабочие очереди: `ready ≥ 20` с ростом не менее 10 за 10 минут,
а также не менее 5 повторных доставок за 5 минут с долей выше 5% от всех
доставок. Эти сигналы должны сохраняться 5 минут. Если запросов нет, HTTP
алерты остаются в состоянии OK. Независимой проверки доступности API здесь нет:
полное падение gateway без входящего трафика эти правила не обнаружат.

Контакт `owner-email` направляет уведомления на адрес владельца. Локальный SMTP
указывает на Mailpit; он сохраняет письма для проверки и не доставляет их в Gmail.
Для внешней доставки нужно передать Grafana SMTP-параметры и секреты через
переменные `GRAFANA_SMTP_HOST`, `GRAFANA_SMTP_USER`, `GRAFANA_SMTP_PASSWORD`,
`GRAFANA_SMTP_FROM_ADDRESS` в окружении развёртывания, не сохраняя пароль в репозитории.

Для проверки сделайте запрос регистрации или короткой ссылки и убедитесь, что
появились счётчик и гистограмма. Сверьте число сообщений и consumers с
RabbitMQ Management UI. Проверьте выражения новых правил в Prometheus и
состояние правил в Grafana. Для проверки уведомлений создайте условия одного
из алертов в тестовой среде и убедитесь, что письмо пришло в Mailpit; после
восстановления показателей алерт должен разрешиться. Проверьте также, что
публичный gateway отвечает 404 на `/metrics`.
