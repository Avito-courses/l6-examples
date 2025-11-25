
Запуск всех тестов  
`go test ./...`

Запуск интеграционных тестов  
`go test -tags=integration ./...`

Поиск состояния гонки  
`go test -race ./...`

Поиск flaky-тестов  
`go test -count=100 ./...`

Сгенерировать отчёт о покрытии  
`go test -coverprofile=coverage.out ./...`

И открыть его в браузере  
`go tool cover -html=coverage.out -o coverage.html`
`firefox coverage.html`

Получение покрытия по всему проекту  
`go tool cover -func=coverage.out`

