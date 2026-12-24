package identity

import (
	"errors"
	"log/slog"
	"net/netip"

	"go.laravel.com/rate"
	"go.laravel.com/web"
)

// limitPerAddress allows this many calls per hour from one IP address.
func limitPerAddress(webRequest *web.Request, actionName string, hourlyLimit int) error {
	return limitAndWarn(webRequest, "identity:"+actionName+":"+getAddressGroup(webRequest.IP()), actionName+" per IP address", hourlyLimit)
}

// limitInTotal allows this many calls per hour from everyone together.
func limitInTotal(webRequest *web.Request, actionName string, hourlyLimit int) error {
	return limitAndWarn(webRequest, "identity:"+actionName, actionName+" in total", hourlyLimit)
}

func limitAndWarn(webRequest *web.Request, limitKey string, limitName string, hourlyLimit int) error {
	_, err := rate.Attempt(webRequest, limitKey, rate.PerHour(hourlyLimit))
	if _, isExceeded := errors.AsType[*rate.TooManyAttemptsError](err); isExceeded {
		slog.WarnContext(webRequest, "sign-in limit reached", "limit", limitName, "per_hour", hourlyLimit, "ip", webRequest.IP())
	}

	return err
}

// getAddressGroup counts an IPv6 network as one address: a single connection
// owns a whole /64, and could otherwise use a new address for every request.
func getAddressGroup(addressText string) string {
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
