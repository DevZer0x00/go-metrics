package routes

import _ "go-metrics/internal/model"

// @title           Metrics Collection Service API
// @version         1.0
// @description     HTTP API сервиса сбора, хранения и получения runtime- и системных метрик.
// @description     Поддерживает сжатие запросов/ответов в gzip и проверку целостности через HMAC-SHA256 (заголовок HashSHA256).
// @host            localhost:8080
// @BasePath        /
// @schemes         http

// @Summary      Обновить метрику через параметры URL
// @Description  Создаёт или обновляет значение метрики, переданной в сегментах URL. Для counter значение прибавляется к текущему, для gauge — перезаписывается.
// @Tags         metrics
// @Param        metricType   path      string  true   "Тип метрики"  Enums(gauge, counter)
// @Param        metricName   path      string  true   "Имя метрики"
// @Param        metricValue  path      string  true   "Значение метрики (int64 для counter, float64 для gauge)"
// @Param        HashSHA256   header    string  false  "HMAC-SHA256 подпись тела запроса (hex)"
// @Success      200          {string}  string  "Метрика успешно обновлена"
// @Failure      400          {string}  string  "Некорректный тип или значение метрики"
// @Failure      404          {string}  string  "Не указано имя метрики"
// @Failure      500          {string}  string  "Внутренняя ошибка сервера"
// @Router       /update/{metricType}/{metricName}/{metricValue} [post]
func _swaggerUpdateFromPath() {}

// @Summary      Обновить метрику в формате JSON
// @Description  Создаёт или обновляет одиночную метрику, переданную в теле запроса в формате JSON.
// @Tags         metrics
// @Accept       json
// @Param        HashSHA256  header    string        false  "HMAC-SHA256 подпись тела запроса (hex)"
// @Param        metric      body      model.Metric  true   "Данные метрики для обновления"
// @Success      200         {string}  string        "Метрика успешно обновлена"
// @Failure      400         {string}  string        "Невалидный JSON, тип или значение метрики, либо неверная подпись HashSHA256"
// @Failure      404         {string}  string        "Не указано имя метрики (id)"
// @Failure      500         {string}  string        "Внутренняя ошибка сервера"
// @Router       /update/ [post]
func _swaggerUpdateFromJSON() {}

// @Summary      Пакетное обновление метрик в формате JSON
// @Description  Атомарно обновляет набор метрик, переданных в виде JSON-массива.
// @Tags         metrics
// @Accept       json
// @Param        HashSHA256  header    string          false  "HMAC-SHA256 подпись тела запроса (hex)"
// @Param        metrics     body      []model.Metric  true   "Массив метрик для пакетного обновления"
// @Success      200         {string}  string          "Пакет метрик успешно обновлён"
// @Failure      400         {string}  string          "Невалидный JSON, тип или значение метрики, либо неверная подпись HashSHA256"
// @Failure      404         {string}  string          "Не указано имя одной из метрик (id)"
// @Failure      500         {string}  string          "Внутренняя ошибка сервера"
// @Router       /updates/ [post]
func _swaggerUpdateBatchFromJSON() {}

// @Summary      Получить значение метрики через URL
// @Description  Возвращает текущее значение метрики в виде обычного текста по её типу и имени.
// @Tags         metrics
// @Produce      plain
// @Param        metricType  path      string      true  "Тип метрики"  Enums(gauge, counter)
// @Param        metricName  path      string      true  "Имя метрики"
// @Header       200         {string}  HashSHA256  "HMAC-SHA256 подпись ответа (если задан ключ)"
// @Success      200         {string}  string      "Строковое представление значения метрики"
// @Failure      400         {string}  string      "Некорректный тип метрики"
// @Failure      404         {string}  string      "Метрика не найдена"
// @Failure      500         {string}  string      "Внутренняя ошибка сервера"
// @Router       /value/{metricType}/{metricName} [get]
func _swaggerGetMetricFromPath() {}

// @Summary      Получить значение метрики в формате JSON
// @Description  Принимает JSON с полями id и type и возвращает заполненную структуру Metric.
// @Tags         metrics
// @Accept       json
// @Produce      json
// @Param        HashSHA256  header    string        false  "HMAC-SHA256 подпись тела запроса (hex)"
// @Param        metric      body      model.Metric  true   "Запрос метрики (поля id и type)"
// @Header       200         {string}  HashSHA256    "HMAC-SHA256 подпись ответа (если задан ключ)"
// @Success      200         {object}  model.Metric  "Найденная метрика со значением"
// @Failure      400         {string}  string        "Невалидный JSON или неверная подпись HashSHA256"
// @Failure      404         {string}  string        "Метрика не найдена"
// @Failure      500         {string}  string        "Внутренняя ошибка сервера"
// @Router       /value/ [post]
func _swaggerGetMetricFromJSON() {}

// @Summary      Получить HTML-страницу со всеми метриками
// @Description  Рендерит HTML-страницу со списком всех зарегистрированных метрик и их текущих значений.
// @Tags         metrics
// @Produce      html
// @Header       200  {string}  HashSHA256  "HMAC-SHA256 подпись ответа (если задан ключ)"
// @Success      200  {string}  string      "HTML-страница со списком метрик"
// @Failure      500  {string}  string      "Внутренняя ошибка сервера"
// @Router       / [get]
func _swaggerGetAllMetrics() {}

// @Summary      Проверка доступности хранилища
// @Description  Проверяет соединение с базой данных/хранилищем метрик с таймаутом 1 секунда.
// @Tags         system
// @Success      200  {string}  string  "Соединение с хранилищем активно"
// @Failure      500  {string}  string  "Хранилище недоступно"
// @Router       /ping [get]
func _swaggerPing() {}
