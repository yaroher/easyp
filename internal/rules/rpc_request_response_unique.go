package rules

import (
	"github.com/samber/lo"

	"github.com/easyp-tech/easyp/internal/core"
)

var _ core.Rule = (*RPCRequestResponseUnique)(nil)

// RPCRequestResponseUnique checks that RPCs request and response types are only used in one RPC.
type RPCRequestResponseUnique struct {
}

// Message implements lint.Rule.
func (r *RPCRequestResponseUnique) Message() string {
	return "request and response types must be unique across all RPCs"
}

// Validate implements lint.Rule.
func (r *RPCRequestResponseUnique) Validate(protoInfo core.ProtoInfo) ([]core.Issue, error) {
	var res []core.Issue
	var messages []string

	pkg := ""
	if packages := protoInfo.Info.ProtoBody.Packages; len(packages) > 0 {
		pkg = packages[0].Name
	}

	for _, service := range protoInfo.Info.ProtoBody.Services {
		for _, rpc := range service.ServiceBody.RPCs {
			for _, reference := range []string{rpc.RPCRequest.MessageType, rpc.RPCResponse.MessageType} {
				name := messageFullName(pkg, reference)
				if lo.Contains(messages, name) {
					res = core.AppendIssue(res, r, rpc.Meta.Pos, reference, rpc.Comments)

					continue
				}

				messages = append(messages, name)
			}
		}
	}

	return res, nil
}
