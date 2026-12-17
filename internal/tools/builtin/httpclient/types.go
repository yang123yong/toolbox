package httpclient

// RequestPayload 描述从前端传入的 HTTP 请求参数。
type RequestPayload struct {
	Action             string         `json:"action,omitempty"`
	RequestID          string         `json:"requestId,omitempty"`
	Method             string         `json:"method"`
	URL                string         `json:"url"`
	QueryParams        []KeyValuePair `json:"queryParams"`
	Headers            []KeyValuePair `json:"headers"`
	BodyType           string         `json:"bodyType"` // none, json, x-www-form-urlencoded, form-data, raw
	RawBody            string         `json:"rawBody"`
	FormData           []KeyValuePair `json:"formData"`
	UrlEncodedData     []KeyValuePair `json:"urlEncodedData"`
	AuthType           string         `json:"authType"` // none, bearer, basic, apikey
	BearerToken        string         `json:"bearerToken"`
	BasicUsername      string         `json:"basicUsername"`
	BasicPassword      string         `json:"basicPassword"`
	ApiKeyName         string         `json:"apiKeyName"`
	ApiKeyValue        string         `json:"apiKeyValue"`
	ApiKeyLocation     string         `json:"apiKeyLocation"` // header, query
	TimeoutMs          int            `json:"timeoutMs"`
	FollowRedirects    bool           `json:"followRedirects"`
	InsecureSkipVerify bool           `json:"insecureSkipVerify"`
}

// KeyValuePair 描述通用的键值对配置项。
type KeyValuePair struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Enabled bool   `json:"enabled"`
	Desc    string `json:"desc,omitempty"`
}

// ResponseTiming 详细记录网络各阶段毫秒耗时。
type ResponseTiming struct {
	DNSLookupMs     int64 `json:"dnsLookupMs"`
	TCPConnectMs    int64 `json:"tcpConnectMs"`
	TLSHandshakeMs  int64 `json:"tlsHandshakeMs"`
	TTFBMs          int64 `json:"ttfbMs"`          // 首字节耗时 (Time To First Byte)
	ContentReadMs   int64 `json:"contentReadMs"`   // 内容传输耗时
	TotalDurationMs int64 `json:"totalDurationMs"` // 完整请求总耗时
}

// ResponseCookie 提取的服务端 Cookie。
type ResponseCookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Path     string `json:"path"`
	Domain   string `json:"domain"`
	Expires  string `json:"expires"`
	Raw      string `json:"raw"`
	HttpOnly bool   `json:"httpOnly"`
	Secure   bool   `json:"secure"`
}

// ResponseResult 描述返回给前端的完整响应信息。
type ResponseResult struct {
	Success       bool                `json:"success"`
	ErrorMessage  string              `json:"errorMessage,omitempty"`
	StatusCode    int                 `json:"statusCode"`
	StatusText    string              `json:"statusText"`
	Proto         string              `json:"proto"`
	Headers       map[string][]string `json:"headers"`
	Cookies       []ResponseCookie    `json:"cookies"`
	BodyText      string              `json:"bodyText"`
	BodyBase64    string              `json:"bodyBase64,omitempty"`
	BodyBytes     int64               `json:"bodyBytes"`
	BodyTruncated bool                `json:"bodyTruncated,omitempty"`
	ContentType   string              `json:"contentType"`
	Timing        ResponseTiming      `json:"timing"`
	ResolvedURL   string              `json:"resolvedUrl"`
}
