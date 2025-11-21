package constants

type RuleEngineCode string

const (
	RuleEngineCodeOk                       RuleEngineCode = "OK"
	RuleEngineCodeBlocking                 RuleEngineCode = "BLOCKING"
	RuleEngineCodeNoBlocking               RuleEngineCode = "NO_BLOCKING"
	RuleEngineCodeTrusted                  RuleEngineCode = "TRUSTED_DEVICE"
	RuleEngineCodeSystemError              RuleEngineCode = "SYSTEM_ERROR"
	RuleEngineCodeParameterValidationError RuleEngineCode = "PARAMETERS_VALIDATION_ERROR"
)
