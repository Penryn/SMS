package xerr

//go:generate stringer -type Code -linecomment

type Code int

// success
const ErrSuccess Code = 0 // Success

// common err
const (
	ErrUnknown Code = iota + 100001 // 服务异常
	ErrParam                        // 参数错误
)

// user err
const (
	ErrUserNotFound          Code = iota + 200001 // 用户不存在
	ErrUserPasswordIncorrect                      // 用户密码错误
	ErrUserAlreadyExists                          // 用户已存在
	ErrUserNotLogin                               // 用户未登录
	ErrUserPermissionDenied                       // 用户权限不足
)
