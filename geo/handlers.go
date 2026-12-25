package geo

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/support/listpages"
)

// UNIT_CACHE_CONTROL comes from the contract: the lists change a few times a year.
const UNIT_CACHE_CONTROL = "public, max-age=86400"

// provinceBody is the contract's Province schema.
type provinceBody struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	FullName string `json:"full_name"`
}

// wardBody is the contract's Ward schema.
type wardBody struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	FullName     string `json:"full_name"`
	ProvinceCode string `json:"province_code"`
}

func listProvinces(webRequest *web.Request) *web.Response {
	return renderUnits(webRequest, db.Table("geo.provinces"), func(foundProvince storedProvince) provinceBody {
		return provinceBody{Code: foundProvince.Code, Name: foundProvince.Name, FullName: foundProvince.FullName}
	})
}

func listProvinceWards(webRequest *web.Request) *web.Response {
	provinceCode := webRequest.PathValue("province_code")
	unknownCodes, err := FindUnknownProvinces(webRequest, []string{provinceCode})
	if err != nil {
		return web.Fail(err)
	}
	if len(unknownCodes) > 0 {
		return web.Abort(http.StatusNotFound)
	}

	return renderUnits(webRequest, db.Table("geo.wards").WhereEq("province_code", provinceCode), func(foundWard storedWard) wardBody {
		return wardBody{Code: foundWard.Code, Name: foundWard.Name, FullName: foundWard.FullName, ProvinceCode: foundWard.ProvinceCode}
	})
}

func renderUnits[Row any, Item any](webRequest *web.Request, unitQuery *db.Query, convertRow func(Row) Item) *web.Response {
	requestedPage, err := listpages.ReadPage(webRequest, "q")
	if err != nil {
		return web.Fail(err)
	}
	searchText, err := listpages.ReadSearchText(webRequest)
	if err != nil {
		return web.Fail(err)
	}
	if searchText != "" {
		unitQuery = unitQuery.WhereRaw("strpos(search_name, ?) > 0", simplifyText(searchText))
	}

	foundRows, err := unitQuery.OrderBy("search_name").OrderBy("code").CursorPaginate[Row](webRequest, requestedPage)
	if err != nil {
		return web.Fail(err)
	}
	listResponse := listpages.RenderPage(webRequest, foundRows, convertRow)
	if listResponse.Status == http.StatusOK {
		listResponse.Header.Set("Cache-Control", UNIT_CACHE_CONTROL)
	}

	return listResponse
}
