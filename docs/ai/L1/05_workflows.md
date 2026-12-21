# Workflows

1. Locate the field in the contract and identify its owner using the [code map](03_code_map.md).
2. The Go resources are handwritten. Check `platform/openapi_contract_test.go` and change the Go implementation and snapshot together.
3. Exercise the [HTTP tests](../../../agentkit/deploy_http_test.go) with both saved and inline inputs. Check omission, false, zero, null, identifiers and conditional headers where relevant.
4. Update the [public guide](../../guides/v3-preview.md) and [design notes](../L2/agentkit-design-decisions.md). Run [verification](01_setup.md).

For cross-language changes run `ruby platform/check-sdks.rb` in the Fern config checkout with the SDK worktrees beside it. Missing operations and different success codes remain separate findings.
