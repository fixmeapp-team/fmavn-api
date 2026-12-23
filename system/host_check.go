package system

import (
	laravel "go.laravel.com"
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// HEALTH_PATH is the contract path of the health check.
const HEALTH_PATH = "/v1/health"

// HostCheck is the framework's TrustHosts with one exception: the health check
// answers on any host. Load balancers and container health checks call it by
// IP address, which TrustHosts rejects in production with a 400. The response
// holds no URL, so a forged Host header has nothing to change.
type HostCheck struct {
	TrustedHosts middleware.TrustHosts
}

func (hostCheck HostCheck) Handle(webRequest *web.Request, nextHandler web.Next) *web.Response {
	if webRequest.URL.Path == HEALTH_PATH {
		return nextHandler(webRequest)
	}

	return hostCheck.TrustedHosts.Handle(webRequest, nextHandler)
}

// allowHealthOnAnyHost swaps TrustHosts for HostCheck, in the same position.
func allowHealthOnAnyHost(middlewareStacks *laravel.Middleware) {
	for stackIndex, globalMiddleware := range middlewareStacks.Global {
		if trustedHosts, isTrustHosts := globalMiddleware.(middleware.TrustHosts); isTrustHosts {
			middlewareStacks.Global[stackIndex] = HostCheck{TrustedHosts: trustedHosts}
		}
	}
}
