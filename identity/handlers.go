package identity

import (
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/support/apiproblems"
	"app/system"
)

// otpRequestBody is the contract's OtpRequest schema.
type otpRequestBody struct {
	PhoneNumber  string    `json:"phone_number"`
	RequestedApp clientApp `json:"app"`
}

func (requestBody *otpRequestBody) Rules() validation.Rules {
	return validation.For(requestBody,
		rule.Field(&requestBody.PhoneNumber, rule.Bail, rule.Required, rule.Regex(PHONE_NUMBER_PATTERN).Message("Enter a Vietnamese mobile number, such as +84901234567")),
		rule.Field(&requestBody.RequestedApp, rule.Required, rule.In(CUSTOMER_APP, PARTNER_APP)),
	)
}

func requestOtp(webRequest *web.Request) *web.Response {
	requestBody, err := webRequest.Validate[otpRequestBody]()
	if err != nil {
		return web.Fail(apiproblems.ConvertToBadRequest(err))
	}

	activeSettings := laravel.ServicesOf[*signInSettings](webRequest)
	if err := limitPerAddress(webRequest, "otp_requests", activeSettings.addressRequestLimit); err != nil {
		return web.Fail(err)
	}
	if err := limitInTotal(webRequest, "otp_requests", activeSettings.totalRequestLimit); err != nil {
		return web.Fail(err)
	}

	newChallenge, err := requestOtpCode(webRequest, requestBody.PhoneNumber, requestBody.RequestedApp, system.ChooseLanguage(webRequest))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(newChallenge).WithStatus(http.StatusAccepted)
}

// otpVerificationBody is the contract's OtpVerification schema.
type otpVerificationBody struct {
	PhoneNumber  string    `json:"phone_number"`
	RequestedApp clientApp `json:"app"`
	OtpCode      string    `json:"code"`
}

func (verificationBody *otpVerificationBody) Rules() validation.Rules {
	return validation.For(verificationBody,
		rule.Field(&verificationBody.PhoneNumber, rule.Bail, rule.Required, rule.Regex(PHONE_NUMBER_PATTERN).Message("Enter a Vietnamese mobile number, such as +84901234567")),
		rule.Field(&verificationBody.RequestedApp, rule.Required, rule.In(CUSTOMER_APP, PARTNER_APP)),
		rule.Field(&verificationBody.OtpCode, rule.Bail, rule.Required, rule.Regex(OTP_CODE_PATTERN).Message("The code has 6 digits")),
	)
}

func verifyOtp(webRequest *web.Request) *web.Response {
	verificationBody, err := webRequest.Validate[otpVerificationBody]()
	if err != nil {
		return web.Fail(apiproblems.ConvertToBadRequest(err))
	}

	verificationLimit := laravel.ServicesOf[*signInSettings](webRequest).addressVerificationLimit
	if err := limitPerAddress(webRequest, "otp_verifications", verificationLimit); err != nil {
		return web.Fail(err)
	}

	signedInResult, err := signIn(webRequest, verificationBody.PhoneNumber, verificationBody.RequestedApp, verificationBody.OtpCode)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(signedInResult)
}

// tokenRefreshBody is the contract's TokenRefresh schema.
type tokenRefreshBody struct {
	RefreshToken string `json:"refresh_token"`
}

func (refreshBody *tokenRefreshBody) Rules() validation.Rules {
	return validation.For(refreshBody, rule.Field(&refreshBody.RefreshToken, rule.Required))
}

func refreshTokens(webRequest *web.Request) *web.Response {
	refreshBody, err := webRequest.Validate[tokenRefreshBody]()
	if err != nil {
		return web.Fail(apiproblems.ConvertToBadRequest(err))
	}

	refreshLimit := laravel.ServicesOf[*signInSettings](webRequest).addressRefreshLimit
	if err := limitPerAddress(webRequest, "token_refreshes", refreshLimit); err != nil {
		return web.Fail(err)
	}

	newTokens, err := refreshSession(webRequest, refreshBody.RefreshToken)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(newTokens)
}

func signOut(webRequest *web.Request) *web.Response {
	if err := revokeSession(webRequest, GetCurrentAccount(webRequest).SessionID); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
