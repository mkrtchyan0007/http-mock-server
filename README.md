# http-mock-server

Минимальный HTTP сервер для тестирования REST API на Go.

## Использование

```go
package main

import "github.com/mkrtchyan0007/http-mock-server/httpmock"

func main() {
    httpmock.Start(8080)
}
