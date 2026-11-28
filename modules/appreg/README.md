# Application registry

Единый реестр продуктовых приложений Aura. HTTP и gRPC API возвращают стабильные
UUID, код, имя, frontend route, backend target, `workspaceRequired` и признак
`defaultEnabled`. Код задаёт имя поддомена; при регистрации выдаётся доступ ко
всем модулям с `defaultEnabled: true`. Публичные маршруты модулей задаются в
`publicRoutes` и обслуживаются на корневом домене без сессии.
Реестр не владеет пользовательскими доступами: Access использует его как каталог.

Внутренние Go-сервисы используют protobuf-контракт
[`api/server/internalapi/appreg.proto`](api/server/internalapi/appreg.proto) по gRPC на
порту 8081. `ListApps` возвращает весь каталог или только записи с
`default_enabled_only`; `GetApp` ищет по UUID, `GetAppByCode` — по коду.
Некорректный идентификатор или код даёт `InvalidArgument`, неизвестная запись —
`NotFound`. Фронтенд использует HTTP/OpenAPI каталог на порту 8082;
его ответ и gRPC-ответ формируются из одного набора записей.

Команда `appreg render-gateway-config --output /generated/modules.yaml --base-domain aura-platform.test`
создаёт YAML-маршруты gateway из того же каталога. Файл записывается атомарно;
при ошибке старый файл не заменяется. В Compose команда запускается до gateway.
Изменения каталога требуют повторной генерации и перезапуска gateway.

```sh
mise run //modules/appreg:test
mise run //modules/appreg:integration-tests
```

Интеграционный тест проверяет одинаковый каталог через HTTP и gRPC.
