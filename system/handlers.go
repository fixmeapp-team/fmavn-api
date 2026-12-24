package system

import "go.laravel.com/web"

// HEALTHY_STATUS is the only value the contract allows in HealthStatus.
const HEALTHY_STATUS = "ok"

// HealthStatus is the contract's HealthStatus schema.
type HealthStatus struct {
	StatusText string `json:"status"`
}

// showHealthStatus says that the process answers. It must not query the
// database: a database outage would make the platform restart healthy
// processes.
func showHealthStatus(webRequest *web.Request) *web.Response {
	return web.JSON(HealthStatus{StatusText: HEALTHY_STATUS})
}
