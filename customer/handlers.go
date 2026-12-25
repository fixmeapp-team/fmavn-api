package customer

import (
	"net/http"
	"uuid"

	"go.laravel.com/web"

	"app/geo"
	"app/identity"
	"app/support/apiproblems"
	"app/support/listpages"
)

func listAddresses(webRequest *web.Request) *web.Response {
	requestedPage, err := listpages.ReadPage(webRequest)
	if err != nil {
		return web.Fail(err)
	}
	foundRows, err := queryAddresses(identity.GetCurrentAccount(webRequest).ID).
		OrderByDesc("created_at").OrderByDesc("id").
		CursorPaginate(webRequest, requestedPage)
	if err != nil {
		return web.Fail(err)
	}
	var wardCodes []string
	for _, savedAddress := range foundRows.Items() {
		wardCodes = append(wardCodes, savedAddress.WardCode)
	}
	namesByWard, err := geo.FindWardNames(webRequest, wardCodes)
	if err != nil {
		return web.Fail(err)
	}

	return listpages.RenderPage(webRequest, foundRows, func(savedAddress storedAddress) addressBody {
		return makeAddressBody(savedAddress, namesByWard[savedAddress.WardCode])
	})
}

func addAddress(webRequest *web.Request) *web.Response {
	createBody, err := webRequest.Validate[addressCreateBody]()
	if err != nil {
		return web.Fail(apiproblems.ConvertToBadRequest(err))
	}
	newAddress := createBody.makeAddress(identity.GetCurrentAccount(webRequest).ID)
	if err := createAddress(webRequest, &newAddress); err != nil {
		return renderAddressError(webRequest, err)
	}

	return renderAddress(webRequest, newAddress, http.StatusCreated)
}

func showAddress(webRequest *web.Request) *web.Response {
	addressId, err := readAddressId(webRequest)
	if err != nil {
		return web.Fail(err)
	}
	savedAddress, err := queryAddresses(identity.GetCurrentAccount(webRequest).ID).WhereEq("id", addressId).First(webRequest)
	if err != nil {
		return web.Fail(err)
	}

	return renderAddress(webRequest, savedAddress, http.StatusOK)
}

func changeAddress(webRequest *web.Request) *web.Response {
	addressId, err := readAddressId(webRequest)
	if err != nil {
		return web.Fail(err)
	}
	updateBody, err := webRequest.Validate[addressUpdateBody]()
	if err != nil {
		return web.Fail(apiproblems.ConvertToBadRequest(err))
	}
	// Half a map point would mix two places.
	if updateBody.Latitude.Present != updateBody.Longitude.Present {
		return web.Fail(errHalfMapPoint)
	}
	changedValues := updateBody.listChangedValues()
	if len(changedValues) == 0 {
		return web.Fail(errEmptyChange)
	}
	changedAddress, err := updateAddress(webRequest, identity.GetCurrentAccount(webRequest).ID, addressId, changedValues)
	if err != nil {
		return renderAddressError(webRequest, err)
	}

	return renderAddress(webRequest, changedAddress, http.StatusOK)
}

func removeAddress(webRequest *web.Request) *web.Response {
	addressId, err := readAddressId(webRequest)
	if err != nil {
		return web.Fail(err)
	}
	removedCount, err := queryAddresses(identity.GetCurrentAccount(webRequest).ID).WhereEq("id", addressId).Delete(webRequest)
	if err != nil {
		return web.Fail(err)
	}
	if removedCount == 0 {
		return web.Abort(http.StatusNotFound)
	}

	return web.NoContent()
}

// readAddressId answers 404 for text that is no id: there is no such address.
func readAddressId(webRequest *web.Request) (uuid.UUID, error) {
	addressId, err := uuid.Parse(webRequest.PathValue("address_id"))
	if err != nil {
		return uuid.UUID{}, &web.Error{Status: http.StatusNotFound}
	}

	return addressId, nil
}

func renderAddress(webRequest *web.Request, savedAddress storedAddress, httpStatus int) *web.Response {
	namesByWard, err := geo.FindWardNames(webRequest, []string{savedAddress.WardCode})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(makeAddressBody(savedAddress, namesByWard[savedAddress.WardCode])).WithStatus(httpStatus)
}
