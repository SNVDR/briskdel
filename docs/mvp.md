# BriskDel — спецификация MVP

BriskDel — сервис быстрой доставки товаров от бизнеса клиенту. В MVP — доставка еды; модель сделана так, чтобы позже возить что угодно (пример: срочно привезти сверло на объект).

Утверждено: 2026-11-28.

## Участники

| Роль | Что делает |
|---|---|
| Клиент (`customer`) | смотрит каталог, создаёт заказ, отменяет его |
| Бизнес (`business`) | ведёт свой каталог, принимает или отклоняет заказы |
| Курьер (`courier`) | берёт готовящиеся заказы, забирает и доставляет их |

## Путь заказа

1. Клиент оформляет заказ у одного бизнеса.
2. Бизнес принимает заказ и начинает готовить — или отклоняет.
3. Пока заказ готовится, его видят свободные курьеры. Один из них нажимает «Беру».
4. Курьер забирает заказ у бизнеса и везёт клиенту.
5. Курьер отмечает доставку.

Курьер сам выбирает заказ (pull-модель). У курьера одновременно может быть только один активный заказ.

## Машина состояний заказа

```
                     отказ курьера до забора
                    ┌──────────────────────┐
                    ▼                      │
created ──► preparing ──► courier_assigned ──► delivering ──► completed
   │            │                │                  │
   │            │                │                  └──► delivery_failed
   └────────────┴────────────────┴──► declined_by_business

из любого нефинального статуса ──► cancelled_by_customer
```

| Из | В | Кто | Комментарий |
|---|---|---|---|
| `created` | `preparing` | бизнес | принял заказ |
| `preparing` | `courier_assigned` | курьер | «Беру»; только если курьер ещё не назначен |
| `courier_assigned` | `delivering` | курьер | забрал заказ у бизнеса |
| `delivering` | `completed` | курьер | доставил |
| `courier_assigned` | `preparing` | курьер | отказался, не успев забрать; заказ возвращается в список доступных |
| `delivering` | `delivery_failed` | курьер | доставка сорвалась (авария, потеря, порча) |
| `created`, `preparing`, `courier_assigned` | `declined_by_business` | бизнес | не может выполнить заказ |
| любой нефинальный | `cancelled_by_customer` | клиент | бесплатно — только из `created`; на поздних статусах — санкции (после MVP) |

**Финальные статусы:** `completed`, `delivery_failed`, `declined_by_business`, `cancelled_by_customer`.

Каждый переход записывается в историю (`OrderStatusChange`). По ней позже считаются штрафы и метрики («сколько готовили», «сколько везли»).

## Модель данных

```go
type Address struct {
	City            string
	Street          string
	BuildingNumber  string
	ApartmentNumber *string
	Comment         *string // подъезд, этаж, домофон
}

type Customer struct {
	ID          UUID
	FirstName   string
	LastName    string
	Email       string
	PhoneNumber string
	Address     Address // адрес по умолчанию
}

type Business struct {
	ID      UUID
	Name    string
	Address Address
}

type Courier struct {
	ID          UUID
	FirstName   string
	LastName    string
	Email       string
	PhoneNumber string
}

type Item struct {
	ID          UUID
	BusinessID  UUID
	Name        string
	Description string
	PriceCents  int64
	IsAvailable bool
}

type Order struct {
	ID         UUID
	Status     OrderStatus
	Address    Address // адрес доставки этого заказа
	CustomerID UUID
	BusinessID UUID
	CourierID  *UUID // nil, пока курьер не назначен
	Items      []OrderItem
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type OrderItem struct {
	ItemID     UUID
	Name       string // копия на момент заказа
	PriceCents int64  // копия на момент заказа
	Quantity   int
}

type OrderStatusChange struct {
	ID         UUID
	OrderID    UUID
	FromStatus *OrderStatus // nil у первой записи (создание заказа)
	ToStatus   OrderStatus
	ActorRole  ActorRole
	ActorID    UUID
	CreatedAt  time.Time
}

type OrderStatus string // created, preparing, courier_assigned, delivering, completed,
                        // delivery_failed, declined_by_business, cancelled_by_customer

type ActorRole string // customer, business, courier
```

Это модель предметной области, а не схема таблиц. Таблицы проектируем на этапе PostgreSQL.

## Права доступа

Каждое действие проходит три проверки: **роль** (кто?), **владение** (чьё?), **статус** (можно ли сейчас?).

| Действие | Кто | Условие |
|---|---|---|
| Посмотреть каталог | клиент, бизнес | клиент — любой бизнес; бизнес — только свой |
| Добавить / изменить товар | бизнес | только свой |
| Создать заказ | клиент | ≥ 1 позиция; quantity > 0; все товары одного бизнеса и `is_available`; цену и ID клиента берёт сервер |
| Посмотреть заказ / список | все | клиент — свои; бизнес — заказы своего бизнеса в любом статусе; курьер — назначенные на него и `preparing` без курьера |
| Принять / отклонить | бизнес | заказ своего бизнеса + машина состояний |
| Доступные заказы, «Беру» | курьер | нет активного заказа; заказ в `preparing`, курьер не назначен |
| Отказаться / забрал / доставил / доставка сорвалась | курьер | `Order.CourierID` == ID курьера + машина состояний |
| Отменить | клиент | свой заказ, статус не финальный |

**Сервер не берёт из запроса то, что знает сам:** цену — из БД, личность — из токена, статус и время — генерирует сам.

## API

| # | Эндпоинт | Кто |
|---|---|---|
| 1 | `GET /businesses` | клиент |
| 2 | `GET /businesses/{id}/items` | клиент; бизнес — только свой |
| 3 | `POST /businesses/{id}/items` | бизнес — только свой |
| 4 | `PATCH /businesses/{id}/items/{item_id}` | бизнес — только свой |
| 5 | `POST /orders` | клиент |
| 6 | `GET /orders/{id}` | все, по матрице прав |
| 7 | `GET /orders` | все — свои заказы |
| 8 | `GET /orders/available` | курьер |
| 9 | `POST /orders/{id}/accept` | бизнес |
| 10 | `POST /orders/{id}/decline` | бизнес |
| 11 | `POST /orders/{id}/take` | курьер |
| 12 | `POST /orders/{id}/reject` | курьер |
| 13 | `POST /orders/{id}/pick-up` | курьер |
| 14 | `POST /orders/{id}/deliver` | курьер |
| 15 | `POST /orders/{id}/fail-delivery` | курьер |
| 16 | `POST /orders/{id}/cancel` | клиент |

Добавление товара (`POST /businesses/{id}/items`):

```json
{"name": "Маргарита", "description": "30 см", "price_cents": 19990, "is_available": true}
```

`PATCH` принимает те же поля, все необязательные.

Создание заказа (`POST /orders`):

```json
{
  "business_id": "6f1c…",
  "items": [{"item_id": "a2b9…", "quantity": 2}],
  "address": {
    "city": "Киев",
    "street": "Крещатик",
    "building_number": "12А",
    "apartment_number": "5",
    "comment": "домофон 5К"
  }
}
```

## Не входит в MVP

- Оплата и штрафы (история для них уже пишется).
- Автоматическое назначение курьера, геолокация, «ближайший курьер» — этап Redis.
- Автоотмена по таймауту (бизнес не отвечает, никто не берёт заказ).
- Уведомления клиенту и курьеру — этап Kafka.
- Рейтинги, отзывы, стоимость доставки, мультивалютность, заказ из нескольких бизнесов, роль оператора.
- Скрытие адреса и телефона клиента до «Беру».
- Регистрация и логин — этап аутентификации. До него пользователи создаются seed-данными в БД.
