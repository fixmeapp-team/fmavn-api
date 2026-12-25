package identity

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"

	"app/notification"
)

// Limits of the contract (requestOtp, verifyOtp).
const (
	PHONE_NUMBER_PATTERN = `^\+84[35789][0-9]{8}$`
	OTP_CODE_PATTERN     = `^[0-9]{6}$`

	OTP_LIFETIME          = 3 * time.Minute
	OTP_RESEND_WAIT       = 60 * time.Second
	OTP_HOURLY_LIMIT      = 5
	OTP_MAX_WRONG_ATTEMPT = 5
)

type storedOtpCode struct {
	ID                uuid.UUID
	PhoneNumber       string
	ClientApp         clientApp
	CodeHash          string
	WrongAttemptCount int64
	ExpiresAt         time.Time
	UsedAt            *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (storedOtpCode) TableName() string {
	return "identity.otp_codes"
}

// otpChallenge is the contract's OtpChallenge schema.
type otpChallenge struct {
	ExpiresAt time.Time `json:"expires_at"`
	ResendAt  time.Time `json:"resend_at"`
	// TestCode is left out where real SMS are sent.
	TestCode string `json:"test_code,omitempty"`
}

// requestOtpCode makes a code and queues its SMS. It never looks at accounts,
// so neither the answer nor its timing can tell whether one exists.
func requestOtpCode(ctx context.Context, phoneNumber string, requestedApp clientApp, languageCode string) (otpChallenge, error) {
	currentTime := date.Now(ctx).UTC().Truncate(time.Second)
	activeSettings := laravel.ServicesOf[*signInSettings](ctx)
	otpCode, isTestNumber := activeSettings.testCodeMap[phoneNumber]
	if !isTestNumber {
		otpCode = generateOtpCode()
	}

	err := db.Transaction(ctx, func(txContext context.Context) error {
		if err := lockPhoneNumber(txContext, phoneNumber); err != nil {
			return err
		}
		if err := checkPhoneNumberLimits(txContext, phoneNumber, currentTime); err != nil {
			return err
		}

		newCode := storedOtpCode{
			ID:          uuid.NewV7(),
			PhoneNumber: phoneNumber,
			ClientApp:   requestedApp,
			ExpiresAt:   currentTime.Add(OTP_LIFETIME),
			CreatedAt:   currentTime,
		}
		var err error
		if newCode.CodeHash, err = hashOtpCode(txContext, newCode, otpCode); err != nil {
			return err
		}
		if err := model.Create(txContext, &newCode); err != nil {
			return err
		}

		if isTestNumber {
			slog.WarnContext(txContext, "sign-in code requested for a test number, no SMS sent", "phone_number", phoneNumber)

			return nil
		}

		return notification.QueueTextMessage(txContext, notification.TextMessage{
			PhoneNumber: phoneNumber,
			MessageText: writeOtpMessage(languageCode, otpCode),
			ExpiresAt:   newCode.ExpiresAt,
		})
	})
	if err != nil {
		return otpChallenge{}, err
	}

	newChallenge := otpChallenge{ExpiresAt: currentTime.Add(OTP_LIFETIME), ResendAt: currentTime.Add(OTP_RESEND_WAIT)}
	if activeSettings.isCodeReturned {
		newChallenge.TestCode = otpCode
	}

	return newChallenge, nil
}

// checkPhoneNumberLimits counts the codes of both apps together: they reach the
// same phone and cost the same.
func checkPhoneNumberLimits(ctx context.Context, phoneNumber string, currentTime time.Time) error {
	recentCodes, err := model.Query[storedOtpCode]().
		WhereEq("phone_number", phoneNumber).
		WhereGt("created_at", currentTime.Add(-time.Hour)).
		OrderByDesc("created_at").
		Limit(OTP_HOURLY_LIMIT).
		Get(ctx)
	if err != nil || len(recentCodes) == 0 {
		return err
	}

	nextAllowedTime := recentCodes[0].CreatedAt.Add(OTP_RESEND_WAIT)
	if len(recentCodes) == OTP_HOURLY_LIMIT {
		hourEndTime := recentCodes[OTP_HOURLY_LIMIT-1].CreatedAt.Add(time.Hour)
		if hourEndTime.After(nextAllowedTime) {
			nextAllowedTime = hourEndTime
		}
	}
	if currentTime.Before(nextAllowedTime) {
		return &rate.TooManyAttemptsError{Limit: OTP_HOURLY_LIMIT, RetryAfter: nextAllowedTime.Sub(currentTime)}
	}

	return nil
}

// verifyOtpCode checks a code and uses it up. It must run in a transaction that
// holds the phone number's lock and is committed whatever the outcome, because
// a wrong try is counted there. A refusal is therefore a separate result.
func verifyOtpCode(txContext context.Context, phoneNumber string, requestedApp clientApp, otpCode string) (codeRefusal error, err error) {
	currentTime := date.Now(txContext)
	newestCode, err := model.Query[storedOtpCode]().
		WhereEq("phone_number", phoneNumber).
		WhereEq("client_app", requestedApp).
		OrderByDesc("created_at").
		First(txContext)
	switch {
	case db.IsNotFound(err):
		return errInvalidOtp, nil
	case err != nil:
		return nil, err
	case newestCode.UsedAt != nil:
		return errInvalidOtp, nil
	case newestCode.WrongAttemptCount >= OTP_MAX_WRONG_ATTEMPT:
		return errOtpAttemptsExceeded, nil
	case !currentTime.Before(newestCode.ExpiresAt):
		return errOtpExpired, nil
	}

	givenHash, err := hashOtpCode(txContext, newestCode, otpCode)
	if err != nil {
		return nil, err
	}
	if !hmac.Equal([]byte(givenHash), []byte(newestCode.CodeHash)) {
		wrongAttemptCount := newestCode.WrongAttemptCount + 1
		if err := model.Update(txContext, &newestCode, db.Values{"wrong_attempt_count": wrongAttemptCount}); err != nil {
			return nil, err
		}
		if wrongAttemptCount >= OTP_MAX_WRONG_ATTEMPT {
			return errOtpAttemptsExceeded, nil
		}

		return errInvalidOtp, nil
	}

	return nil, model.Update(txContext, &newestCode, db.Values{"used_at": currentTime})
}

// lockPhoneNumber makes requests about one phone number wait for each other
// until the transaction ends. Without it, parallel requests could pass a limit
// together or create two accounts.
func lockPhoneNumber(txContext context.Context, phoneNumber string) error {
	_, err := db.Exec(txContext, "select pg_advisory_xact_lock(hashtextextended(?, 0))", "identity.phone_number:"+phoneNumber)

	return err
}

func generateOtpCode() string {
	randomNumber, _ := rand.Int(rand.Reader, big.NewInt(1_000_000)) // never fails with rand.Reader

	return fmt.Sprintf("%06d", randomNumber)
}

// hashOtpCode is keyed with APP_KEY: there are only a million codes, so anyone
// who reads the database could try them all against a plain hash. The hash also
// covers the row it belongs to.
func hashOtpCode(ctx context.Context, codeRow storedOtpCode, otpCode string) (string, error) {
	appEncrypter, err := crypt.From(ctx)
	if err != nil {
		return "", err
	}
	codeHmac := hmac.New(sha256.New, appEncrypter.Keys()[0])
	codeHmac.Write([]byte(strings.Join([]string{"identity.otp_code", codeRow.ID.String(), codeRow.PhoneNumber, string(codeRow.ClientApp), otpCode}, "|")))

	return hex.EncodeToString(codeHmac.Sum(nil)), nil
}

// writeOtpMessage keeps to letters without accents and to 160 characters, so
// the text is a single, cheap SMS in both languages.
func writeOtpMessage(languageCode string, otpCode string) string {
	if languageCode == "en" {
		return "FixMeApp: " + otpCode + " is your sign-in code. It is valid for 3 minutes. Do not share it with anyone."
	}

	return "FixMeApp: " + otpCode + " la ma dang nhap cua ban, co hieu luc trong 3 phut. Khong chia se ma nay voi bat ky ai."
}
