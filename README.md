# js

[![Go Reference](https://pkg.go.dev/badge/github.com/goldic/js.svg)](https://pkg.go.dev/github.com/goldic/js)

Read, search, and transform JSON in Go without defining a struct for every response.
Use `js.Value` to follow a path, `js.Array` to search a list, and `js.Object` to work with named fields.

```sh
go get github.com/goldic/js
```

## Examples

Each example is a complete program. Save one as `main.go` in your Go module and run `go run main.go`.

- [Read nested fields and array elements](#read-nested-fields-and-array-elements)
- [Find an item in an array](#find-an-item-in-an-array)
- [Search an object by key or value](#search-an-object-by-key-or-value)
- [Filter records and build a JSON response](#filter-records-and-build-a-json-response)
- [Fetch live prices from Binance](#fetch-live-prices-from-binance)
- [Send HTTP headers and POST parameters](#send-http-headers-and-post-parameters)

### Read nested fields and array elements

Extract the shipping address from the last order. A negative index counts from the end of the array.
You can chain `Get` calls or pass the entire path to `GetPath`.

```go
package main

import (
	"fmt"
	"log"

	"github.com/goldic/js"
)

func main() {
	data := []byte(`{
		"customer": {
			"orders": [
				{"id": 41, "shipping": {"city": "Paris"}},
				{"id": 42, "shipping": {"city": "London"}}
			]
		}
	}`)

	doc, err := js.Parse(data)
	if err != nil {
		log.Fatal(err)
	}

	order := doc.Get("customer").Get("orders").Get(-1)
	address := order.Get("shipping").Object()
	fmt.Println(order.Get("id").Int(), address.GetStr("city"))

	fmt.Println(doc.GetPath("customer.orders.-1.shipping.city"))
	fmt.Println(order.GetPath("billing.city").IsNull())
}
```

```text
42 London
London
true
```

A missing key or an out-of-range index returns a null value, so you can keep chaining calls.
Use `Get("a.b")` for a literal key containing a dot. `GetPath("a.b")` reads two nested keys.

### Find an item in an array

Look up a product by SKU, then find the first product that is both in stock and under $50.

```go
package main

import (
	"fmt"

	"github.com/goldic/js"
)

func main() {
	products := js.MustParse([]byte(`[
		{"sku": "KB-1", "name": "Keyboard", "stock": 0, "price": 45},
		{
			"sku": "HD-2", "name": "Headset", "stock": 3, "price": 70,
			"colors": ["black", "blue"]
		},
		{"sku": "MS-3", "name": "Mouse",    "stock": 8, "price": 25}
	]`)).Array()

	if item := products.FindObjectBy("sku", "HD-2"); item != nil {
		fmt.Println(item.GetStr("name"), item.GetInt("stock"))
		fmt.Println(item.GetArr("colors").IndexOf("blue"))
	}

	match := products.FindObject(func(item js.Object) bool {
		return item.GetInt("stock") > 0 && item.GetNum("price") < 50
	})
	if match != nil {
		fmt.Println(match.GetStr("sku"))
	}
}
```

```text
Headset 3
1
MS-3
```

`IndexOf` returns the zero-based position of a value or `-1` if it is missing.
`FindObjectBy` and `FindObject` return `nil` when no object matches. `FindObjectBy` uses Go's `==` operator.
JSON numbers decode as `float64`, so use `FindObject` with a numeric getter when comparing against an `int`.

### Search an object by key or value

A service returns warehouses keyed by code. Look up one warehouse directly, then find all
warehouses that can ship at least five units. `ForEach` visits keys in sorted order.

```go
package main

import (
	"fmt"

	"github.com/goldic/js"
)

func main() {
	warehouses := js.MustParseObject([]byte(`{
		"LHR": {"city": "London",    "stock": 12},
		"CDG": {"city": "Paris",     "stock": 7},
		"AMS": {"city": "Amsterdam", "stock": 2}
	}`))

	fmt.Println(warehouses.GetObj("LHR").GetStr("city"))

	warehouses.ForEach(func(code string, warehouse js.Value) {
		if stock := warehouse.Get("stock").Int(); stock >= 5 {
			fmt.Println(code, stock)
		}
	})
}
```

```text
London
CDG 7
LHR 12
```

### Filter records and build a JSON response

Keep paid orders and calculate each line total in cents. `Filter` and `Map` each return a new array.

```go
package main

import (
	"fmt"

	"github.com/goldic/js"
)

func main() {
	orders := js.MustParse([]byte(`[
		{"id": 41, "paid": true,  "qty": 2, "unitCents": 1250},
		{"id": 42, "paid": false, "qty": 1, "unitCents": 900},
		{"id": 43, "paid": true,  "qty": 3, "unitCents": 500}
	]`)).Array()

	paid := orders.Filter(func(order js.Value) bool {
		return order.Get("paid").Bool()
	})
	items := paid.Map(func(order js.Value, _ int) any {
		return js.Object{
			"id":         order.Get("id").Int(),
			"totalCents": order.Get("qty").Int() * order.Get("unitCents").Int(),
		}
	})

	fmt.Println(js.Encode(js.Object{"count": items.Len(), "items": items}))
}
```

```json
{"count":2,"items":[{"id":41,"totalCents":2500},{"id":43,"totalCents":1500}]}
```

### Fetch live prices from Binance

Use `js.Load` to fetch two symbols from the public
[Binance price ticker](https://github.com/binance/binance-spot-api-docs/blob/master/rest-api.md#ticker-price).
The endpoint accepts a JSON array in the `symbols` query parameter and returns prices as strings.
Reading each price with `GetStr` preserves the decimal digits supplied by the exchange.

```go
package main

import (
	"fmt"
	"log"
	"net/url"

	"github.com/goldic/js"
)

func main() {
	const endpoint = "https://data-api.binance.vision/api/v3/ticker/price"
	symbols := js.Array{"BTCUSDT", "ETHUSDT"}
	query := url.Values{}
	query.Set("symbols", js.Encode(symbols))

	quotes, err := js.Load(endpoint + "?" + query.Encode())
	if err != nil {
		log.Fatal(err)
	}

	for _, quote := range quotes.Objects() {
		fmt.Println(quote.GetStr("symbol"), quote.GetStr("price"))
	}
}
```

The prices in this sample will change when you run the program.

```text
BTCUSDT 45028.01000000
ETHUSDT 1378.00000000
```

### Send HTTP headers and POST parameters

[httpbin](https://httpbin.org/) echoes the request as JSON. Send the same search twice
and inspect the fields the server received. `js.RequestValue` sets `Content-Type` based on the body.

| Go body | Content-Type | Echoed field |
| --- | --- | --- |
| `url.Values` | `application/x-www-form-urlencoded` | `form` |
| `js.Object` | `application/json` | `json` |

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"

	"github.com/goldic/js"
)

func main() {
	const endpoint = "https://httpbin.org/post"
	headers := js.Object{
		"User-Agent": "quotes-cli/1.0",
		"X-Client":   "quotes-cli",
	}

	form := url.Values{}
	form.Set("symbol", "BTCUSDT")
	form.Set("limit", "5")

	reply, err := js.RequestValue(http.MethodPost, endpoint, headers, form)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.GetPath("headers.X-Client"))
	fmt.Println(reply.Get("form").JSON())

	body := js.Object{"symbol": "BTCUSDT", "limit": 5}
	reply, err = js.RequestValue(http.MethodPost, endpoint, headers, body)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Get("json").JSON())
}
```

Form values arrive as strings. The JSON body preserves the numeric type of `limit`.

```text
quotes-cli
{"limit":"5","symbol":"BTCUSDT"}
{"limit":5,"symbol":"BTCUSDT"}
```

The HTTP helpers treat only status `200` as success. Use `js.IsHTTPError(err)` to identify a
status error and `js.HTTPStatusCode(err)` to read its code. Use `js.Request` when you need the
raw response bytes, including the body of an HTTP error.

## Parsing dates and timestamps

Use `js.ParseTime(s)` to get a `time.Time` and a parsing error. Leading and trailing
whitespace is ignored. Empty input returns the zero time and a nil error.

| Input | Examples |
| --- | --- |
| Calendar dates | `2024-02-29`, `2024/02/29`, `29.02.2024`, `29.02.24`, `290224` |
| Compact dates and times | `20240229`, `20240229143542`, `20240229_143542` |
| Local clock readings interpreted as UTC | `2024-02-29 14:35`, `29.02.2024 14:35:42.007`, `2024/02/29 14:35:42` |
| Timestamps with a zone | `2024-02-29T14:35:42.123456789Z`, `2024-02-29T20:05:42+05:30`, `2024-02-29 09:35:42-0500` |
| HTTP and RFC1123 dates | `Thu, 29 Feb 2024 14:35:42 GMT`, `Thu, 29 Feb 2024 20:05:42 +0530` |
| Go and JavaScript | `time.Now().String()`, `Thu Feb 29 2024 09:35:42 GMT-0500 (Eastern Standard Time)` |
| Unix timestamp strings | 10 digits for seconds, 13 for milliseconds, 16 for microseconds, 19 for nanoseconds |

`js.ToStr(t)` formats a `time.Time` as `2006-01-02 15:04:05`. To preserve the offset
and fractional seconds, use `t.Format(time.RFC3339Nano)` before calling `js.ParseTime`.
Numeric arguments to `js.ToTime` are always interpreted as Unix seconds.

## More ways to read and write JSON

| Task | Function |
| --- | --- |
| Read from an `io.Reader` | `js.ReadValue(r)` |
| Parse a local file | `js.ParseFile("orders.json")` |
| Decode part of a response into a Go struct | `doc.Get("customer").MarshalTo(&customer)` |
| Write JSON to an `io.Writer` | `js.Write(w, data)` |
| Save formatted JSON to a file | `js.MarshalIndentToFile("orders.json", data)` |

Use `js.Parse` or `js.ParseObject` for input that can be malformed. The `MustParse` variants
used with fixed examples panic on decoding errors.

See the [Go package reference](https://pkg.go.dev/github.com/goldic/js) for all types and functions.

## License

[MIT](LICENSE)
