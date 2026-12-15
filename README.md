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