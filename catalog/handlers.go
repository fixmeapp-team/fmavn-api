package catalog

import (
	"errors"
	"strings"

	"go.laravel.com/web"

	"app/geo"
	"app/support/listpages"
)

const PROVINCE_FILTER = "filter[province_code]"

func listServices(webRequest *web.Request) *web.Response {
	requestedPage, err := listpages.ReadPage(webRequest, PROVINCE_FILTER)
	if err != nil {
		return web.Fail(err)
	}
	serviceQuery := queryVisibleServices()

	if queryValues := webRequest.URL.Query(); queryValues.Has(PROVINCE_FILTER) {
		wantedProvinces := strings.Split(queryValues.Get(PROVINCE_FILTER), ",")
		unknownProvinces, err := geo.FindUnknownProvinces(webRequest, wantedProvinces)
		if err != nil {
			return web.Fail(err)
		}
		if len(unknownProvinces) > 0 {
			return web.Fail(listpages.NewParameterError(PROVINCE_FILTER, "Use codes from GET /v1/provinces"))
		}
		serviceQuery = serviceQuery.WhereRaw("province_codes && string_to_array(?, ',')::varchar[]", strings.Join(wantedProvinces, ","))
	}

	foundServices, err := serviceQuery.OrderBy("sort_order").OrderBy("id").CursorPaginate[storedService](webRequest, requestedPage)
	if err != nil {
		return web.Fail(err)
	}

	return listpages.RenderPage(webRequest, foundServices, buildServiceBody)
}

func showService(webRequest *web.Request) *web.Response {
	foundService, err := findVisibleService(webRequest, webRequest.PathValue("service_id"))
	if err != nil {
		return web.Fail(err)
	}

	foundTypes, typeError := listUsedPropertyTypes(webRequest, foundService.ID)
	foundOptions, optionError := queryVisibleOptions(foundService.ID).Get[storedOption](webRequest)
	foundAddOns, addOnError := listVisibleAddOns(webRequest, foundService.ID)
	foundBadges, badgeError := listServiceBadges(webRequest, foundService.ID)
	if err := errors.Join(typeError, optionError, addOnError, badgeError); err != nil {
		return web.Fail(err)
	}

	return web.JSON(serviceDetailBody{
		serviceBody:   buildServiceBody(foundService),
		PropertyTypes: convertItems(foundTypes, buildPropertyTypeBody),
		Options:       convertItems(foundOptions, buildOptionBody),
		AddOns:        convertItems(foundAddOns, buildAddOnBody),
		Badges:        convertItems(foundBadges, buildBadgeBody),
	})
}
