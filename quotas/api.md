# Quotas

Response Types:

- <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#Quota">Quota</a>
- <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaCompute">QuotaCompute</a>
- <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaDimensionDetail">QuotaDimensionDetail</a>
- <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaList">QuotaList</a>
- <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaNetworking">QuotaNetworking</a>
- <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaNKS">QuotaNKS</a>
- <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaStorage">QuotaStorage</a>

Methods:

- <code title="get /v1/quotas">client.Quotas.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaService.List">List</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, query <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaListParams">QuotaListParams</a>) (\*<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/packages/pagination">pagination</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/packages/pagination#Cursor">Cursor</a>[<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#Quota">Quota</a>], <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/quotas/{region}">client.Quotas.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaService.Get">Get</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, region <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaGetParamsRegion">QuotaGetParamsRegion</a>) (\*<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#Quota">Quota</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>

## Requests

Params Types:

- <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaRequestLimitParam">QuotaRequestLimitParam</a>

Response Types:

- <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaRequest">QuotaRequest</a>
- <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaRequestLimit">QuotaRequestLimit</a>
- <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaRequestList">QuotaRequestList</a>

Methods:

- <code title="post /v1/quotas/requests">client.Quotas.Requests.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#RequestService.New">New</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, body <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#RequestNewParams">RequestNewParams</a>) (\*<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaRequest">QuotaRequest</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/quotas/requests">client.Quotas.Requests.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#RequestService.List">List</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, query <a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#RequestListParams">RequestListParams</a>) (\*<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/packages/pagination">pagination</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/packages/pagination#Cursor">Cursor</a>[<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaRequest">QuotaRequest</a>], <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="post /v1/quotas/requests/{request_id}/cancel">client.Quotas.Requests.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#RequestService.Cancel">Cancel</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, requestID <a href="https://pkg.go.dev/builtin#string">string</a>) (\*<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaRequest">QuotaRequest</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/quotas/requests/{request_id}">client.Quotas.Requests.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#RequestService.Get">Get</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, requestID <a href="https://pkg.go.dev/builtin#string">string</a>) (\*<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas">quotas</a>.<a href="https://pkg.go.dev/github.com/nirvana-labs/nirvana-go/v3/quotas#QuotaRequest">QuotaRequest</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
