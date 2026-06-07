# Практическое занятие №11 — GraphQL API с использованием gqlgen

**Студент:** Выборнов Олег Андреевич  
**Группа:** ЭФМО-02-25  
**Дисциплина:** Технологии индустриального программирования  
**Преподаватель:** Адышкин Сергей Сергеевич  

---

## Цель работы

Освоить разработку GraphQL API на языке Go с использованием библиотеки gqlgen: описать GraphQL-схему, сгенерировать серверный каркас, реализовать резолверы для запросов (Query) и мутаций (Mutation), проверить работу через Playground.

---

## Что такое GraphQL

GraphQL — язык запросов к API и среда выполнения запросов на стороне сервера. Предложен как альтернатива REST в ситуациях, где клиенту нужно гибко управлять составом возвращаемых данных.

**Отличия от REST:**

| Аспект | REST | GraphQL |
|--------|------|---------|
| Точки входа | Много (`/tasks`, `/tasks/:id`) | Одна (`/query`) |
| Состав ответа | Фиксирован сервером | Задаётся клиентом |
| Over-fetching | Возможен | Нет — клиент берёт ровно нужные поля |
| Under-fetching | Требует N запросов | Один запрос, несколько объектов |

**Ключевые термины схемы:**

- `type` — описание объекта предметной области  
- `input` — входной тип для передачи данных в мутацию  
- `Query` — операции чтения (read-only)  
- `Mutation` — операции изменения состояния  
- `resolver` — функция на сервере, которая выполняет конкретный запрос/мутацию  

---

## Что такое gqlgen

`gqlgen` — библиотека для Go, которая генерирует серверный каркас из GraphQL-схемы.

**Поток разработки:**
1. Описать схему в `schema.graphqls`
2. Запустить `gqlgen generate` → создаются интерфейсы и заготовки резолверов
3. Заполнить резолверы реальной бизнес-логикой

---

## Архитектура

```
server.go           — точка входа, HTTP-сервер, Playground
graph/
  schema.graphqls   — схема (источник истины для API)
  generated.go      — сгенерированный код (не редактировать)
  resolver.go       — Resolver struct с зависимостями
  schema.resolvers.go — реализация Query и Mutation резолверов
  model/
    models_gen.go   — сгенерированные Go-типы (Task, inputs)
internal/
  store/
    store.go        — потокобезопасное in-memory хранилище
```

---

## GraphQL-схема

```graphql
type Task {
  id: ID!
  title: String!
  description: String
  done: Boolean!
}

type Query {
  tasks: [Task!]!
  task(id: ID!): Task
}

type Mutation {
  createTask(input: CreateTaskInput!): Task!
  updateTask(id: ID!, input: UpdateTaskInput!): Task!
  deleteTask(id: ID!): Boolean!
}

input CreateTaskInput {
  title: String!
  description: String
}

input UpdateTaskInput {
  title: String
  description: String
  done: Boolean
}
```

`!` означает non-null поле. `[Task!]!` — non-null список non-null элементов.

---

## Быстрый старт

### 1. Получить зависимости

```powershell
cd pz11
go mod tidy
```

### 2. Сгенерировать код

```powershell
go run github.com/99designs/gqlgen generate
```

Команда создаст два файла:
- `graph/generated.go` — код HTTP-обработчика, парсинга запросов и диспетчеризации
- `graph/model/models_gen.go` — Go-структуры `Task`, `CreateTaskInput`, `UpdateTaskInput`

### 3. Запустить сервер

```powershell
go run server.go
```

Или с другим портом:

```powershell
$env:PORT="9090"; go run server.go
```

### 4. Открыть Playground

Перейдите в браузере на `http://localhost:8080/`

---

## Проверка через Playground

### Запрос списка задач

```graphql
query {
  tasks {
    id
    title
    done
  }
}
```

**Ответ:**
```json
{
  "data": {
    "tasks": [
      { "id": "t_001", "title": "Первая задача", "done": false },
      { "id": "t_002", "title": "Вторая задача", "done": true }
    ]
  }
}
```

![Запрос списка задач](images/01_tasks_query.png)

---

### Запрос одной задачи по ID

```graphql
query GetTask($id: ID!) {
  task(id: $id) {
    id
    title
    description
    done
  }
}
```

Переменные (вкладка **Variables** в Playground):
```json
{
  "id": "t_001"
}
```

**Ответ:**
```json
{
  "data": {
    "task": {
      "id": "t_001",
      "title": "Первая задача",
      "description": "Учебный пример",
      "done": false
    }
  }
}
```

![Запрос одной задачи](images/02_task_by_id.png)

---

### Создание задачи

```graphql
mutation Create($input: CreateTaskInput!) {
  createTask(input: $input) {
    id
    title
    description
    done
  }
}
```

Переменные:
```json
{
  "input": {
    "title": "Изучить GraphQL",
    "description": "Практическая работа №11"
  }
}
```

**Ответ:**
```json
{
  "data": {
    "createTask": {
      "id": "t_003",
      "title": "Изучить GraphQL",
      "description": "Практическая работа №11",
      "done": false
    }
  }
}
```

![Создание задачи](images/03_create_mutation.png)

---

### Обновление задачи

