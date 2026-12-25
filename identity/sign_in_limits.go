package identity

import (
	"errors"
	"log/slog"

	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/support/requestlimits"
)

// limitPerAddress allows this many calls per hour from one IP address.
func limitPerAddress(webRequest *web.Request, actionName string, hourlyLimit int) error {
	return limitAndWarn(webRequest, "identity:"+actionName+":"+requestlimits.GetAddressGroup(webRequest.IP()), actionName+" per IP address", hourlyLimit)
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
