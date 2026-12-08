

## Тесты

Запустить все тесты:

```bash
go test ./...
```

Запустить тесты хендлеров продуктов с подробным выводом:

```bash
go test -v ./internal/handlers/product
```

Тесты хендлеров используют mock storage, поэтому для них не требуется запущенная PostgreSQL.

### Ручной mock и mockery

Ветки `tests-manual` и `tests-mockery` показывают два способа подменить storage в тестах:

- `tests-manual` — ручной `ProductsMock` в `internal/handlers/product/product_mock.go`. Результат каждого метода задаётся функцией, например `GetAllProductsFunc`.
- `tests-mockery` — mock генерируется mockery в `internal/handlers/product/mocks/Products.go`. В тестах задаются ожидания через `On(...).Return(...)`.

Обе версии проверяют одни и те же HTTP-хендлеры; различается только создание и настройка mock.

Перегенерировать mockery-mock для интерфейса `Products`:

```bash
go generate ./internal/handlers/product
```

Директива `go:generate` находится рядом с интерфейсом `Products` в `internal/handlers/product/products.go`. Она запускает mockery версии `v2.53.7`. Не редактируйте сгенерированный `mocks/Products.go` вручную.

##  Версии проекта
`main` — стартовая точка проекта. Ветки `tests-manual` и `tests-mockery` — отдельные примеры организации тестовых моков.


