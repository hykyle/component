package constant

// 错误码常量
const (
	CodeOK             = 1
	CodeUnknown        = 2
	CodeNotLogin       = 1001
	CodeIllegalParam   = 1002
	CodeTokenExpired   = 1003
	CodePermDenied     = 1004
	CodeNotFound       = 1005
	CodeDuplicate      = 1006
	CodePswdMistake    = 1007
	CodeEmptyParam     = 1008
	CodeCaptchaErr     = 1009
	CodeTokenErr       = 1010
	CodeCircular       = 1011
	CodeCountLimit     = 1012
	CodeUnlicensed     = 1013
	CodeInvalidLicense = 1014
	CodeLeaseExpired   = 1015
	CodeSizeLimit      = 1016
	CodeVerifyFailed   = 1017
)

// 常量错误码信息
var codeMsgs = map[int]string{
	CodeOK:             "ok",
	CodeUnknown:        "unknown",
	CodeNotLogin:       "not login yet",
	CodeIllegalParam:   "illegal param",
	CodeTokenExpired:   "token expired",
	CodePermDenied:     "permission denied",
	CodeDuplicate:      "duplicate",
	CodeNotFound:       "not found",
	CodePswdMistake:    "password mistake",
	CodeEmptyParam:     "empty param",
	CodeCaptchaErr:     "captcha error",
	CodeTokenErr:       "token error",
	CodeCircular:       "circular dependency",
	CodeCountLimit:     "count limit",
	CodeUnlicensed:     "unlicensed",
	CodeInvalidLicense: "invalid license",
	CodeLeaseExpired:   "lease expired",
	CodeSizeLimit:      "size limit",
	CodeVerifyFailed:   "verify failed",
}

// CodeMsg 获取错误码信息
func CodeMsg(code int) string {
	msg, ok := codeMsgs[code]
	if !ok {
		msg = "undefined error"
	}
	return msg
}

// RegisterCode 非并发安全
func RegisterCode(code int, msg string) {
	if _, ok := codeMsgs[code]; ok {
		panic("duplicate error code")
	}
	codeMsgs[code] = msg
}
