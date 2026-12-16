# go-musthave-metrics-tpl

Шаблон репозитория для трека «Сервер сбора метрик и алертинга».

## Начало работы

1. Склонируйте репозиторий в любую подходящую директорию на вашем компьютере.
2. В корне репозитория выполните команду `go mod init <name>` (где `<name>` — адрес вашего репозитория на GitHub без префикса `https://`) для создания модуля.

## Обновление шаблона

Чтобы иметь возможность получать обновления автотестов и других частей шаблона, выполните команду:

```
git remote add -m v2 template https://github.com/Yandex-Practicum/go-musthave-metrics-tpl.git
```

Для обновления кода автотестов выполните команду:

```
git fetch template && git checkout template/v2 .github
```

Затем добавьте полученные изменения в свой репозиторий.

## Запуск автотестов

Для успешного запуска автотестов называйте ветки `iter<number>`, где `<number>` — порядковый номер инкремента. Например, в ветке с названием `iter4` запустятся автотесты для инкрементов с первого по четвёртый.

При мёрже ветки с инкрементом в основную ветку `main` будут запускаться все автотесты.

Подробнее про локальный и автоматический запуск читайте в [README автотестов](https://github.com/Yandex-Practicum/go-autotests).

## Структура проекта

Приведённая в этом репозитории структура проекта является рекомендуемой, но не обязательной.

Это лишь пример организации кода, который поможет вам в реализации сервиса.

При необходимости можно вносить изменения в структуру проекта, использовать любые библиотеки и предпочитаемые структурные паттерны организации кода приложения, например:
- **DDD** (Domain-Driven Design)
- **Clean Architecture**
- **Hexagonal Architecture**
- **Layered Architecture**

## Профилирование

```text
File: ___4go_build_go_metrics_cmd_server
Build ID: c654647bac5e46c85b0fa0dfba89fc46b94b963f
Type: alloc_space
Time: 2026-12-14 18:37:03 MSK
Showing nodes accounting for -9723.25MB, 8.76% of 111058.33MB total
Dropped 179 nodes (cum <= 555.29MB)
      flat  flat%   sum%        cum   cum%
-5518.20MB  4.97%  4.97% -5518.20MB  4.97%  bytes.growSlice
-4851.89MB  4.37%  9.34% -4781.88MB  4.31%  io.ReadAll
 1772.76MB  1.60%  7.74%  1772.76MB  1.60%  compress/flate.(*dictDecoder).init (inline)
-1150.04MB  1.04%  8.78% -1719.59MB  1.55%  fmt.Sprintf
 -541.51MB  0.49%  9.26%  -542.51MB  0.49%  fmt.(*pp).printValue
  531.86MB  0.48%  8.79%   531.86MB  0.48%  go-metrics/internal/http/middleware.init.func1
 -517.01MB  0.47%  9.25% -2236.59MB  2.01%  go-metrics/internal/model.GetMetricHash
 -511.34MB  0.46%  9.71% -33078.80MB 29.79%  compress/gzip.NewReader
  405.50MB  0.37%  9.35%  2178.27MB  1.96%  compress/flate.NewReader
  179.22MB  0.16%  9.18%   179.22MB  0.16%  bufio.NewReaderSize (inline)
  178.51MB  0.16%  9.02%   178.51MB  0.16%  reflect.unsafe_New
  117.04MB  0.11%  8.92%   119.54MB  0.11%  encoding/json/v2.makeStringArshaler.func2
   77.17MB 0.069%  8.85%    77.17MB 0.069%  sync.(*Pool).pinSlow
   77.15MB 0.069%  8.78%    77.15MB 0.069%  bufio.NewWriterSize (inline)
   36.51MB 0.033%  8.75%   129.57MB  0.12%  net/http.readRequestLimit
  -15.50MB 0.014%  8.76% -9832.48MB  8.85%  go-metrics/internal/http/middleware.GzipEncodedMiddleware.func1.1
    4.50MB 0.0041%  8.76% -1287.85MB  1.16%  go-metrics/internal/handler.(*UpdateMetricsHandler).UpdateBatchFromJSONHandlerFunc.func1
    4.50MB 0.0041%  8.75%   221.73MB   0.2%  net/http.(*conn).readRequest
      -4MB 0.0036%  8.76% -1291.85MB  1.16%  github.com/go-chi/chi/v5/middleware.(*Compressor).Handler.func1
       1MB 0.0009%  8.76% -6627.85MB  5.97%  go-metrics/internal/http/middleware.LoggingMiddleware.func1.1
    0.50MB 0.00045%  8.76% -9593.22MB  8.64%  net/http.(*conn).serve
         0     0%  8.76%   179.22MB  0.16%  bufio.NewReader (inline)
         0     0%  8.76% -5586.21MB  5.03%  bytes.(*Buffer).ReadFrom
         0     0%  8.76% -5518.20MB  4.97%  bytes.(*Buffer).grow
         0     0%  8.76%  2355.49MB  2.12%  compress/gzip.(*Reader).Reset
         0     0%  8.76%  2175.77MB  1.96%  compress/gzip.(*Reader).readHeader
         0     0%  8.76%   263.08MB  0.24%  encoding/json.Unmarshal
         0     0%  8.76%   263.08MB  0.24%  encoding/json/v2.Unmarshal
         0     0%  8.76%   206.05MB  0.19%  encoding/json/v2.makePointerArshaler.func3
         0     0%  8.76%   241.06MB  0.22%  encoding/json/v2.makeSliceArshaler.func3
         0     0%  8.76%   124.04MB  0.11%  encoding/json/v2.makeStructArshaler.func3
         0     0%  8.76%   241.06MB  0.22%  encoding/json/v2.unmarshalDecode
         0     0%  8.76%  -542.51MB  0.49%  fmt.(*pp).doPrintf
         0     0%  8.76%  -542.51MB  0.49%  fmt.(*pp).printArg
         0     0%  8.76% -9824.96MB  8.85%  github.com/go-chi/chi/v5.(*Mux).ServeHTTP
         0     0%  8.76% -1287.85MB  1.16%  github.com/go-chi/chi/v5.(*Mux).routeHTTP
         0     0%  8.76%   125.03MB  0.11%  github.com/go-playground/validator/v10.(*Validate).Struct (inline)
         0     0%  8.76%   125.03MB  0.11%  github.com/go-playground/validator/v10.(*Validate).StructCtx
         0     0%  8.76%       93MB 0.084%  github.com/go-playground/validator/v10.(*validate).extractTypeInternal
         0     0%  8.76%      107MB 0.096%  github.com/go-playground/validator/v10.(*validate).traverseField
         0     0%  8.76%      107MB 0.096%  github.com/go-playground/validator/v10.(*validate).validateStruct
         0     0%  8.76%    70.01MB 0.063%  go-metrics/internal/http/middleware.(*poolGzipReadCloser).Read
         0     0%  8.76% -9833.98MB  8.85%  go-metrics/internal/http/middleware.HashCheckerMiddleware.func1.1
         0     0%  8.76% -2236.59MB  2.01%  go-metrics/internal/model.(*Metric).Hash (inline)
         0     0%  8.76% -2237.59MB  2.01%  go-metrics/internal/repository.(*MemStorage).UpdateAndSaveBatch
         0     0%  8.76% -2112.57MB  1.90%  go-metrics/internal/service.(*MetricsService).UpdateFromModels
         0     0%  8.76% -5586.21MB  5.03%  io.Copy
         0     0%  8.76% -5586.21MB  5.03%  io.copyBuffer
         0     0%  8.76% -9833.98MB  8.85%  net/http.HandlerFunc.ServeHTTP
         0     0%  8.76%    82.66MB 0.074%  net/http.newBufioWriterSize
         0     0%  8.76% -9824.96MB  8.85%  net/http.serverHandler.ServeHTTP
         0     0%  8.76%    85.51MB 0.077%  reflect.New
         0     0%  8.76%       93MB 0.084%  reflect.Value.Interface (inline)
         0     0%  8.76%       93MB 0.084%  reflect.packEface (inline)
         0     0%  8.76%       93MB 0.084%  reflect.packEfaceData
         0     0%  8.76%       93MB 0.084%  reflect.valueInterface
         0     0%  8.76%   622.50MB  0.56%  sync.(*Pool).Get
         0     0%  8.76%    57.54MB 0.052%  sync.(*Pool).Put
         0     0%  8.76%    77.17MB 0.069%  sync.(*Pool).pin
```

## Godoc

<!-- gomarkdoc:embed:start -->

<!-- Code generated by gomarkdoc. DO NOT EDIT -->

# agent

```go
import "go-metrics/internal/agent"
```

Package agent реализует клиентского агента для сбора runtime\-метрик и их отправки на сервер сбора метрик по HTTP.

## Index

- [type MetricsAgent](<#MetricsAgent>)
  - [func NewMetricsAgent\(client \*resty.Client, addr \*config.ServerAddr, hashKey string, logger \*zerolog.Logger\) \*MetricsAgent](<#NewMetricsAgent>)
  - [func \(a \*MetricsAgent\) CollectGopsutilMetrics\(ctx context.Context\) error](<#MetricsAgent.CollectGopsutilMetrics>)
  - [func \(a \*MetricsAgent\) CollectMemMetrics\(ctx context.Context\) error](<#MetricsAgent.CollectMemMetrics>)
  - [func \(a \*MetricsAgent\) SendReports\(ctx context.Context, metrics \[\]\*model.Metric\) error](<#MetricsAgent.SendReports>)
  - [func \(a \*MetricsAgent\) Snapshot\(ctx context.Context\) \[\]\*model.Metric](<#MetricsAgent.Snapshot>)


<a name="MetricsAgent"></a>
## type [MetricsAgent](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/agent/agent.go#L20-L25>)

MetricsAgent собирает runtime метрики и отправляет их пакетами на сервер.

```go
type MetricsAgent struct {
    // contains filtered or unexported fields
}
```

<a name="NewMetricsAgent"></a>
### func [NewMetricsAgent](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/agent/agent.go#L28>)

```go
func NewMetricsAgent(client *resty.Client, addr *config.ServerAddr, hashKey string, logger *zerolog.Logger) *MetricsAgent
```

NewMetricsAgent создаёт и настраивает новый экземпляр [MetricsAgent](<#MetricsAgent>).

<a name="MetricsAgent.CollectGopsutilMetrics"></a>
### func \(\*MetricsAgent\) [CollectGopsutilMetrics](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/agent/agent.go#L70>)

```go
func (a *MetricsAgent) CollectGopsutilMetrics(ctx context.Context) error
```

CollectGopsutilMetrics собирает системные метрики \(загрузка CPU, использование памяти\) с помощью gopsutil.

<a name="MetricsAgent.CollectMemMetrics"></a>
### func \(\*MetricsAgent\) [CollectMemMetrics](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/agent/agent.go#L59>)

```go
func (a *MetricsAgent) CollectMemMetrics(ctx context.Context) error
```

CollectMemMetrics собирает метрики.

<a name="MetricsAgent.SendReports"></a>
### func \(\*MetricsAgent\) [SendReports](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/agent/agent.go#L86>)

```go
func (a *MetricsAgent) SendReports(ctx context.Context, metrics []*model.Metric) error
```

SendReports отправляет переданный срез метрик на эндпоинт \`/updates/\` сервера методом POST. В случае ошибки выполнения HTTP\-запроса возвращает обёрнутую ошибку.

<a name="MetricsAgent.Snapshot"></a>
### func \(\*MetricsAgent\) [Snapshot](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/agent/agent.go#L80>)

```go
func (a *MetricsAgent) Snapshot(ctx context.Context) []*model.Metric
```

Snapshot возвращает текущий снимок всех накопленных метрик в виде среза \[model.Metric\].

# app

```go
import "go-metrics/internal/app"
```

Package app отвечает за инициализацию, запуск и корректное завершение работы HTTP\-сервера сбора метрик.

## Index

- [func RunServer\(ctx context.Context, environments \[\]string, arguments \[\]string, logger \*zerolog.Logger\) error](<#RunServer>)


<a name="RunServer"></a>
## func [RunServer](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/app/server.go#L29>)

```go
func RunServer(ctx context.Context, environments []string, arguments []string, logger *zerolog.Logger) error
```

RunServer разбирает конфигурацию сервера из переменных окружения и аргументов командной строки и запускает HTTP\-сервер.

При отмене переданного контекста ctx выполняется graceful shutdown HTTP\-сервера с таймаутом 5 секунд и закрытием зависимостей. Возвращает ошибку при сбое инициализации или аварийной остановке сервера.

# assets

```go
import "go-metrics/internal/assets"
```

Package assets предоставляет встроенные HTML\-шаблоны и функции для их рендеринга.

## Index

- [func ExecuteGetAllMetricsTemplate\(w io.Writer, data \[\]\*GetAllMetricsTemplateData\) error](<#ExecuteGetAllMetricsTemplate>)
- [type GetAllMetricsTemplateData](<#GetAllMetricsTemplateData>)


<a name="ExecuteGetAllMetricsTemplate"></a>
## func [ExecuteGetAllMetricsTemplate](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/assets/assets.go#L29>)

```go
func ExecuteGetAllMetricsTemplate(w io.Writer, data []*GetAllMetricsTemplateData) error
```

ExecuteGetAllMetricsTemplate рендерит HTML\-шаблон \`metrics\_list.tmpl\` со списком метрик data и записывает результат в w.

<a name="GetAllMetricsTemplateData"></a>
## type [GetAllMetricsTemplateData](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/assets/assets.go#L22-L25>)

GetAllMetricsTemplateData описывает данные одной метрики для отображения в HTML\-шаблоне списка всех метрик.

```go
type GetAllMetricsTemplateData struct {
    Name  string
    Value string
}
```

# config

```go
import "go-metrics/internal/config"
```

## Index

- [func InitLog\(w io.Writer\) \*zerolog.Logger](<#InitLog>)
- [type AgentConfig](<#AgentConfig>)
  - [func ParseAgentOptions\(environments \[\]string, arguments \[\]string\) \(\*AgentConfig, error\)](<#ParseAgentOptions>)
- [type PollConfig](<#PollConfig>)
- [type ReportConfig](<#ReportConfig>)
- [type ServerAddr](<#ServerAddr>)
- [type ServerAudit](<#ServerAudit>)
- [type ServerConfig](<#ServerConfig>)
  - [func ParseServerOptions\(environments \[\]string, arguments \[\]string\) \(\*ServerConfig, error\)](<#ParseServerOptions>)
- [type ServerDatabasePersistenсe](<#ServerDatabasePersistenсe>)
- [type ServerFilePersistence](<#ServerFilePersistence>)
- [type ServerPersistence](<#ServerPersistence>)


<a name="InitLog"></a>
## func [InitLog](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/config/logger.go#L11>)

```go
func InitLog(w io.Writer) *zerolog.Logger
```

InitLog создаёт и настраивает новый экземпляр \[zerolog.Logger\], записывающий структурированные JSON\-логи в переданный поток вывода w.

<a name="AgentConfig"></a>
## type [AgentConfig](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/config/agent.go#L23-L34>)

AgentConfig содержит все настройки агента сбора/отправки метрик

```go
type AgentConfig struct {
    // ServerAddr смотреть [ServerAddr]
    ServerAddr *ServerAddr
    // Poll смотреть [PollConfig]
    Poll *PollConfig
    // Report смотреть [ReportConfig]
    Report *ReportConfig
    // HeaderHashKey задаёт секретный ключ для вычисления HMAC-SHA256 подписи запросов (переменная окружения KEY).
    HeaderHashKey string `env:"KEY"`
    // RateLimit ограничивает максимальное число одновременно исходящих запросов на сервер (переменная окружения RATE_LIMIT).
    RateLimit uint64 `env:"RATE_LIMIT"`
}
```

<a name="ParseAgentOptions"></a>
### func [ParseAgentOptions](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/config/agent.go#L38>)

```go
func ParseAgentOptions(environments []string, arguments []string) (*AgentConfig, error)
```

ParseAgentOptions разбирает конфигурацию агента из аргументов командной строки arguments и переменных окружения environments.

<a name="PollConfig"></a>
## type [PollConfig](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/config/agent.go#L11-L14>)

PollConfig содержит параметры периодичности сбора метрик агентом.

```go
type PollConfig struct {
    // Interval задаёт интервал сбора метрик в секундах (переменная окружения POLL_INTERVAL).
    Interval uint64 `env:"POLL_INTERVAL"`
}
```

<a name="ReportConfig"></a>
## type [ReportConfig](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/config/agent.go#L17-L20>)

ReportConfig содержит параметры периодичности отправки метрик на сервер.

```go
type ReportConfig struct {
    // Interval задаёт интервал отправки отчётов с метриками в секундах (переменная окружения REPORT_INTERVAL).
    Interval uint64 `env:"REPORT_INTERVAL"`
}
```

<a name="ServerAddr"></a>
## type [ServerAddr](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/config/server.go#L11-L14>)

ServerAddr содержит сетевой адрес, на котором сервер принимает входящие соединения.

```go
type ServerAddr struct {
    // Addr задаёт адрес в формате host:port (переменная окружения ADDRESS).
    Addr string `env:"ADDRESS"`
}
```

<a name="ServerAudit"></a>
## type [ServerAudit](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/config/server.go#L35-L38>)

ServerAudit содержит настройки приёмников событий аудита при изменении метрик.

```go
type ServerAudit struct {
    FilePath string `env:"AUDIT_FILE"`
    URL      string `env:"AUDIT_URL"`
}
```

<a name="ServerConfig"></a>
## type [ServerConfig](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/config/server.go#L41-L46>)

ServerConfig параметры конфигурации HTTP\-сервера сбора метрик.

```go
type ServerConfig struct {
    Addr          *ServerAddr
    Persistence   *ServerPersistence
    HeaderHashKey string `env:"KEY"`
    Audit         *ServerAudit
}
```

<a name="ParseServerOptions"></a>
### func [ParseServerOptions](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/config/server.go#L50>)

```go
func ParseServerOptions(environments []string, arguments []string) (*ServerConfig, error)
```

ParseServerOptions разбирает конфигурацию сервера из аргументов командной строки arguments и переменных окружения environments.

<a name="ServerDatabasePersistenсe"></a>
## type [ServerDatabasePersistenсe](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/config/server.go#L30-L32>)

ServerDatabasePersistenсe содержит параметры подключения к PostgreSQL для хранения метрик.

```go
type ServerDatabasePersistenсe struct {
    DSN string `env:"DATABASE_DSN"`
}
```

<a name="ServerFilePersistence"></a>
## type [ServerFilePersistence](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/config/server.go#L24-L27>)

ServerFilePersistence содержит настройки файлового сохранения и восстановления метрик.

```go
type ServerFilePersistence struct {
    StorageFilePath string `env:"FILE_STORAGE_PATH"`
    RestoreOnStart  bool   `env:"RESTORE"`
}
```

<a name="ServerPersistence"></a>
## type [ServerPersistence](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/config/server.go#L17-L21>)

ServerPersistence содержит хранения метрик на сервере

```go
type ServerPersistence struct {
    File     *ServerFilePersistence
    Database *ServerDatabasePersistenсe
    Interval uint64 `env:"STORE_INTERVAL"`
}
```

# event

```go
import "go-metrics/internal/event"
```

Package event реализует синхронный потокобезопасный диспетчер доменных событий для подписки слушателей и рассылки уведомлений \(например, событий аудита\).

## Index

- [type Dispatcher](<#Dispatcher>)
  - [func NewDispatcher\(logger \*zerolog.Logger\) \*Dispatcher](<#NewDispatcher>)
  - [func \(d \*Dispatcher\) AddListener\(listener Listener\) error](<#Dispatcher.AddListener>)
  - [func \(d \*Dispatcher\) AddListeners\(listeners ...Listener\) error](<#Dispatcher.AddListeners>)
  - [func \(d \*Dispatcher\) Dispatch\(ctx context.Context, event Event\) error](<#Dispatcher.Dispatch>)
- [type Event](<#Event>)
- [type EventName](<#EventName>)
- [type Listener](<#Listener>)


<a name="Dispatcher"></a>
## type [Dispatcher](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/event/dispatcher.go#L33-L37>)

Dispatcher хранит зарегистрированных слушателей и синхронно доставляет им события.

```go
type Dispatcher struct {
    // contains filtered or unexported fields
}
```

<a name="NewDispatcher"></a>
### func [NewDispatcher](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/event/dispatcher.go#L40>)

```go
func NewDispatcher(logger *zerolog.Logger) *Dispatcher
```

NewDispatcher создаёт и инициализирует новый экземпляр [Dispatcher](<#Dispatcher>).

<a name="Dispatcher.AddListener"></a>
### func \(\*Dispatcher\) [AddListener](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/event/dispatcher.go#L90>)

```go
func (d *Dispatcher) AddListener(listener Listener) error
```

AddListener регистрирует одного слушателя listener в диспетчере. Является обёрткой над [Dispatcher.AddListeners](<#Dispatcher.AddListeners>).

<a name="Dispatcher.AddListeners"></a>
### func \(\*Dispatcher\) [AddListeners](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/event/dispatcher.go#L96>)

```go
func (d *Dispatcher) AddListeners(listeners ...Listener) error
```

AddListeners регистрирует одного или нескольких слушателей в диспетчере. Если хотя бы один из переданных слушателей равен nil, возвращается ошибка.

<a name="Dispatcher.Dispatch"></a>
### func \(\*Dispatcher\) [Dispatch](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/event/dispatcher.go#L54>)

```go
func (d *Dispatcher) Dispatch(ctx context.Context, event Event) error
```

Dispatch синхронно передаёт событие event всем слушателям, подписанным на Event.Name, в порядке их регистрации.

Перед запуском каждого обработчика проверяется отмена контекста ctx. Паники внутри Listener.HandleEvent перехватываются и преобразуются в ошибки со стектрейсом, не прерывая выполнение остальных слушателей. Все возникшие ошибки объединяются с помощью [errors.Join](<https://pkg.go.dev/errors/#Join>). Если передан nil вместо события, возвращается ошибка.

<a name="Event"></a>
## type [Event](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/event/dispatcher.go#L19-L22>)

Event описывает базовый интерфейс события, обрабатываемого диспетчером [Dispatcher](<#Dispatcher>).

```go
type Event interface {
    // Name возвращает имя типа события, по которому подбираются слушатели.
    Name() EventName
}
```

<a name="EventName"></a>
## type [EventName](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/event/dispatcher.go#L16>)

EventName представляет уникальный строковый идентификатор типа события.

```go
type EventName string
```

<a name="Listener"></a>
## type [Listener](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/event/dispatcher.go#L25-L30>)

Listener определяет обработчик конкретного типа событий.

```go
type Listener interface {
    // EventName возвращает имя события, на которое подписан слушатель.
    EventName() EventName
    // HandleEvent выполняет обработку переданного события event в рамках контекста ctx.
    HandleEvent(ctx context.Context, event Event) error
}
```

# handler

```go
import "go-metrics/internal/handler"
```

## Index

- [Variables](<#variables>)
- [type GetMetricsHandler](<#GetMetricsHandler>)
  - [func NewGetMetricsHandler\(service \*service.MetricsService, logger \*zerolog.Logger\) \*GetMetricsHandler](<#NewGetMetricsHandler>)
  - [func \(handler \*GetMetricsHandler\) GetAllMetricsHandlerFunc\(\) http.HandlerFunc](<#GetMetricsHandler.GetAllMetricsHandlerFunc>)
  - [func \(handler \*GetMetricsHandler\) GetHandlerFunc\(\) http.HandlerFunc](<#GetMetricsHandler.GetHandlerFunc>)
  - [func \(handler \*GetMetricsHandler\) GetMetricValueHandler\(\) http.HandlerFunc](<#GetMetricsHandler.GetMetricValueHandler>)
- [type MetricsUpdateEvent](<#MetricsUpdateEvent>)
  - [func \(e \*MetricsUpdateEvent\) Name\(\) event.EventName](<#MetricsUpdateEvent.Name>)
- [type SystemHandler](<#SystemHandler>)
  - [func NewSystemHandler\(pinger service.Pinger, logger \*zerolog.Logger\) \*SystemHandler](<#NewSystemHandler>)
  - [func \(sh \*SystemHandler\) PingFunc\(\) http.HandlerFunc](<#SystemHandler.PingFunc>)
- [type UpdateMetricsHandler](<#UpdateMetricsHandler>)
  - [func NewUpdateMetricsHandler\(dispatcher \*event.Dispatcher, service \*service.MetricsService, logger \*zerolog.Logger\) \*UpdateMetricsHandler](<#NewUpdateMetricsHandler>)
  - [func \(h \*UpdateMetricsHandler\) UpdateBatchFromJSONHandlerFunc\(\) http.HandlerFunc](<#UpdateMetricsHandler.UpdateBatchFromJSONHandlerFunc>)
  - [func \(h \*UpdateMetricsHandler\) UpdateFromJSONHandlerFunc\(\) http.HandlerFunc](<#UpdateMetricsHandler.UpdateFromJSONHandlerFunc>)
  - [func \(h \*UpdateMetricsHandler\) UpdateFromPathHandlerFunc\(\) http.HandlerFunc](<#UpdateMetricsHandler.UpdateFromPathHandlerFunc>)


## Variables

<a name="MetricsUpdateEventName"></a>MetricsUpdateEventName определяет имя события аудита, публикуемого при обновлении метрик.

```go
var MetricsUpdateEventName = event.EventName("metrics_update")
```

<a name="GetMetricsHandler"></a>
## type [GetMetricsHandler](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/metrics_get.go#L17-L20>)

GetMetricsHandler предоставляет HTTP\-обработчики для чтения значений метрик в текстовом, JSON и HTML форматах.

```go
type GetMetricsHandler struct {
    // contains filtered or unexported fields
}
```

<a name="NewGetMetricsHandler"></a>
### func [NewGetMetricsHandler](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/metrics_get.go#L23>)

```go
func NewGetMetricsHandler(service *service.MetricsService, logger *zerolog.Logger) *GetMetricsHandler
```

NewGetMetricsHandler создаёт новый экземпляр [GetMetricsHandler](<#GetMetricsHandler>)

<a name="GetMetricsHandler.GetAllMetricsHandlerFunc"></a>
### func \(\*GetMetricsHandler\) [GetAllMetricsHandlerFunc](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/metrics_get.go#L61>)

```go
func (handler *GetMetricsHandler) GetAllMetricsHandlerFunc() http.HandlerFunc
```

GetAllMetricsHandlerFunc возвращает \[http.HandlerFunc\] рендерящего HTLM страницу с метриками.

<a name="GetMetricsHandler.GetHandlerFunc"></a>
### func \(\*GetMetricsHandler\) [GetHandlerFunc](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/metrics_get.go#L31>)

```go
func (handler *GetMetricsHandler) GetHandlerFunc() http.HandlerFunc
```

GetHandlerFunc возвращает \[http.HandlerFunc\] для обработки запросов с путем вида \`/value/\{metricType\}/\{metricName\}\`.

<a name="GetMetricsHandler.GetMetricValueHandler"></a>
### func \(\*GetMetricsHandler\) [GetMetricValueHandler](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/metrics_get.go#L89>)

```go
func (handler *GetMetricsHandler) GetMetricValueHandler() http.HandlerFunc
```

GetMetricValueHandler возвращает \[http.HandlerFunc\] для обработки POST\-запросов, принимающих JSON\-объект \[model.Metric\] \(с полями ID и MType\) и возвращающих заполненную структуру метрики в формате \`application/json\`.

<a name="MetricsUpdateEvent"></a>
## type [MetricsUpdateEvent](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/metrics_update.go#L23-L30>)

MetricsUpdateEvent представляет событие обновления одной или нескольких метрик.

```go
type MetricsUpdateEvent struct {
    // Metrics содержит список идентификаторов обновлённых метрик.
    Metrics []string `json:"metrics"`
    // IPAddress содержит IP-адрес клиента, инициировавшего обновление.
    IPAddress string `json:"ip_address"`
    // Timestamp хранит время события в формате Unix timestamp (в секундах).
    Timestamp int64 `json:"ts"`
}
```

<a name="MetricsUpdateEvent.Name"></a>
### func \(\*MetricsUpdateEvent\) [Name](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/metrics_update.go#L33>)

```go
func (e *MetricsUpdateEvent) Name() event.EventName
```

Name возвращает уникальное имя события [MetricsUpdateEventName](<#MetricsUpdateEventName>).

<a name="SystemHandler"></a>
## type [SystemHandler](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/system.go#L14-L17>)

SystemHandler предоставляет системные HTTP\-обработчики, в частности проверку работоспособности и доступности хранилища метрик.

```go
type SystemHandler struct {
    // contains filtered or unexported fields
}
```

<a name="NewSystemHandler"></a>
### func [NewSystemHandler](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/system.go#L20>)

```go
func NewSystemHandler(pinger service.Pinger, logger *zerolog.Logger) *SystemHandler
```

NewSystemHandler создаёт новый экземпляр [SystemHandler](<#SystemHandler>)

<a name="SystemHandler.PingFunc"></a>
### func \(\*SystemHandler\) [PingFunc](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/system.go#L28>)

```go
func (sh *SystemHandler) PingFunc() http.HandlerFunc
```

PingFunc возвращает \[http.HandlerFunc\]

<a name="UpdateMetricsHandler"></a>
## type [UpdateMetricsHandler](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/metrics_update.go#L39-L43>)

UpdateMetricsHandler предоставляет HTTP\-обработчики для создания и обновления одиночных метрик и пакетов метрик.

```go
type UpdateMetricsHandler struct {
    // contains filtered or unexported fields
}
```

<a name="NewUpdateMetricsHandler"></a>
### func [NewUpdateMetricsHandler](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/metrics_update.go#L46>)

```go
func NewUpdateMetricsHandler(dispatcher *event.Dispatcher, service *service.MetricsService, logger *zerolog.Logger) *UpdateMetricsHandler
```

NewUpdateMetricsHandler создаёт новый экземпляр [UpdateMetricsHandler](<#UpdateMetricsHandler>)

<a name="UpdateMetricsHandler.UpdateBatchFromJSONHandlerFunc"></a>
### func \(\*UpdateMetricsHandler\) [UpdateBatchFromJSONHandlerFunc](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/metrics_update.go#L129>)

```go
func (h *UpdateMetricsHandler) UpdateBatchFromJSONHandlerFunc() http.HandlerFunc
```

UpdateBatchFromJSONHandlerFunc возвращает \[http.HandlerFunc\] для обработки POST\-запросов \`/updates/\`, принимающих JSON\-массив структур \[model.Metric\] для пакетного обновления.

<a name="UpdateMetricsHandler.UpdateFromJSONHandlerFunc"></a>
### func \(\*UpdateMetricsHandler\) [UpdateFromJSONHandlerFunc](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/metrics_update.go#L88>)

```go
func (h *UpdateMetricsHandler) UpdateFromJSONHandlerFunc() http.HandlerFunc
```

UpdateFromJSONHandlerFunc возвращает \[http.HandlerFunc\] для обработки POST\-запросов \`/update/\`, принимающих JSON\-объект \[model.Metric\] в теле запроса.

<a name="UpdateMetricsHandler.UpdateFromPathHandlerFunc"></a>
### func \(\*UpdateMetricsHandler\) [UpdateFromPathHandlerFunc](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/handler/metrics_update.go#L56>)

```go
func (h *UpdateMetricsHandler) UpdateFromPathHandlerFunc() http.HandlerFunc
```

UpdateFromPathHandlerFunc возвращает \[http.HandlerFunc\] для обработки POST\-запросов вида \`/update/\{type\}/\{name\}/\{value\}\`.

# helper

```go
import "go-metrics/internal/helper"
```

Package helper содержит вспомогательные утилиты общего назначения, включая механизм повторного выполнения операций при временных ошибках.

## Index

- [type RetryableHelper](<#RetryableHelper>)
  - [func NewRetryableHelper\(sleeper Sleeper, applicableError func\(err error\) bool, triesPeriods \[\]time.Duration, logger \*zerolog.Logger\) \*RetryableHelper](<#NewRetryableHelper>)
  - [func \(helper \*RetryableHelper\) Run\(ctx context.Context, retryableFunc func\(\) error\) error](<#RetryableHelper.Run>)
- [type Sleeper](<#Sleeper>)
- [type StandardSleeper](<#StandardSleeper>)
  - [func \(s \*StandardSleeper\) Sleep\(duration time.Duration\) \<\-chan time.Time](<#StandardSleeper.Sleep>)


<a name="RetryableHelper"></a>
## type [RetryableHelper](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/helper/retrailable.go#L30-L35>)

RetryableHelper выполняет переданную функцию с повторными попытками при возникновении допустимых \(повторяемых\) ошибок.

```go
type RetryableHelper struct {
    // contains filtered or unexported fields
}
```

<a name="NewRetryableHelper"></a>
### func [NewRetryableHelper](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/helper/retrailable.go#L38-L43>)

```go
func NewRetryableHelper(sleeper Sleeper, applicableError func(err error) bool, triesPeriods []time.Duration, logger *zerolog.Logger) *RetryableHelper
```

NewRetryableHelper создаёт новый экземпляр [RetryableHelper](<#RetryableHelper>).

<a name="RetryableHelper.Run"></a>
### func \(\*RetryableHelper\) [Run](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/helper/retrailable.go#L66>)

```go
func (helper *RetryableHelper) Run(ctx context.Context, retryableFunc func() error) error
```

Run выполняет функцию retryableFunc, повторяя вызов при ошибках, для которых applicableErrorFunc возвращает true.

Первая попытка выполняется без задержки, последующие — после ожидания интервалов из triesPeriods. Выполнение прерывается при отмене контекста ctx, при получении неповторяемой ошибки или после исчерпания всех попыток \(возвращается последняя ошибка\).

<a name="Sleeper"></a>
## type [Sleeper](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/helper/retrailable.go#L14-L18>)

Sleeper абстрагирует ожидание заданного интервала времени, позволяя подменять реальные таймеры в юнит\-тестах.

```go
type Sleeper interface {
    // Sleep возвращает канал, в который будет отправлено текущее время
    // по истечении интервала duration.
    Sleep(time.Duration) <-chan time.Time
}
```

<a name="StandardSleeper"></a>
## type [StandardSleeper](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/helper/retrailable.go#L21>)

StandardSleeper реализует интерфейс [Sleeper](<#Sleeper>) с использованием стандартного [time.After](<https://pkg.go.dev/time/#After>).

```go
type StandardSleeper struct{}
```

<a name="StandardSleeper.Sleep"></a>
### func \(\*StandardSleeper\) [Sleep](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/helper/retrailable.go#L24>)

```go
func (s *StandardSleeper) Sleep(duration time.Duration) <-chan time.Time
```

Sleep возвращает канал из [time.After](<https://pkg.go.dev/time/#After>), срабатывающий через заданный интервал duration.

# model

```go
import "go-metrics/internal/model"
```

## Index

- [Constants](<#constants>)
- [func GetMetricHash\(id string\) string](<#GetMetricHash>)
- [type Metric](<#Metric>)
  - [func NewMetric\(id string, mtype string\) \*Metric](<#NewMetric>)
  - [func \(metric \*Metric\) Clone\(\) \*Metric](<#Metric.Clone>)
  - [func \(metric \*Metric\) Hash\(\) string](<#Metric.Hash>)
  - [func \(metric \*Metric\) UpdateDelta\(value int64\) int64](<#Metric.UpdateDelta>)
  - [func \(metric \*Metric\) UpdateValue\(value float64\) float64](<#Metric.UpdateValue>)
  - [func \(metric \*Metric\) ValueToString\(\) string](<#Metric.ValueToString>)


## Constants

<a name="Counter"></a>

```go
const (
    // Counter обозначает накопительный целочисленный счётчик.
    Counter = "counter"
    // Gauge обозначает метрику с плавающей точкой, хранящую текущее мгновенное значение.
    Gauge = "gauge"
)
```

<a name="GetMetricHash"></a>
## func [GetMetricHash](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/model/metric.go#L109>)

```go
func GetMetricHash(id string) string
```

GetMetricHash возвращает MD5\-хеш строки id

<a name="Metric"></a>
## type [Metric](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/model/metric.go#L19-L29>)

Metric представляет единичную метрику с идентификатором, типом и значением.

```go
type Metric struct {
    // ID задаёт уникальное имя метрики.
    ID  string `json:"id"`
    // MType определяет тип метрики ([Counter] или [Gauge]).
    MType string `json:"type"`
    // Delta хранит приращение или накопленное значение для метрик типа [Counter].
    Delta *int64 `json:"delta,omitempty"`
    // Value хранит текущее значение для метрик типа [Gauge].
    Value *float64 `json:"value,omitempty"`
    // contains filtered or unexported fields
}
```

<a name="NewMetric"></a>
### func [NewMetric](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/model/metric.go#L36>)

```go
func NewMetric(id string, mtype string) *Metric
```

NewMetric создаёт новый экземпляр [Metric](<#Metric>) с идентификатором id и типом mtype, инициализируя нулевым значением поле Delta \(для [Counter](<#Counter>)\) или Value \(для [Gauge](<#Counter>)\).

<a name="Metric.Clone"></a>
### func \(\*Metric\) [Clone](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/model/metric.go#L94>)

```go
func (metric *Metric) Clone() *Metric
```

Clone создаёт глубокую копию метрики, выделяя новую память для указателей Delta или Value.

<a name="Metric.Hash"></a>
### func \(\*Metric\) [Hash](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/model/metric.go#L85>)

```go
func (metric *Metric) Hash() string
```

Hash возвращает MD5\-хеш идентификатора метрики в шестнадцатеричном формате,

<a name="Metric.UpdateDelta"></a>
### func \(\*Metric\) [UpdateDelta](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/model/metric.go#L55>)

```go
func (metric *Metric) UpdateDelta(value int64) int64
```

UpdateDelta прибавляет value к текущему значению Delta и возвращает обновлённый итог. Вызывать метод следует только для метрик типа [Counter](<#Counter>) с инициализированным полем Delta.

<a name="Metric.UpdateValue"></a>
### func \(\*Metric\) [UpdateValue](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/model/metric.go#L63>)

```go
func (metric *Metric) UpdateValue(value float64) float64
```

UpdateValue перезаписывает текущее значение Value переданным value и возвращает его. Вызывать метод следует только для метрик типа [Gauge](<#Counter>) с инициализированным полем Value.

<a name="Metric.ValueToString"></a>
### func \(\*Metric\) [ValueToString](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/model/metric.go#L73>)

```go
func (metric *Metric) ValueToString() string
```

ValueToString возвращает строковое представление текущего значения метрики: десятичное целое число для [Counter](<#Counter>) или число с фиксированной точностью до 3 знаков после запятой с удалением завершающего нуля для [Gauge](<#Counter>). Для неизвестного типа метрики возвращает пустую строку.

# repository

```go
import "go-metrics/internal/repository"
```

Package repository содержит в себе реализацию service.MetricRepository для разных типов хранилищ

## Index

- [type MemStorage](<#MemStorage>)
  - [func NewMemStorage\(\) \*MemStorage](<#NewMemStorage>)
  - [func \(ms \*MemStorage\) All\(ctx context.Context\) \(\[\]\*model.Metric, error\)](<#MemStorage.All>)
  - [func \(ms \*MemStorage\) GetOrRegister\(ctx context.Context, mtype, name string\) \(\*model.Metric, error\)](<#MemStorage.GetOrRegister>)
  - [func \(ms \*MemStorage\) Has\(ctx context.Context, mtype, name string\) \(bool, error\)](<#MemStorage.Has>)
  - [func \(ms \*MemStorage\) Save\(ctx context.Context, metric \*model.Metric\) error](<#MemStorage.Save>)
  - [func \(ms \*MemStorage\) UpdateAndSaveBatch\(ctx context.Context, metrics \[\]\*model.Metric\) error](<#MemStorage.UpdateAndSaveBatch>)
- [type PostgresStorage](<#PostgresStorage>)
  - [func NewPostgresStorage\(db \*sql.DB, logger \*zerolog.Logger\) \(\*PostgresStorage, error\)](<#NewPostgresStorage>)
  - [func \(ps \*PostgresStorage\) All\(ctx context.Context\) \(\[\]\*model.Metric, error\)](<#PostgresStorage.All>)
  - [func \(ps \*PostgresStorage\) GetOrRegister\(ctx context.Context, mtype, id string\) \(\*model.Metric, error\)](<#PostgresStorage.GetOrRegister>)
  - [func \(ps \*PostgresStorage\) Has\(ctx context.Context, mtype, name string\) \(bool, error\)](<#PostgresStorage.Has>)
  - [func \(ps \*PostgresStorage\) Save\(ctx context.Context, metric \*model.Metric\) error](<#PostgresStorage.Save>)
  - [func \(ps \*PostgresStorage\) UpdateAndSaveBatch\(ctx context.Context, metrics \[\]\*model.Metric\) error](<#PostgresStorage.UpdateAndSaveBatch>)


<a name="MemStorage"></a>
## type [MemStorage](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/mem_storage.go#L13-L17>)

MemStorage реализация service.MetricRepository для хранения метрик в памяти. Все методы безопасны для конкурентного доступа из нескольких горутин.

```go
type MemStorage struct {
    // contains filtered or unexported fields
}
```

<a name="NewMemStorage"></a>
### func [NewMemStorage](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/mem_storage.go#L20>)

```go
func NewMemStorage() *MemStorage
```

NewMemStorage возвращает инициализированное хранилище.

<a name="MemStorage.All"></a>
### func \(\*MemStorage\) [All](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/mem_storage.go#L78>)

```go
func (ms *MemStorage) All(ctx context.Context) ([]*model.Metric, error)
```

All возвращает срез всех сохранённых в памяти метрик обоих типов \(\[model.Counter\] и \[model.Gauge\]\).

<a name="MemStorage.GetOrRegister"></a>
### func \(\*MemStorage\) [GetOrRegister](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/mem_storage.go#L29>)

```go
func (ms *MemStorage) GetOrRegister(ctx context.Context, mtype, name string) (*model.Metric, error)
```

GetOrRegister возвращает существующую метрику с типом mtype и именем name или создаёт и сохраняет новую с нулевым значением.

<a name="MemStorage.Has"></a>
### func \(\*MemStorage\) [Has](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/mem_storage.go#L67>)

```go
func (ms *MemStorage) Has(ctx context.Context, mtype, name string) (bool, error)
```

Has проверяет, существует ли в хранилище метрика с типом mtype и именем name.

<a name="MemStorage.Save"></a>
### func \(\*MemStorage\) [Save](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/mem_storage.go#L45>)

```go
func (ms *MemStorage) Save(ctx context.Context, metric *model.Metric) error
```

Save сохраняет или перезаписывает метрику metric в хранилище.

<a name="MemStorage.UpdateAndSaveBatch"></a>
### func \(\*MemStorage\) [UpdateAndSaveBatch](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/mem_storage.go#L55>)

```go
func (ms *MemStorage) UpdateAndSaveBatch(ctx context.Context, metrics []*model.Metric) error
```

UpdateAndSaveBatch сохраняет переданный срез метрик metrics

<a name="PostgresStorage"></a>
## type [PostgresStorage](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/postgres_storage.go#L23-L27>)

PostgresStorage реализует хранилище метрик на базе PostgreSQL с автоматическим применением миграций и повторным выполнением запросов при транзиентных сбоях БД.

```go
type PostgresStorage struct {
    // contains filtered or unexported fields
}
```

<a name="NewPostgresStorage"></a>
### func [NewPostgresStorage](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/postgres_storage.go#L31>)

```go
func NewPostgresStorage(db *sql.DB, logger *zerolog.Logger) (*PostgresStorage, error)
```

NewPostgresStorage накатывает миграции схемы базы данных через \[migrations.RunMigrations\] и инициализирует новый экземпляр [PostgresStorage](<#PostgresStorage>).

<a name="PostgresStorage.All"></a>
### func \(\*PostgresStorage\) [All](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/postgres_storage.go#L112>)

```go
func (ps *PostgresStorage) All(ctx context.Context) ([]*model.Metric, error)
```

All возвращает срез всех метрик

<a name="PostgresStorage.GetOrRegister"></a>
### func \(\*PostgresStorage\) [GetOrRegister](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/postgres_storage.go#L77>)

```go
func (ps *PostgresStorage) GetOrRegister(ctx context.Context, mtype, id string) (*model.Metric, error)
```

GetOrRegister запрашивает метрику с типом mtype и идентификатором id из таблицы \`metric\`. Если запись в БД отсутствует, возвращает новую инициализированную нулевым значением метрику \[model.NewMetric\] без сохранения в БД.

<a name="PostgresStorage.Has"></a>
### func \(\*PostgresStorage\) [Has](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/postgres_storage.go#L152>)

```go
func (ps *PostgresStorage) Has(ctx context.Context, mtype, name string) (bool, error)
```

Has проверяет наличие записи для метрики с типом mtype и именем name

<a name="PostgresStorage.Save"></a>
### func \(\*PostgresStorage\) [Save](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/postgres_storage.go#L182>)

```go
func (ps *PostgresStorage) Save(ctx context.Context, metric *model.Metric) error
```

Save сохраняет или перезаписывает метрику metric в хранилище.

<a name="PostgresStorage.UpdateAndSaveBatch"></a>
### func \(\*PostgresStorage\) [UpdateAndSaveBatch](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/repository/postgres_storage.go#L222>)

```go
func (ps *PostgresStorage) UpdateAndSaveBatch(ctx context.Context, metrics []*model.Metric) error
```

UpdateAndSaveBatch сохраняет переданный срез метрик metrics

# routes

```go
import "go-metrics/internal/routes"
```

## Index

- [func NewRouter\(dispatcher \*event.Dispatcher, metricsService \*service.MetricsService, hashKey string, pinger service.Pinger, logger \*zerolog.Logger\) \*chi.Mux](<#NewRouter>)


<a name="NewRouter"></a>
## func [NewRouter](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/routes/router.go#L15>)

```go
func NewRouter(dispatcher *event.Dispatcher, metricsService *service.MetricsService, hashKey string, pinger service.Pinger, logger *zerolog.Logger) *chi.Mux
```

NewRouter создает и возвращает ссылку на \[chi.Mux\]

# service

```go
import "go-metrics/internal/service"
```

## Index

- [Variables](<#variables>)
- [func CheckMetricType\(metricType string\) error](<#CheckMetricType>)
- [type DBPinger](<#DBPinger>)
  - [func NewDBPinger\(db \*sql.DB\) \*DBPinger](<#NewDBPinger>)
  - [func \(p \*DBPinger\) Ping\(ctx context.Context\) error](<#DBPinger.Ping>)
- [type MemMetricsPersister](<#MemMetricsPersister>)
  - [func NewMetricsPersister\(storage \*repository.MemStorage, logger \*zerolog.Logger, loadOnInit bool, storageFilePath string\) \*MemMetricsPersister](<#NewMetricsPersister>)
  - [func \(m \*MemMetricsPersister\) Flush\(ctx context.Context\) error](<#MemMetricsPersister.Flush>)
  - [func \(m \*MemMetricsPersister\) Init\(ctx context.Context\) error](<#MemMetricsPersister.Init>)
- [type MetricRepository](<#MetricRepository>)
  - [func MetricRepositoryFactory\(db \*sql.DB, cfg \*config.ServerPersistence, logger \*zerolog.Logger\) \(MetricRepository, error\)](<#MetricRepositoryFactory>)
- [type MetricRepositoryPersister](<#MetricRepositoryPersister>)
  - [func MetricRepositoryPersisterFactory\(repo MetricRepository, cfg \*config.ServerPersistence, logger \*zerolog.Logger\) MetricRepositoryPersister](<#MetricRepositoryPersisterFactory>)
- [type MetricsService](<#MetricsService>)
  - [func NewMetricsService\(repository MetricRepository, persister MetricRepositoryPersister, logger \*zerolog.Logger\) \*MetricsService](<#NewMetricsService>)
  - [func \(service \*MetricsService\) Close\(ctx context.Context\)](<#MetricsService.Close>)
  - [func \(service \*MetricsService\) Get\(ctx context.Context, metricType, metricName string\) \(\*model.Metric, error\)](<#MetricsService.Get>)
  - [func \(service \*MetricsService\) GetAll\(ctx context.Context\) \(\[\]\*model.Metric, error\)](<#MetricsService.GetAll>)
  - [func \(service \*MetricsService\) InitPersister\(ctx context.Context, persistInterval uint64\) error](<#MetricsService.InitPersister>)
  - [func \(service \*MetricsService\) UpdateFromModel\(ctx context.Context, metricReq \*model.Metric\) error](<#MetricsService.UpdateFromModel>)
  - [func \(service \*MetricsService\) UpdateFromModels\(ctx context.Context, metrics \[\]\*model.Metric\) error](<#MetricsService.UpdateFromModels>)
  - [func \(service \*MetricsService\) UpdateFromStringValue\(ctx context.Context, metricType, metricName, metricValue string\) error](<#MetricsService.UpdateFromStringValue>)
- [type NopPersister](<#NopPersister>)
  - [func NewNopPersister\(\) \*NopPersister](<#NewNopPersister>)
  - [func \(persister \*NopPersister\) Flush\(ctx context.Context\) error](<#NopPersister.Flush>)
  - [func \(persister \*NopPersister\) Init\(ctx context.Context\) error](<#NopPersister.Init>)
- [type NopPinger](<#NopPinger>)
  - [func \(p \*NopPinger\) Ping\(ctx context.Context\) error](<#NopPinger.Ping>)
- [type Pinger](<#Pinger>)
  - [func PingerFactory\(db \*sql.DB, cfg \*config.ServerPersistence\) Pinger](<#PingerFactory>)


## Variables

<a name="ErrInvalidMetricType"></a>

```go
var ErrInvalidMetricType = errors.New("invalid metric type")
```

<a name="ErrInvalidMetricValue"></a>

```go
var ErrInvalidMetricValue = errors.New("invalid metric value")
```

<a name="ErrMetricNotFound"></a>

```go
var ErrMetricNotFound = errors.New("metric not found")
```

<a name="CheckMetricType"></a>
## func [CheckMetricType](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/metric_service.go#L85>)

```go
func CheckMetricType(metricType string) error
```



<a name="DBPinger"></a>
## type [DBPinger](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/storage_pinger.go#L22-L24>)



```go
type DBPinger struct {
    // contains filtered or unexported fields
}
```

<a name="NewDBPinger"></a>
### func [NewDBPinger](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/storage_pinger.go#L14>)

```go
func NewDBPinger(db *sql.DB) *DBPinger
```



<a name="DBPinger.Ping"></a>
### func \(\*DBPinger\) [Ping](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/storage_pinger.go#L26>)

```go
func (p *DBPinger) Ping(ctx context.Context) error
```



<a name="MemMetricsPersister"></a>
## type [MemMetricsPersister](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/mem_storage_persister.go#L16-L21>)



```go
type MemMetricsPersister struct {
    // contains filtered or unexported fields
}
```

<a name="NewMetricsPersister"></a>
### func [NewMetricsPersister](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/mem_storage_persister.go#L23>)

```go
func NewMetricsPersister(storage *repository.MemStorage, logger *zerolog.Logger, loadOnInit bool, storageFilePath string) *MemMetricsPersister
```



<a name="MemMetricsPersister.Flush"></a>
### func \(\*MemMetricsPersister\) [Flush](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/mem_storage_persister.go#L73>)

```go
func (m *MemMetricsPersister) Flush(ctx context.Context) error
```



<a name="MemMetricsPersister.Init"></a>
### func \(\*MemMetricsPersister\) [Init](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/mem_storage_persister.go#L32>)

```go
func (m *MemMetricsPersister) Init(ctx context.Context) error
```



<a name="MetricRepository"></a>
## type [MetricRepository](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/metric_service.go#L16-L22>)



```go
type MetricRepository interface {
    GetOrRegister(ctx context.Context, mtype, name string) (*model.Metric, error)
    Has(ctx context.Context, mtype, name string) (bool, error)
    All(ctx context.Context) ([]*model.Metric, error)
    Save(ctx context.Context, metric *model.Metric) error
    UpdateAndSaveBatch(ctx context.Context, metrics []*model.Metric) error
}
```

<a name="MetricRepositoryFactory"></a>
### func [MetricRepositoryFactory](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/factory.go#L12>)

```go
func MetricRepositoryFactory(db *sql.DB, cfg *config.ServerPersistence, logger *zerolog.Logger) (MetricRepository, error)
```



<a name="MetricRepositoryPersister"></a>
## type [MetricRepositoryPersister](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/metric_service.go#L24-L27>)



```go
type MetricRepositoryPersister interface {
    Init(ctx context.Context) error
    Flush(ctx context.Context) error
}
```

<a name="MetricRepositoryPersisterFactory"></a>
### func [MetricRepositoryPersisterFactory](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/factory.go#L20>)

```go
func MetricRepositoryPersisterFactory(repo MetricRepository, cfg *config.ServerPersistence, logger *zerolog.Logger) MetricRepositoryPersister
```



<a name="MetricsService"></a>
## type [MetricsService](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/metric_service.go#L38-L45>)



```go
type MetricsService struct {
    // contains filtered or unexported fields
}
```

<a name="NewMetricsService"></a>
### func [NewMetricsService](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/metric_service.go#L47>)

```go
func NewMetricsService(repository MetricRepository, persister MetricRepositoryPersister, logger *zerolog.Logger) *MetricsService
```



<a name="MetricsService.Close"></a>
### func \(\*MetricsService\) [Close](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/metric_service.go#L208>)

```go
func (service *MetricsService) Close(ctx context.Context)
```



<a name="MetricsService.Get"></a>
### func \(\*MetricsService\) [Get](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/metric_service.go#L93>)

```go
func (service *MetricsService) Get(ctx context.Context, metricType, metricName string) (*model.Metric, error)
```



<a name="MetricsService.GetAll"></a>
### func \(\*MetricsService\) [GetAll](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/metric_service.go#L103>)

```go
func (service *MetricsService) GetAll(ctx context.Context) ([]*model.Metric, error)
```



<a name="MetricsService.InitPersister"></a>
### func \(\*MetricsService\) [InitPersister](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/metric_service.go#L182>)

```go
func (service *MetricsService) InitPersister(ctx context.Context, persistInterval uint64) error
```



<a name="MetricsService.UpdateFromModel"></a>
### func \(\*MetricsService\) [UpdateFromModel](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/metric_service.go#L130>)

```go
func (service *MetricsService) UpdateFromModel(ctx context.Context, metricReq *model.Metric) error
```



<a name="MetricsService.UpdateFromModels"></a>
### func \(\*MetricsService\) [UpdateFromModels](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/metric_service.go#L160>)

```go
func (service *MetricsService) UpdateFromModels(ctx context.Context, metrics []*model.Metric) error
```



<a name="MetricsService.UpdateFromStringValue"></a>
### func \(\*MetricsService\) [UpdateFromStringValue](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/metric_service.go#L107>)

```go
func (service *MetricsService) UpdateFromStringValue(ctx context.Context, metricType, metricName, metricValue string) error
```



<a name="NopPersister"></a>
## type [NopPersister](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/nop_storage_persister.go#L5>)



```go
type NopPersister struct{}
```

<a name="NewNopPersister"></a>
### func [NewNopPersister](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/nop_storage_persister.go#L7>)

```go
func NewNopPersister() *NopPersister
```



<a name="NopPersister.Flush"></a>
### func \(\*NopPersister\) [Flush](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/nop_storage_persister.go#L15>)

```go
func (persister *NopPersister) Flush(ctx context.Context) error
```



<a name="NopPersister.Init"></a>
### func \(\*NopPersister\) [Init](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/nop_storage_persister.go#L11>)

```go
func (persister *NopPersister) Init(ctx context.Context) error
```



<a name="NopPinger"></a>
## type [NopPinger](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/storage_pinger.go#L12>)



```go
type NopPinger struct{}
```

<a name="NopPinger.Ping"></a>
### func \(\*NopPinger\) [Ping](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/storage_pinger.go#L18>)

```go
func (p *NopPinger) Ping(ctx context.Context) error
```



<a name="Pinger"></a>
## type [Pinger](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/storage_pinger.go#L8-L10>)



```go
type Pinger interface {
    Ping(ctx context.Context) error
}
```

<a name="PingerFactory"></a>
### func [PingerFactory](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/factory.go#L42>)

```go
func PingerFactory(db *sql.DB, cfg *config.ServerPersistence) Pinger
```



# middleware

```go
import "go-metrics/internal/http/middleware"
```

## Index

- [func GzipEncodedMiddleware\(logger \*zerolog.Logger\) func\(next http.Handler\) http.Handler](<#GzipEncodedMiddleware>)
- [func HashCheckerMiddleware\(hashKey string\) func\(next http.Handler\) http.Handler](<#HashCheckerMiddleware>)
- [func LoggingMiddleware\(logger \*zerolog.Logger\) func\(next http.Handler\) http.Handler](<#LoggingMiddleware>)


<a name="GzipEncodedMiddleware"></a>
## func [GzipEncodedMiddleware](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/http/middleware/gzip_encoded.go#L44>)

```go
func GzipEncodedMiddleware(logger *zerolog.Logger) func(next http.Handler) http.Handler
```

GzipEncodedMiddleware возвращает HTTP middleware, которое прозрачно распаковывает тело входящего запроса, если заголовок \`Content\-Encoding\` имеет значение \`gzip\`.

<a name="HashCheckerMiddleware"></a>
## func [HashCheckerMiddleware](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/http/middleware/hash_checker.go#L29>)

```go
func HashCheckerMiddleware(hashKey string) func(next http.Handler) http.Handler
```

HashCheckerMiddleware возвращает HTTP middleware, которое проверяет целостность и подлинность входящих запросов по заголовку \`HashSHA256\` с использованием HMAC\-SHA256, а также подписывает исходящие ответы.

<a name="LoggingMiddleware"></a>
## func [LoggingMiddleware](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/http/middleware/logging.go#L33>)

```go
func LoggingMiddleware(logger *zerolog.Logger) func(next http.Handler) http.Handler
```

LoggingMiddleware возвращает HTTP middleware, которое замеряет время обработки входящего запроса и записывает в logger структурированную запись уровня Info с HTTP\-методом, URI, кодом статуса ответа и длительностью выполнения.

# middleware

```go
import "go-metrics/internal/resty/middleware"
```

## Index

- [func RequestGzipCompress\(logger \*zerolog.Logger\) func\(\_ \*resty.Client, request \*resty.Request\) error](<#RequestGzipCompress>)
- [func RequestHeaderHasher\(hashKey string\) func\(\_ \*resty.Client, request \*resty.Request\) error](<#RequestHeaderHasher>)


<a name="RequestGzipCompress"></a>
## func [RequestGzipCompress](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/resty/middleware/compress.go#L13>)

```go
func RequestGzipCompress(logger *zerolog.Logger) func(_ *resty.Client, request *resty.Request) error
```



<a name="RequestHeaderHasher"></a>
## func [RequestHeaderHasher](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/resty/middleware/hasher.go#L11>)

```go
func RequestHeaderHasher(hashKey string) func(_ *resty.Client, request *resty.Request) error
```



# audit

```go
import "go-metrics/internal/service/audit"
```

## Index

- [type FileMetricUpdateListener](<#FileMetricUpdateListener>)
  - [func NewAuditFileMetricUpdateListener\(filePath string\) \(\*FileMetricUpdateListener, error\)](<#NewAuditFileMetricUpdateListener>)
  - [func \(l \*FileMetricUpdateListener\) EventName\(\) event.EventName](<#FileMetricUpdateListener.EventName>)
  - [func \(l \*FileMetricUpdateListener\) HandleEvent\(ctx context.Context, event event.Event\) error](<#FileMetricUpdateListener.HandleEvent>)
- [type RemoteMetricUpdateListener](<#RemoteMetricUpdateListener>)
  - [func NewAuditRemoteMetricUpdateListener\(client \*resty.Client\) \*RemoteMetricUpdateListener](<#NewAuditRemoteMetricUpdateListener>)
  - [func \(l \*RemoteMetricUpdateListener\) EventName\(\) event.EventName](<#RemoteMetricUpdateListener.EventName>)
  - [func \(l \*RemoteMetricUpdateListener\) HandleEvent\(ctx context.Context, event event.Event\) error](<#RemoteMetricUpdateListener.HandleEvent>)


<a name="FileMetricUpdateListener"></a>
## type [FileMetricUpdateListener](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/audit/audit_file.go#L12-L15>)



```go
type FileMetricUpdateListener struct {
    // contains filtered or unexported fields
}
```

<a name="NewAuditFileMetricUpdateListener"></a>
### func [NewAuditFileMetricUpdateListener](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/audit/audit_file.go#L17>)

```go
func NewAuditFileMetricUpdateListener(filePath string) (*FileMetricUpdateListener, error)
```



<a name="FileMetricUpdateListener.EventName"></a>
### func \(\*FileMetricUpdateListener\) [EventName](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/audit/audit_file.go#L26>)

```go
func (l *FileMetricUpdateListener) EventName() event.EventName
```



<a name="FileMetricUpdateListener.HandleEvent"></a>
### func \(\*FileMetricUpdateListener\) [HandleEvent](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/audit/audit_file.go#L30>)

```go
func (l *FileMetricUpdateListener) HandleEvent(ctx context.Context, event event.Event) error
```



<a name="RemoteMetricUpdateListener"></a>
## type [RemoteMetricUpdateListener](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/audit/audit_remote.go#L12-L14>)



```go
type RemoteMetricUpdateListener struct {
    // contains filtered or unexported fields
}
```

<a name="NewAuditRemoteMetricUpdateListener"></a>
### func [NewAuditRemoteMetricUpdateListener](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/audit/audit_remote.go#L16>)

```go
func NewAuditRemoteMetricUpdateListener(client *resty.Client) *RemoteMetricUpdateListener
```



<a name="RemoteMetricUpdateListener.EventName"></a>
### func \(\*RemoteMetricUpdateListener\) [EventName](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/audit/audit_remote.go#L20>)

```go
func (l *RemoteMetricUpdateListener) EventName() event.EventName
```



<a name="RemoteMetricUpdateListener.HandleEvent"></a>
### func \(\*RemoteMetricUpdateListener\) [HandleEvent](<https://github.com/DevZer0x00/go-metrics/blob/v2/internal/service/audit/audit_remote.go#L24>)

```go
func (l *RemoteMetricUpdateListener) HandleEvent(ctx context.Context, event event.Event) error
```



Generated by [gomarkdoc](<https://github.com/princjef/gomarkdoc>)


<!-- gomarkdoc:embed:end -->