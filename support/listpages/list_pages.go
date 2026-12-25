// Package listpages reads the list parameters of the contract (`limit`,
// `cursor`, `q`) and answers with its ListPage shape (api-naming.md, section 8).
package listpages

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/support/apiproblems"
)

const (
	DEFAULT_PAGE_SIZE     = 20
	MAXIMUM_PAGE_SIZE     = 100
	MAXIMUM_SEARCH_LENGTH = 200
)

// ListPage is the body of every list answer.
type ListPage[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}

// ReadPage reads `limit` and `cursor`. Pass the result to CursorPaginate. Name
// the other list parameters that the endpoint supports, such as "q" or
// "filter[status]": the rest is refused, because a caller who misspells a
// filter would otherwise get everything.
func ReadPage(webRequest *web.Request, supportedParameters ...string) (pagination.Page, error) {
	queryValues := webRequest.URL.Query()
	requestedPage := pagination.Page{Size: DEFAULT_PAGE_SIZE}

	for _, parameterName := range slices.Sorted(maps.Keys(queryValues)) {
		if isListParameter(parameterName) && !slices.Contains(supportedParameters, parameterName) {
			return requestedPage, NewParameterError(parameterName, "This list does not support "+parameterName)
		}
	}

	if queryValues.Has("limit") {
		pageSize, err := strconv.Atoi(queryValues.Get("limit"))
		if err != nil || pageSize < 1 || pageSize > MAXIMUM_PAGE_SIZE {
			return requestedPage, NewParameterError("limit", "limit must be a number from 1 to 100")
		}
		requestedPage.Size = pageSize
	}

	if queryValues.Has("cursor") {
		listKey, positionText, _ := strings.Cut(queryValues.Get("cursor"), ".")
		listPosition, err := pagination.ParseCursor(positionText)
		if err != nil || listPosition.IsZero() || listKey != makeListKey(webRequest) {
			return requestedPage, newCursorProblem()
		}
		requestedPage.Cursor = listPosition
	}

	return requestedPage, nil
}

func isListParameter(parameterName string) bool {
	return strings.HasPrefix(parameterName, "filter[") || slices.Contains([]string{"sort", "q", "include", "include_total"}, parameterName)
}

// ReadSearchText reads `q`; it is empty when the caller does not search.
func ReadSearchText(webRequest *web.Request) (string, error) {
	queryValues := webRequest.URL.Query()
	searchText := queryValues.Get("q")
	isReadable := utf8.ValidString(searchText) && !strings.ContainsRune(searchText, 0)
	searchLength := utf8.RuneCountInString(searchText)
	if queryValues.Has("q") && (!isReadable || searchLength < 1 || searchLength > MAXIMUM_SEARCH_LENGTH) {
		return "", NewParameterError("q", "q must have 1 to 200 characters")
	}

	return searchText, nil
}

// RenderPage answers with the rows that CursorPaginate found.
func RenderPage[Row any, Item any](webRequest *web.Request, foundRows *pagination.CursorPaginator[Row], convertRow func(Row) Item) *web.Response {
	// CursorPaginate goes back to the first page when a cursor does not fit the
	// query. The contract wants an error, so nobody reads the first page twice.
	if webRequest.URL.Query().Has("cursor") && foundRows.OnFirstPage() {
		return web.Fail(newCursorProblem())
	}

	listPage := ListPage[Item]{Items: []Item{}, HasMore: foundRows.HasMorePages()}
	for _, foundRow := range foundRows.Items() {
		listPage.Items = append(listPage.Items, convertRow(foundRow))
	}
	if listPage.HasMore {
		nextCursor := makeListKey(webRequest) + "." + foundRows.NextCursor().String()
		listPage.NextCursor = &nextCursor
	}

	return web.JSON(listPage)
}

// NewParameterError is `400 bad_request` for one query parameter.
func NewParameterError(parameterName string, errorMessage string) error {
	var fieldErrors validation.Errors
	fieldErrors.Add(parameterName, errorMessage)

	return apiproblems.ConvertToBadRequest(&web.InputError{Fields: fieldErrors})
}

func newCursorProblem() error {
	return apiproblems.NewCodedProblem(http.StatusBadRequest, "invalid_cursor", "The cursor does not belong to this list. Start again without it.")
}

// makeListKey ties a cursor to its path and filters: with others, the same
// position would skip rows without anyone noticing.
func makeListKey(webRequest *web.Request) string {
	filterValues := url.Values{}
	for parameterName, parameterValues := range webRequest.URL.Query() {
		if parameterName != "limit" && parameterName != "cursor" {
			filterValues[parameterName] = parameterValues
		}
	}
	listHash := sha256.Sum256([]byte(webRequest.URL.Path + "?" + filterValues.Encode()))

	return hex.EncodeToString(listHash[:4])
}
