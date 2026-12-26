# Локальная инфраструктура

В корне шаблона один раз выполните `mise trust` и `mise install`.
Понадобятся Bash, Git и Docker с Linux-контейнерами и поддержкой
`docker save --platform`. Для k3d нужен Docker в rootful-режиме: с rootless
Docker kubelet в k3s не может открыть `/dev/kmsg`. На macOS подойдёт Docker
в Lima, если там включён rootful-демон.

| Команда                        | Что произойдёт                                                                                               |
|--------------------------------|--------------------------------------------------------------------------------------------------------------|
| `mise run k8s-up`              | Создаст или запустит `dp-local`, развернёт платформу, модули и frontend и напечатает строку для `/etc/hosts` |
| `mise run k8s-deploy billing`  | Соберёт и развернёт модуль `modules/billing` или обновит его                                                 |
| `mise run k8s-deploy-frontend` | Пересоберёт и развернёт frontend                                                                             |
| `mise run k8s-down`            | Остановит кластер с сохранением данных                                                                       |
| `mise run k8s-delete`          | **Удалит кластер со всеми данными**, включая данные других модулей                                           |

Кластер общий для копий шаблона на одном Docker-хосте. Платформа использует
отдельный kubeconfig в `dist/k8s/kubeconfig`. Команды выполняйте из корня шаблона.

## Домен

По умолчанию используется `dp.test`. Чтобы сменить домен, задайте его
в `mise.local.toml` в корне шаблона. Git игнорирует этот файл.

```toml
[env]
K8S_DOMAIN = "team.test"
```

Можно также выполнить `export K8S_DOMAIN=team.test` в текущем терминале.
Укажите DNS-имя без схемы, порта, пути и `*.`. Запустите `mise run k8s-up`,
скопируйте последнюю строку с `127.0.0.1` в `/etc/hosts` и откройте
`http://api.team.test:8080/gateway/status`. При смене домена замените старую строку.
Пересоздавать кластер и заново разворачивать модули не нужно.

## Состав платформы

[Подготовка кластера](../mise-tasks/k8s-up) устанавливает компоненты по порядку.

| Каталог                                       | Содержимое                                                   |
|-----------------------------------------------|--------------------------------------------------------------|
| [cluster](cluster/)                           | k3d и настройки Traefik для Gateway API                      |
| [gateway-api](gateway-api/)                   | Namespace, GatewayClass и общий Gateway                      |
| [modules/gateway](../modules/gateway/deploy/) | Go gateway из текущего репозитория и его конфигурация        |
| [infra/data](infra/data/)                     | MySQL, RabbitMQ и S3 с PVC                                   |
| [infra/mailpit.yaml](infra/mailpit.yaml)      | Локальный SMTP для mailer                                    |
| [infra/observability](infra/observability/)   | Prometheus, Tempo, Grafana и дашборд Linkerd                 |
| [infra/temporal](infra/temporal/)             | Настройки официального чарта Temporal, UI и SQL для двух баз |
| [infra/routes](infra/routes/values.yaml)      | Поддомены, сервисы и порты для HTTPRoute                     |

При первом запуске Go gateway собирается под архитектуру узла. Для S3
используется готовый образ [PGSTY Silo](https://github.com/pgsty/silo),
форка MinIO. Версия и digest закреплены в [values.yaml](infra/data/values.yaml).
Учебные пароли подходят только для локального стенда.

### Адреса по умолчанию

| Адрес                                                       | Назначение                     | Логин и пароль                     |
|-------------------------------------------------------------|--------------------------------|------------------------------------|
| [api.dp.test](http://api.dp.test:8080/gateway/status)       | Состояние Go gateway           | —                                  |
| [rabbitmq.dp.test](http://rabbitmq.dp.test:8080)            | RabbitMQ Management            | local / local                      |
| [grafana.dp.test](http://grafana.dp.test:8080/d/dp-linkerd) | Дашборд Linkerd                | admin / admin при первом входе     |
| [prometheus.dp.test](http://prometheus.dp.test:8080)        | Prometheus                     | —                                  |
| [minio.dp.test](http://minio.dp.test:8080)                  | Консоль Silo                   | local-minio / local-minio-password |
| [s3.dp.test](http://s3.dp.test:8080)                        | S3 API, path-style             | Те же ключи                        |
| [temporal.dp.test](http://temporal.dp.test:8080)            | Temporal UI, namespace default | —                                  |
| [mailpit.dp.test](http://mailpit.dp.test:8080)              | Просмотр локальных писем       | —                                  |
| [dp.test](http://dp.test:8080)                              | Пользовательский интерфейс     | —                                  |

## Граница между платформой и модулем

`k8s-up` последовательно разворачивает все модули из `modules/`, затем frontend и gateway.
Повторный запуск пересобирает образы, но сохраняет данные кластера.
Генератор создаёт [рабочий пример](../README.md#модуль-в-kubernetes) в `modules/<name>/deploy/`.
Студент адаптирует его в своём модуле. Общая [задача деплоя](../mise-tasks/k8s-deploy) отвечает за сборку образа,
подготовку БД, развёртывание и регистрацию маршрутов.

- В namespace `apps` включено автоматическое добавление прокси Linkerd.
  Между подами с прокси работает mTLS. Traefik и инфраструктура находятся вне mesh.
- Входящий запрос к корневому домену или поддомену проходит через Traefik и попадает в Go gateway.
  Gateway монтирует в `/config`
  собственный ConfigMap и необязательный `apps/gateway-routes`. Модули публикуют
  в нём свои файлы через server-side apply с разными именами ключей и менеджеров
  полей. При изменении версии ConfigMap задача деплоя перезапускает gateway.
  Повторная установка платформы сохраняет маршруты приложений.
- Prometheus собирает метрики прокси Linkerd в `apps`. Для отправки трейсов в Tempo
  приложению нужен экспортёр OTLP. Данные наблюдаемости могут пропасть при пересоздании подов.

| Зависимость | Адрес в кластере                                                                                    |
|-------------|-----------------------------------------------------------------------------------------------------|
| MySQL       | `mysql.infra.svc.cluster.local:3306`                                                                |
| RabbitMQ    | `rabbitmq.infra.svc.cluster.local:5672`                                                             |
| S3          | `http://minio.infra.svc.cluster.local:9000`                                                         |
| Temporal    | `temporal-frontend.temporal.svc.cluster.local:7233`                                                 |
| Tempo OTLP  | `tempo.infra.svc.cluster.local:4317` для gRPC, `http://tempo.infra.svc.cluster.local:4318` для HTTP |

Для ручной диагностики в отдельном терминале используйте локальный kubeconfig.

```sh
export KUBECONFIG="$PWD/dist/k8s/kubeconfig"
mise exec -- kubectl -n apps get pods
mise exec -- linkerd check --proxy -n apps
mise exec -- helm list -A
mise exec -- kubectl -n infra port-forward svc/mysql 3306
```
