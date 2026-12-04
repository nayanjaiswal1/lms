package labblock

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

type Issue struct {
	Code     string   `json:"code"`
	Block    string   `json:"block,omitempty"`
	Message  string   `json:"message"`
	Severity Severity `json:"severity"`
}

func Errf(code, block, msg string) Issue {
	return Issue{Code: code, Block: block, Message: msg, Severity: SeverityError}
}

func Warnf(code, block, msg string) Issue {
	return Issue{Code: code, Block: block, Message: msg, Severity: SeverityWarning}
}

func HasErrors(issues []Issue) bool {
	for _, i := range issues {
		if i.Severity == SeverityError {
			return true
		}
	}
	return false
}

const (
	CodeManifestInvalid   = "manifest_invalid"
	CodeUnknownKind       = "unknown_block_kind"
	CodeStackMismatch     = "stack_mismatch"
	CodeAppRange          = "app_version_range"
	CodeUnsatisfied       = "requirement_unsatisfied"
	CodeSlotConflict      = "slot_conflict"
	CodeChainInvalid      = "chain_invalid"
	CodeChainTooLong      = "chain_too_long"
	CodeConflict          = "block_conflict"
	CodeCheckCoverage     = "check_coverage"
	CodeCarrierCoverage   = "carrier_coverage"
	CodeBudget            = "budget_exceeded"
	CodeBlockYanked       = "block_yanked"
	CodeBlockNotFound     = "block_not_found"
	CodeBlockForeignOrg   = "block_foreign_org"
	CodeParamInvalid      = "param_invalid"
	CodeParamLiteral      = "param_literal_unsafe"
	CodePoolInvalid       = "pool_invalid"
	CodeVariantsCapped    = "variants_capped"
	CodeRoleCardinality   = "role_cardinality"
	CodeDifficultyDerived = "difficulty_derived"
)
