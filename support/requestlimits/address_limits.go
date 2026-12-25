// Package requestlimits limits how often one caller can use an endpoint.
package requestlimits

import (
	"net/netip"

	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// PUBLIC_READ_LIMIT is generous, because mobile networks put many people behind
// one address. All public endpoints of the app data share it.
const PUBLIC_READ_LIMIT = 600

// PublicReadLimit allows PUBLIC_READ_LIMIT requests per minute from one IP
// address. Add it to every route that works without signing in and reads data.
type PublicReadLimit struct{}

func (PublicReadLimit) Handle(webRequest *web.Request, nextHandler web.Next) *web.Response {
	return middleware.ThrottlePerMinute(PUBLIC_READ_LIMIT).
		WithBucket("public_reads").
		WithKey(GetAddressGroup(webRequest.IP())).
		Handle(webRequest, nextHandler)
}

// GetAddressGroup counts an IPv6 network as one address: a single connection
// owns a whole /64, and could otherwise use a new address for every request.
func GetAddressGroup(addressText string) string {
	ipAddress, err := netip.ParseAddr(addressText)
	if err != nil || ipAddress.Unmap().Is4() {
		return addressText
	}
	networkPrefix, err := ipAddress.WithZone("").Prefix(64)
	if err != nil {
		return addressText
	}

	return networkPrefix.String()
}
