# Наблюдаемость

Локальный стек: Prometheus `http://localhost:9090`, Grafana `http://localhost:3000`,
Mailpit `http://localhost:8025`. Запуск: `mise run local-up`. Prometheus опрашивает
API-сервисы, gateway, message-handler процессы и RabbitMQ внутри сети Compose.
Дашборды и правила находятся в `observability/grafana/`. Помимо общего обзора,
есть отдельные экраны для внешнего RPS через gateway, исходящих зависимостей и
обработки событий. RPS внутренних вызовов не
суммируется с внешним трафиком. Grafana получает трассы из Tempo; отдельный
публичный порт Tempo не нужен.

## Контракт метрик

* `aura_http_requests_total{method,route,status}` и
  `aura_http_request_duration_seconds{method,route}` измеряют входящий HTTP.
  `route` — шаблон маршрута, для неизвестного маршрута — `unmatched`.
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

## Алерты и проверка

Grafana проверяет недоступность целей, долю HTTP 5xx и технических gRPC-ошибок,
HTTP p95, возраст outbox и долю технических ошибок сценариев. Для долей используется окно
5 минут и минимальная частота запросов; правило должно держаться 5 минут.
Пороги 5% ошибок, 2 секунды HTTP p95 и 60 секунд для outbox — начальные значения. Настройте их после
наблюдения обычной нагрузки и согласования целевых показателей.

Контакт `owner-email` направляет уведомления на адрес владельца. Локальный SMTP
указывает на Mailpit; он сохраняет письма для проверки и не доставляет их в Gmail.
Для внешней доставки нужно передать Grafana SMTP-параметры и секреты через
переменные `GRAFANA_SMTP_HOST`, `GRAFANA_SMTP_USER`, `GRAFANA_SMTP_PASSWORD`,
`GRAFANA_SMTP_FROM_ADDRESS` в окружении развёртывания, не сохраняя пароль в репозитории.

Для проверки сделайте запрос регистрации или короткой ссылки и убедитесь, что
появились счётчик и гистограмма. Остановите один service или message-handler:
через пять минут его `up` должен стать 0, а Mailpit должен получить письмо.
После запуска процесса алерт должен разрешиться. Проверьте также, что публичный
gateway отвечает 404 на `/metrics`.
