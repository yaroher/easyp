package rules_test

import (
	"testing"

	"github.com/easyp-tech/easyp/internal/core"
	"github.com/easyp-tech/easyp/internal/rules"
)

func TestRPCRulesReadQualifiedMessageTypes(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		rule   core.Rule
		issues []string
	}{
		"request standard name":  {rule: &rules.RPCRequestStandardName{}},
		"response standard name": {
			rule:   &rules.RPCResponseStandardName{},
			issues: []string{"qualified.v1.SaveResponse"},
		},
		"request response unique": {
			rule:   &rules.RPCRequestResponseUnique{},
			issues: []string{"qualified.v1.SaveResponse"},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert, protos := start(t)

			issues, err := tc.rule.Validate(protos[qualifiedProto])
			assert.NoError(err)

			var got []string
			for _, issue := range issues {
				got = append(got, issue.SourceName)
			}

			assert.Equal(tc.issues, got)
		})
	}
}
