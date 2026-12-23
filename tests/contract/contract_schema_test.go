package contract

import "testing"

func TestSchemaCheckFindsContractViolations(t *testing.T) {
	bodyCases := map[string]struct {
		responseBody string
		wantValid    bool
	}{
		"contract example": {`{"status":"ok"}`, true},
		"wrong value":      {`{"status":"up"}`, false},
		"missing field":    {`{}`, false},
		"wrong type":       {`{"status":1}`, false},
		"not JSON":         {`<html>`, false},
	}

	for caseName, bodyCase := range bodyCases {
		t.Run(caseName, func(t *testing.T) {
			schemaError := validateSchemaBody("HealthStatus", bodyCase.responseBody)
			if isValid := schemaError == nil; isValid != bodyCase.wantValid {
				t.Errorf("valid = %v, want %v (error: %v)", isValid, bodyCase.wantValid, schemaError)
			}
		})
	}
}

func TestUnknownSchemaIsAnError(t *testing.T) {
	if schemaError := validateSchemaBody("NoSuchSchema", `{}`); schemaError == nil {
		t.Error("a schema that is not in the contract was accepted")
	}
}
