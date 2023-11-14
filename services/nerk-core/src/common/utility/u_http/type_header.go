package u_http

type Header string

const (

	// Custom.

	HeaderAppVersion Header = "App-Version"

	// Standard.

	HeaderAccept                    Header = "Accept"
	HeaderAcceptEncoding            Header = "Accept-Encoding"
	HeaderAcceptLanguage            Header = "Accept-Language"
	HeaderAccessControlAllowHeaders Header = "Access-Control-Allow-Headers"
	HeaderAccessControlAllowMethods Header = "Access-Control-Allow-Methods"
	HeaderAccessControlAllowOrigin  Header = "Access-Control-Allow-Origin"
	HeaderAuthorization             Header = "Authorization"
	HeaderCacheControl              Header = "Cache-Control"

	HeaderCloudClareIpCountry Header = "Cf-Ipcountry"

	HeaderConnection              Header = "Connection"
	HeaderContentEncoding         Header = "Content-Encoding"
	HeaderContentDisposition      Header = "Content-Disposition"
	HeaderContentLanguage         Header = "Content-Language"
	HeaderContentType             Header = "Content-Type"
	HeaderSecWebSocketKey         Header = "Sec-Websocket-Key"
	HeaderSecWebSocketVersion     Header = "Sec-Websocket-Version"
	HeaderStrictTransportSecurity Header = "Strict-Transport-Security"
	HeaderUpgrade                 Header = "Upgrade"
	HeaderUseragent               Header = "User-Agent"

	HeaderXContentTypeOptions Header = "X-Content-Type-Options"
	HeaderXForwardedFor       Header = "X-Forwarded-For"

	// Stream.

	HeaderStreamApiKey         Header = "X-API-KEY"
	HeaderStreamSignature      Header = "X-SIGNATURE"
	HeaderStreamWebhookAttempt Header = "X-WEBHOOK-ATTEMPT"
	HeaderStreamWebhookId      Header = "X-WEBHOOK-ID"

	// Stripe.

	HeaderStripeSignature Header = "Stripe-Signature"
)

func (h Header) String() string {
	return string(h)
}