```graphql
mutation Update($id: ID!, $input: UpdateTaskInput!) {
  updateTask(id: $id, input: $input) {
    id
    title
    description
    done
  }
}
```

Переменные:
```json
{
  "id": "t_001",
  "input": {
    "done": true
  }
}
```

![Обновление задачи](images/04_update_mutation.png)

---

### Удаление задачи

```graphql
mutation Delete($id: ID!) {
  deleteTask(id: $id)
}
```

Переменные:
```json
{
  "id": "t_002"
}
```

**Ответ:**
```json
{
  "data": {
    "deleteTask": true
  }
}
```

![Удаление задачи](images/05_delete_mutation.png)

---

## Ключевые фрагменты реализации

### Resolver struct (resolver.go)

```go
type Resolver struct {
    Store *store.Store
}
```

Resolver хранит зависимости. В данном примере — только хранилище. В реальной системе здесь могли бы быть сервис, репозиторий, HTTP-клиент.

### Query-резолвер (Tasks)

```go
func (r *queryResolver) Tasks(ctx context.Context) ([]*model.Task, error) {
    raw := r.Store.List()
    out := make([]*model.Task, 0, len(raw))
    for _, t := range raw {
        out = append(out, &model.Task{
            ID:          t.ID,
            Title:       t.Title,
            Description: t.Description,
            Done:        t.Done,
        })
    }
    return out, nil
}
```

### Mutation-резолвер (UpdateTask)

```go
func (r *mutationResolver) UpdateTask(ctx context.Context, id string, input model.UpdateTaskInput) (*model.Task, error) {
    t, err := r.Store.Update(id, input.Title, input.Description, input.Done)
    if err != nil {
        return nil, err
    }
    return &model.Task{
        ID: t.ID, Title: t.Title,
        Description: t.Description, Done: t.Done,
    }, nil
}
```

Все поля `UpdateTaskInput` — указатели (`*string`, `*bool`), что позволяет различить «не передано» и «передано пустое значение» (partial update).

---

## Интеграция с существующим сервисом tasks

Если в проекте уже есть сервис tasks с репозиторным слоем, GraphQL-резолверы могут вызывать его напрямую:

```go
type Resolver struct {
    TaskService *service.TaskService  // тот же сервис, что и у REST-обработчиков
}
```

Это правильная архитектура: GraphQL и REST используют единый источник данных, бизнес-логика не дублируется.

---

## Контрольные вопросы

**1. Что такое GraphQL и в чём его основное отличие от REST API?**

GraphQL — язык запросов к API, где клиент сам описывает структуру нужных данных в одном запросе. В REST сервер фиксирует формат ответа и набор endpoint'ов. В GraphQL один endpoint, а клиент управляет выборкой полей.

**2. Для чего используется GraphQL-схема?**

Схема — единственный источник истины для API. Она описывает все типы данных, доступные операции (Query/Mutation) и их входные/выходные типы. На основе схемы gqlgen генерирует интерфейсы и модели, а клиент получает возможность исследовать API через интроспекцию.

**3. Чем Query отличается от Mutation?**

Query — операции чтения, не изменяют состояние системы. Mutation — операции изменения (создание, обновление, удаление). Разделение делает API понятнее и позволяет инфраструктуре различать безопасные и небезопасные запросы.

**4. Что такое резолвер и какую роль он выполняет?**

Резолвер — Go-функция, которая фактически выполняет запрос или мутацию. Она получает контекст и аргументы, обращается к хранилищу/сервису и возвращает данные. Резолверы связывают GraphQL-схему с реальной бизнес-логикой.

**5. Почему GraphQL позволяет уменьшить over-fetching данных?**

Клиент перечисляет в запросе только нужные поля. Сервер вернёт именно их. В REST ответ фиксирован — даже если экрану нужны 2 поля из 10, сервер вернёт все 10.

**6. Для чего используется библиотека gqlgen в Go-проекте?**

gqlgen читает GraphQL-схему и генерирует Go-интерфейсы, модели и HTTP-обработчик. Разработчику остаётся только заполнить реализации резолверов — рутинный инфраструктурный код создаётся автоматически.

**7. Почему желательно использовать общий сервисный слой для REST и GraphQL?**

Чтобы не дублировать бизнес-логику. Оба транспортных слоя (REST и GraphQL) должны использовать один и тот же сервис/репозиторий. Это упрощает сопровождение: изменение правила проверки достаточно сделать в одном месте.

**8. Что произойдёт, если GraphQL-запрос попытается получить слишком большой объём данных?**

В базовой реализации сервер обработает запрос и вернёт все данные. В production-системах настраивают ограничения: `max depth` (глубина запроса), `max complexity` (вычислительная сложность), пагинацию. gqlgen поддерживает все эти механизмы через middleware.

**9. Какие преимущества даёт Playground при тестировании API?**

Playground предоставляет встроенную документацию (из схемы), автодополнение запросов, вкладку переменных, инспектор ответов. Тестирование API происходит прямо в браузере без внешних инструментов.

**10. В каких случаях GraphQL особенно удобен на практике?**

Когда у API несколько типов клиентов с разными потребностями (мобильный, веб, партнёры); когда страницы используют разные наборы полей одной сущности; когда нужна гибкость без версионирования (добавление полей не ломает существующих клиентов).
